package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/veridit/hug/huginn/internal/task"
)

// groupBoard is a board with an epic, two tags shared by two rows each
// (kx2ndm's groups, tags since 0r39a5) and a plain task:
//
//	Launch (epic, no tag)
//	Launch posts, Launch mail (tag later, children of Launch)
//	Ops one, Ops two (tag ops)
//	Plain
func groupBoard(t *testing.T) (model, map[string]string) {
	t.Helper()
	s := &task.Store{Root: t.TempDir()}
	ids := map[string]string{}
	mk := func(title, tag string) {
		var tags []string
		if tag != "" {
			tags = []string{tag}
		}
		r, err := s.New(task.NewOptions{Title: title, Goal: "g", Acceptance: []string{"a"}, Labels: tags})
		if err != nil {
			t.Fatal(err)
		}
		ids[title] = r.Task.ID
	}
	mk("Launch", "")
	mk("Launch posts", "later")
	mk("Ops one", "ops")
	mk("Launch mail", "later")
	mk("Ops two", "ops")
	mk("Plain", "")
	for _, c := range []string{"Launch posts", "Launch mail"} {
		if _, err := s.Set(ids[c], "parent", ids["Launch"]); err != nil {
			t.Fatal(err)
		}
	}
	m := newModel(s, Options{User: "tester"})
	m.width, m.height = 80, 24
	m.resize()
	m.setView("list")
	m.move(0, true)
	return m, ids
}

// kx2ndm check 1, as 0r39a5 has it: rows sharing a tag sit under it, the
// epic's children under the epic and their shared tag a level down; a
// row under a heading leaves out the tag the heading names. The overview
// footer says what ↳ means. (The group cell is gone: groups are tags.)
func TestRowsShowTagHeadingsAndEpic(t *testing.T) {
	t.Parallel()
	m, ids := groupBoard(t)
	for _, view := range []string{"overview", "list"} {
		for _, w := range []int{80, 140} {
			m.width, m.height = w, 30
			m.resize()
			m.setView(view)
			s := screen(m)
			if n := len(strings.Split(s, "\n")); n != 30 {
				t.Fatalf("%s at %d: %d lines", view, w, n)
			}
			for _, want := range []string{"└ #later  [2]", "  ├ Launch posts", "  └ Launch mail", "#ops  [2]", "├ Ops one", "└ Ops two"} {
				if !strings.Contains(s, want) {
					t.Fatalf("%s at %d lacks %q:\n%s", view, w, want, s)
				}
			}
			if strings.Contains(s, "later · ") || strings.Contains(s, "ops · ") {
				t.Fatalf("%s at %d: a row repeats its heading's tag:\n%s", view, w, s)
			}
			for _, line := range strings.Split(s, "\n") {
				if strings.Contains(line, ids["Plain"]) && (strings.Contains(line, "↳") || strings.Contains(line, "├") || strings.Contains(line, "└")) {
					t.Fatalf("%s at %d: a task with no tag or epic is nested: %q", view, w, line)
				}
			}
			if view == "overview" && !strings.Contains(s, "! lint finding · ↳ epic") {
				t.Fatalf("overview at %d: no legend for ↳ in the footer:\n%s", w, s)
			}
		}
	}
}

// kx2ndm check 3, as 0r39a5 has it: no heading is a stop or folds. j/k
// go from task to task past the headings; Space marks the task under the
// cursor (rxr4z8); a reload keeps the task selected.
func TestHeadingsAreNoStops(t *testing.T) {
	t.Parallel()
	m, ids := groupBoard(t)
	var order []string
	for range 6 {
		sel, ok := m.selected()
		if !ok {
			t.Fatalf("no task selected after %v:\n%s", order, screen(m))
		}
		order = append(order, sel.Title)
		m = press(m, "j")
	}
	if got := strings.Join(order, ", "); got != "Launch, Launch posts, Launch mail, Ops one, Ops two, Plain" {
		t.Fatalf("j walks %s", got)
	}
	m = selectRow(t, m, ids["Ops one"])
	m = press(m, " ")
	if len(m.marks) != 1 || m.confirm != "" {
		t.Fatalf("Space on a row: marks %v confirm %q", m.marks, m.confirm)
	}
	m = press(m, "esc")
	before, _ := m.selected()
	m.applyKeeping(loadSnapshot(m.store, &loadCounter{}, &closeLog{}, nil))
	if sel, _ := m.selected(); sel.ID != before.ID || before.ID == "" {
		t.Fatalf("reload lost the task: %q, was %q", sel.Title, before.Title)
	}
}

// kx2ndm check 5, as 0r39a5 has it: at 80 and 140 columns the list, the
// overview and the board keep their height and no line runs wider than
// the terminal; golden reviewed.
func TestGroupedViewsFitAndGolden(t *testing.T) {
	t.Parallel()
	m, ids := groupBoard(t)
	var out strings.Builder
	for _, view := range []string{"list", "overview", "board"} {
		for _, w := range []int{80, 140} {
			mm := m
			mm.width, mm.height = w, 24
			mm.resize()
			mm.setView(view)
			mm.move(0, true)
			lines := strings.Split(screen(mm), "\n")
			if len(lines) != 24 {
				t.Fatalf("%s at %d: %d lines", view, w, len(lines))
			}
			for _, l := range lines {
				if ansi.StringWidth(l) > w {
					t.Fatalf("%s at %d: %d wide: %q", view, w, ansi.StringWidth(l), l)
				}
			}
			fmt.Fprintf(&out, "== %s · %dx24\n%s\n", view, w, strings.Join(lines, "\n"))
		}
	}
	// Ids are random: each becomes a name as wide, so columns stay.
	text := out.String()
	names := map[string]string{"Launch": "LAUNCH", "Launch posts": "POSTS0", "Launch mail": "MAIL00", "Ops one": "OPS001", "Ops two": "OPS002", "Plain": "PLAIN0"}
	for title, id := range ids {
		text = strings.ReplaceAll(text, id, names[title])
	}
	golden(t, "testdata/group/views.txt", "TestGroupedViewsFitAndGolden", text)
}
