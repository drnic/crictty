package app

import (
	"fmt"

	"github.com/ashish0kumar/crictty/internal/cricbuzz"
	"github.com/ashish0kumar/crictty/internal/models"
)

// App represents the main application structure
type App struct {
	client      *cricbuzz.Client
	singleMatch bool
	Matches     []models.MatchInfo
}

// New initializes a new App instance with all live matches
func New() (*App, error) {
	a := &App{client: cricbuzz.NewClient()}
	matches, err := a.FetchMatches(0)
	if err != nil {
		return nil, fmt.Errorf("failed to get live matches: %v", err)
	}
	a.Matches = matches
	return a, nil
}

// NewWithMatchID initializes a new App instance with a specific match ID
func NewWithMatchID(matchID uint32) (*App, error) {
	client := cricbuzz.NewClient()
	matchInfo, err := client.GetMatchInfo(matchID)
	if err != nil {
		return nil, fmt.Errorf("failed to get match info: %v", err)
	}

	matchInfo.MatchShortName = fmt.Sprintf("%s vs %s",
		matchInfo.CricbuzzInfo.MatchHeader.Team1.ShortName,
		matchInfo.CricbuzzInfo.MatchHeader.Team2.ShortName)

	return &App{
		client:      client,
		singleMatch: true,
		Matches:     []models.MatchInfo{matchInfo},
	}, nil
}

// FetchMatches fetches fresh match data without modifying the App, so it can
// run in the background. The selected match is kept even after it stops being
// live, so its result can still be seen.
func (a *App) FetchMatches(selectedID uint32) ([]models.MatchInfo, error) {
	previous := make(map[uint32]models.MatchInfo, len(a.Matches))
	for _, m := range a.Matches {
		previous[m.CricbuzzMatchID] = m
	}

	if a.singleMatch {
		id := a.Matches[0].CricbuzzMatchID
		match, err := a.client.GetMatchInfo(id)
		if err != nil {
			return nil, err
		}
		match.MatchShortName = previous[id].MatchShortName
		return []models.MatchInfo{match}, nil
	}

	live, err := a.client.GetLiveMatches()
	if err != nil {
		return nil, err
	}
	if selected, ok := previous[selectedID]; ok {
		listed := false
		for _, l := range live {
			listed = listed || l.ID == selectedID
		}
		if !listed {
			live = append(live, cricbuzz.LiveMatch{ID: selectedID, ShortName: selected.MatchShortName})
		}
	}

	var matches []models.MatchInfo
	for _, l := range live {
		match, err := a.client.GetMatchInfo(l.ID)
		if err != nil {
			// Keep showing the last known data through a temporary failure
			old, ok := previous[l.ID]
			if !ok {
				continue
			}
			match = old
		}
		match.MatchShortName = l.ShortName
		matches = append(matches, match)
	}
	return matches, nil
}

// GetMatchNames returns a slice of match names formatted for display
func (a *App) GetMatchNames() []string {
	names := make([]string, len(a.Matches))
	for i, match := range a.Matches {
		names[i] = fmt.Sprintf("%s - %s",
			match.MatchShortName,
			match.CricbuzzInfo.MatchHeader.MatchFormat)
	}
	return names
}
