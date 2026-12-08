package tui

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/veridit/hug/huginn/internal/task"
)

// walkBoard: every title but Rocket's holds "zz". Rocket is a todo epic
// of Fuel zz; Doc one zz and Doc two zz share the tag docs. A search for
// zz shows, top to bottom: Alpha zz, Rocket's line (the epic does not
// match), Fuel zz, the #docs heading, Doc one zz, Doc two zz.
func walkBoard(t *testing.T) (model, map[string]string) {
	t.Helper()
	s := &task.Store{Root: t.TempDir()}
	if err := os.WriteFile(filepath.Join(s.Root, task.ConfigName), []byte("tags = [\"docs\"]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ids := map[string]string{}
	for _, c := range []struct {
		title string
		tags  []string
	}{
		{"Alpha zz", nil},
		{"Rocket", nil},
		{"Fuel zz", nil},
		{"Doc one zz", []string{"docs"}},
		{"Doc two zz", []string{"docs"}},
	} {
		r, err := s.New(task.NewOptions{Title: c.title, Goal: "G", Acceptance: []string{"C"}, Labels: c.tags})
		if err != nil {
			t.Fatal(err)
		}
		ids[c.title] = r.Task.ID
	}
	if _, err := s.Set(ids["Fuel zz"], "parent", ids["Rocket"]); err != nil {
		t.Fatal(err)
	}
	m := newModel(s, Options{User: "tester"})
	m.width, m.height = 140, 40
	m.resize()
	return m, ids
}

// kefy0g: with a search shown, j/k and n walk match to match across an
// epic's line and a tag heading, in the overview and the board; inside a
// task n and p do the same. The cursor never lands on either line (s7yrr1,
// 0r39a5: no heading is a stop). Killed: walk without m.stop
// (search.go:241), and stop true for a tag heading (group.go:259).
func TestSearchWalkNeverStopsOnEpicLineOrTagHeading(t *testing.T) {
	t.Parallel()
	down := []string{"Alpha zz", "Fuel zz", "Doc one zz", "Doc two zz"}
	for _, view := range []string{"overview", "board"} {
		m, ids := walkBoard(t)
		m.setView(view)
		m = press(m, "/", "zz", "enter")
		pane := m.pane
		rows := m.paneRows(pane)
		heads := 0
		for _, r := range rows {
			if isHead(r) {
				heads++
			}
		}
		want := []int{m.visibleIndex(ids["Alpha zz"]), headRow(0), m.visibleIndex(ids["Fuel zz"]), headRow(1), m.visibleIndex(ids["Doc one zz"]), m.visibleIndex(ids["Doc two zz"])}
		if !slices.Equal(rows, want) || heads != 2 || m.grouped(pane).heads[0].epic == "" || m.grouped(pane).heads[1].tag != "docs" {
			t.Fatalf("%s: the rows are not Alpha, the epic's line, Fuel, #docs, Doc one, Doc two: %v\n%s", view, rows, screen(m))
		}
		at := func(m model, step, title string) {
			t.Helper()
			sel, ok := m.selected()
			if m.pane != pane || isHead(m.cursor) || !ok || sel.ID != ids[title] {
				t.Fatalf("%s: %s: pane %d cursor %d selected %q (%v), want %s, a match, never a heading\n%s", view, step, m.pane, m.cursor, names(ids, []string{sel.ID}), ok, title, screen(m))
			}
		}
		at(m, "the search", "Alpha zz")
		// Down with j and n in turn, up with k: each step is the next match.
		for i, key := range []string{"j", "n", "j"} {
			m = press(m, key)
			at(m, key+" from "+down[i], down[i+1])
		}
		for i := len(down) - 1; i > 0; i-- {
			m = press(m, "k")
			at(m, "k from "+down[i], down[i-1])
		}
		// Inside a task n and p step the matches too, no heading between.
		m = press(m, "enter")
		if !m.detail {
			t.Fatalf("%s: Enter on Alpha zz did not open it", view)
		}
		for i, key := range []string{"n", "n", "n"} {
			m = press(m, key)
			at(m, key+" inside "+down[i], down[i+1])
		}
		for i := len(down) - 1; i > 0; i-- {
			m = press(m, "p")
			at(m, "p inside "+down[i], down[i-1])
		}
	}
}

// visibleIndex is the index in m.visible of the task id.
func (m model) visibleIndex(id string) int {
	for i, t := range m.visible {
		if t.ID == id {
			return i
		}
	}
	return -1
}
