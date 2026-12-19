package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

// mmfw71 (crab 21:05): a TUI left open for days showed the version corner
// and nobody pressed R. The offer must be seen: the corner in the focus
// colours (reverse, so it shows without colour too) and one line at the top,
// "hug vX is installed; R reloads", at every width the corner shows. Still
// never by itself (Jørgen 2026-11-16).
func TestReloadOfferIsSeen(t *testing.T) {
	const notice = "hug v0.7.34 is installed; R reloads"
	for _, w := range []int{80, 140} {
		m, execed := reloadModel(t)
		m.width, m.height = w, 40
		m.resize()
		m.setView("list")
		m.styles.renderer.SetColorProfile(termenv.TrueColor)
		plain := ansi.Strip(m.View())
		if strings.Contains(plain, notice) {
			t.Fatalf("width %d: notice with no newer hug", w)
		}
		m, quit := step(t, m, binaryMsg{})
		if quit || len(*execed) != 0 {
			t.Fatalf("width %d: reloaded by itself", w)
		}
		view := m.View()
		lines := strings.Split(view, "\n")
		if len(lines) != m.height {
			t.Fatalf("width %d: %d lines, want %d", w, len(lines), m.height)
		}
		if got := strings.TrimSpace(ansi.Strip(lines[0])); got != notice {
			t.Errorf("width %d: first line %q, want %q", w, got, notice)
		}
		if want := m.styles.focus.Render(notice); !strings.Contains(lines[0], want) {
			t.Errorf("width %d: notice not in the focus style: %q", w, lines[0])
		}
		last := lines[len(lines)-1]
		if corner := m.corner(); !strings.Contains(last, m.styles.focus.Render(corner)) {
			t.Errorf("width %d: corner %q not in the focus style: %q", w, corner, last)
		}
		goldenFile(t, fmt.Sprintf("testdata/mmfw71/offer-%d.txt", w), ansi.Strip(view)+"\n")
		// In a task the one header band keeps the offer above it.
		d := press(m, "enter")
		if !d.taskScreen() {
			t.Fatalf("width %d: Enter did not open a task", w)
		}
		dl := strings.Split(d.View(), "\n")
		if len(dl) != d.height || strings.TrimSpace(ansi.Strip(dl[0])) != notice {
			t.Errorf("width %d: task screen: %d lines, first %q", w, len(dl), ansi.Strip(dl[0]))
		}
	}
}
