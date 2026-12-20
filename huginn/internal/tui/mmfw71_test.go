package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

// cv7nwz (jhf 2026-12-20): a newer hug shows once, in the bottom-right
// version corner in the focus colours (reverse, so it shows without colour
// too); the top line mmfw71 added said the same and is gone. Still never a
// reload by itself while keys come (Jørgen 2026-11-16; idle: below).
func TestReloadOfferIsSeen(t *testing.T) {
	const notice = "is installed; R reloads"
	for _, w := range []int{80, 140} {
		m, execed := reloadModel(t)
		m.width, m.height = w, 40
		m.resize()
		m.setView("list")
		m.styles.renderer.SetColorProfile(termenv.TrueColor)
		before := strings.Split(m.View(), "\n")
		m, quit := step(t, m, binaryMsg{})
		if quit || len(*execed) != 0 {
			t.Fatalf("width %d: reloaded by itself", w)
		}
		view := m.View()
		lines := strings.Split(view, "\n")
		if len(lines) != m.height {
			t.Fatalf("width %d: %d lines, want %d", w, len(lines), m.height)
		}
		if strings.Contains(ansi.Strip(view), notice) {
			t.Errorf("width %d: the top-line notice is back", w)
		}
		if ansi.Strip(lines[0]) != ansi.Strip(before[0]) {
			t.Errorf("width %d: first line changed with a newer hug: %q, was %q", w, ansi.Strip(lines[0]), ansi.Strip(before[0]))
		}
		last := lines[len(lines)-1]
		corner := m.corner()
		if !strings.Contains(corner, "v0.7.34") || !strings.Contains(last, m.styles.focus.Render(corner)) {
			t.Errorf("width %d: corner %q not shown in the focus style: %q", w, corner, last)
		}
		goldenFile(t, fmt.Sprintf("testdata/mmfw71/offer-%d.txt", w), ansi.Strip(view)+"\n")
		// In a task the corner says it too, and nothing above the breadcrumb.
		d := press(m, "enter")
		if !d.taskScreen() {
			t.Fatalf("width %d: Enter did not open a task", w)
		}
		dl := strings.Split(d.View(), "\n")
		if len(dl) != d.height || strings.Contains(ansi.Strip(d.View()), notice) || !strings.Contains(dl[len(dl)-1], d.styles.focus.Render(d.corner())) {
			t.Errorf("width %d: task screen: %d lines, first %q, last %q", w, len(dl), ansi.Strip(dl[0]), ansi.Strip(dl[len(dl)-1]))
		}
	}
}

// mmfw71 (jhf, 2026-12-19: "Yes" to reloading when idle; his 2026-11-16
// ruling was never by itself): a TUI with no key for an hour, a newer hug
// installed and nothing open (no prompt, palette, confirm, help or editor)
// reloads itself and says so. The clock is injected: no real hour passes.
func TestIdleReloadAfterAnHour(t *testing.T) {
	now := time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC)
	idleNow = func() time.Time { return now }
	t.Cleanup(func() { idleNow = time.Now })
	at := func(d time.Duration) { now = time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC).Add(d) }

	m, execed := reloadModel(t)
	m.setView("list")
	m.lastKey = now
	// No newer hug: an hour and a day of idle reload nothing.
	at(25 * time.Hour)
	if m, quit := step(t, m, idleTickMsg{}); quit || m.reloadTo != "" {
		t.Fatal("reloaded with no newer hug installed")
	}
	at(0)
	m, _ = step(t, m, binaryMsg{})
	if m.newer == "" {
		t.Fatal("no newer hug offered")
	}
	at(59*time.Minute + 59*time.Second)
	if m, quit := step(t, m, idleTickMsg{}); quit || m.reloadTo != "" {
		t.Fatal("reloaded before the hour")
	}
	// A key restarts the hour.
	m = press(m, "j")
	at(59*time.Minute + 59*time.Second + 59*time.Minute)
	if m, quit := step(t, m, idleTickMsg{}); quit || m.reloadTo != "" {
		t.Fatal("reloaded an hour after the first key, not after the last")
	}
	// An hour of nothing, but something is open: it waits.
	at(59*time.Minute + 59*time.Second + time.Hour)
	for _, open := range []struct {
		name string
		keys []string
	}{{"find prompt", []string{"/"}}, {"palette", []string{":"}}, {"help", []string{"?"}}} {
		o := press(m, open.keys...)
		o.lastKey = m.lastKey // opening it was a key; the hour is of the quiet before
		if o, quit := step(t, o, idleTickMsg{}); quit || o.reloadTo != "" {
			t.Fatalf("reloaded with the %s open", open.name)
		}
	}
	e := m
	e.editing = true
	if e, quit := step(t, e, idleTickMsg{}); quit || e.reloadTo != "" {
		t.Fatal("reloaded with the editor open")
	}
	c := m
	c.confirm = "drop?"
	if c, quit := step(t, c, idleTickMsg{}); quit || c.reloadTo != "" {
		t.Fatal("reloaded with a confirm open")
	}
	if len(*execed) != 0 {
		t.Fatalf("exec'd: %v", *execed)
	}
	// Nothing open, an hour since the last key: it reloads, as R does.
	m, quit := step(t, m, idleTickMsg{})
	if !quit || m.reloadTo != "v0.7.34" {
		t.Fatalf("no idle reload: quit %v reloadTo %q message %q", quit, m.reloadTo, m.message)
	}
	if h := m.handoff(); !h.Idle {
		t.Fatal("the handoff does not say the reload was idle")
	}
	if got, want := reloadedMessage("v0.7.34", &handoff{Idle: true}), "reloaded hug v0.7.34 (idle 1h)"; got != want {
		t.Fatalf("message %q, want %q", got, want)
	}
	if got, want := reloadedMessage("v0.7.34", &handoff{}), "reloaded hug v0.7.34"; got != want {
		t.Fatalf("message %q, want %q", got, want)
	}
}

// A reload by R is not an idle one, and a new hug that does not start after
// an idle try leaves the TUI running with its fix: line, not trying again
// every minute.
func TestIdleReloadBrokenBinaryStays(t *testing.T) {
	now := time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC)
	idleNow = func() time.Time { return now }
	t.Cleanup(func() { idleNow = time.Now })
	m, _ := reloadModel(t)
	m.setView("list")
	m.lastKey = now
	m, _ = step(t, m, binaryMsg{})
	probeBinary = func(string) (string, error) { return "", fmt.Errorf("Library not loaded") }
	now = now.Add(2 * time.Hour)
	m, quit := step(t, m, idleTickMsg{})
	if quit || !strings.Contains(m.message, "does not start") || !strings.Contains(m.message, "\nfix: ") {
		t.Fatalf("quit %v message %q", quit, m.message)
	}
	if m.newer != "" || m.idleReload {
		t.Fatalf("still offering or idle-reloading after a broken binary: newer %q idle %v", m.newer, m.idleReload)
	}
	m2, _ := reloadModel(t)
	m2.setView("list")
	m2, _ = step(t, m2, binaryMsg{})
	m2, quit = step(t, m2, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("R")})
	if !quit || m2.handoff().Idle {
		t.Fatalf("R reloaded as idle: quit %v", quit)
	}
}
