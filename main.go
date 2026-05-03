package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ── colour palette ────────────────────────────────────────────────────────────

var (
	colorBG       = lipgloss.Color("#120d1e") // deep blue-purple background
	colorGrid     = lipgloss.Color("#FF8C00") // orange grid lines
	colorFixed    = lipgloss.Color("#FFD700") // gold  – numbers given by puzzle
	colorUser     = lipgloss.Color("#90EE90") // green – user's correct entries
	colorError    = lipgloss.Color("#FF6B6B") // red   – wrong entry
	colorCursorBG = lipgloss.Color("#2d1b5e") // lighter purple for selected cell
	colorTitle    = lipgloss.Color("#DA70D6") // orchid title text
	colorHelp     = lipgloss.Color("#9B72CF") // muted purple for help text
	colorHelpKey  = lipgloss.Color("#FFD700") // gold key labels
	colorWin      = lipgloss.Color("#00FF7F") // spring-green win message
	colorDimDot   = lipgloss.Color("#3a2a5e") // dim dot for empty cursor cell
)

// rainbow cycle used when a correct digit is entered
var flashPalette = []lipgloss.Color{
	"#FF0000", "#FF6600", "#FFFF00", "#00FF00",
	"#00BFFF", "#8B00FF", "#FF00FF", "#FF1493",
}

const flashTicks = 18 // total animation frames per correct entry

// ── message types ─────────────────────────────────────────────────────────────

type flashMsg time.Time

// ── model ─────────────────────────────────────────────────────────────────────

type model struct {
	grid     [9][9]int
	solution [9][9]int
	fixed    [9][9]bool // cells the player cannot change
	errors   [9][9]bool // cells containing a wrong digit
	cursor   [2]int     // [row, col]
	flash    map[[2]int]int
	won      bool
	showHelp bool
	width    int
	height   int
}

func newModel() model {
	rand.Seed(time.Now().UnixNano()) //nolint:staticcheck
	puzzle, solution := generatePuzzle()

	var fixed [9][9]bool
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			fixed[r][c] = puzzle[r][c] != 0
		}
	}

	return model{
		grid:     puzzle,
		solution: solution,
		fixed:    fixed,
		cursor:   [2]int{4, 4},
		flash:    make(map[[2]int]int),
		showHelp: true,
	}
}

func (m model) Init() tea.Cmd { return nil }

// tick schedules the next animation frame.
func tick() tea.Cmd {
	return tea.Tick(70*time.Millisecond, func(t time.Time) tea.Msg {
		return flashMsg(t)
	})
}

func (m model) checkWin() bool {
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			if m.grid[r][c] != m.solution[r][c] {
				return false
			}
		}
	}
	return true
}

// ── Update ────────────────────────────────────────────────────────────────────

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height

	case flashMsg:
		for cell := range m.flash {
			m.flash[cell]--
			if m.flash[cell] <= 0 {
				delete(m.flash, cell)
			}
		}
		if len(m.flash) > 0 {
			return m, tick()
		}

	case tea.KeyMsg:
		// ── win screen controls ──
		if m.won {
			switch msg.String() {
			case "n", "r", "enter":
				return newModel(), nil
			case "q", "ctrl+c":
				return m, tea.Quit
			}
			return m, nil
		}

		// ── gameplay controls ──
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit

		case "up", "k":
			if m.cursor[0] > 0 {
				m.cursor[0]--
			}
		case "down", "j":
			if m.cursor[0] < 8 {
				m.cursor[0]++
			}
		case "left", "h":
			if m.cursor[1] > 0 {
				m.cursor[1]--
			}
		case "right", "l":
			if m.cursor[1] < 8 {
				m.cursor[1]++
			}

		case "tab":
			// Jump to the next empty editable cell (wraps around)
			r, c := m.cursor[0], m.cursor[1]
			for i := 0; i < 81; i++ {
				c++
				if c >= 9 {
					c = 0
					r = (r + 1) % 9
				}
				if !m.fixed[r][c] && m.grid[r][c] == 0 {
					m.cursor = [2]int{r, c}
					break
				}
			}

		case "1", "2", "3", "4", "5", "6", "7", "8", "9":
			r, c := m.cursor[0], m.cursor[1]
			if !m.fixed[r][c] {
				num := int(msg.String()[0] - '0')
				m.grid[r][c] = num
				if num == m.solution[r][c] {
					m.errors[r][c] = false
					m.flash[[2]int{r, c}] = flashTicks
					if m.checkWin() {
						m.won = true
					}
					return m, tick()
				}
				m.errors[r][c] = true
			}

		case "backspace", "delete", " ":
			r, c := m.cursor[0], m.cursor[1]
			if !m.fixed[r][c] {
				m.grid[r][c] = 0
				m.errors[r][c] = false
			}

		case "?":
			m.showHelp = !m.showHelp

		case "n":
			return newModel(), nil
		}
	}

	return m, nil
}

// ── View ──────────────────────────────────────────────────────────────────────

func (m model) View() string {
	titleStyle := lipgloss.NewStyle().
		Foreground(colorTitle).
		Background(colorBG).
		Bold(true)

	title := titleStyle.Render("  ★  S U D O K U  ★  ")
	grid := m.renderGrid()

	var bottom string
	switch {
	case m.won:
		ws := lipgloss.NewStyle().
			Foreground(colorWin).
			Background(colorBG).
			Bold(true)
		bottom = ws.Render("  ★  YOU WIN!  Press N for a new game or Q to quit  ★  ")

	case m.showHelp:
		bottom = m.renderHelp()

	default:
		bottom = lipgloss.NewStyle().
			Foreground(colorHelp).
			Background(colorBG).
			Render("  Press ? for help")
	}

	content := lipgloss.JoinVertical(lipgloss.Center,
		title,
		"",
		grid,
		"",
		bottom,
	)

	if m.width > 0 && m.height > 0 {
		return lipgloss.NewStyle().
			Width(m.width).
			Height(m.height).
			Align(lipgloss.Center, lipgloss.Center).
			Background(colorBG).
			Render(content)
	}

	return lipgloss.NewStyle().
		Background(colorBG).
		Padding(1, 3).
		Render(content)
}

// renderGrid builds the 9×9 grid string with Unicode box-drawing chars.
//
//	Heavy (double) lines separate the nine 3×3 boxes.
//	Light (single) lines separate individual cells within a box.
func (m model) renderGrid() string {
	gs := lipgloss.NewStyle().Foreground(colorGrid).Background(colorBG)

	var sb strings.Builder

	for row := 0; row < 9; row++ {
		// Horizontal rule above this row
		switch {
		case row == 0:
			sb.WriteString(gs.Render("╔═══╤═══╤═══╦═══╤═══╤═══╦═══╤═══╤═══╗"))
		case row%3 == 0:
			sb.WriteString(gs.Render("╠═══╪═══╪═══╬═══╪═══╪═══╬═══╪═══╪═══╣"))
		default:
			sb.WriteString(gs.Render("╟───┼───┼───╫───┼───┼───╫───┼───┼───╢"))
		}
		sb.WriteByte('\n')

		// Cell content row
		for col := 0; col < 9; col++ {
			if col%3 == 0 {
				sb.WriteString(gs.Render("║"))
			} else {
				sb.WriteString(gs.Render("│"))
			}
			sb.WriteString(m.renderCell(row, col))
		}
		sb.WriteString(gs.Render("║"))
		sb.WriteByte('\n')
	}

	// Bottom border
	sb.WriteString(gs.Render("╚═══╧═══╧═══╩═══╧═══╧═══╩═══╧═══╧═══╝"))

	return sb.String()
}

// renderCell returns a styled 3-character wide cell string " N ".
func (m model) renderCell(row, col int) string {
	val := m.grid[row][col]
	isCursor := m.cursor[0] == row && m.cursor[1] == col

	bg := colorBG
	if isCursor {
		bg = colorCursorBG
	}

	style := lipgloss.NewStyle().Background(bg)

	// Determine foreground / style based on cell state
	flashKey := [2]int{row, col}
	if ticks, ok := m.flash[flashKey]; ok && ticks > 0 {
		idx := (flashTicks - ticks) % len(flashPalette)
		style = style.Foreground(flashPalette[idx]).Bold(true)
	} else if m.fixed[row][col] {
		style = style.Foreground(colorFixed).Bold(true)
	} else if m.errors[row][col] {
		style = style.Foreground(colorError).Bold(true)
	} else if val != 0 {
		style = style.Foreground(colorUser).Bold(true)
	} else {
		style = style.Foreground(colorDimDot)
	}

	if val == 0 {
		if isCursor {
			return style.Render(" · ")
		}
		return style.Render("   ")
	}

	return style.Render(fmt.Sprintf(" %d ", val))
}

// renderHelp returns the instruction panel shown below the grid.
func (m model) renderHelp() string {
	ks := lipgloss.NewStyle().Foreground(colorHelpKey).Background(colorBG).Bold(true)
	ds := lipgloss.NewStyle().Foreground(colorHelp).Background(colorBG)

	lines := []string{
		ks.Render("  How to play:"),
		fmt.Sprintf("  %s %s  %s %s  %s %s",
			ks.Render("↑↓←→"), ds.Render("Move cursor"),
			ks.Render("1-9"), ds.Render("Enter digit"),
			ks.Render("⌫/Del"), ds.Render("Clear cell"),
		),
		fmt.Sprintf("  %s %s  %s %s  %s %s  %s %s",
			ks.Render("Tab"), ds.Render("Next empty cell"),
			ks.Render("N"), ds.Render("New game"),
			ks.Render("?"), ds.Render("Toggle help"),
			ks.Render("Q"), ds.Render("Quit"),
		),
		"",
		ds.Render("  ") +
			ks.Render("Gold") + ds.Render(" = given  ") +
			ks.Render("Green") + ds.Render(" = correct  ") +
			ks.Render("Red") + ds.Render(" = wrong  ") +
			ds.Render("Cursor flashes ") + ks.Render("rainbow") + ds.Render(" on correct entry"),
	}

	return strings.Join(lines, "\n")
}

// ── entry point ───────────────────────────────────────────────────────────────

func main() {
	p := tea.NewProgram(newModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
