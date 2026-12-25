package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ashish0kumar/crictty/internal/app"
	"github.com/ashish0kumar/crictty/internal/models"

	tea "github.com/charmbracelet/bubbletea"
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
