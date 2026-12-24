package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Every Tab stop on the status line under the title shows its mark: an id
// the line cuts off is no stop there (it has its own in the details).
func TestCrabStatusLineStopIsVisible(t *testing.T) {
	for _, w := range []int{60, 80, 100, 160} {
		m, ids := textBoard(t)
		m.width, m.height = w, 45
		m.resize()
		m = openTask(t, m, ids["Mainta"])
		for i := 0; i < 12; i++ {
			tk, _ := m.selected()
			if s, ok := m.markedStop(tk); ok && s.where == stopStage {
				h := m.detailHeader(tk)
				last := ansi.Strip(h[len(h)-1])
				t.Logf("%d: stop %s: %q", w, s.shown, last)
				if !strings.Contains(last, "▸"+s.shown) {
					t.Errorf("at %d: focus is on %s but the status line shows no mark: %q", w, s.shown, last)
				}
			}
			m = press(m, "tab")
		}
	}
}

// Focus on an id in the line moves nothing but the mark: since stays at the
// right edge and the line stays within the page.
func TestCrabStatusLineKeepsItsShapeUnderFocus(t *testing.T) {
	m, ids := idBoard(t)
	m.width, m.height = 120, 45
	m.resize()
	m = openTask(t, m, ids["Main"])
	tk, _ := m.selected()
	h := m.detailHeader(tk)
	plain := ansi.Strip(h[len(h)-1])
	for i := 0; i < 12; i++ {
		if s, ok := m.markedStop(tk); ok && s.where == stopStage {
			h = m.detailHeader(tk)
			got := ansi.Strip(h[len(h)-1])
			t.Logf("plain   %q\nfocused %q", plain, got)
			if a, b := strings.Index(plain, "since"), strings.Index(got, "since"); lipgloss.Width(plain[:max(a, 0)]) != lipgloss.Width(got[:max(b, 0)]) {
				t.Errorf("since moves on focus:\n%q\n%q", plain, got)
			}
			return
		}
		m = press(m, "tab")
	}
	t.Fatal("no stage stop")
}
