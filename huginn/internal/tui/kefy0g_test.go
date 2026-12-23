package tui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/id"
	"github.com/veridit/hug/huginn/internal/task"
)

// walkWord is what the walk searches for. The search matches ids too
// (textMatches), so a word an id can hold makes Rocket a match whenever
// its random id holds it (979dpp: 5 in 1024 fixtures).
const walkWord = "uu"

// 979dpp: the walk's word can never be in a task id: some letter of it is
// not in id.Alphabet.
func TestWalkWordNeverInAnID(t *testing.T) {
	if strings.Trim(walkWord, id.Alphabet) == "" {
		t.Fatalf("the search word %q is made of id letters (%s): a task whose random id holds it matches the search, so the walk's rows depend on chance", walkWord, id.Alphabet)
	}
}

// walkBoard: every title but Rocket's holds walkWord. Rocket is a todo epic
// of Fuel; Doc one and Doc two share the tag docs. A search for walkWord
// shows, top to bottom: Alpha, Rocket's line (the epic does not match),
// Fuel, the #docs heading, Doc one, Doc two.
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
		{"Alpha " + walkWord, nil},
		{"Rocket", nil},
		{"Fuel " + walkWord, nil},
		{"Doc one " + walkWord, []string{"docs"}},
		{"Doc two " + walkWord, []string{"docs"}},
	} {
		r, err := s.New(task.NewOptions{Title: c.title, Goal: "G", Acceptance: []string{"C"}, Labels: c.tags})
		if err != nil {
			t.Fatal(err)
		}
		ids[c.title] = r.Task.ID
	}
	if _, err := s.Set(ids["Fuel "+walkWord], "parent", ids["Rocket"]); err != nil {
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
	down := []string{"Alpha " + walkWord, "Fuel " + walkWord, "Doc one " + walkWord, "Doc two " + walkWord}
	for _, view := range []string{"overview", "board"} {
		m, ids := walkBoard(t)
		m.setView(view)
		m = press(m, "/", walkWord, "enter")
		pane := m.pane
		rows := m.paneRows(pane)
		heads := 0
		for _, r := range rows {
			if isHead(r) {
				heads++
			}
		}
		want := []int{m.visibleIndex(ids["Alpha "+walkWord]), headRow(0), m.visibleIndex(ids["Fuel "+walkWord]), headRow(1), m.visibleIndex(ids["Doc one "+walkWord]), m.visibleIndex(ids["Doc two "+walkWord])}
		if !slices.Equal(rows, want) || heads != 2 || m.grouped(pane).heads[0].epic == "" || !slices.Equal(m.grouped(pane).heads[1].tags, []string{"docs"}) {
			t.Fatalf("%s: the rows are not Alpha, the epic's line, Fuel, #docs, Doc one, Doc two: %v\n%s", view, rows, screen(m))
		}
		at := func(m model, step, title string) {
			t.Helper()
			sel, ok := m.selected()
			if m.pane != pane || isHead(m.cursor) || !ok || sel.ID != ids[title] {
				t.Fatalf("%s: %s: pane %d cursor %d selected %q (%v), want %s, a match, never a heading\n%s", view, step, m.pane, m.cursor, names(ids, []string{sel.ID}), ok, title, screen(m))
			}
		}
		at(m, "the search", "Alpha "+walkWord)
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
			t.Fatalf("%s: Enter on Alpha did not open it", view)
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
