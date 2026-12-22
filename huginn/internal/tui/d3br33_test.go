package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

	"github.com/veridit/hug/huginn/internal/task"
)

// d3br33 (Jørgen 2026-12-19, on 6841af request 1): N on a task's page makes
// the new task that task's child, the prompt says so, Tab drops the parent,
// and Esc after creating comes back to the page N was pressed on.

func titled(m model, title string) (task.Task, bool) {
	for _, t := range m.all {
		if t.Title == title {
			return t, true
		}
	}
	return task.Task{}, false
}

func TestNOnATaskPageMakesAChildAndEscComesBack(t *testing.T) {
	t.Parallel()
	m, ids := idBoard(t)
	m.height = 11
	m.resize()
	m = openID(t, m, ids["Epic"])
	m = tabUntil(t, m, "the second child", onChild(1))
	y := m.viewport.YOffset
	if y == 0 {
		t.Fatal("fixture: the page is not scrolled; make it longer")
	}
	m = press(m, "N")
	if m.prompt != "new title" || !strings.HasPrefix(m.input.Prompt, "new child of "+ids["Epic"]+": ") {
		t.Fatalf("prompt %q / %q, want 'new child of %s: '", m.prompt, m.input.Prompt, ids["Epic"])
	}
	m = press(m, "Fresh child", "enter", "enter")
	nt, ok := titled(m, "Fresh child")
	if !ok || nt.Parent != ids["Epic"] {
		t.Fatalf("new task parent %q (found %v), want parent %s", nt.Parent, ok, ids["Epic"])
	}
	if tk, _ := m.selected(); tk.ID != nt.ID {
		t.Fatalf("after creating, %s is open, want the new %s", tk.ID, nt.ID)
	}
	m = press(m, "esc")
	if tk, _ := m.selected(); tk.ID != ids["Epic"] || !m.detail || m.viewport.YOffset != y {
		t.Fatalf("Esc: open %s detail %v offset %d, want the epic at offset %d", tk.ID, m.detail, m.viewport.YOffset, y)
	}
}

func TestTabInTheNewChildPromptMakesAPlainTask(t *testing.T) {
	t.Parallel()
	m, ids := idBoard(t)
	m = openID(t, m, ids["Epic"])
	m = press(m, "N", "tab")
	if m.prompt != "new title" || strings.Contains(m.input.Prompt, "child") {
		t.Fatalf("after Tab the prompt is %q, want a plain new title", m.input.Prompt)
	}
	m = press(m, "Plain one", "enter", "enter")
	if nt, ok := titled(m, "Plain one"); !ok || nt.Parent != "" {
		t.Fatalf("new task parent %q (found %v), want none", nt.Parent, ok)
	}
	m = press(m, "esc")
	if tk, _ := m.selected(); tk.ID != ids["Epic"] || !m.detail {
		t.Fatalf("Esc: open %s, want the epic", tk.ID)
	}
}

// Two levels (parentFor): on a child's page N makes a task in the same epic
// that the page's task waits for (w5bgjj; first a sibling, crab's review
// 2026-12-19; jhf's 6841af is a child of an epic).
func TestNOnAChildsPageMakesAChildOfItsEpic(t *testing.T) {
	t.Parallel()
	m, ids := idBoard(t)
	m = openID(t, m, ids["Main"])
	m = press(m, "N")
	if m.prompt != "new title" || m.input.Prompt != "new task "+ids["Main"]+" waits for, in the same epic ("+ids["Epic"]+" Epic): " {
		t.Fatalf("prompt %q on a child's page, want 'new task %s waits for, in the same epic (%s Epic): '", m.input.Prompt, ids["Main"], ids["Epic"])
	}
	m = press(m, "Sibling", "enter", "enter")
	if nt, ok := titled(m, "Sibling"); !ok || nt.Parent != ids["Epic"] {
		t.Fatalf("new task parent %q (found %v), want %s", nt.Parent, ok, ids["Epic"])
	}
	m = press(m, "esc")
	if tk, _ := m.selected(); tk.ID != ids["Main"] || !m.detail {
		t.Fatalf("Esc: open %s, want the child's page %s", tk.ID, ids["Main"])
	}
}

func TestNInTheListIsUnchanged(t *testing.T) {
	t.Parallel()
	m, _ := idBoard(t)
	m.setView("list")
	if m = press(m, "N"); m.input.Prompt != "new title " {
		t.Fatalf("list prompt %q", m.input.Prompt)
	}
}

// The epic's title is cut to leave room to type (2hbc5g), and the id stays.
func TestTheWaitsForPromptCutsALongEpicTitle(t *testing.T) {
	t.Parallel()
	m, ids := idBoard(t)
	m = openID(t, m, ids["Main"])
	m.width = 100
	for i := range m.all {
		if m.all[i].ID == ids["Epic"] {
			m.all[i].Title = "A very long epic title that cannot fit in the prompt line"
		}
	}
	m = press(m, "N")
	p := m.input.Prompt
	if !strings.Contains(p, "in the same epic ("+ids["Epic"]+" A very") || !strings.Contains(p, "…): ") || lipgloss.Width(p) > 100-20 {
		t.Fatalf("prompt %q (%d wide), want the title cut with … within 80 columns", p, lipgloss.Width(p))
	}
}

// With no room the title is left out and the id stays (2hbc5g).
func TestTheWaitsForPromptLeavesOutTheTitleWithoutRoom(t *testing.T) {
	t.Parallel()
	m, ids := idBoard(t)
	m = openID(t, m, ids["Main"])
	m.width = 60
	m = press(m, "N")
	if want := "new task " + ids["Main"] + " waits for, in the same epic (" + ids["Epic"] + "): "; m.input.Prompt != want {
		t.Fatalf("prompt %q, want %q", m.input.Prompt, want)
	}
}
