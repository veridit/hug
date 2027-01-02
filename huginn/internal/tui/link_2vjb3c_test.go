package tui

import (
	"strings"
	"sync"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/veridit/hug/huginn/internal/task"
)

// titleLinkBoard is a board of tasks for the link step: Alpha is the one the
// palette links from, the others are found by their titles; one with the same
// words is closed.
func titleLinkBoard(t *testing.T, search func(string) ([]string, error)) (m model, ids map[string]string) {
	t.Helper()
	s := &task.Store{Root: t.TempDir()}
	ids = map[string]string{}
	for _, title := range []string{"Alpha task", "Tasks carry a cost estimate and a budget", "Cost estimate in the footer of hug tui", "Budget warning before a take is refused", "Closed cost estimate idea", "Unrelated", "Task show: a long task is a summary of its file", "Is this task a long one", "Prose that only mentions it"} {
		goal := "G"
		if title == "Prose that only mentions it" {
			goal = "a long task is explained here"
		}
		r, err := s.New(task.NewOptions{Title: title, Goal: goal, Acceptance: []string{"c"}})
		if err != nil {
			t.Fatal(err)
		}
		ids[title] = r.Task.ID
	}
	// Done needs every check ticked.
	if _, err := s.Take(ids["Closed cost estimate idea"], "erin"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CheckWith(ids["Closed cost estimate idea"], 1, "evidence"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Done(ids["Closed cost estimate idea"]); err != nil {
		t.Fatal(err)
	}
	m = newModel(s, Options{User: "tester", NoWatch: true, NoReload: true, Search: search})
	m.setView("list")
	m.width, m.height = 100, 40
	return m, ids
}

func titleLinkRows(m model, kind string) []string {
	var out []string
	for _, c := range m.completions() {
		out = append(out, strings.TrimPrefix(c.value, "link "+kind+" "))
	}
	return out
}

func openTitleLink(m model, ids map[string]string, typed string) model {
	m = press(m, "/", "Alpha task", "enter")
	m = press(m, "enter") // opens the selected task
	return press(m, ":", "link dependency "+typed)
}

// 2vjb3c check 1: a title word finds the task in the link step; the closed
// task with the same words is not offered.
func TestLinkFindsATaskByWordsOfItsTitle(t *testing.T) {
	t.Parallel()
	m, ids := titleLinkBoard(t, nil)
	m = openTitleLink(m, ids, "cost est")
	got := titleLinkRows(m, "dependency")
	want := []string{ids["Tasks carry a cost estimate and a budget"], ids["Cost estimate in the footer of hug tui"]}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("rows = %v, want %v (open tasks with the words, board order)", got, want)
	}
}

// 2vjb3c: the rows follow the board's own search: the index's ranking first.
func TestLinkTitleRowsFollowTheBoardsRanking(t *testing.T) {
	t.Parallel()
	var byPath func(string) string
	search := func(q string) ([]string, error) {
		if !strings.HasPrefix(q, "cost") {
			return nil, nil
		}
		return []string{byPath("Cost estimate in the footer of hug tui"), byPath("Tasks carry a cost estimate and a budget")}, nil
	}
	m, ids := titleLinkBoard(t, search)
	byPath = func(title string) string {
		for _, x := range m.all {
			if x.Title == title {
				return x.Path
			}
		}
		return ""
	}
	m = openTitleLink(m, ids, "cost est")
	got := titleLinkRows(m, "dependency")
	if len(got) < 2 || got[0] != ids["Cost estimate in the footer of hug tui"] || got[1] != ids["Tasks carry a cost estimate and a budget"] {
		t.Fatalf("rows = %v, want the ranked order", got)
	}
}

// 2vjb3c check 2: / in the id place is the board's search alone (no id rows);
// Enter on a hit fills its id and reaches the confirm line.
func TestSlashInTheLinkStepSearchesTitles(t *testing.T) {
	t.Parallel()
	m, ids := titleLinkBoard(t, nil)
	m0 := m
	m = openTitleLink(m, ids, "/budget")
	got := titleLinkRows(m, "dependency")
	want := []string{ids["Tasks carry a cost estimate and a budget"], ids["Budget warning before a take is refused"]}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("rows after / = %v, want %v", got, want)
	}
	// Enter does the same as on an id row (crab's ruling 1): the confirm line
	// names the whole id, and one more Enter runs it.
	hit := ids["Tasks carry a cost estimate and a budget"]
	byID := openTitleLink(m0, ids, hit[:4])
	bySearch := press(m, "enter")
	byID = press(byID, "enter")
	for name, v := range map[string]model{"search": bySearch, "id": byID} {
		if s := ansi.Strip(v.View()); !strings.Contains(s, "--add "+hit+"? Enter yes · Esc no") {
			t.Errorf("%s: no confirm line naming %s:\n%s", name, hit, s)
		}
	}
}

// 2vjb3c (crab's ruling 3): Esc in the search goes one level back with the id
// place empty; the line before it is kept.
func TestEscInTheLinkSearchEmptiesTheIdPlace(t *testing.T) {
	t.Parallel()
	m, ids := titleLinkBoard(t, nil)
	m = openTitleLink(m, ids, "/budget")
	m = press(m, "esc")
	if got := m.input.Value(); got != "link dependency " || m.prompt == "" {
		t.Fatalf("after Esc the line is %q (prompt %q), want %q", got, m.prompt, "link dependency ")
	}
}

// 2vjb3c check 4: the no-choices line says why.
func TestNoChoicesLineSaysWhyInTheLinkStep(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m, ids := titleLinkBoard(t, nil)
	closed := ids["Closed cost estimate idea"]
	m1 := openTitleLink(m, ids, closed)
	if s := ansi.Strip(m1.View()); !strings.Contains(s, closed+" (Closed cost") || !strings.Contains(s, " is done: only an open task can be linked") {
		t.Errorf("a closed task's id, with its title:\n%s", s)
	}
	// Narrow: the title is cut, never the id or the reason.
	m1.width = 95
	line := m1.noChoicesLine()
	if !strings.HasPrefix(line, closed+" (Clo") || !strings.Contains(line, "…) is done: only an open task can be linked. Esc goes up a level; ? shows help") {
		t.Errorf("at 95 columns: %q", line)
	}
	m2 := openTitleLink(m, ids, "xyz")
	if s := ansi.Strip(m2.View()); !strings.Contains(s, "no open task matches xyz") {
		t.Errorf("nothing matches:\n%s", s)
	}
	m3 := openTitleLink(m, ids, "/zebra")
	if s := ansi.Strip(m3.View()); !strings.Contains(s, "no open task matches zebra") {
		t.Errorf("/ finds nothing:\n%s", s)
	}
}

// 2vjb3c: words typed for a link reach the confirm line as they reach it for
// an id: Enter runs the marked row, not the letters typed.
func TestEnterAfterTitleWordsRunsTheMarkedRow(t *testing.T) {
	t.Parallel()
	m, ids := titleLinkBoard(t, nil)
	m = openTitleLink(m, ids, "cost est")
	m = press(m, "enter")
	hit := ids["Tasks carry a cost estimate and a budget"]
	if s := ansi.Strip(m.View()); !strings.Contains(s, "--add "+hit+"? Enter yes · Esc no") {
		t.Fatalf("no confirm line naming %s:\n%s", hit, s)
	}
}

// 2vjb3c (crab's amend 1): the index is asked once per changed text, however
// often the rows are built for a key and for a drawn frame.
func TestTheIndexIsAskedOncePerChangedText(t *testing.T) {
	t.Parallel()
	asked := map[string]int{}
	var mu sync.Mutex
	search := func(q string) ([]string, error) {
		mu.Lock()
		asked[q]++
		mu.Unlock()
		return nil, nil
	}
	m, ids := titleLinkBoard(t, search)
	m = openTitleLink(m, ids, "cost est")
	for i := 0; i < 5; i++ {
		_ = m.View()
		_ = m.completions()
	}
	if asked["cost est"] != 1 {
		t.Fatalf("the index was asked %d times for %q, want once (asked: %v)", asked["cost est"], "cost est", asked)
	}
	m = press(m, "x") // a changed text asks again
	if asked["cost estx"] != 1 {
		t.Fatalf("after one more letter: %v", asked)
	}
}

// The screens of the link step, as drawn at 100 columns: the palette part of
// the frame, ids made steady (testdata/link/title.txt).
func TestLinkStepScreensGolden(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m, ids := titleLinkBoard(t, nil)
	steady := map[string]string{}
	for i, title := range []string{"Alpha task", "Tasks carry a cost estimate and a budget", "Cost estimate in the footer of hug tui", "Budget warning before a take is refused", "Closed cost estimate idea", "Unrelated"} {
		steady[ids[title]] = strings.Repeat(string(rune('a'+i)), 6)
	}
	var b strings.Builder
	for _, c := range []struct{ name, typed string }{
		{"1. a title word", "cost est"},
		{"2. / searches the titles", "/budget"},
		{"3. / finds nothing", "/zebra"},
		{"4. the id of a closed task", ids["Closed cost estimate idea"]},
		{"5. nothing at all", "xyz"},
	} {
		lines := strings.Split(ansi.Strip(openTitleLink(m, ids, c.typed).View()), "\n")
		from := 0
		for i, l := range lines {
			if strings.HasPrefix(l, ": link") {
				from = i - 1
			}
		}
		text := strings.Join(lines[from:], "\n")
		for id, s := range steady {
			text = strings.ReplaceAll(text, id, s)
		}
		b.WriteString("== " + c.name + "\n" + text + "\n")
	}
	golden(t, "testdata/link/title.txt", "TestLinkStepScreensGolden", b.String())
}

// 2vjb3c (crab's amend 1): ids; then tasks whose title holds the typed text as
// it stands; then titles that hold all its words; then the search's own order.
// The same after /.
func TestTitleRowsOrderPhraseThenWordsThenSearch(t *testing.T) {
	t.Parallel()
	var all func() []task.Task
	search := func(q string) ([]string, error) {
		if !strings.HasPrefix(q, "a long") {
			return nil, nil
		}
		// The index ranks the text that only mentions the words first.
		var out []string
		for _, title := range []string{"Prose that only mentions it", "Is this task a long one", "Task show: a long task is a summary of its file"} {
			for _, x := range all() {
				if x.Title == title {
					out = append(out, x.Path)
				}
			}
		}
		return out, nil
	}
	m, ids := titleLinkBoard(t, search)
	all = func() []task.Task { return m.all }
	want := []string{ids["Task show: a long task is a summary of its file"], ids["Is this task a long one"], ids["Prose that only mentions it"]}
	for _, typed := range []string{"a long task is", "/a long task is"} {
		got := titleLinkRows(openTitleLink(m, ids, typed), "dependency")
		if strings.Join(got, " ") != strings.Join(want, " ") {
			t.Errorf("%q: rows = %v, want phrase title, all-words title, then the rest: %v", typed, got, want)
		}
	}
}

// 2vjb3c (crab's amend 2): the confirm line says it in the person's words,
// with the title of the task he picked; only the title is cut.
func TestConfirmLineSaysItInWords(t *testing.T) {
	t.Parallel()
	m, ids := titleLinkBoard(t, nil)
	alpha, pick := ids["Alpha task"], ids["Task show: a long task is a summary of its file"]
	title := "Task show: a long task is a summary of its file"
	for _, c := range []struct {
		kind, want string
		width      int
	}{
		{"needs", alpha + " needs " + pick + " (" + title + ")? Enter yes · Esc no", 120},
		{"needed-by", pick + " (" + title + ") needs " + alpha + "? Enter yes · Esc no", 120},
		{"parent", "put " + alpha + " in the epic " + pick + " (" + title + ")? Enter yes · Esc no", 120},
	} {
		v := m
		v.width = c.width
		v = press(v, "/", "Alpha task", "enter", "enter")
		v = press(v, ":", "link "+c.kind+" "+pick, "enter")
		if s := ansi.Strip(v.View()); !strings.Contains(s, "▶ "+c.want) {
			t.Errorf("link %s: the confirm line is not %q:\n%s", c.kind, c.want, s)
		}
		if c.kind == "needs" {
			v.width = 70
			if s := ansi.Strip(v.View()); !strings.Contains(s, alpha+" needs "+pick+" (Task show: a long") || !strings.Contains(s, "…)? Enter yes · Esc no") {
				t.Errorf("at 70 columns only the title is cut:\n%s", s)
			}
		}
	}
}
