package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/ashish0kumar/crictty/internal/app"
	"github.com/ashish0kumar/crictty/internal/models"
	"github.com/ashish0kumar/crictty/internal/vestaboard"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	mainWidth    = 65 // Preferred width of the main content area
	minWidth     = 28 // Narrowest width the content is laid out for
	minNameWidth = 12 // Narrowest player name column before a column is dropped
)

// keyMap defines the key bindings for the application
type keyMap struct {
	Up    key.Binding
	Down  key.Binding
	Left  key.Binding
	Right key.Binding
	Tab   key.Binding
	Quit  key.Binding
}

// Define key bindings for navigation and actions
var keys = keyMap{
	Up: key.NewBinding(
		key.WithKeys("up", "k"),
		key.WithHelp("↑/k", "move up"),
	),
	Down: key.NewBinding(
		key.WithKeys("down", "j"),
		key.WithHelp("↓/j", "move down"),
	),
	Left: key.NewBinding(
		key.WithKeys("left", "h"),
		key.WithHelp("←/h", "previous match"),
	),
	Right: key.NewBinding(
		key.WithKeys("right", "l"),
		key.WithHelp("→/l", "next match"),
	),
	Tab: key.NewBinding(
		key.WithKeys("b"),
		key.WithHelp("b", "switch batting/bowling"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
		key.WithHelp("q", "quit"),
	),
}

type tickMsg time.Time

// matchesMsg carries the result of a background refresh
type matchesMsg struct {
	matches []models.MatchInfo
	err     error
}

// boardTickMsg prompts a check of whether the Vestaboard needs updating
type boardTickMsg time.Time

// boardSentMsg carries the result of sending a board to the Vestaboard
type boardSentMsg struct{ err error }

// Model represents the state of the application
type Model struct {
	app            *app.App
	selectedMatch  int
	currentInnings int
	showBowling    bool
	tickRate       int
	width          int
	height         int
	board          *vestaboard.Updater // nil when no Vestaboard is configured
}

// NewModel creates a new Model instance with the given app and tick rate.
// The board may be nil.
func NewModel(app *app.App, tickRate int, board *vestaboard.Updater) Model {
	return Model{
		app:            app,
		selectedMatch:  0,
		currentInnings: 0,
		showBowling:    false,
		tickRate:       tickRate,
		board:          board,
	}
}

// Init initializes the model, setting up the initial state and starting the tick command
func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{tea.EnterAltScreen, tickCmd(m.tickRate), m.windowTitle()}
	if m.board != nil {
		cmds = append(cmds, boardTickCmd())
	}
	return tea.Batch(cmds...)
}

// boardTickCmd returns a command that triggers the next Vestaboard check
func boardTickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return boardTickMsg(t)
	})
}

// fetchCmd returns a command that refreshes the matches in the background
func (m Model) fetchCmd() tea.Cmd {
	selectedID := m.selectedID()
	return func() tea.Msg {
		matches, err := m.app.FetchMatches(selectedID)
		return matchesMsg{matches, err}
	}
}

// selectedID returns the ID of the selected match, or 0 if there is none
func (m Model) selectedID() uint32 {
	if m.selectedMatch < len(m.app.Matches) {
		return m.app.Matches[m.selectedMatch].CricbuzzMatchID
	}
	return 0
}

// SelectedMatchID returns the ID of the selected match, or 0 if there is none
func (m Model) SelectedMatchID() uint32 {
	return m.selectedID()
}

// setMatches replaces the matches, keeping the same match selected
func (m *Model) setMatches(matches []models.MatchInfo) {
	selectedID := m.selectedID()
	m.app.Matches = matches
	for i, match := range matches {
		if match.CricbuzzMatchID == selectedID {
			m.selectedMatch = i
			return
		}
	}
	m.selectedMatch = 0
	m.currentInnings = 0
}

// windowTitle sets the terminal title to the teams and latest score of the
// selected match, or to the match status before play starts
func (m Model) windowTitle() tea.Cmd {
	if m.selectedMatch >= len(m.app.Matches) {
		return tea.SetWindowTitle("crictty")
	}
	match := m.app.Matches[m.selectedMatch]
	header := match.CricbuzzInfo.MatchHeader
	title := match.MatchShortName
	if header.Team1.ShortName != "" && header.Team2.ShortName != "" {
		title = fmt.Sprintf("%s v %s", header.Team1.ShortName, header.Team2.ShortName)
	}

	var latest *models.InningsScore
	for i, in := range match.CricbuzzInfo.Miniscore.MatchScoreDetails.InningsScoreList {
		if latest == nil || in.InningsID > latest.InningsID {
			latest = &match.CricbuzzInfo.Miniscore.MatchScoreDetails.InningsScoreList[i]
		}
	}
	switch {
	case latest != nil && (latest.Score > 0 || latest.Overs > 0 || latest.Wickets > 0):
		title += " · " + m.formatInningsScore(*latest)
	case header.Status != "":
		title += " · " + header.Status
	}
	return tea.SetWindowTitle(title)
}

// tickCmd returns a command that ticks at the specified rate and updates matches
func tickCmd(tickRate int) tea.Cmd {
	return tea.Tick(time.Duration(tickRate)*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// Update handles incoming messages and updates the model state accordingly
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Handle window size changes
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	// Handle key messages for navigation and actions
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keys.Quit):
			return m, tea.Quit
		case key.Matches(msg, keys.Left):
			if m.selectedMatch > 0 {
				m.selectedMatch--
				m.currentInnings = 0
				m.showBowling = false
				return m, m.windowTitle()
			}
		case key.Matches(msg, keys.Right):
			if m.selectedMatch < len(m.app.Matches)-1 {
				m.selectedMatch++
				m.currentInnings = 0
				m.showBowling = false
				return m, m.windowTitle()
			}
		case key.Matches(msg, keys.Up):
			if m.currentInnings > 0 {
				m.currentInnings--
			}
		case key.Matches(msg, keys.Down):
			if m.selectedMatch < len(m.app.Matches) {
				match := m.app.Matches[m.selectedMatch]
				if m.currentInnings < len(match.Scorecard)-1 {
					m.currentInnings++
				}
			}
		case key.Matches(msg, keys.Tab):
			m.showBowling = !m.showBowling
		}

	// Refresh the matches, the next tick is scheduled once the refresh is done
	case tickMsg:
		return m, m.fetchCmd()

	case matchesMsg:
		if msg.err == nil {
			m.setMatches(msg.matches)
		}
		return m, tea.Batch(tickCmd(m.tickRate), m.windowTitle())

	// Update the Vestaboard when something worth showing has happened
	case boardTickMsg:
		cmds := []tea.Cmd{boardTickCmd()}
		if m.selectedMatch < len(m.app.Matches) {
			if board, ok := m.board.Next(m.app.Matches[m.selectedMatch], time.Time(msg)); ok {
				cmds = append(cmds, func() tea.Msg {
					return boardSentMsg{m.board.Send(board)}
				})
			}
		}
		return m, tea.Batch(cmds...)

	case boardSentMsg:
		m.board.Sent(msg.err, time.Now())
	}

	return m, nil
}

// View renders the current state of the model as a string
func (m Model) View() string {
	// If no matches are available show not found message
	if len(m.app.Matches) == 0 {
		return m.renderNotFoundMessage()
	}

	var content strings.Builder

	// Match tabs
	if len(m.app.Matches) > 1 {
		content.WriteString(m.renderMatchTabs())
		content.WriteString("\n")
	}

	// Current match info
	if m.selectedMatch < len(m.app.Matches) {
		match := m.app.Matches[m.selectedMatch]
		content.WriteString(m.renderMatchInfo(match))
		if !m.compact() {
			content.WriteString(helpStyle.Render(fmt.Sprintf("Match id : %d", match.CricbuzzMatchID)))
			content.WriteString("\n")
		}
	}

	// Help
	content.WriteString("\n")
	help := "q: quit • ←→: matches • ↑↓: innings • b: batting/bowling"
	if m.compact() {
		help = "q quit • ←→ match • ↑↓ innings • b bat/bowl"
	}
	content.WriteString(helpStyle.Render(help))
	if m.board != nil {
		content.WriteString("\n")
		content.WriteString(helpStyle.Render(m.board.Status()))
	}

	return m.centerHorizontally(content.String())
}

// contentWidth returns the width to lay the content out in, which is narrower
// than mainWidth when the terminal is. The width is 0 until it is known.
func (m Model) contentWidth() int {
	if m.width == 0 {
		return mainWidth
	}
	return max(minWidth, min(mainWidth, m.width))
}

// compact reports whether the terminal is too narrow for the full layout, such
// as on a phone
func (m Model) compact() bool {
	return m.contentWidth() < mainWidth
}

// spread places two blocks at opposite edges of the content area. It reports
// false if they do not fit next to each other.
func (m Model) spread(left, right string) (string, bool) {
	gap := m.contentWidth() - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		return "", false
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, left, strings.Repeat(" ", gap), right), true
}

// renderMatchTabs renders a tab per match, or only the selected match and its
// position when the tabs do not fit
func (m Model) renderMatchTabs() string {
	names := m.app.GetMatchNames()
	var tabs []string
	for i, name := range names {
		style := tabStyle
		if i == m.selectedMatch {
			style = activeTabStyle
		}
		tabs = append(tabs, style.Render(name))
	}
	row := lipgloss.JoinHorizontal(lipgloss.Top, tabs...)
	if m.width == 0 || lipgloss.Width(row) <= m.width {
		return row
	}
	return scoreStyle.Render(names[m.selectedMatch]) +
		helpStyle.Render(fmt.Sprintf("  %d/%d", m.selectedMatch+1, len(names)))
}

// centerHorizontally centers the content horizontally in the terminal
func (m Model) centerHorizontally(content string) string {
	return lipgloss.NewStyle().
		MarginTop(1).
		Width(m.width).
		Align(lipgloss.Center).
		Render(content)
}

// renderNotFoundMessage renders a message when no live matches are found
func (m Model) renderNotFoundMessage() string {
	notFoundMessage := "\nNo live matches found at the moment :(\n\n" +
		"This could be due to:\n\n" +
		"• Temporary issues with the Cricbuzz API\n" +
		"• No matches currently being played\n" +
		"• Your internet connection\n\n" +
		"Please try again in a few moments.\n\n" +
		"Use the --match-id flag with a valid match ID from Cricbuzz to view a specific match.\n\n"

	notFoundMessage += helpStyle.Render("Press 'q' to quit\n")
	return m.styleNotFoundMessage(notFoundMessage)
}

// styleNotFoundMessage styles the "no matches" message
func (m Model) styleNotFoundMessage(content string) string {
	width, padding := mainWidth, 4
	if m.width > 0 && m.width < mainWidth+2 {
		width, padding = max(minWidth, m.width)-2, 1 // leave room for the border
	}
	return tabStyle.
		Width(width).
		MarginTop(max(0, (m.height-20)/2)).
		MarginLeft(max(0, (m.width-width-2)/2)).
		Padding(0, padding).
		Render(content)
}

// renderMatchInfo renders the match information including teams, scores, and current innings
func (m Model) renderMatchInfo(match models.MatchInfo) string {
	var content strings.Builder

	// Match header
	if len(m.app.Matches) <= 1 {
		header := fmt.Sprintf("%s vs %s - %s",
			match.CricbuzzInfo.MatchHeader.Team1.ShortName,
			match.CricbuzzInfo.MatchHeader.Team2.ShortName,
			match.CricbuzzInfo.MatchHeader.MatchFormat)
		headerStyled := activeTabStyle.Align(lipgloss.Center)
		if m.compact() {
			headerStyled = scoreStyle
		}
		content.WriteString(headerStyled.Render(header))
		content.WriteString("\n")
	}

	// Team scores
	content.WriteString("\n")
	content.WriteString(m.renderTeamScores(match.CricbuzzInfo.Miniscore.MatchScoreDetails))
	content.WriteString("\n\n")

	// Current innings info
	miniscore := match.CricbuzzInfo.Miniscore
	content.WriteString(m.renderCurrentInnings(miniscore))
	content.WriteString("\n")

	// Scorecard with batting/bowling tabs
	if len(match.Scorecard) > 0 && m.currentInnings < len(match.Scorecard) {
		content.WriteString(m.renderCurrentInningsScorecard(match.Scorecard[m.currentInnings], m.currentInnings))
	}

	return content.String()
}

// renderTeamScores renders the scores of both teams in a match
func (m Model) renderTeamScores(scoreDetails models.MatchScoreDetails) string {
	if len(scoreDetails.InningsScoreList) == 0 {
		return ""
	}

	// The first and third innings go on the left, the others on the right
	var all, left, right []string
	for i, innings := range scoreDetails.InningsScoreList {
		score := scoreStyle.Render(m.formatInningsScore(innings))
		all = append(all, score)
		if i%2 == 0 {
			left = append(left, score)
		} else {
			right = append(right, score)
		}
	}

	row, ok := m.spread(
		lipgloss.JoinVertical(lipgloss.Left, left...),
		lipgloss.JoinVertical(lipgloss.Right, right...))
	if !ok {
		return strings.Join(all, "\n")
	}
	return row
}

// formatInningsScore formats the innings score for display
func (m Model) formatInningsScore(innings models.InningsScore) string {
	if innings.IsDeclared {
		return fmt.Sprintf("%s %d/%d D (%.1f)",
			innings.BatTeamName,
			innings.Score,
			innings.Wickets,
			innings.Overs)
	} else if innings.Wickets == 10 {
		return fmt.Sprintf("%s %d (%.1f)",
			innings.BatTeamName,
			innings.Score,
			innings.Overs)
	} else {
		return fmt.Sprintf("%s %d/%d (%.1f)",
			innings.BatTeamName,
			innings.Score,
			innings.Wickets,
			innings.Overs)
	}
}

// renderCurrentInnings renders the current innings information including batsmen and bowler details
func (m Model) renderCurrentInnings(miniscore models.CricbuzzMiniscore) string {
	var content strings.Builder

	statusGap := "\n\n\n"
	if m.compact() {
		statusGap = "\n\n"
	}

	// Show live if there is no status and the match is in progress
	if miniscore.Status == "" && miniscore.MatchScoreDetails.State == "In Progress" {
		content.WriteString(statusStyle.Render("1st Innings"))
		content.WriteString(statusGap)
	}

	// Match status
	if miniscore.Status != "" {
		statusStyled := statusStyle.Width(m.contentWidth()).Align(lipgloss.Center)
		content.WriteString(statusStyled.Render(miniscore.Status))
		content.WriteString(statusGap)
	}

	// Left side - Current batsmen
	striker := fmt.Sprintf("%s %d(%d)*",
		miniscore.BatsmanStriker.BatName,
		miniscore.BatsmanStriker.BatRuns,
		miniscore.BatsmanStriker.BatBalls)

	nonStriker := fmt.Sprintf("%s %d(%d)",
		miniscore.BatsmanNonStriker.BatName,
		miniscore.BatsmanNonStriker.BatRuns,
		miniscore.BatsmanNonStriker.BatBalls)

	// Right side - Current bowler
	bowlerName := miniscore.BowlerStriker.BowlName

	bowlerFigures := fmt.Sprintf("%d-%d (%.1f)",
		miniscore.BowlerStriker.BowlWkts,
		miniscore.BowlerStriker.BowlRuns,
		miniscore.BowlerStriker.BowlOvs)

	batsmen := lipgloss.JoinVertical(lipgloss.Left,
		scoreStyle.Render(striker), scoreStyle.Render(nonStriker))
	bowler := lipgloss.JoinVertical(lipgloss.Right,
		scoreStyle.Render(bowlerName), scoreStyle.Render(bowlerFigures))

	row, ok := m.spread(batsmen, bowler)
	if !ok {
		row = lipgloss.JoinVertical(lipgloss.Center, batsmen, bowler)
	}
	content.WriteString(row)

	return content.String()
}

// renderCurrentInningsScorecard renders the scorecard for the current innings
func (m Model) renderCurrentInningsScorecard(innings models.MatchInningsInfo, inningsNumber int) string {
	var content strings.Builder

	match := m.app.Matches[m.selectedMatch]

	// Display innings indicator based on match format
	inningsIndicator := m.renderInningsIndicator(inningsNumber, len(match.Scorecard))
	scorecardTabs := m.renderScorecardTabs()

	headerRow, ok := m.spread(inningsIndicator, scorecardTabs)
	if !ok {
		headerRow = lipgloss.JoinVertical(lipgloss.Center, inningsIndicator, scorecardTabs)
	}

	content.WriteString(fmt.Sprintf("\n%s\n", headerRow))

	// Display the Batting or Bowling card based on the toggle
	if m.showBowling {
		if len(innings.BowlerDetails) > 0 {
			content.WriteString(m.renderBowlingCard(innings.BowlerDetails))
		} else {
			content.WriteString(statusStyle.Render("No bowling data available for this innings"))
		}
	} else {
		if len(innings.BatsmanDetails) > 0 {
			content.WriteString(m.renderBattingCard(innings.BatsmanDetails))
		} else {
			content.WriteString(statusStyle.Render("No batting data available for this innings"))
		}
	}
	content.WriteString("\n")

	return content.String()
}

func (m Model) renderInningsIndicator(currentInnings, totalInnings int) string {
	// Create the tabs
	var inningsTabs []string
	for i := 0; i < totalInnings; i++ {
		tabLabel := ""
		switch i {
		case 0:
			tabLabel = fmt.Sprintf("%dst", i+1)
		case 1:
			tabLabel = fmt.Sprintf("%dnd", i+1)
		case 2:
			tabLabel = fmt.Sprintf("%drd", i+1)
		default:
			tabLabel = fmt.Sprintf("%dth", i+1)
		}

		if i == currentInnings {
			inningsTabs = append(inningsTabs, activeTabStyle.Render(tabLabel))
		} else {
			inningsTabs = append(inningsTabs, tabStyle.Render(tabLabel))
		}
	}

	// Join tabs together
	return lipgloss.JoinHorizontal(lipgloss.Center, inningsTabs...)
}

// renderScorecardTabs renders the tabs for switching between batting and bowling scorecards
func (m Model) renderScorecardTabs() string {
	var battingTab, bowlingTab string

	if m.showBowling {
		battingTab = tabStyle.Render("Bat")
		bowlingTab = activeTabStyle.Render("Bowl")
	} else {
		battingTab = activeTabStyle.Render("Bat")
		bowlingTab = tabStyle.Render("Bowl")
	}

	tabs := lipgloss.JoinHorizontal(lipgloss.Center, battingTab, bowlingTab)
	if m.compact() {
		return tabs
	}
	return lipgloss.NewStyle().MarginBottom(1).Render(tabs)
}

// renderTableRow lays out a player name and five statistics across the content
// area. The columns tighten on a narrow terminal, and the last one is dropped
// if there would be too little room for the name.
func (m Model) renderTableRow(style lipgloss.Style, name string, stats ...string) string {
	widths := []int{5, 4, 4, 3, 8}
	if m.compact() {
		widths = []int{4, 3, 3, 2, 6}
	}

	nameWidth := func() int {
		w := m.contentWidth() - 2 // the style pads each side
		for _, col := range widths {
			w -= col + 1
		}
		return w
	}
	if nameWidth() < minNameWidth {
		widths = widths[:len(widths)-1]
	}

	row := fmt.Sprintf("%-*s", nameWidth(), truncateString(name, nameWidth()))
	for i, col := range widths {
		row += fmt.Sprintf(" %*s", col, stats[i])
	}
	return style.Render(row)
}

// playerRowStyle returns the style of a player's row, without the blank line
// above it on a narrow terminal so that a whole innings fits on a phone
func (m Model) playerRowStyle() lipgloss.Style {
	if m.compact() {
		return rowStyle.MarginTop(0)
	}
	return rowStyle
}

// renderBattingCard renders the batting scoreboard for the current innings
func (m Model) renderBattingCard(batsmen []models.BatsmanInfo) string {
	if len(batsmen) == 0 {
		return ""
	}

	var content strings.Builder

	content.WriteString(m.renderTableRow(tableHeaderStyle, "Batsman", "R", "B", "4s", "6s", "S/R"))
	content.WriteString("\n")

	// Separator line
	separator := strings.Repeat("─", m.contentWidth())
	content.WriteString(helpStyle.Render(separator))
	content.WriteString("\n")

	// Data rows
	for _, bat := range batsmen {
		// Check if player is out
		isOut := bat.Status != "" &&
			bat.Status != "not out" &&
			bat.Status != "*" &&
			!strings.Contains(strings.ToLower(bat.Status), "not out")

		// Player stats row
		nameRow := m.renderTableRow(m.playerRowStyle(),
			bat.Name,
			bat.Runs,
			bat.Balls,
			bat.Fours,
			bat.Sixes,
			bat.StrikeRate)

		content.WriteString(nameRow)
		content.WriteString("\n")

		// Dismissal info below name
		if isOut {
			dismissalInfo := strings.TrimSpace(bat.Status)
			dismissalRow := dismissalInfo
			dismissalStyle := lipgloss.NewStyle().
				Width(m.contentWidth()).
				Align(lipgloss.Left).
				PaddingLeft(1).
				Foreground(lipgloss.Color("8"))
			content.WriteString(dismissalStyle.Render(dismissalRow))
			content.WriteString("\n")
		} else {
			dismissalRow := "not out"
			dismissalStyle := lipgloss.NewStyle().
				Width(m.contentWidth()).
				Align(lipgloss.Left).
				PaddingLeft(1).
				Foreground(lipgloss.Color("8"))
			content.WriteString(dismissalStyle.Render(dismissalRow))
			content.WriteString("\n")
		}
	}

	return content.String()
}

// renderBowlingCard renders the bowling scoreboard for the current innings
func (m Model) renderBowlingCard(bowlers []models.BowlerInfo) string {
	if len(bowlers) == 0 {
		return ""
	}

	var content strings.Builder

	content.WriteString(m.renderTableRow(tableHeaderStyle, "Bowler", "O", "M", "R", "W", "Econ"))
	content.WriteString("\n")

	// Separator line
	separator := strings.Repeat("─", m.contentWidth())
	content.WriteString(helpStyle.Render(separator))
	content.WriteString("\n")

	// Data rows
	for _, bowl := range bowlers {
		// Bowler stats row
		nameRow := m.renderTableRow(m.playerRowStyle(),
			bowl.Name,
			bowl.Overs,
			bowl.Maidens,
			bowl.Runs,
			bowl.Wickets,
			bowl.Economy)

		content.WriteString(nameRow)
		content.WriteString("\n")
	}

	return content.String()
}

// truncateString truncates a string to a maximum length and appends "..." if truncated
func truncateString(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen-3]) + "..."
}
