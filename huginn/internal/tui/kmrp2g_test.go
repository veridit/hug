package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/veridit/hug/huginn/internal/task"
)

// kmrp2g (Jørgen 2027-01-01, answer a): one pair of words for a link between
// two tasks, on screens and prompts: needs / needed by. Files, JSON and the
// words typed before stay as they are.

func noneOf(t *testing.T, where, screen string, words ...string) {
	t.Helper()
	for _, w := range words {
		if strings.Contains(strings.ToLower(screen), w) {
			t.Errorf("%s still says %q:\n%s", where, w, screen)
		}
	}
}

func TestThePageCallsLinksNeedsAndNeededBy(t *testing.T) {
	t.Parallel()
	m, ids := linkBoard(t) // Alpha needs Base; Needs needs Alpha
	m.height = 70
	m.resize()
	scr := screenOf(m)
	for _, want := range []string{"Needs", "needed by", ids["Base"], ids["Needs"]} {
		if !strings.Contains(scr, want) {
			t.Errorf("the page lacks %q:\n%s", want, scr)
		}
	}
	noneOf(t, "the page", scr, "dependenc", "dependent", "depends on")
}

func TestLinkUnlinkAndDepMenusUseNeedsAndNeededBy(t *testing.T) {
	t.Parallel()
	m, ids := linkBoard(t)
	link := screenOf(press(m, ":", "link "))
	for _, want := range []string{"needs", "needed-by"} {
		if !strings.Contains(link, want) {
			t.Errorf("link lacks %q:\n%s", want, link)
		}
	}
	noneOf(t, "link", link, "dependenc", "dependent", "depending")
	got := rowValues(m, "unlink ")
	for _, want := range []string{"unlink needs " + ids["Base"], "unlink needed-by " + ids["Needs"]} {
		if !contains(got, want) {
			t.Errorf("unlink offers %v, want %q", got, want)
		}
	}
	dep := screenOf(press(m, ":", "dep "))
	noneOf(t, "dep", dep, "dependenc", "waits for")
	if !strings.Contains(dep, "needs") {
		t.Errorf("dep's rows do not say needs:\n%s", dep)
	}
}

// check 4: the words typed before still work, and mean what the new ones do.
func TestOldAndNewWordsAfterLinkAndUnlinkDoTheSame(t *testing.T) {
	t.Parallel()
	m, ids := linkBoard(t)
	a := alphaOf(m, ids)
	for _, c := range []struct{ old, new string }{{"dependency", "needs"}, {"dependent", "needed-by"}} {
		if o, n := strings.Join(linkArgs(m, a, c.old+" "+ids["Free"]), " "), strings.Join(linkArgs(m, a, c.new+" "+ids["Free"]), " "); o == "" || o != n {
			t.Errorf("link %s -> %q, link %s -> %q: want the same, not empty", c.old, o, c.new, n)
		}
		if o, n := strings.Join(unlinkArgs(m, a, c.old+" "+ids["Base"]), " "), strings.Join(unlinkArgs(m, a, c.new+" "+ids["Base"]), " "); o == "" || o != n {
			t.Errorf("unlink %s -> %q, unlink %s -> %q: want the same, not empty", c.old, o, c.new, n)
		}
	}
}

func alphaOf(m model, ids map[string]string) task.Task {
	for _, x := range m.all {
		if x.ID == ids["Alpha"] {
			return x
		}
	}
	return task.Task{}
}

// check 3: the new-task prompt names no id, fits one line at 80 columns with
// the longest epic title, and the small line below says where it goes and
// what Tab does.
func TestTheNewTaskPromptNamesNoIdAndFitsEighty(t *testing.T) {
	t.Parallel()
	m, ids := idBoard(t)
	m.width = 80
	for i := range m.all {
		if m.all[i].ID == ids["Epic"] {
			m.all[i].Title = "Bug run 2026-12-19: every crash the night run found, with the logs attached to each"
		}
	}
	m = openID(t, m, ids["Main"])
	m = press(m, "N")
	if p := m.input.Prompt; p != "new task that this one needs: " {
		t.Fatalf("prompt %q on a child's page, want 'new task that this one needs: '", p)
	}
	bar := ansi.Strip(m.keyBar())
	for _, want := range []string{`in the epic "Bug run`, "Tab", "without the link"} {
		if !strings.Contains(bar, want) {
			t.Errorf("the small line lacks %q: %q", want, bar)
		}
	}
	if w := lipgloss.Width(m.input.Prompt); w > 80 || lipgloss.Width(bar) > 80 || strings.Contains(bar, "\n") {
		t.Errorf("prompt %d wide, small line %d wide (%q): want one line each within 80", w, lipgloss.Width(bar), bar)
	}
	for _, id := range ids {
		if strings.Contains(m.input.Prompt, id) {
			t.Errorf("prompt %q names the id %s", m.input.Prompt, id)
		}
	}
	// Tab drops the link, keeps the epic; Tab again drops the epic.
	m = press(m, "tab")
	if p, bar := m.input.Prompt, ansi.Strip(m.keyBar()); p != "new task: " || !strings.Contains(bar, `in the epic "Bug run`) || !strings.Contains(bar, "without the epic") {
		t.Errorf("after one Tab: prompt %q, small line %q", p, bar)
	}
	m = press(m, "tab")
	if p := m.input.Prompt; p != "new title " {
		t.Errorf("after two Tabs: prompt %q, want a plain new title", p)
	}
}

func TestTheNewTaskPromptOnAnEpicsPage(t *testing.T) {
	t.Parallel()
	m, ids := idBoard(t)
	m = openID(t, m, ids["Epic"])
	m = press(m, "N")
	if p := m.input.Prompt; p != "new task in this epic: " {
		t.Fatalf("prompt %q on an epic's page, want 'new task in this epic: '", p)
	}
}
