package tui

import (
	"bytes"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// 6q4fbb (Jørgen 2026-12-19): the wheel scrolled the terminal behind hug.
// hug tui asks the terminal for mouse reports (cell motion: CSI ?1002h)
// and turns the wheel into ↑/↓.

type quitAtOnce struct{}

func (quitAtOnce) Init() tea.Cmd                         { return tea.Quit }
func (q quitAtOnce) Update(tea.Msg) (tea.Model, tea.Cmd) { return q, tea.Quit }
func (quitAtOnce) View() string                          { return "" }

func TestTUIAsksForTheMouse(t *testing.T) {
	var out bytes.Buffer
	opts := append(screenOptions(), tea.WithInput(strings.NewReader("")), tea.WithOutput(&out))
	if _, err := tea.NewProgram(quitAtOnce{}, opts...).Run(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "\x1b[?1002h") {
		t.Fatalf("hug tui does not turn mouse reporting on: %q", out.String())
	}
}

func wheel(m model, b tea.MouseButton) model {
	next, _ := m.update(tea.MouseMsg{Action: tea.MouseActionPress, Button: b})
	return next.(model)
}

func TestWheelMovesTheListCursor(t *testing.T) {
	t.Parallel()
	m, _ := idBoard(t)
	m.setView("list")
	m.clamp()
	start := m.cursor
	// The wheel is the arrow keys: the same row as ↓, then as ↑.
	down := press(m, "down").cursor
	if down == start {
		t.Fatal("fixture: ↓ does not move the cursor")
	}
	if m = wheel(m, tea.MouseButtonWheelDown); m.cursor != down {
		t.Fatalf("wheel down: cursor %d, ↓ gives %d", m.cursor, down)
	}
	up := press(m, "up").cursor
	if m = wheel(m, tea.MouseButtonWheelUp); m.cursor != up {
		t.Fatalf("wheel up: cursor %d, ↑ gives %d", m.cursor, up)
	}
	start = m.cursor
	// A click is no key: nothing moves.
	next, _ := m.update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if next.(model).cursor != start {
		t.Fatal("a click moved the cursor")
	}
}

func TestWheelScrollsThePage(t *testing.T) {
	t.Parallel()
	m, ids := idBoard(t)
	m.height = 11
	m.resize()
	m = openID(t, m, ids["Epic"])
	m.detailPane = focusPage // on the page, ↓ scrolls
	y := m.viewport.YOffset
	if m = wheel(m, tea.MouseButtonWheelDown); m.viewport.YOffset != y+1 {
		t.Fatalf("wheel down on the page: offset %d, want %d", m.viewport.YOffset, y+1)
	}
}
