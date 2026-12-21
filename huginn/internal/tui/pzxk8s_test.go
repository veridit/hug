package tui

import "testing"

// pzxk8s: a prompt opened on a task page may move the page to keep the focus
// in sight; closing it gives the page back the place it had.
func scrolledPage(t *testing.T) (model, string) {
	t.Helper()
	m, ids := idBoard(t)
	m.height = 15
	m.resize()
	m = openID(t, m, ids["Main"])
	// The marked block ends on the page's last row: a prompt taking that row
	// moves the page to keep it in sight.
	if _, e, ok := m.markedBlock(); ok {
		m.viewport.SetYOffset(e - m.viewport.Height + 1)
	}
	if m.viewport.YOffset == 0 {
		t.Fatal("fixture: the page is not scrolled; make it longer")
	}
	return m, ids["Main"]
}

func TestPromptClosedLeavesThePageWhereItWas(t *testing.T) {
	t.Parallel()
	for _, key := range []string{"N", ":", "/"} {
		m, _ := scrolledPage(t)
		y := m.viewport.YOffset
		m = press(m, key)
		m = press(m, "esc")
		if m.viewport.YOffset != y || !m.detail {
			t.Errorf("%s then Esc: offset %d (detail %v), want %d", key, m.viewport.YOffset, m.detail, y)
		}
	}
}

// A page the reader moved while the prompt was open stays where they put it.
func TestPromptClosedKeepsWhereTheReaderMovedThePage(t *testing.T) {
	t.Parallel()
	m, _ := scrolledPage(t)
	m = press(m, "N")
	m.viewport.SetYOffset(m.viewport.YOffset + 1)
	moved := m.viewport.YOffset
	m = press(m, "esc")
	if m.viewport.YOffset != moved {
		t.Errorf("offset %d after Esc, want the %d the reader left it at", m.viewport.YOffset, moved)
	}
}

// The place belongs to the page it was taken on: a new task opened from the
// prompt shows its own focus, not the rows the old page's offset gives.
func TestPromptClosedDoesNotGiveAnotherPageThePlace(t *testing.T) {
	t.Parallel()
	m, _ := scrolledPage(t)
	m = press(m, "N", "Fresh child", "enter", "enter")
	nt, ok := titled(m, "Fresh child")
	if tk, _ := m.selected(); !ok || tk.ID != nt.ID {
		t.Fatalf("fixture: the new task is not open (%v)", ok)
	}
	if m.home.set {
		t.Errorf("the place %+v is kept for the new page", m.home)
	}
	y, h := m.viewport.YOffset, m.viewport.Height
	// The epic's page stood at 1 when N was pressed; the new page settles at 3
	// (its epic line above the title, y5hkqc, is one more header line).
	if y != 3 {
		t.Errorf("the new task's page is at offset %d, want the 3 it settles at (not the epic's 1)", y)
	}
	if _, e, ok := m.markedBlock(); ok && (e < y || e >= y+h) {
		t.Errorf("the new task's focus is on page row %d, the view shows %d..%d", e, y, y+h-1)
	}
}
