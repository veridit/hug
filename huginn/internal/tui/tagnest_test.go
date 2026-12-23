package tui

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/veridit/hug/huginn/internal/task"
)

// 0r39a5 (Jørgen 2026-12-02 19:32Z, 19:37Z, 19:40Z; crab 01:00Z): rows
// that share a tag sit under it, automatically, in every section, inside
// an epic's block and outside one. A tag on 2+ rows makes a heading; a
// row with several goes under the one the most rows share, tie a-z,
// never by hug.toml's order; a tag on one row makes none.

// tagNestBoard, all todo, in rank order (tags in brackets):
//
//	Docs one [docs ui]   Plain   Epic E (epic)   Kid a [api] (E)
//	Docs two [docs]      Kid b [api ui] (E)      Kid c [ui] (E)
//	Solo [zeta]          UI three [ui]           Kid d [ui] (E)
//
// hug.toml lists api, ui, docs, zeta: its order would put Docs one under
// ui and Kid a, Kid b under api, which the rule does not.
func tagNestBoard(t *testing.T) (model, map[string]string) {
	t.Helper()
	s := &task.Store{Root: t.TempDir()}
	if err := os.WriteFile(filepath.Join(s.Root, task.ConfigName), []byte("tags = [\"api\", \"ui\", \"docs\", \"zeta\"]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ids := map[string]string{}
	rows := []struct {
		title string
		tags  []string
		epic  string
	}{
		{"Docs one", []string{"docs", "ui"}, ""}, {"Plain", nil, ""}, {"Epic E", nil, ""},
		{"Kid a", []string{"api"}, "Epic E"}, {"Docs two", []string{"docs"}, ""},
		{"Kid b", []string{"api", "ui"}, "Epic E"}, {"Kid c", []string{"ui"}, "Epic E"},
		{"Solo", []string{"zeta"}, ""}, {"UI three", []string{"ui"}, ""}, {"Kid d", []string{"ui"}, "Epic E"},
	}
	for _, r := range rows {
		got, err := s.New(task.NewOptions{Title: r.title, Goal: "G", Acceptance: []string{"C"}, Labels: r.tags})
		if err != nil {
			t.Fatal(err)
		}
		ids[r.title] = got.Task.ID
	}
	for _, r := range rows {
		if r.epic != "" {
			if _, err := s.Set(ids[r.title], "parent", ids[r.epic]); err != nil {
				t.Fatal(err)
			}
		}
	}
	m := newModel(s, Options{User: "tester"})
	m.width, m.height = 140, 40
	m.resize()
	return m, ids
}

// sectionLines is the screen's lines from the one holding from to the one
// before the one holding to ("" for the end).
func sectionLines(t *testing.T, s, from, to string) []string {
	t.Helper()
	all := strings.Split(s, "\n")
	at := lineOf(all, from)
	if at < 0 {
		t.Fatalf("no %q on screen:\n%s", from, s)
	}
	lines := all[at+1:]
	if to != "" {
		if end := lineOf(lines, to); end >= 0 {
			lines = lines[:end]
		}
	}
	return lines
}

// checkTagNesting checks lines (one section) against the rule, by id.
func checkTagNesting(t *testing.T, where string, lines []string, ids map[string]string) {
	t.Helper()
	at := func(title string) int {
		n := lineOf(lines, ids[title])
		if n < 0 {
			t.Fatalf("%s: %s not shown:\n%s", where, title, strings.Join(lines, "\n"))
		}
		return n
	}
	text := strings.Join(lines, "\n")
	fail := func(msg string) {
		t.Helper()
		t.Fatalf("%s: %s\n%s", where, msg, text)
	}
	// Outside an epic: docs (2 rows; ties ui on Docs one, docs is first
	// a-z) heads Docs one and Docs two, moved up to where Docs one is.
	d1 := at("Docs one")
	if d1 < 1 || !strings.Contains(lines[d1-1], "#docs  [2]") || strings.Contains(lines[d1-1], ids["Docs one"]) {
		fail("no #docs [2] heading right above Docs one")
	}
	if at("Docs two") != d1+1 || !strings.Contains(lines[d1], "├") || !strings.Contains(lines[d1+1], "└") {
		fail("Docs two is not right under Docs one, tree-marked, under #docs")
	}
	if strings.Contains(lines[d1+1], "docs ·") || !strings.Contains(lines[d1], "ui ·") {
		fail("under #docs a row repeats docs, or Docs one lost its other tag")
	}
	if at("Plain") != d1+2 {
		fail("Plain is not after the #docs block")
	}
	// UI three is left with ui alone outside the epic: no heading.
	if u := at("UI three"); u < 1 || strings.Contains(lines[u-1], "#ui") || strings.Contains(lines[u], "├") || strings.Contains(lines[u], "└") {
		fail("UI three has a heading of its own (ui is on one loose row)")
	}
	// A tag on one row makes no heading.
	if strings.Contains(text, "#zeta  [") || strings.Contains(text, "#api  [") {
		fail("a tag on one row has a heading")
	}
	// Inside the epic: ui is on 3 children (b, c, d), api on 2 (a, b):
	// Kid b goes under ui; api is left on Kid a alone, no heading.
	e := at("Epic E")
	if e+5 >= len(lines) || at("Kid a") != e+1 || !strings.Contains(lines[e+1], "├ ") {
		fail("Kid a is not the epic's first child")
	}
	h := e + 2
	if !strings.Contains(lines[h], "└ #ui  [3]") {
		fail("no '└ #ui  [3]' heading in the epic's block after Kid a")
	}
	for n, kid := range []string{"Kid b", "Kid c", "Kid d"} {
		mark := "├ "
		if n == 2 {
			mark = "└ "
		}
		if at(kid) != h+1+n || !strings.Contains(lines[h+1+n], "  "+mark) {
			fail(kid + " is not under #ui in the epic, marked '  " + mark + "'")
		}
		if strings.Contains(lines[h+1+n], "ui ·") {
			fail(kid + " repeats the tag its heading names")
		}
	}
}

// Check 4: no grouping chosen, the overview's NEXT UP and the list, at 80
// and 140.
func TestRowsSharingATagSitUnderIt(t *testing.T) {
	t.Parallel()
	for _, w := range []int{80, 140} {
		m, ids := tagNestBoard(t)
		m.width, m.height = w, 60
		m.resize()
		m = nextUp(m)
		checkTagNesting(t, "NEXT UP at "+strconv.Itoa(w), sectionLines(t, screen(m), "═══ NEXT UP", "═══ RECENTLY CLOSED"), ids)
		m.setView("list")
		checkTagNesting(t, "list at "+strconv.Itoa(w), sectionLines(t, screen(m), "─── TASKS", ""), ids)
	}
}

// Check 4: a heading is no task and no stop: j from Docs one goes to
// Docs two, k from Docs one goes to the row above the heading (none here:
// it stays), and the counts are the tasks'.
func TestTagHeadingIsNoStop(t *testing.T) {
	t.Parallel()
	m, ids := tagNestBoard(t)
	m.width, m.height = 140, 40
	m.resize()
	m.setView("list")
	m.move(0, true)
	if sel, _ := m.selected(); sel.ID != ids["Docs one"] {
		t.Fatalf("top stop is %q, want Docs one\n%s", sel.Title, screen(m))
	}
	m = press(m, "j")
	if sel, _ := m.selected(); sel.ID != ids["Docs two"] {
		t.Fatalf("j: %q, want Docs two", sel.Title)
	}
	m = press(m, "k", "k")
	if sel, ok := m.selected(); !ok || sel.ID != ids["Docs one"] {
		t.Fatalf("k k: %q %v, want Docs one", sel.Title, ok)
	}
	if !strings.Contains(screen(m), "TASKS  [10]") {
		t.Fatalf("the count is not the tasks':\n%s", screen(m))
	}
}

// Grouping is automatic (crab 01:00Z): no g cycle, ': grouping X' is
// refused with a fix, and a saved view with a grouping loads as the
// automatic view.
func TestGroupingIsAutomatic(t *testing.T) {
	t.Parallel()
	m, ids := tagNestBoard(t)
	m.setView("list")
	before := screen(m)
	m = press(m, "g")
	if s := screen(m); strings.Contains(s, "grouped by") || strings.Contains(s, "▾") {
		t.Fatalf("g groups the rows:\n%s", s)
	}
	for _, g := range []string{"tag", "group", "flat", ""} {
		m = commandLine(m, strings.TrimSpace("grouping "+g))
		if !strings.Contains(m.message, "grouping is automatic: rows sharing a tag sit under it") || !strings.Contains(m.message, "\nfix: ") {
			t.Fatalf(": grouping %s: %q", g, m.message)
		}
	}
	if s := screen(m); strings.Contains(s, "grouped by") || strings.Contains(s, "▾") {
		t.Fatalf("a grouping is shown:\n%s", s)
	}
	for _, g := range []string{"group", "tag"} {
		r, _ := tagNestBoard(t)
		r.resume(handoff{View: "list", Grouping: g, Folded: []string{"tag:docs"}})
		checkTagNesting(t, "saved grouping "+g, sectionLines(t, screen(r), "─── TASKS", ""), ids2(r, ids))
		if s := screen(r); strings.Contains(s, "grouped by") || strings.Contains(s, "▾") || strings.Contains(s, "▸") {
			t.Fatalf("saved grouping %s:\n%s", g, s)
		}
	}
	_ = before
}

// ids2 maps tagNestBoard's titles to r's ids (each board has its own).
func ids2(r model, _ map[string]string) map[string]string {
	out := map[string]string{}
	for _, t := range r.all {
		out[t.Title] = t.ID
	}
	return out
}

// Check 4 golden: the overview and the list at 80 and 140, reviewed.
func TestTagNestingGolden(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	for _, w := range []int{80, 140} {
		for _, view := range []string{"overview", "list"} {
			m, ids := tagNestBoard(t)
			m.width, m.height = w, 30
			m.resize()
			m.setView(view)
			if view == "overview" {
				m = nextUp(m)
			}
			lines := strings.Split(screen(m), "\n")
			if len(lines) != 30 {
				t.Fatalf("%s at %d: %d lines", view, w, len(lines))
			}
			for _, l := range lines {
				if ansi.StringWidth(l) > w {
					t.Fatalf("%s at %d: %d wide: %q", view, w, ansi.StringWidth(l), l)
				}
			}
			text := strings.Join(lines, "\n")
			names := map[string]string{"Docs one": "DOCS01", "Plain": "PLAIN0", "Epic E": "EPICE0", "Kid a": "KIDA00", "Docs two": "DOCS02", "Kid b": "KIDB00", "Kid c": "KIDC00", "Solo": "SOLO00", "UI three": "UI0003", "Kid d": "KIDD00"}
			for title, id := range ids {
				text = strings.ReplaceAll(text, id, names[title])
			}
			out.WriteString("== " + view + " · " + strconv.Itoa(w) + "x30\n" + text + "\n")
		}
	}
	golden(t, "testdata/0r39a5/tags.txt", "TestTagNestingGolden", out.String())
}
