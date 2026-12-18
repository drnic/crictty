package cricbuzz

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ashish0kumar/crictty/internal/models"

	"github.com/PuerkitoBio/goquery"
)

// URL constants for Cricbuzz API endpoints
const (
	CricbuzzURL               = "https://www.cricbuzz.com"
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
		httpClient: &http.Client{},
	}
}

const requestInterval = 1 * time.Second

var lastRequest time.Time

// makeRequest performs an HTTP GET request to the specified URL with rate limiting
func (c *Client) makeRequest(url string) (*http.Response, error) {
	time.Sleep(time.Until(lastRequest.Add(requestInterval)))
	lastRequest = time.Now()
	return c.httpClient.Get(url)
}

// GetAllLiveMatches fetches all live matches from Cricbuzz
func (c *Client) GetAllLiveMatches() ([]models.MatchInfo, error) {
	// Fetch the Cricbuzz homepage to get live matches
	resp, err := c.makeRequest(CricbuzzURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch cricbuzz homepage: %v", err)
	}
	defer resp.Body.Close()

	// Parse the HTML response
	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %v", err)
	}

	// Find all live matches in the navigation menu
	var matches []models.MatchInfo
	doc.Find("nav.cb-mat-mnu a").Each(func(i int, s *goquery.Selection) {
		text := strings.TrimSpace(s.Text())
		if text == "" || text == "MATCHES" {
			return
		}

		// Check if the match is live
		parts := strings.Split(text, "-")
		if len(parts) >= 2 && strings.TrimSpace(parts[1]) == "Live" {
			href, exists := s.Attr("href")
			if !exists {
				return
			}

			// Extract match ID from the href
			pathParts := strings.Split(href, "/")
			if len(pathParts) < 3 {
				return
			}

			// Convert match ID to uint32
			matchID, err := strconv.ParseUint(pathParts[2], 10, 32)
			if err != nil {
				return
			}

			// Fetch match info using the match ID
			matchInfo, err := c.GetMatchInfo(uint32(matchID))
			if err != nil {
				return
			}

			// Set the match short name and append to the matches slice
			matchInfo.MatchShortName = strings.TrimSpace(parts[0])
			matches = append(matches, matchInfo)
		}
	})

	return matches, nil
}

// GetMatchInfo fetches detailed match information for a given match ID
func (c *Client) GetMatchInfo(matchID uint32) (models.MatchInfo, error) {
	// Construct the URL for the match API
	url := fmt.Sprintf("%s%d", CricbuzzMatchAPI, matchID)
	resp, err := c.makeRequest(url)
	if err != nil {
		return models.MatchInfo{}, fmt.Errorf("failed to fetch match info: %v", err)
	}
	defer resp.Body.Close()

	// Check if the response status is OK
	var cricbuzzJSON models.CricbuzzJSON
	if err := json.NewDecoder(resp.Body).Decode(&cricbuzzJSON); err != nil {
		return models.MatchInfo{}, fmt.Errorf("failed to decode JSON: %v", err)
	}

	// Check if the match is complete
	scorecard, err := c.GetScorecard(matchID)
	if err != nil {
		scorecard = []models.MatchInningsInfo{}
	}

	return models.MatchInfo{
		CricbuzzMatchID:      matchID,
		CricbuzzMatchAPILink: url,
		CricbuzzInfo:         cricbuzzJSON,
		Scorecard:            scorecard,
	}, nil
}

// GetScorecard fetches the scorecard for a given match ID
func (c *Client) GetScorecard(matchID uint32) ([]models.MatchInningsInfo, error) {
	// Construct the URL for the scorecard API
	url := fmt.Sprintf("%s%d", CricbuzzMatchScorecardAPI, matchID)
	resp, err := c.makeRequest(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch scorecard: %v", err)
	}
	defer resp.Body.Close()

	var data scorecardJSON
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("failed to decode scorecard: %v", err)
	}

	var scorecard []models.MatchInningsInfo
	for _, in := range data.ScoreCard {
		var innings models.MatchInningsInfo
		for _, k := range sortedKeys(in.BatTeamDetails.BatsmenData) {
			b := in.BatTeamDetails.BatsmenData[k]
			if b.OutDesc == "" { // yet to bat
				continue
			}
			status := b.OutDesc
			if status == "batting" {
				status = "not out"
			}
			innings.BatsmanDetails = append(innings.BatsmanDetails, models.BatsmanInfo{
				Name: b.Name, Status: status,
				Runs: fmt.Sprint(b.Runs), Balls: fmt.Sprint(b.Balls),
				Fours: fmt.Sprint(b.Fours), Sixes: fmt.Sprint(b.Sixes),
				StrikeRate: fmt.Sprint(b.StrikeRate),
			})
		}
		for _, k := range sortedKeys(in.BowlTeamDetails.BowlersData) {
			b := in.BowlTeamDetails.BowlersData[k]
			innings.BowlerDetails = append(innings.BowlerDetails, models.BowlerInfo{
				Name: b.Name, Overs: fmt.Sprint(b.Overs), Maidens: fmt.Sprint(b.Maidens),
				Runs: fmt.Sprint(b.Runs), Wickets: fmt.Sprint(b.Wickets),
				NoBalls: fmt.Sprint(b.NoBalls), Wides: fmt.Sprint(b.Wides),
				Economy: fmt.Sprint(b.Economy),
			})
		}
		scorecard = append(scorecard, innings)
	}

	return scorecard, nil
}

// scorecardJSON is the part of the scorecard response that the UI shows
type scorecardJSON struct {
	ScoreCard []struct {
		BatTeamDetails struct {
			BatsmenData map[string]struct {
				Name       string `json:"batName"`
				Runs       int    `json:"runs"`
				Balls      int    `json:"balls"`
				Fours      int    `json:"fours"`
				Sixes      int    `json:"sixes"`
				StrikeRate any    `json:"strikeRate"`
				OutDesc    string `json:"outDesc"`
			} `json:"batsmenData"`
		} `json:"batTeamDetails"`
		BowlTeamDetails struct {
			BowlersData map[string]struct {
				Name    string `json:"bowlName"`
				Overs   any    `json:"overs"`
				Maidens int    `json:"maidens"`
				Runs    int    `json:"runs"`
				Wickets int    `json:"wickets"`
				Economy any    `json:"economy"`
				NoBalls int    `json:"no_balls"`
				Wides   int    `json:"wides"`
			} `json:"bowlersData"`
		} `json:"bowlTeamDetails"`
	} `json:"scoreCard"`
}

// sortedKeys orders keys such as "bat_2" and "bat_10" by their number
func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	num := func(k string) int {
		n, _ := strconv.Atoi(k[strings.LastIndex(k, "_")+1:])
		return n
	}
	sort.Slice(keys, func(i, j int) bool { return num(keys[i]) < num(keys[j]) })
	return keys
}
