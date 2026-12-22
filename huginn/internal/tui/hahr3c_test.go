package tui

import (
	"strings"
	"testing"
)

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

// w5bgjj: N on the page of a task inside an epic makes a task in that epic
// which the page's task waits for; Esc comes back to the page, which lists it.

func TestNOnAnEpicChildMakesATaskItWaitsFor(t *testing.T) {
	t.Parallel()
	m, ids := idBoard(t)
	m = openID(t, m, ids["Main"])
	m = press(m, "N", "Needed first", "enter", "enter")
	nt, ok := titled(m, "Needed first")
	if !ok || nt.Parent != ids["Epic"] {
		t.Fatalf("new task parent %q (found %v), want the epic %s", nt.Parent, ok, ids["Epic"])
	}
	m = press(m, "esc")
	main, _ := m.selected()
	if main.ID != ids["Main"] || !m.detail {
		t.Fatalf("Esc: open %s detail %v, want the page of %s", main.ID, m.detail, ids["Main"])
	}
	found := false
	for _, d := range main.Dependencies {
		found = found || d.Ref == nt.ID
	}
	if !found {
		t.Fatalf("%s depends on %v, want the new %s", main.ID, main.Dependencies, nt.ID)
	}
	if !strings.Contains(m.detailText(main), nt.ID) {
		t.Fatalf("the page does not show %s:\n%s", nt.ID, m.detailText(main))
	}
}

func TestTabInTheWaitsForPromptKeepsTheEpicDropsTheLink(t *testing.T) {
	t.Parallel()
	m, ids := idBoard(t)
	m = openID(t, m, ids["Main"])
	m = press(m, "N", "tab")
	if m.input.Prompt != "new task in epic ("+ids["Epic"]+" Epic): " {
		t.Fatalf("after Tab the prompt is %q", m.input.Prompt)
	}
	m = press(m, "Unlinked", "enter", "enter", "esc")
	nt, ok := titled(m, "Unlinked")
	main, _ := m.selected()
	if !ok || nt.Parent != ids["Epic"] {
		t.Fatalf("new task parent %q (found %v), want %s", nt.Parent, ok, ids["Epic"])
	}
	for _, d := range main.Dependencies {
		if d.Ref == nt.ID {
			t.Fatalf("%s waits for %s after Tab", main.ID, nt.ID)
		}
	}
}
