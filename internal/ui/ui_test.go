package ui

import (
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
	if cmd != nil {
		t.Error("a key press should not schedule another refresh")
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
