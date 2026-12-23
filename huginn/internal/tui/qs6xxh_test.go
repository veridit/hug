package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/veridit/hug/huginn/internal/task"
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
	for i := 1; i <= 40; i++ {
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

// Goldens at 100x30 on 8a0ybb's shape (a long Acceptance that holds the
// focus, so open; Requests, Questions, Notes and History taller than the
// page, folded): a jump to the folded Notes, which opens it, and the way
// back, which folds it again.
func TestJumpToNotesAndBackGolden(t *testing.T) {
	m := fileBoard(t, "testdata/8a0ybb/8a0ybb.md", "8a0ybb", 100, 30)
	to := 0
	for ; to < 30 && !strings.Contains(detailPlain(m), "▸ NOTES (27) · Enter folds"); to++ {
		m = press(m, "L")
	}
	if !strings.Contains(detailPlain(m), "▸ NOTES (27) · Enter folds") {
		t.Fatalf("L never opened NOTES:\n%s", detailPlain(m))
	}
	if got := topLine(m); !strings.HasPrefix(got, "▸ NOTES") {
		t.Fatalf("the jump left %q at the top, want the NOTES heading", got)
	}
	arrived := ansi.Strip(m.View())
	m = press(m, "H")
	if strings.Contains(detailPlain(m), "NOTES (27) · Enter folds") || strings.Contains(detailPlain(m), "⌄ NOTES") {
		t.Fatalf("H away from NOTES left it open")
	}
	goldenFile(t, "testdata/qs6xxh/jump-notes-100x30.txt", "== L: Notes opened, at the top\n"+arrived+"\n== H: Notes folded again, the previous heading at the top\n"+ansi.Strip(m.View())+"\n")
}

// A tall Acceptance folds when the focus is not on it (crab's rule: one
// size rule for every section with a heading); its checks are no stops
// then, h/l land on its heading, and Enter opens it.
func TestTallAcceptanceFoldsAndItsChecksAreNoStops(t *testing.T) {
	m := sizedTask(t, 2, 3, 3)
	m = press(m, "esc") // leave the page, then open it from the list: the focus opens on the checks
	m = openID(t, m, "qs6x01")
	m.unfolded = nil // as if the focus had not opened on the checks
	m.detailPane = focusPage
	text := detailPlain(m)
	if !strings.Contains(text, "› ACCEPTANCE ○40 (") {
		t.Fatalf("a 40-check Acceptance at 100x30 is not folded:\n%s", text)
	}
	tk, _ := m.selected()
	for _, s := range m.focusRing(tk) {
		if s.pane == focusAcceptance {
			t.Fatalf("a check is a stop while Acceptance is folded: %+v", m.focusRing(tk))
		}
	}
	m = press(m, "l", "l")
	for i := 0; i < 8 && !strings.Contains(detailPlain(m), "▸ ACCEPTANCE"); i++ {
		m = press(m, "l")
	}
	if !strings.Contains(detailPlain(m), "▸ ACCEPTANCE ○40 (") {
		t.Fatalf("l never landed on the folded ACCEPTANCE heading:\n%s", detailPlain(m))
	}
	if m = press(m, "enter"); !strings.Contains(detailPlain(m), "check number 40") {
		t.Fatalf("Enter did not open ACCEPTANCE:\n%s", detailPlain(m))
	}
}

// The task opens on its checks: that section stays open, however tall.
func TestTheSectionHoldingTheOpeningFocusStaysOpen(t *testing.T) {
	m := sizedTask(t, 2, 3, 3)
	if m.detailPane != focusAcceptance || !strings.Contains(detailPlain(m), "check number 40") {
		t.Fatalf("pane %d: the 40 checks (taller than the page) are not open under the opening focus:\n%s", m.detailPane, detailPlain(m))
	}
}

// A resize that makes the section the reader is in taller than the page
// does not fold it.
func TestAResizeDoesNotFoldTheSectionTheReaderIsIn(t *testing.T) {
	m := sizedTask(t, 20, 3, 3) // Details: 20 paragraphs, 40 lines: open on a tall page
	m.height = 60
	m.resize()
	m.unfolded = nil
	m.detailPane = focusPage
	m.syncDetail()
	if !strings.Contains(detailPlain(m), "⌄ DETAILS (20)") {
		t.Fatalf("fixture: Details not open at 60 rows:\n%s", detailPlain(m))
	}
	m.viewport.SetYOffset(headLine(m, "DETAILS") + 1) // the reader is in it
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = next.(model)
	if !strings.Contains(detailPlain(m), "⌄ DETAILS (20)") {
		t.Fatalf("the resize folded the Details the reader is in:\n%s", detailPlain(m))
	}
}

// A check that carries a question to a person keeps Acceptance open,
// however tall, even with the focus elsewhere.
func TestAcceptanceWithAQuestionOnACheckNeverFolds(t *testing.T) {
	s := &task.Store{Root: t.TempDir()}
	var checks []string
	for i := 1; i <= 40; i++ {
		checks = append(checks, fmt.Sprintf("check number %d", i))
	}
	r, err := s.New(task.NewOptions{Title: "Asked", Goal: "g", Acceptance: checks})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Take(r.Task.ID, "tester"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Ask(r.Task.ID, task.Question{What: "which one?", For: "tester", Check: 5}, "bot"); err != nil {
		t.Fatal(err)
	}
	m := newModel(s, Options{User: "tester"})
	m.width, m.height = 100, 30
	m.resize()
	m = openID(t, m, r.Task.ID)
	m.unfolded = nil
	m.detailPane = focusPage
	m.syncDetail()
	text := detailPlain(m)
	if !strings.Contains(text, "check number 40") || strings.Contains(text, "› ACCEPTANCE") {
		t.Fatalf("Acceptance with a question on a check folded:\n%s", text)
	}
}

// A find leaves a section that is short, so open, as it is: typing text it
// does not hold must not fold it.
func TestFindLeavesAShortSectionOpen(t *testing.T) {
	m := sizedTask(t, 2, 3, 3)
	m = typeFind(m, "note entry 1") // Notes holds it: the find "opens" it, already open
	for i := 0; i < len("note entry 1"); i++ {
		m = press(m, "backspace")
	}
	m = press(m, "z", "z", "z") // no section holds this
	text := detailPlain(m)
	if !strings.Contains(text, "⌄ NOTES (3)") || !strings.Contains(text, "⌄ HISTORY (3)") {
		t.Fatalf("a find folded a short section:\n%s", text)
	}
}

// A file shown in line (Space on a file link) is not part of its section's
// size: the section does not fold on it, and the page's measure is kept
// (at most one on Space, none on j).
func TestAFileShownInLineDoesNotFoldItsSection(t *testing.T) {
	s := &task.Store{Root: t.TempDir()}
	acc := []string{"open sample.txt first"}
	for i := 0; i < 17; i++ {
		acc = append(acc, fmt.Sprintf("check %d", i))
	}
	r, err := s.New(task.NewOptions{Title: "Main", Goal: "g", Acceptance: acc, Top: true})
	if err != nil {
		t.Fatal(err)
	}
	id := r.Task.ID
	if _, _, err := s.Attach(id, "sample.txt", []byte(strings.Repeat("a line of the file\n", 40)), "", false); err != nil {
		t.Fatal(err)
	}
	m := newModel(s, Options{User: "tester", Checkout: t.TempDir()})
	m.width, m.height = 100, 30
	m.resize()
	m = openID(t, m, id)
	m = tabTo(t, m, "open ▸sample.txt")
	m.unfolded = nil // the focus came another way than the opening one
	n := 0
	f := func(slot string, _ int) {
		if slot == "tall" {
			n++
		}
	}
	pageWorked.Store(&f)
	defer pageWorked.Store(nil)
	m = press(m, " ")
	onSpace := n
	n = 0
	m = press(m, "j")
	if text := pageText(m); !strings.Contains(text, "a line of the file") || strings.Contains(text, "› ACCEPTANCE") {
		t.Fatalf("the file shown in line folded its section or is gone:\n%s", text)
	}
	if onSpace > 1 || n != 0 {
		t.Fatalf("page measured %d times on Space and %d on j, want at most 1 and 0", onSpace, n)
	}
	// Without the memo (a fresh page, the file still shown) it is the same.
	fresh := m
	fresh.page = nil
	if text := detailPlain(fresh); strings.Contains(text, "› ACCEPTANCE") {
		t.Fatalf("measured with the file in line, Acceptance folds:\n%s", text)
	}
}
