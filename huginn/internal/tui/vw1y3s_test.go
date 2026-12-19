package tui

import (
	"testing"
)

// vw1y3s (Jørgen 2026-12-19, on 3rpv14's children): back from a task opened
// from a parent's Children, a dependency or a link puts the focus and the
// scroll where they were, so the next child is one step away.

// tabUntil presses Tab until ok says the focus is there (at most 60 times).
func tabUntil(t *testing.T, m model, what string, ok func(model) bool) model {
	t.Helper()
	for i := 0; i < 60; i++ {
		if ok(m) {
			return m
		}
		m = press(m, "tab")
	}
	t.Fatalf("Tab never reached %s", what)
	return m
}

func onChild(i int) func(model) bool {
	return func(m model) bool {
		tk, _ := m.selected()
		s, ok := m.markedStop(tk)
		return m.detailPane == focusIDs && ok && s.where == stopChildren && s.index == i
	}
}

func TestBackFromChildKeepsTheChildFocused(t *testing.T) {
	t.Parallel()
	m, ids := idBoard(t)
	m.height = 11 // short: the Children rows sit below the first screen
	m.resize()
	m = openID(t, m, ids["Epic"])
	m = tabUntil(t, m, "the second child", onChild(1))
	pane, idAt, y := m.detailPane, m.idAt, m.viewport.YOffset
	if y == 0 {
		t.Fatalf("fixture: the second child is on the first screen; make the page longer")
	}
	m = press(m, "enter")
	if tk, _ := m.selected(); tk.ID == ids["Epic"] {
		t.Fatal("Enter did not open the child")
	}
	m = press(m, "esc")
	if tk, _ := m.selected(); tk.ID != ids["Epic"] || !m.detail {
		t.Fatalf("Esc: open %s, want the epic", tk.ID)
	}
	if !onChild(1)(m) || m.detailPane != pane || m.idAt != idAt {
		t.Fatalf("back: pane %d idAt %d, want pane %d idAt %d (the second child)", m.detailPane, m.idAt, pane, idAt)
	}
	if m.viewport.YOffset != y {
		t.Fatalf("back: scrolled to %d, want %d", m.viewport.YOffset, y)
	}
	// The next child is one Tab away: here there is none, so Tab leaves Children.
	if onChild(1)(press(m, "shift+tab")) {
		t.Fatal("Shift-Tab did not move off the second child")
	}
}

func TestBackFromDependencyAndLinkKeepsFocus(t *testing.T) {
	t.Parallel()
	m, ids := idBoard(t)
	m = openID(t, m, ids["Main"])
	for _, c := range []struct {
		name string
		at   func(model) bool
		pane int
	}{
		{"the dependency", func(m model) bool { return m.detailPane == focusDeps && m.dependency == 0 }, focusDeps},
		{"the link", func(m model) bool { return m.detailPane == focusLinks && m.link == 0 }, focusLinks},
	} {
		at := tabUntil(t, m, c.name, c.at)
		back := press(at, "enter", "esc")
		if tk, _ := back.selected(); tk.ID != ids["Main"] || !back.detail {
			t.Fatalf("%s: Esc opened %s, want Main", c.name, tk.ID)
		}
		if !c.at(back) {
			t.Fatalf("%s: back on pane %d (dependency %d link %d), want pane %d", c.name, back.detailPane, back.dependency, back.link, c.pane)
		}
	}
}

// The parent lost the row meanwhile: back clamps the focus, no panic.
func TestBackClampsWhenTheParentLostTheRow(t *testing.T) {
	t.Parallel()
	m, ids := idBoard(t)
	m = openID(t, m, ids["Epic"])
	m = tabUntil(t, m, "the second child", onChild(1))
	m = press(m, "enter")
	// Other leaves the epic while it is open.
	if _, err := m.store.Set(ids["Other"], "parent", ""); err != nil {
		t.Fatal(err)
	}
	if cmd := m.reload(); cmd != nil {
		m, _ = step(t, m, cmd())
	}
	m = press(m, "esc")
	if tk, _ := m.selected(); tk.ID != ids["Epic"] {
		t.Fatalf("Esc opened %s, want the epic", tk.ID)
	}
	tk, _ := m.selected()
	if m.ringAt(m.focusRing(tk)) < 0 {
		t.Fatalf("back: focus on pane %d idAt %d, a stop the page no longer has", m.detailPane, m.idAt)
	}
	// As a page opened fresh: the checks, the top.
	if m.detailPane != focusAcceptance || m.viewport.YOffset != 0 {
		t.Fatalf("back: pane %d offset %d, want the checks at the top", m.detailPane, m.viewport.YOffset)
	}
	_ = m.View()
}
