package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ashish0kumar/crictty/internal/app"
	"github.com/ashish0kumar/crictty/internal/models"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func matches(ids ...uint32) []models.MatchInfo {
	var list []models.MatchInfo
	for _, id := range ids {
		list = append(list, models.MatchInfo{CricbuzzMatchID: id})
	}
	return list
}

func TestSelectionSurvivesRefresh(t *testing.T) {
	var m tea.Model = NewModel(&app.App{Matches: matches(1, 2, 3)}, 1000, nil)

	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRight})
	if cmd == nil {
		t.Fatal("a key press should update the terminal title")
	}
	if msg := fmt.Sprintf("%T", cmd()); msg != "tea.setWindowTitleMsg" {
		t.Errorf("a key press sent %s, want only a title update", msg)
	}
	if id := m.(Model).selectedID(); id != 2 {
		t.Fatalf("selected %d, want 2", id)
	}

	m, cmd = m.Update(matchesMsg{matches: matches(9, 1, 3, 2)})
	if cmd == nil {
		t.Error("a finished refresh should schedule the next one")
	}
	if id := m.(Model).selectedID(); id != 2 {
		t.Errorf("selected %d after the list changed, want 2", id)
	}

	m, _ = m.Update(matchesMsg{matches: matches(9)})
	if id := m.(Model).selectedID(); id != 9 {
		t.Errorf("selected %d after the match went away, want 9", id)
	}
	m, _ = m.Update(matchesMsg{matches: nil})
	if id := m.(Model).selectedID(); id != 0 {
		t.Errorf("selected %d with no matches, want 0", id)
	}
}

func TestWindowTitle(t *testing.T) {
	match := models.MatchInfo{MatchShortName: "AUS vs NZ - TEST"}
	match.CricbuzzInfo.MatchHeader.Team1.ShortName = "AUS"
	match.CricbuzzInfo.MatchHeader.Team2.ShortName = "NZ"
	match.CricbuzzInfo.MatchHeader.Status = "Match starts at 10:30"
	scores := &match.CricbuzzInfo.Miniscore.MatchScoreDetails.InningsScoreList
	*scores = []models.InningsScore{{InningsID: 1, BatTeamName: "AUS"}}

	title := func() string {
		m := NewModel(&app.App{Matches: []models.MatchInfo{match}}, 1000, nil)
		return fmt.Sprint(m.windowTitle()())
	}
	if got, want := title(), "AUS v NZ · Match starts at 10:30"; got != want {
		t.Errorf("before play got %q, want %q", got, want)
	}

	(*scores)[0].Score, (*scores)[0].Wickets, (*scores)[0].Overs = 42, 1, 10.2
	if got := title(); got == "AUS v NZ · Match starts at 10:30" || !strings.Contains(got, "42") {
		t.Errorf("during play got %q, want the score", got)
	}
}

func testMatch() models.MatchInfo {
	match := models.MatchInfo{MatchShortName: "AUS vs NZ", CricbuzzMatchID: 151239}
	header := &match.CricbuzzInfo.MatchHeader
	header.Team1.ShortName, header.Team2.ShortName, header.MatchFormat = "AUS", "NZ", "TEST"
	mini := &match.CricbuzzInfo.Miniscore
	mini.Status = "Day 4: 1st Session - Australia trail by 92 runs"
	mini.BatsmanStriker = models.Batsman{BatName: "Travis Head", BatRuns: 20, BatBalls: 25}
	mini.BatsmanNonStriker = models.Batsman{BatName: "Jack Clayton", BatRuns: 7, BatBalls: 5}
	mini.BowlerStriker = models.Bowler{BowlName: "Nathan Smith", BowlRuns: 14, BowlOvs: 1.5}
	mini.MatchScoreDetails.InningsScoreList = []models.InningsScore{
		{InningsID: 1, BatTeamName: "AUS", Score: 228, Wickets: 10, Overs: 75.4},
		{InningsID: 2, BatTeamName: "NZ", Score: 374, Wickets: 10, Overs: 145.2},
		{InningsID: 3, BatTeamName: "AUS", Score: 54, Wickets: 1, Overs: 8.5},
	}
	var innings models.MatchInningsInfo
	for i := 0; i < 11; i++ {
		innings.BatsmanDetails = append(innings.BatsmanDetails, models.BatsmanInfo{
			Name: "Jake Weatherald", Status: "b Kyle Jamieson",
			Runs: "125", Balls: "223", Fours: "14", Sixes: "0", StrikeRate: "108.70"})
		innings.BowlerDetails = append(innings.BowlerDetails, models.BowlerInfo{
			Name: "Nathan Smith", Overs: "31.5", Maidens: "10", Runs: "114", Wickets: "0", Economy: "7.64"})
	}
	match.Scorecard = []models.MatchInningsInfo{innings, innings, innings}
	return match
}

func TestViewFitsTerminalWidth(t *testing.T) {
	one := []models.MatchInfo{testMatch()}
	several := []models.MatchInfo{testMatch(), testMatch(), testMatch()}
	for _, list := range [][]models.MatchInfo{nil, one, several} {
		for _, bowling := range []bool{false, true} {
			for width := minWidth; width <= 120; width++ {
				m := NewModel(&app.App{Matches: list}, 1000, nil)
				m.width, m.height, m.showBowling = width, 45, bowling
				if got := lipgloss.Width(m.View()); got > width {
					t.Errorf("%d matches, bowling %v: view is %d wide in a terminal of %d",
						len(list), bowling, got, width)
				}
			}
		}
	}
}

func TestPhoneLayout(t *testing.T) {
	m := NewModel(&app.App{Matches: []models.MatchInfo{testMatch()}}, 1000, nil)
	m.width, m.height = 50, 45
	view := m.View()
	t.Log("\n" + view)

	if got := lipgloss.Height(view); got > m.height-1 {
		t.Errorf("a full innings is %d lines tall, leaving no room for the board status in %d", got, m.height)
	}
	onOneLine := func(parts ...string) {
		t.Helper()
		for _, line := range strings.Split(view, "\n") {
			found := true
			for _, part := range parts {
				found = found && strings.Contains(line, part)
			}
			if found {
				return
			}
		}
		t.Errorf("no line contains all of %q", parts)
	}
	onOneLine("AUS 228", "NZ 374")
	onOneLine("Travis Head", "Nathan Smith")
	onOneLine("1st", "3rd", "Bat", "Bowl")
	onOneLine("Jake Weatherald", "125", "223", "14", "108.70")
}
