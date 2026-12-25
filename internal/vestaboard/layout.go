package vestaboard

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/ashish0kumar/crictty/internal/models"
)

const (
	boardRows = 6
	boardCols = 22
	textLines = boardRows - 2 // inside the border
	textCols  = boardCols - 4 // inside the border and a blank column each side
)

// Board is a grid of Vestaboard character codes
type Board [boardRows][boardCols]int

// line is a row of text with a left-aligned label and a right-aligned value
type line struct{ label, value string }

// Render lays out a match as four lines of text, with a border if themed
func Render(match models.MatchInfo, theme *Theme) Board {
	var board Board
	if theme != nil {
		for col := 0; col < boardCols; col++ {
			board[0][col] = theme[col%2]
			board[boardRows-1][col] = theme[col%2]
		}
		for row := 1; row < boardRows-1; row++ {
			board[row][0] = theme[0]
			board[row][boardCols-1] = theme[1]
		}
	}

	for i, l := range matchLines(match) {
		if i == textLines {
			break
		}
		for j, code := range encode(l.format()) {
			board[i+1][j+2] = code
		}
	}
	return board
}

// format fits the line to the text width, shortening the label if necessary
func (l line) format() string {
	label, value := []rune(l.label), []rune(l.value)
	if len(value) > textCols {
		value = value[:textCols]
	}
	room := textCols - len(value)
	if len(value) > 0 {
		room-- // keep a gap between them
	}
	if room < 0 {
		room = 0
	}
	if len(label) > room {
		label = label[:room]
	}
	return string(label) + strings.Repeat(" ", textCols-len(label)-len(value)) + string(value)
}

// matchLines chooses what is worth showing at this stage of the match
func matchLines(match models.MatchInfo) []line {
	header := match.CricbuzzInfo.MatchHeader
	mini := match.CricbuzzInfo.Miniscore
	current, ok := currentInnings(match)

	if !ok {
		return previewLines(header)
	}
	if header.Complete || matchState(match) == "Complete" {
		return resultLines(match)
	}

	score := line{current.BatTeamName, formatScore(current)}
	isTest := header.MatchFormat == "TEST"
	var lines []line

	switch {
	case (isTest && current.InningsID == 4) || (!isTest && current.InningsID == 2):
		lines = append([]line{score}, chaseLines(match, current)...)

	case isTest && current.InningsID > 1:
		lead := 0
		for _, in := range mini.MatchScoreDetails.InningsScoreList {
			if in.BatTeamID == current.BatTeamID {
				lead += int(in.Score)
			} else {
				lead -= int(in.Score)
			}
		}
		position := line{"LEAD", fmt.Sprint(lead)}
		if lead < 0 {
			position = line{"TRAIL", fmt.Sprint(-lead)}
		} else if lead == 0 {
			position = line{"SCORES LEVEL", ""}
		}
		lines = append([]line{score, position}, batterLines(mini)...)

	case !isTest && current.InningsID == 1:
		balls := ballsBowled(current.Overs)
		lines = []line{score, {"OVERS", formatOvers(balls)}}
		if balls > 0 {
			rate := float64(current.Score) * 6 / float64(balls)
			lines = append(lines, line{"RUN RATE", fmt.Sprintf("%.2f", rate)})
			if max := maxBalls(match, current); max > balls {
				projected := math.Round(rate * float64(max) / 6)
				lines = append(lines, line{"PROJECTED", fmt.Sprintf("%.0f", projected)})
			}
		}

	default:
		lines = []line{score, {"OVERS", formatOvers(ballsBowled(current.Overs))}}
		lines = append(lines, batterLines(mini)...)
	}

	// During a break say so, in place of the least important line
	switch state := matchState(match); state {
	case "", "In Progress", "Preview", "Toss":
	default:
		if state == "Drink" {
			state = "Drinks"
		}
		if len(lines) >= textLines {
			lines = lines[:textLines-1]
		}
		lines = append(lines, line{state, ""})
	}
	return lines
}

// chaseLines describes a run chase in the last innings of a match
func chaseLines(match models.MatchInfo, current models.InningsScore) []line {
	mini := match.CricbuzzInfo.Miniscore

	// Prefer the supplied target, as rain can revise it
	target := int(mini.Target)
	if target == 0 {
		target = 1
		for _, in := range mini.MatchScoreDetails.InningsScoreList {
			if in.BatTeamID == current.BatTeamID {
				if in.InningsID != current.InningsID {
					target -= int(in.Score)
				}
			} else {
				target += int(in.Score)
			}
		}
	}
	need := target - int(current.Score)
	if need < 0 {
		need = 0
	}
	lines := []line{{"NEED", fmt.Sprint(need)}}

	left := ballsBowled(float32(mini.OversRem))
	if left == 0 {
		left = maxBalls(match, current) - ballsBowled(current.Overs)
	}
	if left <= 0 {
		return append(lines, batterLines(mini)...)
	}
	return append(lines,
		line{"OVERS LEFT", formatOvers(left)},
		line{"RRR", fmt.Sprintf("%.2f", float64(need)*6/float64(left))})
}

// batterLines shows the batters at the crease. Their order does not depend on
// who is on strike, so that the tiles do not flip every time they cross.
func batterLines(mini models.CricbuzzMiniscore) []line {
	first, second := mini.BatsmanStriker, mini.BatsmanNonStriker
	if first.BatID == second.BatID {
		second = models.Batsman{}
	} else if first.BatID > second.BatID {
		first, second = second, first
	}
	var lines []line
	for _, b := range []models.Batsman{first, second} {
		if names := strings.Fields(b.BatName); len(names) > 0 {
			lines = append(lines, line{names[len(names)-1], fmt.Sprint(b.BatRuns)})
		}
	}
	return lines
}

// resultLines shows each team's latest score and who won
func resultLines(match models.MatchInfo) []line {
	header := match.CricbuzzInfo.MatchHeader
	innings := match.CricbuzzInfo.Miniscore.MatchScoreDetails.InningsScoreList

	var lines []line
	for _, team := range []models.Team{header.Team1, header.Team2} {
		var latest models.InningsScore
		for _, in := range innings {
			if in.BatTeamID == team.ID && in.InningsID > latest.InningsID {
				latest = in
			}
		}
		value := "-"
		if latest.InningsID > 0 {
			value = formatScore(latest)
		}
		lines = append(lines, line{team.ShortName, value})
	}

	result := header.Status
	for _, team := range []models.Team{header.Team1, header.Team2} {
		if team.Name != "" {
			result = strings.Replace(result, team.Name, team.ShortName, 1)
		}
	}
	return append(lines, wrap(result)...)
}

// previewLines describes a match that has not started
func previewLines(header models.MatchHeader) []line {
	lines := []line{
		{header.Team1.ShortName + " V " + header.Team2.ShortName, ""},
		{header.MatchDescription, ""},
	}
	start := time.UnixMilli(int64(header.MatchStartTimestamp))
	if header.State == "Preview" || header.State == "Upcoming" {
		return append(lines, line{"STARTS", start.Local().Format("Mon 3:04PM")})
	}
	return append(lines, wrap(header.Status)...)
}

// wrap splits text into lines that fit the board
func wrap(text string) []line {
	var lines []line
	current := ""
	for _, word := range strings.Fields(text) {
		if current != "" && len(current)+1+len(word) > textCols {
			lines = append(lines, line{current, ""})
			current = ""
		}
		current = strings.TrimSpace(current + " " + word)
	}
	if current != "" {
		lines = append(lines, line{current, ""})
	}
	return lines
}

// currentInnings returns the most recent innings, if play has started
func currentInnings(match models.MatchInfo) (models.InningsScore, bool) {
	var current models.InningsScore
	for _, in := range match.CricbuzzInfo.Miniscore.MatchScoreDetails.InningsScoreList {
		if in.InningsID > current.InningsID {
			current = in
		}
	}
	return current, current.InningsID > 0
}

func matchState(match models.MatchInfo) string {
	if state := match.CricbuzzInfo.Miniscore.MatchScoreDetails.State; state != "" {
		return state
	}
	return match.CricbuzzInfo.MatchHeader.State
}

// formatScore formats a score the Australian way, wickets first
func formatScore(in models.InningsScore) string {
	if in.Wickets == 10 {
		return fmt.Sprint(in.Score)
	}
	score := fmt.Sprintf("%d/%d", in.Wickets, in.Score)
	if in.IsDeclared {
		score += " DEC"
	}
	return score
}

// ballsBowled converts overs such as 12.3 (12 overs and 3 balls) into balls
func ballsBowled(overs float32) int {
	tenths := int(math.Round(float64(overs) * 10))
	return tenths/10*6 + tenths%10
}

func formatOvers(balls int) string {
	if balls%6 == 0 {
		return fmt.Sprint(balls / 6)
	}
	return fmt.Sprintf("%d.%d", balls/6, balls%6)
}

// maxBalls returns the length of a limited overs innings, or 0 if unknown
func maxBalls(match models.MatchInfo, in models.InningsScore) int {
	if i := int(in.InningsID) - 1; i >= 0 && i < len(match.Scorecard) {
		if revised := match.Scorecard[i].RevisedOvers; revised > 0 {
			return ballsBowled(float32(revised))
		}
	}
	switch match.CricbuzzInfo.MatchHeader.MatchFormat {
	case "T20":
		return 20 * 6
	case "ODI":
		return 50 * 6
	}
	return 0
}

const (
	letters     = "ABCDEFGHIJKLMNOPQRSTUVWXYZ" // codes 1 to 26
	digits      = "1234567890"                 // codes 27 to 36
	punctuation = "!@#$() - +&=;: '\"%,.  /? " // codes 37 to 61, spaces are unused
)

// encode converts text to character codes, leaving unsupported ones blank
func encode(text string) []int {
	var codes []int
	for _, r := range strings.ToUpper(text) {
		code := 0
		if r != ' ' {
			if i := strings.IndexRune(letters+digits+punctuation, r); i >= 0 {
				code = i + 1
			}
		}
		codes = append(codes, code)
	}
	return codes
}
