package cricbuzz

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ashish0kumar/crictty/internal/models"
)

// URL constants for Cricbuzz endpoints
const (
	CricbuzzLiveScoresURL     = "https://www.cricbuzz.com/cricket-match/live-scores"
	CricbuzzMatchAPI          = "https://www.cricbuzz.com/api/mcenter/comm/"
	CricbuzzMatchScorecardAPI = "https://www.cricbuzz.com/api/mcenter/scorecard/"
)

// Client represents the Cricbuzz API client
type Client struct {
	httpClient *http.Client
}

// NewClient initializes a new Cricbuzz API client
func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 20 * time.Second},
	}
}

const requestInterval = 1 * time.Second

var lastRequest time.Time

// get fetches the specified URL with rate limiting and returns its body
func (c *Client) get(url string) ([]byte, error) {
	time.Sleep(time.Until(lastRequest.Add(requestInterval)))
	lastRequest = time.Now()

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %s", resp.Status)
	}
	return io.ReadAll(resp.Body)
}

// LiveMatch identifies a match that is currently being played
type LiveMatch struct {
	ID        uint32
	ShortName string
}

// GetLiveMatches lists the matches currently being played
func (c *Client) GetLiveMatches() ([]LiveMatch, error) {
	page, err := c.get(CricbuzzLiveScoresURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch live scores: %v", err)
	}
	return parseLiveMatches(page)
}

// The page embeds its data as a sequence of JSON string fragments
var pageDataPattern = regexp.MustCompile(`self\.__next_f\.push\(\[1,("(?:[^"\\]|\\.)*")\]\)`)

// parseLiveMatches extracts the in-progress matches from the live scores page
func parseLiveMatches(page []byte) ([]LiveMatch, error) {
	var data strings.Builder
	for _, m := range pageDataPattern.FindAllSubmatch(page, -1) {
		var fragment string
		if err := json.Unmarshal(m[1], &fragment); err == nil {
			data.WriteString(fragment)
		}
	}

	const marker = `"matchInfo":{`
	var matches []LiveMatch
	found := false
	seen := map[uint32]bool{}
	for rest := data.String(); ; {
		i := strings.Index(rest, marker)
		if i < 0 {
			break
		}
		rest = rest[i+len(marker)-1:]

		var info struct {
			MatchID uint32 `json:"matchId"`
			State   string `json:"state"`
			Team1   struct {
				ShortName string `json:"teamSName"`
			} `json:"team1"`
			Team2 struct {
				ShortName string `json:"teamSName"`
			} `json:"team2"`
		}
		if err := json.NewDecoder(strings.NewReader(rest)).Decode(&info); err != nil || info.MatchID == 0 {
			continue
		}
		found = true
		if seen[info.MatchID] || !isLive(info.State) {
			continue
		}
		seen[info.MatchID] = true
		matches = append(matches, LiveMatch{
			ID:        info.MatchID,
			ShortName: info.Team1.ShortName + " vs " + info.Team2.ShortName,
		})
	}

	// Distinguish "nothing on right now" from "the page layout changed"
	if !found {
		return nil, fmt.Errorf("no match data found on the live scores page")
	}
	return matches, nil
}

// isLive reports whether a match state means play is under way, breaks included
func isLive(state string) bool {
	switch state {
	case "", "Preview", "Upcoming", "Complete", "Abandon":
		return false
	}
	return true
}

// GetMatchInfo fetches detailed match information for a given match ID
func (c *Client) GetMatchInfo(matchID uint32) (models.MatchInfo, error) {
	url := fmt.Sprintf("%s%d", CricbuzzMatchAPI, matchID)
	body, err := c.get(url)
	if err != nil {
		return models.MatchInfo{}, fmt.Errorf("failed to fetch match info: %v", err)
	}

	var cricbuzzJSON models.CricbuzzJSON
	if err := json.Unmarshal(body, &cricbuzzJSON); err != nil {
		return models.MatchInfo{}, fmt.Errorf("failed to decode JSON: %v", err)
	}
	if cricbuzzJSON.MatchHeader.MatchID == 0 {
		return models.MatchInfo{}, fmt.Errorf("match %d not found", matchID)
	}

	// The scorecard is optional, matches that have not started have none
	scorecard, err := c.GetScorecard(matchID)
	if err != nil {
		scorecard = []models.MatchInningsInfo{}
	}

	return models.MatchInfo{
		CricbuzzMatchID:      matchID,
		CricbuzzMatchAPILink: url,
		CricbuzzInfo:         cricbuzzJSON,
		Scorecard:            scorecard,
		LastUpdated:          time.Now(),
	}, nil
}

// GetScorecard fetches the scorecard for a given match ID
func (c *Client) GetScorecard(matchID uint32) ([]models.MatchInningsInfo, error) {
	body, err := c.get(fmt.Sprintf("%s%d", CricbuzzMatchScorecardAPI, matchID))
	if err != nil {
		return nil, fmt.Errorf("failed to fetch scorecard: %v", err)
	}
	return parseScorecard(body)
}

// parseScorecard converts the scorecard API response into innings details
func parseScorecard(body []byte) ([]models.MatchInningsInfo, error) {
	var raw struct {
		ScoreCard []struct {
			InningsID      uint32 `json:"inningsId"`
			BatTeamDetails struct {
				BatsmenData map[string]struct {
					Name       string     `json:"batName"`
					OutDesc    string     `json:"outDesc"`
					Runs       models.Num `json:"runs"`
					Balls      models.Num `json:"balls"`
					Fours      models.Num `json:"fours"`
					Sixes      models.Num `json:"sixes"`
					StrikeRate models.Num `json:"strikeRate"`
				} `json:"batsmenData"`
			} `json:"batTeamDetails"`
			BowlTeamDetails struct {
				BowlersData map[string]struct {
					Name    string     `json:"bowlName"`
					Overs   models.Num `json:"overs"`
					Maidens models.Num `json:"maidens"`
					Runs    models.Num `json:"runs"`
					Wickets models.Num `json:"wickets"`
					NoBalls models.Num `json:"no_balls"`
					Wides   models.Num `json:"wides"`
					Economy models.Num `json:"economy"`
				} `json:"bowlersData"`
			} `json:"bowlTeamDetails"`
			ScoreDetails struct {
				RevisedOvers models.Num `json:"revisedOvers"`
			} `json:"scoreDetails"`
		} `json:"scoreCard"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("failed to decode scorecard: %v", err)
	}
	sort.SliceStable(raw.ScoreCard, func(i, j int) bool {
		return raw.ScoreCard[i].InningsID < raw.ScoreCard[j].InningsID
	})

	var scorecard []models.MatchInningsInfo
	for _, in := range raw.ScoreCard {
		innings := models.MatchInningsInfo{RevisedOvers: float64(in.ScoreDetails.RevisedOvers)}
		for _, k := range orderedKeys(in.BatTeamDetails.BatsmenData) {
			b := in.BatTeamDetails.BatsmenData[k]
			if b.OutDesc == "" && b.Balls == 0 {
				continue // yet to bat
			}
			innings.BatsmanDetails = append(innings.BatsmanDetails, models.BatsmanInfo{
				Name:       b.Name,
				Status:     b.OutDesc,
				Runs:       num(b.Runs),
				Balls:      num(b.Balls),
				Fours:      num(b.Fours),
				Sixes:      num(b.Sixes),
				StrikeRate: fmt.Sprintf("%.2f", b.StrikeRate),
			})
		}
		for _, k := range orderedKeys(in.BowlTeamDetails.BowlersData) {
			b := in.BowlTeamDetails.BowlersData[k]
			innings.BowlerDetails = append(innings.BowlerDetails, models.BowlerInfo{
				Name:    b.Name,
				Overs:   num(b.Overs),
				Maidens: num(b.Maidens),
				Runs:    num(b.Runs),
				Wickets: num(b.Wickets),
				NoBalls: num(b.NoBalls),
				Wides:   num(b.Wides),
				Economy: fmt.Sprintf("%.2f", b.Economy),
			})
		}
		scorecard = append(scorecard, innings)
	}
	return scorecard, nil
}

// num formats a number without trailing zeros
func num(n models.Num) string {
	return strconv.FormatFloat(float64(n), 'f', -1, 64)
}

// orderedKeys sorts keys such as "bat_2" and "bat_10" by their numeric suffix
func orderedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	position := func(k string) int {
		n, _ := strconv.Atoi(k[strings.LastIndex(k, "_")+1:])
		return n
	}
	sort.Slice(keys, func(i, j int) bool { return position(keys[i]) < position(keys[j]) })
	return keys
}
