package ui

import (
	"strings"
	"testing"

	"github.com/ashish0kumar/crictty/internal/models"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

var navNames = []string{
	"AUS vs NZ - TEST", "RSA vs ENG - TEST", "BOL vs LIONS - TEST",
	"NWEST vs KNG - TEST", "NZW vs BANW - ODI", "IND vs SL - T20",
}

func TestMatchNavUsesBoxesWhenTheyFit(t *testing.T) {
	if got := renderMatchNav(navNames, 0, 200); lipgloss.Height(got) != 3 {
		t.Errorf("want boxed tabs, got:\n%s", got)
	}
}

func TestMatchNavSlim(t *testing.T) {
	want := "AUS vs NZ - TEST | RSA vs ENG | BOL vs LIONS | NWEST vs KNG | NZW vs BANW | IND vs SL"
	if got := renderMatchNav(navNames, 0, 108); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestMatchNavKeepsSelectedVisible(t *testing.T) {
	for width := 25; width <= 120; width++ {
		for i, name := range navNames {
			got := renderMatchNav(navNames, i, width)
			if !strings.Contains(got, name) {
				t.Errorf("width %d: %q does not show %q", width, got, name)
			}
			if w := lipgloss.Width(got); w > width {
				t.Errorf("width %d: %q is %d wide", width, got, w)
			}
		}
	}
}

func TestNotOutBatsmenAreBold(t *testing.T) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI)
	defer lipgloss.SetColorProfile(old)

	card := Model{height: 60}.renderBattingCard([]models.BatsmanInfo{
		{Name: "Tom Latham", Status: "lbw b Mitchell Starc"},
		{Name: "Jacob Duffy", Status: "not out"},
	})
	for _, line := range strings.Split(card, "\n") {
		bold := strings.Contains(line, "\x1b[1m")
		if strings.Contains(line, "Tom Latham") && bold {
			t.Errorf("dismissed batsman is bold: %q", line)
		}
		if strings.Contains(line, "Jacob Duffy") && !bold {
			t.Errorf("not out batsman is not bold: %q", line)
		}
	}
}
