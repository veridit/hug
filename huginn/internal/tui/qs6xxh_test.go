package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// qs6xxh (Jørgen 2026-11-25 on 9a479v, jhf 2026-12-20): H and L on a task's
// page jump to the previous and next heading; a section folds when its
// text is taller than the page area, whatever its name, and a jump opens
// it. j, k, J, K and the wheel never open or fold.

// sizedTask writes a task whose Details has d lines, Notes n entries and
// History h entries (each entry one line: two on the page, a blank
// between), at 100x30.
func sizedTask(t *testing.T, d, n, h int) model {
	t.Helper()
	var b strings.Builder
	b.WriteString("---\nid: qs6x01\ntitle: \"Sized\"\nstate: \"doing\"\ntype: feature\npriority: \"medium\"\nassignee: [\"ox\"]\nlabels: []\nrank: \"zzzzzzzzzzwh\"\ncreated: 2026-11-19\nupdated: 2026-11-19\n---\n\n")
	b.WriteString("## Goal\nThe goal.\n\n## Purpose\nThe purpose.\n\n## Principle\nThe principle.\n\n## Details\n")
	for i := 1; i <= d; i++ {
		fmt.Fprintf(&b, "details line %d\n\n", i)
	}
	b.WriteString("## Acceptance\n")
	for i := 1; i <= 20; i++ {
		fmt.Fprintf(&b, "- [ ] check number %d\n", i)
	}
	b.WriteString("\n## Notes\n")
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&b, "note entry %d\n", i)
	}
	b.WriteString("\n## History\n")
	for i := 1; i <= h; i++ {
		fmt.Fprintf(&b, "history entry %d\n", i)
	}
	file := filepath.Join(t.TempDir(), "qs6x01.md")
	if err := os.WriteFile(file, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	m := fileBoard(t, file, "qs6x01", 100, 30)
	m.viewport.GotoTop() // a page opens scrolled to its focus (the first check)
	return m
}

// topLine is the page line at the top of the view, plain.
func topLine(m model) string {
	t, _ := m.selected()
	lines := m.pageLines(t)
	if m.viewport.YOffset >= len(lines) {
		return ""
	}
	return strings.TrimSpace(ansi.Strip(lines[m.viewport.YOffset]))
}

func TestSectionFoldsBySizeNotName(t *testing.T) {
	// Details of 8 paragraphs (16 lines) is over the old 6 lines and under
	// the page: open. History of 4 entries is under the page: open. Notes
	// of 60 entries is taller than the page: folded.
	m := sizedTask(t, 8, 60, 4)
	text := detailPlain(m)
	for _, open := range []string{"⌄ DETAILS (8)", "⌄ HISTORY (4)"} {
		if !strings.Contains(text, open+"\n") {
			t.Errorf("want %q (short, so open) on the page:\n%s", open, text)
		}
	}
	if !strings.Contains(text, "› NOTES (60)\n") {
		t.Errorf("want \"› NOTES (60)\" (taller than the page, so folded):\n%s", text)
	}
	if strings.Contains(text, "note entry 1\n") || !strings.Contains(text, "history entry 1") {
		t.Errorf("Notes text on the page or History text off it:\n%s", text)
	}
}

func TestLJumpsToEachHeadingAndOpensAFoldedOne(t *testing.T) {
	m := sizedTask(t, 8, 60, 4)
	for i, name := range []string{"PURPOSE", "PRINCIPLE", "DETAILS (8)", "ACCEPTANCE", "NOTES (60)", "HISTORY (4)"} {
		before := m.viewport.YOffset
		m = press(m, "L")
		if !inView(m, name) {
			t.Fatalf("L number %d (offset %d before, %d after): %s is not in view; top line %q", i+1, before, m.viewport.YOffset, name, topLine(m))
		}
		if i < 4 && m.viewport.YOffset != headLine(m, name) {
			t.Fatalf("L number %d: %s is not at the top of the view (offset %d, line %d)", i+1, name, m.viewport.YOffset, headLine(m, name))
		}
	}
}

// headLine is the page line of heading name (it starts the line, its sign
// dropped), or -1.
func headLine(m model, name string) int {
	t, _ := m.selected()
	for i, l := range m.pageLines(t) {
		if strings.HasPrefix(strings.TrimLeft(l, "▸›⌄ "), name) {
			return i
		}
	}
	return -1
}

// inView says heading name is on screen.
func inView(m model, name string) bool {
	l := headLine(m, name)
	return l >= m.viewport.YOffset && l < m.viewport.YOffset+m.viewport.Height
}

func TestJumpOpensTheFoldedSectionAndTheNextJumpFoldsItAgain(t *testing.T) {
	m := sizedTask(t, 8, 60, 4)
	for i := 0; i < 5; i++ { // Purpose, Principle, Details, Acceptance, Notes
		m = press(m, "L")
	}
	if !strings.Contains(detailPlain(m), "note entry 1") {
		t.Fatalf("a jump to the folded NOTES did not open it:\n%s", detailPlain(m))
	}
	m = press(m, "H") // back to Acceptance: Notes was opened only by the jump
	if strings.Contains(detailPlain(m), "note entry 1") {
		t.Fatalf("H away from NOTES left it open, though only the jump opened it")
	}
	if got := topLine(m); !strings.HasPrefix(got, "▸ ACCEPTANCE") && !strings.HasPrefix(got, "ACCEPTANCE") {
		t.Fatalf("H: top line %q, want ACCEPTANCE", got)
	}
}

func TestEnterOpenStaysOpenAfterAJump(t *testing.T) {
	m := sizedTask(t, 8, 60, 4)
	for i := 0; i < 5; i++ {
		m = press(m, "L")
	}
	m = press(m, "enter", "enter") // fold then open again: Enter's own open
	if !strings.Contains(detailPlain(m), "note entry 1") {
		t.Fatalf("Enter did not open NOTES")
	}
	m = press(m, "H")
	if !strings.Contains(detailPlain(m), "note entry 1") {
		t.Fatalf("H folded a section Enter had opened")
	}
}

func TestScrollNeverOpensOrFolds(t *testing.T) {
	m := sizedTask(t, 8, 60, 4)
	before := detailPlain(m)
	for _, k := range []string{"j", "j", "J", "J", "J", "k", "K", "down", "up"} {
		m = press(m, k)
	}
	if after := detailPlain(m); after != before {
		t.Fatalf("scrolling changed what is folded:\n%s\n---\n%s", before, after)
	}
}

func TestHAtTheTopAndLAtTheEndMoveNothing(t *testing.T) {
	m := sizedTask(t, 8, 60, 4)
	if y := m.viewport.YOffset; press(m, "H").viewport.YOffset != y {
		t.Fatalf("H on the first heading moved the view")
	}
	for i := 0; i < 20; i++ {
		m = press(m, "L")
	}
	y, text := m.viewport.YOffset, detailPlain(m)
	m = press(m, "L")
	if m.viewport.YOffset != y || detailPlain(m) != text {
		t.Fatalf("L past the last heading changed the page (wrapped or moved)")
	}
}

// openFold opens the focused section if it is folded; Enter on an open one
// folds it, which older tests did not mean.
func openFold(m model) model {
	if strings.Contains(detailPlain(m), "· Enter opens") {
		m = press(m, "enter")
	}
	return m
}
