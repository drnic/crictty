package vestaboard

import (
	"fmt"
	"strings"

	"github.com/ashish0kumar/crictty/internal/models"
)

// Theme is the pair of colours that alternate around the border. The first
// colour is also the left edge, and the second the right edge.
type Theme [2]int

var colours = map[string]int{
	"black":  0,
	"red":    63,
	"orange": 64,
	"yellow": 65,
	"green":  66,
	"blue":   67,
	"violet": 68,
	"white":  69,
}

// teamThemes maps teams to the closest available tiles. Order matters: when
// both teams in a match have a theme, the one listed first is used.
var teamThemes = []struct {
	team  string
	theme string
}{
	{"Australia", "yellow,green"},
	{"Brisbane Heat", "blue,green"}, // teal

	// Big Bash League
	{"Adelaide Strikers", "blue,white"},
	{"Hobart Hurricanes", "violet,white"},
	{"Melbourne Renegades", "red,white"},
	{"Melbourne Stars", "green,white"},
	{"Perth Scorchers", "orange,white"},
	{"Sydney Sixers", "violet,red"}, // magenta
	{"Sydney Thunder", "green,yellow"},

	// International
	{"Afghanistan", "blue,red"},
	{"Bangladesh", "green,red"},
	{"England", "blue,red"},
	{"India", "blue,orange"},
	{"Ireland", "green,blue"},
	{"New Zealand", "black,white"},
	{"Pakistan", "green,white"},
	{"South Africa", "green,yellow"},
	{"Sri Lanka", "blue,yellow"},
	{"West Indies", "red,yellow"},
	{"Zimbabwe", "red,green"},
}

// themeFunc picks the theme for a match, or nil for no border
type themeFunc func(models.MatchHeader) *Theme

// ParseTheme understands "auto" (match the teams playing), "none", a team
// name, or one or two colours such as "yellow,green"
func ParseTheme(s string) (themeFunc, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	fixed := func(t *Theme) themeFunc {
		return func(models.MatchHeader) *Theme { return t }
	}

	switch s {
	case "", "auto":
		return autoTheme, nil
	case "none":
		return fixed(nil), nil
	}
	for _, t := range teamThemes {
		if strings.ToLower(t.team) == s {
			theme, err := parseColours(t.theme)
			return fixed(theme), err
		}
	}
	theme, err := parseColours(s)
	if err != nil {
		return nil, fmt.Errorf("unknown theme %q: use auto, none, a team name, or colours such as yellow,green", s)
	}
	return fixed(theme), nil
}

func parseColours(s string) (*Theme, error) {
	names := strings.Split(s, ",")
	if len(names) > 2 {
		return nil, fmt.Errorf("too many colours in %q", s)
	}
	var theme Theme
	for i := range theme {
		name := strings.TrimSpace(names[i%len(names)])
		code, ok := colours[name]
		if !ok {
			return nil, fmt.Errorf("unknown colour %q", name)
		}
		theme[i] = code
	}
	return &theme, nil
}

// autoTheme picks the theme of the first listed team that is playing
func autoTheme(header models.MatchHeader) *Theme {
	team1 := strings.TrimSuffix(header.Team1.Name, " Women")
	team2 := strings.TrimSuffix(header.Team2.Name, " Women")
	for _, t := range teamThemes {
		if t.team == team1 || t.team == team2 {
			theme, _ := parseColours(t.theme)
			return theme
		}
	}
	return nil
}
