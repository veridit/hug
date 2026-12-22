package tui

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

// apqx10 check 3 (jhf 2026-12-21 13:12): the task page's ACCEPTANCE heading
// carries the row's progress cell, the same text in the same colour, and
// FILES carries the row's ⎘N. Golden at 100x30; check 3's colour is the
// escape that opens each cell.
func TestPageHeadingsCarryTheRowCells(t *testing.T) {
	m, _ := ageModel(t)
	m.styles = newTheme()
	m.styles.renderer.SetColorProfile(termenv.TrueColor)
	m.styles.renderer.SetHasDarkBackground(true)
	m.width, m.height = 100, 30
	m.resize()
	sel, _ := m.selected()
	if _, err := m.store.CheckWith(sel.ID, 1, "evidence"); err != nil {
		t.Fatal(err)
	}
	m.refresh(sel.Path)
	sel, _ = m.selected()
	raw := m.detailText(sel)
	text := ansi.Strip(raw)
	row := m.progress(sel)
	opens := regexp.MustCompile(`^(\x1b\[[0-9;]*m)`)
	for _, c := range []struct{ name, unused, cell, rowCell string }{
		{"ACCEPTANCE", "", m.progressMark(sel), strings.TrimRight(ansi.Strip(row), " ")},
		{"FILES", "", m.fileMark(sel), m.fileText(sel)},
	} {
		if c.cell == "" || ansi.Strip(c.cell) != c.rowCell {
			t.Fatalf("%s cell %q, the row's text is %q", c.name, ansi.Strip(c.cell), c.rowCell)
		}
		if !strings.Contains(raw, " "+c.cell) {
			t.Fatalf("heading %s does not carry its row cell %q:\n%s", c.name, c.rowCell, text)
		}
	}
	if a, b := opens.FindString(row), opens.FindString(m.progressMark(sel)); a == "" || a != b {
		t.Fatalf("colour of the row's progress %q, of the heading's %q", a, b)
	}
	// The row draws its ⎘N dim (render.go): the heading's is that colour.
	if a, b := opens.FindString(m.styles.dim.Render(m.fileCount(sel))), opens.FindString(m.fileMark(sel)); a == "" || a != b {
		t.Fatalf("colour of the row's ⎘N %q, of the heading's %q", a, b)
	}
	if !strings.Contains(text, "ACCEPTANCE ◑ 1/2") || !strings.Contains(text, "FILES ⎘2") {
		t.Fatalf("page lacks 'ACCEPTANCE ◑ 1/2' or 'FILES ⎘2':\n%s", text)
	}
	goldenFile(t, filepath.Join("testdata", "apqx10", "page-100x30.txt"), text)
}

// apqx10 check 2: a struck check is on no page count: four checks, one
// struck, two ticked, and the heading says 2/3.
func TestPageHeadingSkipsStruckChecks(t *testing.T) {
	m, _ := ageModel(t)
	m.width, m.height = 100, 30
	m.resize()
	sel, _ := m.selected()
	if _, err := m.store.SetText(sel.ID, nil, []string{"third", "fourth"}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.store.Strike(sel.ID, 4, "not relevant", "tester", false); err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{1, 2} {
		if _, err := m.store.CheckWith(sel.ID, n, "evidence"); err != nil {
			t.Fatal(err)
		}
	}
	m.refresh(sel.Path)
	sel, _ = m.selected()
	if text := ansi.Strip(m.detailText(sel)); !strings.Contains(text, "ACCEPTANCE ◑ 2/3") {
		t.Fatalf("heading lacks 'ACCEPTANCE ◑ 2/3':\n%s", text)
	}
}
