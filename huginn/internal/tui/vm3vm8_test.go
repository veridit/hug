package tui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// vm3vm8 (jhf 2026-12-21, statbus screenshot): "reloaded hug v2612.0.12
// (idle 1h)" read as the body's last line: the message line was drawn, then
// the empty input line, then the keys. A message touches the key bar, and the
// input line takes a row only while something uses it.
func TestMessageSitsOnTheKeyBar(t *testing.T) {
	m, _ := glanceModel(t, 100, 30)
	m.setView("overview")
	m.message = "saved 000001"
	lines := strings.Split(strings.TrimSuffix(ansi.Strip(m.View()), "\n"), "\n")
	n := len(lines)
	if !strings.Contains(lines[n-2], "saved 000001") {
		t.Fatalf("the row above the key bar is %q, want the message:\n%s", lines[n-2], strings.Join(lines[n-4:], "\n"))
	}
	// jhf 2026-12-21: "is it really worth it to waste one line at the
	// bottom always?" With no prompt the input line's row is the body's.
	free := m.bodyHeight()
	prompted := press(m, "N")
	if prompted.prompt == "" {
		t.Fatal("fixture: N opened no prompt")
	}
	if got := prompted.bodyHeight(); got != free-1 {
		t.Fatalf("body %d rows with no prompt, %d with one: want the prompt to take exactly the one row", free, got)
	}
	if pl := strings.Split(strings.TrimSuffix(ansi.Strip(prompted.View()), "\n"), "\n"); len(pl) != len(lines) {
		t.Fatalf("the screen is %d lines with a prompt, %d without", len(pl), len(lines))
	}
	goldenFile(t, filepath.Join("testdata", "vm3vm8", "message-100x30.txt"), strings.Join(lines[n-6:], "\n"))
}

// vm3vm8 / cv7nwz: version news has one place, the bottom-right corner. An
// idle reload says so there, not on the message line; it goes when the
// screen does, as a message would (tz9z14).
func TestIdleReloadSaysSoInTheCorner(t *testing.T) {
	m, _ := glanceModel(t, 120, 30)
	m.setView("overview")
	m.opts.Version = "v0.7.34"
	m.noteReload(&handoff{Idle: true})
	if m.message != "" {
		t.Fatalf("the message line says %q, want it free", m.message)
	}
	bar := func(m model) string {
		lines := strings.Split(strings.TrimSuffix(ansi.Strip(m.View()), "\n"), "\n")
		return lines[len(lines)-1]
	}
	if got := bar(m); !strings.HasSuffix(strings.TrimRight(got, " "), "hug v0.7.34 · reloaded (idle 1h)") {
		t.Fatalf("key bar %q, want it to end in the corner 'hug v0.7.34 · reloaded (idle 1h)'", got)
	}
	goldenFile(t, filepath.Join("testdata", "vm3vm8", "reloaded-120x30.txt"), bar(m))
	if got := bar(press(m, "j")); !strings.Contains(got, "reloaded") {
		t.Fatalf("moving in the overview dropped the corner's reloaded: %q", got)
	}
	if got := bar(press(m, "enter")); strings.Contains(got, "reloaded") {
		t.Fatalf("opening a task kept the corner's reloaded: %q", got)
	}
	m.noteReload(&handoff{})
	if got := m.corner(); got != "hug v0.7.34 · reloaded" {
		t.Fatalf("after R the corner is %q, want 'hug v0.7.34 · reloaded'", got)
	}
}

// footerAt is the index of the message line in lines, m's View split: right
// on the key bar when the input line is free (vm3vm8), else above the input.
func footerAt(m model, lines []string) int {
	if m.inputFree() {
		return len(lines) - 2
	}
	return len(lines) - 3
}
