package tui

import (
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/task"
)

// moveBoard makes tasks in rank order from titles; "epic:" titles get the
// next task as a child, "done:" and "dropped:" titles are closed. Commits are
// counted.
func moveBoard(t *testing.T, titles ...string) (model, map[string]string, *int) {
	t.Helper()
	s := &task.Store{Root: t.TempDir()}
	ids := map[string]string{}
	var epic string
	for _, title := range titles {
		r, err := s.New(task.NewOptions{Title: title, Goal: "G", Acceptance: []string{"C"}})
		if err != nil {
			t.Fatal(err)
		}
		id := r.Task.ID
		ids[title] = id
		if epic != "" {
			if _, err := s.Set(id, "parent", epic); err != nil {
				t.Fatal(err)
			}
			epic = ""
		}
		switch {
		case strings.HasPrefix(title, "epic:"):
			epic = id
		case strings.HasPrefix(title, "done:"):
			if _, err := s.Check(id, 1); err != nil {
				t.Fatal(err)
			}
			if _, err := s.Take(id, "tester"); err != nil { // take before done (6ephqk)
				t.Fatal(err)
			}
			if _, err := s.Done(id); err != nil {
				t.Fatal(err)
			}
		case strings.HasPrefix(title, "dropped:"):
			if _, err := s.Drop(id, "test reason"); err != nil {
				t.Fatal(err)
			}
		}
	}
	commits := 0
	m := newModel(s, Options{User: "tester", Commit: func(string) error { commits++; return nil }})
	m.width, m.height = 140, 40
	m.resize()
	return m, ids, &commits
}

// shown is the ids of the rows in the current section, top to bottom.
func shown(m model) []string {
	var out []string
	for _, i := range m.indices() {
		out = append(out, m.visible[i].ID)
	}
	return out
}

func selectRow(t *testing.T, m model, id string) model {
	t.Helper()
	for _, i := range m.indices() {
		if m.visible[i].ID == id {
			m.cursor = i
			return m
		}
	}
	t.Fatalf("%s not shown: %v", id, shown(m))
	return m
}

func nextUp(m model) model {
	m.setView("overview")
	m.pane = sectionNext
	m.clamp()
	return m
}

// screenOrder is the order in which ids appear on screen.
func screenOrder(m model, ids ...string) []string {
	view := m.View()
	type at struct {
		id  string
		pos int
	}
	var found []at
	for _, id := range ids {
		if p := strings.Index(view, id); p >= 0 {
			found = append(found, at{id, p})
		}
	}
	for i := range found {
		for j := i + 1; j < len(found); j++ {
			if found[j].pos < found[i].pos {
				found[i], found[j] = found[j], found[i]
			}
		}
	}
	var out []string
	for _, f := range found {
		out = append(out, f.id)
	}
	return out
}

// Check 1 and 3 (ksv323; e3sevr: J/K page, moving is m): in NEXT UP, a
// grab one row down moves a row past the row shown below it, with no
// confirm, and the result names both tasks. Since s7yrr1 (Jørgen
// 2026-12-02, reverses 'NEXT UP never shows an epic') the epic is a row
// there with its child Xray under it, and a task moves past the epic's
// block whole: below its last row, never into it.
func TestMoveJPastEpicBlockInNextUp(t *testing.T) {
	t.Parallel()
	m, ids, commits := moveBoard(t, "Alpha", "epic: Gem", "Xray", "Child")
	a, x, c, gem := ids["Alpha"], ids["Xray"], ids["Child"], ids["epic: Gem"]
	m = nextUp(m)
	if got := strings.Join(shown(m), " "); got != a+" "+gem+" "+x+" "+c {
		t.Fatalf("NEXT UP before: %s (the epic %s heads Xray)", got, gem)
	}
	m = selectRow(t, m, a)
	m = press(m, "m", "j", "enter")
	if m.confirm != "" {
		t.Fatal("m j Enter asked:", m.confirmLine())
	}
	if got := strings.Join(shown(m), " "); got != gem+" "+x+" "+a+" "+c {
		t.Fatalf("NEXT UP after J: %s", got)
	}
	if got := strings.Join(screenOrder(m, a, gem, x, c), " "); got != gem+" "+x+" "+a+" "+c {
		t.Fatalf("screen after J: %s\n%s", got, m.View())
	}
	if want := "moved " + a + " below " + x + ", row 3 of 4 in NEXT UP"; m.message != want || *commits != 1 {
		t.Fatalf("message %q (want %q), commits %d", m.message, want, *commits)
	}
	if sel, _ := m.selected(); sel.ID != a {
		t.Fatal("selection did not follow the moved task", sel.ID)
	}
	// Only Alpha moved: the full order is the order shown.
	var full []string
	for _, v := range m.all {
		full = append(full, v.ID)
	}
	if got := strings.Join(full, " "); got != gem+" "+x+" "+a+" "+c {
		t.Fatalf("full order: %s", got)
	}
}

// Check 2: a grab up moves past the row shown above; at the first or last
// row shown, nothing is asked and no commit is made.
func TestMoveKAndEdges(t *testing.T) {
	t.Parallel()
	m, ids, commits := moveBoard(t, "Alpha", "epic: Gem", "Xray", "Child")
	a, x, c := ids["Alpha"], ids["Xray"], ids["Child"]
	m = selectRow(t, nextUp(m), c)
	m = press(m, "m", "k", "enter")
	if m.confirm != "" {
		t.Fatal("m k Enter asked:", m.confirmLine())
	}
	// Up past the epic Gem's block (Gem, Xray) whole (s7yrr1).
	gem := ids["epic: Gem"]
	if got := strings.Join(shown(m), " "); got != a+" "+c+" "+gem+" "+x || *commits != 1 {
		t.Fatalf("after K: %s, commits %d", got, *commits)
	}
	if want := "moved " + c + " above " + gem + ", row 2 of 4 in NEXT UP"; m.message != want {
		t.Fatal(m.message)
	}
	m = selectRow(t, m, a)
	m = press(m, "m", "k", "enter")
	if m.confirm != "" || m.message != "dropped where it was; nothing changed" {
		t.Fatalf("first row: confirm %q message %q", m.confirm, m.message)
	}
	m = selectRow(t, m, x)
	m = press(m, "m", "j", "enter")
	if m.confirm != "" || m.message != "dropped where it was; nothing changed" {
		t.Fatalf("last row: confirm %q message %q", m.confirm, m.message)
	}
	if *commits != 1 {
		t.Fatal("an edge press made a commit", *commits)
	}
}

// Check 4: with a filter, a grab moves relative to the rows the filter shows.
func TestMoveRelativeToFilteredRows(t *testing.T) {
	t.Parallel()
	m, ids, commits := moveBoard(t, "Alpha one", "Beta", "Gamma", "Alpha two", "Delta")
	a1, a2 := ids["Alpha one"], ids["Alpha two"]
	m.setView("list")
	m = press(m, "/", "Alpha", "tab")
	if got := strings.Join(shown(m), " "); got != a1+" "+a2 {
		t.Fatalf("filtered: %s", got)
	}
	m = selectRow(t, m, a1)
	m = press(m, "m", "j", "enter")
	if want := "moved " + a1 + " below " + a2 + ", row 2 of 2 in the list (filtered)"; m.message != want {
		t.Fatalf("message %q, want %q", m.message, want)
	}
	if got := strings.Join(shown(m), " "); got != a2+" "+a1 || *commits != 1 {
		t.Fatalf("filtered after J: %s, commits %d", got, *commits)
	}
	var full []string
	for _, v := range m.all {
		full = append(full, v.Title)
	}
	if got := strings.Join(full, ", "); got != "Beta, Gamma, Alpha two, Alpha one, Delta" {
		t.Fatal("full order", got)
	}
	m = press(m, "m", "j", "enter")
	if m.confirm != "" || m.message != "dropped where it was; nothing changed" {
		t.Fatal(m.message)
	}
}

// Check 5, Jørgen's case: closed tasks and an epic ranked between the rows
// of NEXT UP. Before ksv323, each J moved past the next task in the full
// order, shown or not: three presses made commits that changed nothing on
// screen. Now every commit changes the order shown, and a press that cannot
// move says so and commits nothing.
func TestMoveThreePressesEachVisible(t *testing.T) {
	t.Parallel()
	m, ids, commits := moveBoard(t, "Alpha", "epic: Gem", "Gem child", "done: Old", "dropped: Gone", "Xray", "Yoke")
	a, x, y, g, gem := ids["Alpha"], ids["Xray"], ids["Yoke"], ids["Gem child"], ids["epic: Gem"]
	m = selectRow(t, nextUp(m), a)
	// The epic heads its child (s7yrr1): the first press moves past both.
	want := [][]string{{gem, g, a, x, y}, {gem, g, x, a, y}, {gem, g, x, y, a}}
	before := strings.Join(shown(m), " ")
	if before != a+" "+gem+" "+g+" "+x+" "+y {
		t.Fatalf("before: %s", before)
	}
	for press3 := 0; press3 < 3; press3++ {
		m = press(m, "m", "j", "enter")
		after := strings.Join(shown(m), " ")
		if after == before || after != strings.Join(want[press3], " ") || *commits != press3+1 {
			t.Fatalf("press %d: %s -> %s, commits %d", press3+1, before, after, *commits)
		}
		if got := strings.Join(screenOrder(m, want[press3]...), " "); got != after {
			t.Fatalf("press %d: screen shows %s", press3+1, got)
		}
		before = after
	}
	m = press(m, "m", "j", "enter")
	if m.confirm != "" || *commits != 3 || m.message != "dropped where it was; nothing changed" {
		t.Fatalf("fourth press: %q, commits %d", m.message, *commits)
	}
}
