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

// s7yrr1: epics are always shown, with their children under them, in the
// overview and the list, with no grouping chosen (Jørgen 2026-12-02).

// epicBoard makes tasks in rank order. kids names each child's epic;
// taken are taken by bob, carol, dave (doing, IN PROGRESS).
func epicBoard(t *testing.T, titles []string, kids map[string]string, taken ...string) (model, map[string]string) {
	t.Helper()
	s := &task.Store{Root: t.TempDir()}
	ids := map[string]string{}
	for _, title := range titles {
		r, err := s.New(task.NewOptions{Title: title, Goal: "G", Acceptance: []string{"C"}})
		if err != nil {
			t.Fatal(err)
		}
		ids[title] = r.Task.ID
	}
	for _, title := range titles {
		if epic := kids[title]; epic != "" {
			if _, err := s.Set(ids[title], "parent", ids[epic]); err != nil {
				t.Fatal(err)
			}
		}
	}
	for i, title := range taken {
		// One doing ticket per person (busy): each taken by its own.
		if _, err := s.Take(ids[title], []string{"bob", "carol", "dave"}[i]); err != nil {
			t.Fatal(err)
		}
	}
	m := newModel(s, Options{User: "tester"})
	m.width, m.height = 140, 40
	m.resize()
	return m, ids
}

// launchBoard: Launch is a todo epic with two todo children and one taken
// (Launch site); Ops is a taken epic whose child is todo; Alpha and Beta
// have no epic.
func launchBoard(t *testing.T) (model, map[string]string) {
	return epicBoard(t,
		[]string{"Alpha", "Launch", "Launch posts", "Beta", "Launch mail", "Ops", "Ops child", "Launch site"},
		map[string]string{"Launch posts": "Launch", "Launch mail": "Launch", "Launch site": "Launch", "Ops child": "Ops"},
		"Launch site", "Ops")
}

// names maps ids back to titles, for messages.
func names(ids map[string]string, got []string) string {
	title := map[string]string{}
	for k, v := range ids {
		title[v] = k
	}
	var out []string
	for _, id := range got {
		out = append(out, title[id])
	}
	return strings.Join(out, ", ")
}

// Check 1: a todo epic is a row in NEXT UP with its todo children right
// under it, tree-marked; a child whose epic is in another section sits
// under a heading naming its epic. The list nests the same way. No
// grouping is chosen.
func TestEpicHeadsItsChildrenInNextUpAndList(t *testing.T) {
	t.Parallel()
	for _, w := range []int{80, 140} {
		m, ids := launchBoard(t)
		m.width, m.height = w, 40
		m.resize()
		m = nextUp(m)
		want := []string{"Alpha", "Launch", "Launch posts", "Launch mail", "Beta", "Ops child"}
		var wantIDs []string
		for _, w := range want {
			wantIDs = append(wantIDs, ids[w])
		}
		if got := shown(m); strings.Join(got, " ") != strings.Join(wantIDs, " ") {
			t.Fatalf("at %d NEXT UP rows: %s\nwant: %s\n%s", w, names(ids, got), strings.Join(want, ", "), screen(m))
		}
		s := screen(m)
		all := strings.Split(s, "\n")
		// NEXT UP's lines only: IN PROGRESS and LINT show some ids too.
		from := lineOf(all, "─── NEXT UP")
		lines := all[from:]
		lines = lines[:lineOf(lines, "─── RECENTLY CLOSED")]
		at := map[string]int{}
		for _, title := range want {
			at[title] = lineOf(lines, ids[title])
		}
		if at["Launch posts"] != at["Launch"]+1 || at["Launch mail"] != at["Launch"]+2 {
			t.Fatalf("at %d the children are not right under their epic:\n%s", w, s)
		}
		if !strings.Contains(lines[at["Launch posts"]], "├") || !strings.Contains(lines[at["Launch mail"]], "└") {
			t.Fatalf("at %d children lack the tree mark:\n%s", w, s)
		}
		// The child of an epic in IN PROGRESS sits under a heading naming it.
		head := lines[at["Ops child"]-1]
		if !strings.Contains(head, ids["Ops"]+"   Ops") || !strings.Contains(lines[at["Ops child"]], "└") {
			t.Fatalf("at %d Ops child is not under its epic's heading:\n%s", w, s)
		}
		if strings.Contains(lines[at["Launch posts"]], ids["Launch"]) {
			t.Fatalf("at %d a child under its epic repeats the epic: %q", w, lines[at["Launch posts"]])
		}

		// The list: every open task, epics nesting their children.
		m.setView("list")
		want = []string{"Alpha", "Launch", "Launch posts", "Launch mail", "Launch site", "Beta", "Ops", "Ops child"}
		wantIDs = nil
		for _, w := range want {
			wantIDs = append(wantIDs, ids[w])
		}
		if got := shown(m); strings.Join(got, " ") != strings.Join(wantIDs, " ") {
			t.Fatalf("at %d list rows: %s\nwant: %s\n%s", w, names(ids, got), strings.Join(want, ", "), screen(m))
		}
		s = screen(m)
		lines = strings.Split(s, "\n")
		launch := lineOf(lines, ids["Launch"])
		for i, title := range []string{"Launch posts", "Launch mail", "Launch site"} {
			l := lineOf(lines, ids[title])
			mark := "├"
			if i == 2 {
				mark = "└"
			}
			if l != launch+1+i || !strings.Contains(lines[l], mark) {
				t.Fatalf("at %d list: %s is not under Launch with %s:\n%s", w, title, mark, s)
			}
		}
		for _, l := range lines {
			if ansi.StringWidth(l) > w {
				t.Fatalf("at %d a line is %d wide: %q", w, ansi.StringWidth(l), l)
			}
		}
	}
}

// Check 1, the heading is not a task: j/k never stop on the line that
// names an epic shown elsewhere; Enter on the epic's own row opens it.
func TestEpicStandInIsNoStop(t *testing.T) {
	t.Parallel()
	m, ids := launchBoard(t)
	m = nextUp(m)
	m = selectRow(t, m, ids["Beta"])
	m = press(m, "j")
	if sel, _ := m.selected(); sel.ID != ids["Ops child"] {
		t.Fatalf("j from Beta: %q, want Ops child", sel.ID)
	}
	m = selectRow(t, m, ids["Launch"])
	m = press(m, "enter")
	if !m.detail {
		t.Fatal("Enter on the epic's row did not open it")
	}
	if sel, _ := m.selected(); sel.ID != ids["Launch"] {
		t.Fatalf("opened %q, want Launch", sel.ID)
	}
}

// rocketBoard: Rocket is a todo epic of Fuel pump and Nose cone.
func rocketBoard(t *testing.T) (model, map[string]string) {
	return epicBoard(t,
		[]string{"Other", "Rocket", "Fuel pump", "Nose cone", "Tail"},
		map[string]string{"Fuel pump": "Rocket", "Nose cone": "Rocket"})
}

// Check 2: / with the epic's title word finds the epic, in the overview
// and the list.
func TestSearchFindsEpic(t *testing.T) {
	t.Parallel()
	for _, view := range []string{"overview", "list"} {
		m, ids := rocketBoard(t)
		m.setView(view)
		m = press(m, "/", "Rocket", "enter")
		if sel, ok := m.selected(); !ok || sel.ID != ids["Rocket"] {
			t.Fatalf("%s: / Rocket selected %q (%v), want the epic %s\n%s", view, sel.ID, ok, ids["Rocket"], screen(m))
		}
		if !strings.Contains(screen(m), ids["Rocket"]+"   Rocket") && !strings.Contains(screen(m), ids["Rocket"]+"  Rocket") {
			lines := strings.Split(screen(m), "\n")
			if l := lineOf(lines, ids["Rocket"]); l < 0 {
				t.Fatalf("%s: the epic has no row of its own:\n%s", view, screen(m))
			}
		}
		if view == "overview" && !strings.Contains(m.matchPlace(), "NEXT UP") {
			t.Fatalf("overview: the epic is not in NEXT UP: %q", m.matchPlace())
		}
	}
}

// Check 2: / with a child's word shows the child under its epic's
// heading; its sibling that does not match is not shown.
func TestSearchShowsChildUnderEpic(t *testing.T) {
	t.Parallel()
	for _, view := range []string{"overview", "list"} {
		for _, w := range []int{80, 140} {
			m, ids := rocketBoard(t)
			m.width, m.height = w, 40
			m.resize()
			m.setView(view)
			m = press(m, "/", "pump", "enter")
			if sel, _ := m.selected(); sel.ID != ids["Fuel pump"] {
				t.Fatalf("%s at %d: selected %q, want Fuel pump", view, w, sel.ID)
			}
			s := screen(m)
			lines := strings.Split(s, "\n")
			pump := lineOf(lines, ids["Fuel pump"])
			if pump < 1 || !strings.Contains(lines[pump-1], ids["Rocket"]+"   Rocket") || !strings.Contains(lines[pump], "└") {
				t.Fatalf("%s at %d: Fuel pump is not under its epic's heading:\n%s", view, w, s)
			}
			if strings.Contains(s, ids["Nose cone"]) {
				t.Fatalf("%s at %d: a sibling that does not match is shown:\n%s", view, w, s)
			}
			// The heading is no stop: the match is the only row to walk.
			m = press(m, "k")
			if sel, _ := m.selected(); sel.ID != ids["Fuel pump"] {
				t.Fatalf("%s at %d: k from the only match went to %q", view, w, sel.ID)
			}
		}
	}
}

// Check 3: hug task next never picks an epic (TestNextSkipsEpicsAndEpicFilter
// in internal/task, kept), and NEXT UP, where the epic is now the top row,
// picks the first row that is not an epic: the cursor lands there when
// the section is opened, after a reload, and when nothing was selected.
func TestNextUpPickIsNeverAnEpic(t *testing.T) {
	t.Parallel()
	m, ids := epicBoard(t,
		[]string{"Launch", "Launch posts", "Alpha"},
		map[string]string{"Launch posts": "Launch"})
	r, err := task.Next(m.all, task.Filter{})
	if err != nil || r.Task.ID == ids["Launch"] {
		t.Fatalf("hug task next: %q %v, picked the epic", r.Task.ID, err)
	}
	m = nextUp(m)
	if got := shown(m); len(got) == 0 || got[0] != ids["Launch"] {
		t.Fatalf("the epic is not NEXT UP's top row: %s", names(ids, got))
	}
	if sel, ok := m.selected(); !ok || sel.ID != ids["Launch posts"] {
		t.Fatalf("NEXT UP picks %q (%v), want Launch posts, the first row that is not an epic\n%s", names(ids, []string{sel.ID}), ok, screen(m))
	}
	// After a reload with nothing selected, and from another section.
	m.applyKeeping(loadSnapshot(m.store, &loadCounter{}, &closeLog{}, nil))
	m.cursor = -1
	m.clamp()
	if sel, _ := m.selected(); sel.ID != ids["Launch posts"] {
		t.Fatalf("after a reload NEXT UP picks %q", names(ids, []string{sel.ID}))
	}
	m.pane = sectionDoing
	m.clamp()
	m = press(m, "l", "l")
	if m.pane != sectionNext {
		t.Fatalf("l l from IN PROGRESS: pane %d", m.pane)
	}
	if sel, _ := m.selected(); sel.ID == ids["Launch"] {
		t.Fatal("entering NEXT UP picked the epic")
	}
	// k still reaches the epic's row: it is shown, only never picked.
	m = selectRow(t, m, ids["Launch posts"])
	m = press(m, "k")
	if sel, _ := m.selected(); sel.ID != ids["Launch"] {
		t.Fatalf("k from Launch posts: %q, want the epic's row", names(ids, []string{sel.ID}))
	}
}

// Check 1 and 2: the overview, the list and a search for a child's word,
// at 80 and 140 columns; ids become names as wide. Golden reviewed.
func TestEpicViewsGolden(t *testing.T) {
	var out strings.Builder
	var ids map[string]string
	for _, w := range []int{80, 140} {
		for _, step := range []string{"overview", "list", "overview / Launch m"} {
			var m model
			m, ids = launchBoard(t)
			m.width, m.height = w, 30
			m.resize()
			view, query, _ := strings.Cut(step, " / ")
			m.setView(view)
			if view == "overview" {
				m = nextUp(m)
			}
			if query != "" {
				m = press(m, "/", query, "enter")
			}
			lines := strings.Split(screen(m), "\n")
			if len(lines) != 30 {
				t.Fatalf("%s at %d: %d lines", step, w, len(lines))
			}
			for _, l := range lines {
				if ansi.StringWidth(l) > w {
					t.Fatalf("%s at %d: %d wide: %q", step, w, ansi.StringWidth(l), l)
				}
			}
			text := strings.Join(lines, "\n")
			// Ids are random: each becomes a name as wide, so columns stay.
			names := map[string]string{"Alpha": "ALPHA0", "Launch": "LAUNCH", "Launch posts": "POSTS0", "Launch mail": "MAIL00", "Launch site": "SITE00", "Beta": "BETA00", "Ops": "OPS000", "Ops child": "OPSKID"}
			for title, id := range ids {
				text = strings.ReplaceAll(text, id, names[title])
			}
			out.WriteString("== " + step + " · " + strconv.Itoa(w) + "x30\n" + text + "\n")
		}
	}
	golden(t, "testdata/s7yrr1/epics.txt", "TestEpicViewsGolden", out.String())
}

// The epic's stand-in line is no stop for a search walk (crab's mutant
// on s7yrr1: walk without the stop test). Since 0r39a5 no heading is a
// stop, so k from the only match, under the stand-in, stays on it.
func TestSearchWalkSkipsStandInWhenGrouped(t *testing.T) {
	t.Parallel()
	m, ids := rocketBoard(t)
	m.width, m.height = 80, 40
	m.resize()
	m.setView("overview")
	m = press(m, "/", "pump", "enter")
	if sel, _ := m.selected(); sel.ID != ids["Fuel pump"] {
		t.Fatalf("selected %q, want Fuel pump", sel.ID)
	}
	m = press(m, "k")
	if sel, ok := m.selected(); !ok || sel.ID != ids["Fuel pump"] {
		t.Fatalf("k from the only match: %q %v, want Fuel pump (the epic's line is no stop)\n%s", sel.ID, ok, screen(m))
	}
}

// Check 5 (2xz3cp): an epic's line outside its children's section has its
// id in the id column and its title in the title column, no ↳; the
// children's marks sit under the first letter of that title.
func TestEpicLineIsInTheColumnsAndMarksHangFromItsTitle(t *testing.T) {
	t.Parallel()
	for _, w := range []int{80, 140} {
		m, ids := launchBoard(t)
		m.width, m.height = w, 40
		m.resize()
		m = nextUp(m)
		lines := strings.Split(screen(m), "\n")
		kid := lineOf(lines, ids["Ops child"])
		if kid < 1 {
			t.Fatalf("at %d no Ops child row:\n%s", w, screen(m))
		}
		head, child := []rune(lines[kid-1]), []rune(lines[kid])
		if strings.Contains(lines[kid-1], "↳") {
			t.Fatalf("at %d the epic line has a ↳: %q", w, lines[kid-1])
		}
		idAt := strings.Index(lines[kid-1], ids["Ops"])
		if idAt != rowHead {
			t.Fatalf("at %d the epic id starts at cell %d, want the id column %d: %q", w, idAt, rowHead, lines[kid-1])
		}
		mark := -1
		for i, r := range child {
			if r == '└' {
				mark = i
				break
			}
		}
		if mark != rowHead+idCell || mark+2 > len(head) || string(head[mark:mark+3]) != "Ops" {
			t.Fatalf("at %d the mark is at cell %d; the epic title must start there (id column %d + %d):\nhead:  %q\nchild: %q", w, mark, rowHead, idCell, lines[kid-1], lines[kid])
		}
	}
}

// Check 4 (2xz3cp): ↳ is not drawn anywhere in the TUI; trees use ├ └ │.
func TestNoReturnArrowInRenderCode(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for i, l := range strings.Split(string(b), "\n") {
			if strings.Contains(l, "↳") {
				t.Errorf("%s:%d draws or mentions ↳: use └ ├ │\nfix: replace it with └ (├ where more follow)", f, i+1)
			}
		}
	}
}
