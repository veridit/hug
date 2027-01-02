package tui

import (
	"slices"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/task"
)

// linkBoard (e8x1vv): Alpha is the subject; Epic is a parent-less task
// with a child Kid; Needs depends on Alpha; Alpha depends on Base.
func linkBoard(t *testing.T) (model, map[string]string) {
	t.Helper()
	s := &task.Store{Root: t.TempDir()}
	ids := map[string]string{}
	for _, title := range []string{"Alpha", "Epic", "Kid", "Base", "Needs", "Free", "Gone"} {
		r, err := s.New(task.NewOptions{Title: title, Goal: "Goal of " + title, Acceptance: []string{"a check of " + title}})
		if err != nil {
			t.Fatal(err)
		}
		ids[title] = r.Task.ID
	}
	if _, err := s.Drop(ids["Gone"], "not needed"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Set(ids["Kid"], "parent", ids["Epic"]); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddDependencies(ids["Alpha"], []string{ids["Base"]}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddDependencies(ids["Needs"], []string{ids["Alpha"]}); err != nil {
		t.Fatal(err)
	}
	m := newModel(s, Options{User: "tester"})
	m.width, m.height = 80, 24
	m.resize()
	m.setView("list")
	return openID(t, m, ids["Alpha"]), ids
}

func rowValues(m model, line string) []string {
	var out []string
	for _, c := range m.contextCompletions(line) {
		out = append(out, c.value)
	}
	return out
}

// check 1: link offers the three rows, in words.
func TestLinkOffersThreeRows(t *testing.T) {
	t.Parallel()
	m, _ := linkBoard(t)
	m = press(m, ":", "link ")
	scr := screenOf(m)
	for _, want := range []string{"as child of (parent)", "as a task it needs", "as a task that needs it"} {
		if !strings.Contains(scr, want) {
			t.Errorf("link lacks the row %q:\n%s", want, scr)
		}
	}
}

// link parent offers only ids that can be a parent (no parent of their
// own, not itself); an epic's own task has none to offer.
func TestLinkParentOffersOnlyPossibleParents(t *testing.T) {
	t.Parallel()
	m, ids := linkBoard(t)
	got := rowValues(m, "link parent ")
	for _, name := range []string{"Epic", "Base", "Needs", "Free"} {
		if !slices.Contains(got, "link parent "+ids[name]) {
			t.Errorf("link parent does not offer %s: %v", name, got)
		}
	}
	for _, name := range []string{"Kid", "Alpha"} {
		if slices.Contains(got, "link parent "+ids[name]) {
			t.Errorf("link parent offers %s, which cannot be a parent: %v", name, got)
		}
	}
	// Epic has a child: it cannot get a parent.
	e := openID(t, m, ids["Epic"])
	if rows := rowValues(e, "link "); slices.Contains(rows, "link parent ") {
		t.Errorf("an epic is offered link parent: %v", rows)
	}
	if rows := rowValues(e, "link parent "); len(rows) != 0 {
		t.Errorf("an epic is offered parents: %v", rows)
	}
}

func TestLinkRunsTheExistingCommands(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		line string
		want func(ids map[string]string) []string
	}{
		{"link parent ", func(i map[string]string) []string { return []string{"set", i["Alpha"], "--parent", i["Epic"]} }},
		{"link dependency ", func(i map[string]string) []string { return []string{"dep", i["Alpha"], "--add", i["Free"]} }},
		{"link dependent ", func(i map[string]string) []string { return []string{"dep", i["Free"], "--add", i["Alpha"]} }},
	} {
		m, ids := linkBoard(t)
		id := ids["Free"]
		if strings.HasPrefix(c.line, "link parent") {
			id = ids["Epic"]
		}
		line := c.line + id
		if !m.contextReady(line) {
			t.Fatalf("%q is not ready", line)
		}
		m.runContext(line)
		if m.confirm != runKey || !slices.Equal(m.pendingArgs, c.want(ids)) {
			t.Errorf("%q asks %q %v, want %v", line, m.confirm, m.pendingArgs, c.want(ids))
		}
	}
}

// link dependency leaves out what it already depends on; dependent what
// already depends on it.
func TestLinkLeavesOutExistingLinks(t *testing.T) {
	t.Parallel()
	m, ids := linkBoard(t)
	if got := rowValues(m, "link dependency "); slices.Contains(got, "link dependency "+ids["Base"]) || !slices.Contains(got, "link dependency "+ids["Free"]) {
		t.Errorf("link dependency: %v", got)
	}
	if got := rowValues(m, "link dependent "); slices.Contains(got, "link dependent "+ids["Needs"]) || !slices.Contains(got, "link dependent "+ids["Free"]) {
		t.Errorf("link dependent: %v", got)
	}
}

// check 1: unlink lists the parent and the dependencies, and runs the
// removing command.
func TestUnlinkListsTheLinks(t *testing.T) {
	t.Parallel()
	m, ids := linkBoard(t)
	if _, err := m.store.Set(ids["Alpha"], "parent", ids["Epic"]); err != nil {
		t.Fatal(err)
	}
	m.refresh(m.detailPath)
	want := []string{"unlink parent " + ids["Epic"], "unlink needs " + ids["Base"], "unlink needed-by " + ids["Needs"]}
	if got := rowValues(m, "unlink "); !slices.Equal(got, want) {
		t.Fatalf("unlink rows %v, want %v", got, want)
	}
	for i, args := range [][]string{
		{"set", ids["Alpha"], "--parent", "none"},
		{"dep", ids["Alpha"], "--remove", ids["Base"]},
		{"dep", ids["Needs"], "--remove", ids["Alpha"]},
	} {
		mm := m
		mm.runContext(want[i])
		if mm.confirm != runKey || !slices.Equal(mm.pendingArgs, args) {
			t.Errorf("%q asks %v, want %v", want[i], mm.pendingArgs, args)
		}
	}
	// A task with no links is not offered unlink.
	f := openID(t, m, ids["Free"])
	if rows := rowValues(f, "unl"); len(rows) != 0 {
		t.Errorf("a task without links is offered %v", rows)
	}
}

// a dropped task is not offered as a target.
func TestLinkLeavesOutClosedTasks(t *testing.T) {
	t.Parallel()
	m, ids := linkBoard(t)
	for _, kind := range []string{"parent", "dependency", "dependent"} {
		if got := rowValues(m, "link "+kind+" "); slices.Contains(got, "link "+kind+" "+ids["Gone"]) {
			t.Errorf("link %s offers the dropped task: %v", kind, got)
		}
	}
}
