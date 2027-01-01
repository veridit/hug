package tui

import (
	"regexp"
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
	for _, want := range []string{"NEEDS", "NEEDED BY", ids["Base"], ids["Needs"]} {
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

// amend 1: two headings, each with its tasks, title then state then id; a
// heading without tasks is left out.
func TestThePageHasNeedsAndNeededByHeadingsWithTitleStateId(t *testing.T) {
	t.Parallel()
	m, ids := linkBoard(t) // Alpha needs Base; Needs needs Alpha; Free is alone
	page := func(name string) string {
		m.height = 70
		m.resize()
		return screenOf(openID(t, m, ids[name]))
	}
	both := page("Alpha")
	lines := strings.Split(ansi.Strip(both), "\n")
	at := func(prefix string) int {
		for i, l := range lines {
			if strings.HasPrefix(strings.TrimSpace(l), prefix) {
				return i
			}
		}
		return -1
	}
	n, nb := at("NEEDS"), at("NEEDED BY")
	if n < 0 || nb < n {
		t.Fatalf("want a NEEDS heading, then a NEEDED BY heading (%d, %d):\n%s", n, nb, both)
	}
	row := func(title, id string, from, to int) {
		for _, l := range lines[from:to] {
			if regexp.MustCompile(title + `\s+\[todo\]\s+` + id).MatchString(l) {
				return
			}
		}
		t.Errorf("no row 'Title [state] id' for %s %s between lines %d and %d:\n%s", title, id, from, to, both)
	}
	row("Base", ids["Base"], n, nb)
	row("Needs", ids["Needs"], nb, len(lines))
	if only := page("Base"); strings.Contains(ansi.Strip(only), "\nNEEDS") || !strings.Contains(only, "NEEDED BY") {
		t.Errorf("Base is only needed: want NEEDED BY and no NEEDS heading:\n%s", only)
	}
	if only := page("Needs"); strings.Contains(only, "NEEDED BY") || !strings.Contains(only, "NEEDS") {
		t.Errorf("Needs only needs: want NEEDS and no NEEDED BY heading:\n%s", only)
	}
	none := page("Free")
	if strings.Contains(none, "NEEDS") || strings.Contains(none, "NEEDED BY") || !strings.Contains(none, "needs no task and is needed by none") {
		t.Errorf("Free has no links: want the one line only:\n%s", none)
	}
}

// amend 2: the stage "depends" is read as "needs" wherever a person reads a
// stage; typed, either word filters the same; stored forms are not touched.
func TestTheStageDependsIsShownAsNeeds(t *testing.T) {
	t.Parallel()
	m, ids := linkBoard(t) // Alpha and Needs are blocked
	m.width, m.height = 140, 40
	m.resize()
	for _, c := range []struct {
		name string
		m    model
	}{
		{"the page", openID(t, m, ids["Alpha"])},
		{"the list", func() model { x := m; x.setView("list"); return x }()},
		{"the board", func() model { x := m; x.setView("board"); return x }()},
		{"the overview", func() model { x := m; x.setView("overview"); return x }()},
		{"help", press(m, "?")},
		{"the state picker", press(m, "f")},
		{"the sort picker", press(m, "s")},
		{"a command list", press(m, ":", "d")},
	} {
		scr := screenOf(c.m)
		if strings.Contains(strings.ToLower(scr), "depends") {
			t.Errorf("%s still says depends:\n%s", c.name, scr)
		}
	}
	if scr := screenOf(openID(t, m, ids["Alpha"])); !strings.Contains(scr, "[needs]") {
		t.Errorf("the page's chip is not [needs]:\n%s", scr)
	}
	if scr := screenOf(func() model { x := m; x.setView("board"); return x }()); !strings.Contains(scr, "needs") {
		t.Errorf("the board has no needs column:\n%s", scr)
	}
	rows := func(word string) []string {
		x := press(m, ":", word, "enter")
		var ids []string
		for _, t := range x.visible {
			ids = append(ids, t.ID)
		}
		return ids
	}
	n, d := rows("needs"), rows("depends")
	if len(n) != 2 || strings.Join(n, ",") != strings.Join(d, ",") {
		t.Errorf(":needs shows %v, :depends shows %v; want the same two blocked tasks", n, d)
	}
}

// amend 4: a task that needs nothing says so in one reading.
func TestFollowingANeedOfATaskThatNeedsNothingSaysSo(t *testing.T) {
	t.Parallel()
	m, ids := linkBoard(t)
	m = openID(t, m, ids["Free"])
	m.followDependency()
	if m.message != "it needs no task" {
		t.Errorf("message %q, want %q", m.message, "it needs no task")
	}
}

// crab's second note: the menu offers needs once; typed depends still runs.
func TestThePaletteOffersNeedsOnceAndDependsStillRuns(t *testing.T) {
	t.Parallel()
	m, _ := linkBoard(t)
	m.width, m.height = 140, 40
	m.resize()
	for _, typed := range []string{"de", "n", "d", ""} {
		scr := screenOf(press(m, ":", typed))
		if n := strings.Count(scr, "Filter tasks that need a task not yet done"); n > 1 {
			t.Errorf(":%s offers the needs filter %d times:\n%s", typed, n, scr)
		}
		if strings.Contains(scr, "depends") {
			t.Errorf(":%s still lists depends:\n%s", typed, scr)
		}
	}
	x := press(m, ":", "depends", "enter")
	if len(x.visible) != 2 {
		t.Errorf(":depends Enter shows %d rows, want the 2 blocked tasks", len(x.visible))
	}
}
