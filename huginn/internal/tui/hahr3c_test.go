package tui

import "testing"

// hahr3c (Jørgen 2026-12-20, request 1): after N and a title from the
// overview or a list, the new task's page opens; Esc comes back to the rows
// with the cursor on the new task, not on the row N was pressed on.

func newFromRows(t *testing.T, view string) {
	t.Helper()
	m, _ := idBoard(t)
	if view != "" {
		m.setView(view)
	}
	if m.detail {
		t.Fatal("fixture: a page is open before N")
	}
	m = press(m, "N", "Fresh task", "enter", "enter")
	nt, ok := titled(m, "Fresh task")
	if !ok {
		t.Fatal("the task was not created")
	}
	if tk, _ := m.selected(); !m.detail || tk.ID != nt.ID {
		t.Fatalf("after creating: detail %v, open %q, want the new page %s", m.detail, tk.ID, nt.ID)
	}
	m = press(m, "esc")
	if tk, ok := m.selected(); m.detail || !ok || tk.ID != nt.ID {
		t.Fatalf("Esc: detail %v, cursor on %q (%v), want rows with the cursor on %s", m.detail, tk.ID, ok, nt.ID)
	}
}

func TestNFromTheOverviewOpensTheNewTaskAndEscLandsOnIt(t *testing.T) {
	t.Parallel()
	newFromRows(t, "")
}

func TestNFromAListOpensTheNewTaskAndEscLandsOnIt(t *testing.T) {
	t.Parallel()
	newFromRows(t, "list")
}
