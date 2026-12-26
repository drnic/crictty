package vestaboard

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ashish0kumar/crictty/internal/models"
)

var (
	aus  = models.Team{ID: 4, Name: "Australia", ShortName: "AUS"}
	nz   = models.Team{ID: 13, Name: "New Zealand", ShortName: "NZ"}
	heat = models.Team{ID: 193, Name: "Brisbane Heat", ShortName: "BRH"}
	six  = models.Team{ID: 198, Name: "Sydney Sixers", ShortName: "SYS"}
)

func newMatch(format string, t1, t2 models.Team, innings ...models.InningsScore) models.MatchInfo {
	var m models.MatchInfo
	m.CricbuzzMatchID = 1
	m.CricbuzzInfo.MatchHeader = models.MatchHeader{MatchFormat: format, Team1: t1, Team2: t2, State: "In Progress"}
	for i := range innings {
		innings[i].InningsID = uint32(i + 1)
	}
	m.CricbuzzInfo.Miniscore.MatchScoreDetails = models.MatchScoreDetails{State: "In Progress", InningsScoreList: innings}
	m.CricbuzzInfo.Miniscore.BatsmanStriker = models.Batsman{BatID: 9, BatName: "Steven Smith", BatRuns: 88}
	m.CricbuzzInfo.Miniscore.BatsmanNonStriker = models.Batsman{BatID: 2, BatName: "Head", BatRuns: 41}
	return m
}

func score(t models.Team, runs, wickets uint32, overs float32) models.InningsScore {
	return models.InningsScore{BatTeamID: t.ID, BatTeamName: t.ShortName, Score: runs, Wickets: wickets, Overs: overs}
}

// text converts a board back to text, with colours as lowercase initials
func text(b Board) string {
	var rows []string
	for _, row := range b {
		var s strings.Builder
		for _, c := range row {
			switch {
			case c == 0:
				s.WriteByte(' ')
			case c >= 63:
				s.WriteByte("roygbvw"[c-63])
			default:
				s.WriteByte((letters + digits + punctuation)[c-1])
			}
		}
		rows = append(rows, s.String())
	}
	return strings.Join(rows, "\n")
}

func TestRender(t *testing.T) {
	chase := newMatch("TEST", aus, nz, score(nz, 300, 10, 90), score(aus, 250, 10, 80), score(nz, 300, 10, 90), score(aus, 257, 5, 60.5))
	chase.CricbuzzInfo.Miniscore.OversRem = 22.1

	unknownOvers := chase
	unknownOvers.CricbuzzInfo.Miniscore.OversRem = 0

	stumps := newMatch("TEST", aus, nz, score(nz, 300, 10, 90), score(aus, 212, 3, 61))
	stumps.CricbuzzInfo.Miniscore.MatchScoreDetails.State = "Stumps"

	rain := newMatch("T20", six, heat, score(six, 160, 7, 20), score(heat, 50, 1, 5))
	rain.CricbuzzInfo.Miniscore.Target = 101
	rain.Scorecard = []models.MatchInningsInfo{{}, {RevisedOvers: 12}}

	result := newMatch("T20", six, heat, score(six, 160, 7, 20), score(heat, 161, 5, 18.2))
	result.CricbuzzInfo.MatchHeader.Complete = true
	result.CricbuzzInfo.MatchHeader.Status = "Brisbane Heat won by 5 wkts"

	tests := []struct {
		name  string
		match models.MatchInfo
		theme string
		want  string
	}{
		{"test chase", chase, "auto", `
ygygygygygygygygygygyg
y AUS          5/257 g
y NEED            94 g
y OVERS LEFT    22.1 g
y RRR           4.24 g
ygygygygygygygygygygyg`},
		{"test chase, overs left unknown", unknownOvers, "none", `
                      
  AUS          5/257  
  NEED            94  
  HEAD            41  
  SMITH           88  
                      `},
		{"test stumps", stumps, "none", `
                      
  AUS          3/212  
  TRAIL           88  
  HEAD            41  
  STUMPS              
                      `},
		{"batting first", newMatch("T20", six, heat, score(heat, 87, 3, 10)), "auto", `
bgbgbgbgbgbgbgbgbgbgbg
b BRH           3/87 g
b OVERS           10 g
b RUN RATE      8.70 g
b PROJECTED      174 g
bgbgbgbgbgbgbgbgbgbgbg`},
		{"rain-affected chase", rain, "none", `
                      
  BRH           1/50  
  NEED            51  
  OVERS LEFT       7  
  RRR           7.29  
                      `},
		{"result", result, "none", `
                      
  SYS          7/160  
  BRH          5/161  
  BRH WON BY 5 WKTS   
                      
                      `},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			theme, err := ParseTheme(tt.theme)
			if err != nil {
				t.Fatal(err)
			}
			got := text(Render(tt.match, theme(tt.match.CricbuzzInfo.MatchHeader)))
			if want := strings.TrimPrefix(tt.want, "\n"); got != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

func TestLineFormatAlwaysFits(t *testing.T) {
	for _, l := range []line{{"A VERY LONG TEAM NAME", "10/1000 DEC"}, {"X", strings.Repeat("9", 30)}, {"", ""}} {
		if got := l.format(); len(got) != textCols {
			t.Errorf("%q is %d wide", got, len(got))
		}
	}
}

func TestEncode(t *testing.T) {
	got := encode("Az190!-+/?*")
	want := []int{1, 26, 27, 35, 36, 37, 44, 46, 59, 60, 0}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got %v, want %v", got, want)
			break
		}
	}
}

func TestThemes(t *testing.T) {
	for _, team := range teamThemes {
		if _, err := ParseTheme(team.team); err != nil {
			t.Error(err)
		}
	}
	if _, err := ParseTheme("purple"); err == nil {
		t.Error("expected an error for an unknown theme")
	}
	unknown := models.MatchHeader{Team1: models.Team{Name: "Thailand"}, Team2: models.Team{Name: "Uzbekistan"}}
	if autoTheme(unknown) != nil {
		t.Error("expected no theme for teams without one")
	}
	women := models.MatchHeader{Team1: models.Team{Name: "India Women"}, Team2: models.Team{Name: "Australia Women"}}
	if got := autoTheme(women); got == nil || *got != (Theme{65, 66}) {
		t.Errorf("got %v for Australia Women", got)
	}
}

func TestUpdaterTiming(t *testing.T) {
	u, err := New(Config{APIKey: "key", Overs: 1})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	check := func(what string, after time.Duration, m models.MatchInfo, want bool, sendErr error) {
		t.Helper()
		now = now.Add(after)
		_, got := u.Next(m, now)
		if got != want {
			t.Errorf("%s: got %v, want %v", what, got, want)
		}
		if got {
			u.Sent(sendErr, now)
		}
	}
	at := func(runs, wickets uint32, overs float32) models.MatchInfo {
		return newMatch("T20", six, heat, score(heat, runs, wickets, overs))
	}

	check("just selected", 0, at(10, 0, 1.2), false, nil)
	check("settled", settleTime, at(10, 0, 1.2), true, nil)
	check("mid-over", time.Minute, at(14, 0, 1.4), false, nil)
	check("end of over", time.Minute, at(15, 0, 2), true, nil)
	check("wicket too soon", time.Second, at(15, 1, 2.1), false, nil)
	check("wicket once allowed", minInterval, at(15, 1, 2.1), true, errors.New("offline"))
	check("waiting to retry", minInterval, at(15, 1, 2.1), false, nil)
	check("retry", retryDelay, at(15, 1, 2.1), true, nil)
	check("runs only, much later", maxInterval, at(19, 1, 2.3), true, nil)
	check("nothing new, much later", maxInterval, at(19, 1, 2.3), false, nil)

	other := at(50, 2, 6)
	other.CricbuzzMatchID = 2
	check("switched match", time.Minute, other, false, nil)
	check("switched back", time.Second, at(19, 1, 2.3), false, nil)
	check("back where we were", time.Minute, at(19, 1, 2.3), false, nil)
	check("switched match again", time.Second, other, false, nil)
	check("switched match settled", settleTime, other, true, nil)
}

func TestSend(t *testing.T) {
	status := http.StatusOK
	var token string
	var got struct{ Characters [][]int }
	var reply string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token = r.Header.Get("X-Vestaboard-Token")
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(reply))
	}))
	defer server.Close()

	u, _ := New(Config{APIKey: "secret", Overs: 1})
	u.url = server.URL
	if err := u.Send(Board{{1, 2, 3}}); err != nil {
		t.Fatal(err)
	}
	if token != "secret" || len(got.Characters) != boardRows || len(got.Characters[0]) != boardCols || got.Characters[0][2] != 3 {
		t.Errorf("unexpected request: token %q, body %v", token, got)
	}
	status = http.StatusForbidden
	if err := u.Send(Board{}); err == nil || strings.Contains(err.Error(), "secret") {
		t.Errorf("unexpected error %v", err)
	}

	// A message that is already on the board is a success, but other conflicts are not
	status = http.StatusConflict
	reply = `{"status":"error","message":"This message is currently displayed on the Vestaboard"}`
	if err := u.Send(Board{}); err != nil {
		t.Errorf("unexpected error %v", err)
	}
	reply = `{"status":"error","message":"Something else"}`
	if err := u.Send(Board{}); err == nil {
		t.Error("expected an error for an unrelated conflict")
	}
}

func TestLoadConfig(t *testing.T) {
	for _, name := range []string{"VESTABOARD_API_KEY", "VESTABOARD_THEME", "VESTABOARD_OVERS"} {
		t.Setenv(name, "")
	}
	dir := t.TempDir()
	local, home := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	os.WriteFile(local, []byte("# comment\nexport VESTABOARD_API_KEY=\"abc\"\nOTHER=1\n"), 0o600)
	os.WriteFile(home, []byte("VESTABOARD_API_KEY=xyz\nVESTABOARD_OVERS=5   # Tests\n"), 0o600)
	t.Setenv("VESTABOARD_THEME", "none")

	keyFile := filepath.Join(dir, "key")
	os.WriteFile(keyFile, []byte("fromfile\n"), 0o600)

	config, err := loadConfig([]string{local, home, filepath.Join(dir, "missing")}, keyFile)
	if err != nil {
		t.Fatal(err)
	}
	if want := (Config{APIKey: "abc", Theme: "none", Overs: 5}); config != want {
		t.Errorf("got %+v, want %+v", config, want)
	}

	// The key file is used only when no other setting gives a key
	config, err = loadConfig(nil, keyFile)
	if err != nil {
		t.Fatal(err)
	}
	if config.APIKey != "fromfile" {
		t.Errorf("got key %q from key file, want %q", config.APIKey, "fromfile")
	}
	config, err = loadConfig(nil, filepath.Join(dir, "missing"))
	if err != nil || config.APIKey != "" {
		t.Errorf("missing key file: got key %q, err %v", config.APIKey, err)
	}
}
