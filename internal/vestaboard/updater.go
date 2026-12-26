// Package vestaboard shows the selected match on a Vestaboard
package vestaboard

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/ashish0kumar/crictty/internal/models"
)

const (
	apiURL = "https://cloud.vestaboard.com/"

	settleTime  = 3 * time.Second  // wait for the user to stop switching matches
	minInterval = 16 * time.Second // the API drops messages sent within 15s
	retryDelay  = time.Minute      // wait after a failure
	maxInterval = 15 * time.Minute // refresh a slow match at least this often
)

// snapshot is what the match looked like when the board was last considered
type snapshot struct {
	matchID uint32
	innings uint32
	wickets uint32
	overs   int // completed overs, in units of Updater.overs
	state   string
}

// Updater decides when the board needs to change, and changes it. Next, Sent
// and Status must be called from one goroutine, Send may be called from any.
type Updater struct {
	apiKey string
	url    string
	client *http.Client
	theme  themeFunc
	overs  int

	selected      uint32 // match the user is looking at
	selectedSince time.Time

	shown       snapshot
	shownAt     time.Time
	board       Board
	nextAllowed time.Time

	sending      bool
	pending      snapshot
	pendingBoard Board
	status       string
}

// New creates an Updater, or returns nil if no API key is configured
func New(config Config) (*Updater, error) {
	if config.APIKey == "" {
		return nil, nil
	}
	theme, err := ParseTheme(config.Theme)
	if err != nil {
		return nil, err
	}
	return &Updater{
		apiKey: config.APIKey,
		url:    apiURL,
		client: &http.Client{Timeout: 15 * time.Second},
		theme:  theme,
		overs:  config.Overs,
		status: "Vestaboard: waiting",
	}, nil
}

// Next returns the board to send now, if any. The board makes noise when it
// moves, so it only changes when there is news: a different match, a wicket, a
// change of innings or state, the end of an over, or a long time without any.
// The caller must pass the result of Send to Sent.
func (u *Updater) Next(match models.MatchInfo, now time.Time) (Board, bool) {
	if match.CricbuzzMatchID != u.selected {
		u.selected = match.CricbuzzMatchID
		u.selectedSince = now
	}
	if u.sending || now.Before(u.nextAllowed) || now.Sub(u.selectedSince) < settleTime {
		return Board{}, false
	}

	current, _ := currentInnings(match)
	latest := snapshot{
		matchID: match.CricbuzzMatchID,
		innings: current.InningsID,
		wickets: current.Wickets,
		overs:   ballsBowled(current.Overs) / 6 / u.overs,
		state:   matchState(match),
	}
	if latest == u.shown && now.Sub(u.shownAt) < maxInterval {
		return Board{}, false
	}

	board := Render(match, u.theme(match.CricbuzzInfo.MatchHeader))
	if board == u.board {
		u.shown, u.shownAt = latest, now
		return Board{}, false
	}
	u.sending = true
	u.pending, u.pendingBoard = latest, board
	return board, true
}

// Sent records the outcome of sending the board returned by Next
func (u *Updater) Sent(err error, now time.Time) {
	u.sending = false
	if err != nil {
		u.nextAllowed = now.Add(retryDelay)
		u.status = fmt.Sprintf("Vestaboard: %v", err)
		return
	}
	u.shown, u.shownAt, u.board = u.pending, now, u.pendingBoard
	u.nextAllowed = now.Add(minInterval)
	u.status = "Vestaboard: updated " + now.Format("3:04PM")
}

// Status describes the last update, for display
func (u *Updater) Status() string {
	return u.status
}

// Send shows the board on the Vestaboard
func (u *Updater) Send(board Board) error {
	body, err := json.Marshal(map[string]Board{"characters": board})
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, u.url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Vestaboard-Token", u.apiKey)

	resp, err := u.client.Do(req)
	if err != nil {
		return fmt.Errorf("could not reach the board")
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 == 2 || resp.StatusCode == http.StatusNotModified {
		return nil
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return fmt.Errorf("API key rejected (%s)", resp.Status)
	}
	detail, _ := io.ReadAll(io.LimitReader(resp.Body, 80))
	// The board already shows this message, such as after restarting crictty
	if resp.StatusCode == http.StatusConflict && strings.Contains(string(detail), "currently displayed") {
		return nil
	}
	return fmt.Errorf("%s %s", resp.Status, strings.Join(strings.Fields(string(detail)), " "))
}
