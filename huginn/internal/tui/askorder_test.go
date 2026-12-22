package tui

import (
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/task"
)

// askedOrderBoard is askedBoard with a second question on aaaaaa: three
// open questions to jhf, aaaaaa#1, cccccc#1 and aaaaaa#2, plus eeeeee's
// design question that carries no number.
func askedOrderBoard(t *testing.T) model {
	t.Helper()
	m := askedBoard(t)
	if _, err := m.store.Ask("aaaaaa", task.Question{What: "and the second one on aaaaaa?", For: "jhf"}, "nautilus"); err != nil {
		t.Fatal(err)
	}
	m.refresh("")
	return m
}

func askedRowIDs(m model) string {
	var ids []string
	for _, i := range m.paneIndices(sectionAsked) {
		ids = append(ids, m.visible[i].ID)
	}
	return strings.Join(ids, " ")
}

// s789h7 check 1: the order the agent set is the order of the ASKED rows:
// a task row stands where its first shown question stands, and a task's
// own questions follow the order too (check 3).
func TestAskedRowsFollowTheAgentsOrder(t *testing.T) {
	m := askedOrderBoard(t)
	m.view = "overview"
	if got := askedRowIDs(m); got != "aaaaaa cccccc eeeeee" {
		t.Fatalf("oldest first before any order: %s", got)
	}
	if _, err := m.store.OrderQuestions("jhf", []task.QuestionRef{{ID: "cccccc", N: 1}, {ID: "aaaaaa", N: 2}, {ID: "aaaaaa", N: 1}}, false); err != nil {
		t.Fatal(err)
	}
	m.refresh("")
	if got := askedRowIDs(m); got != "cccccc aaaaaa eeeeee" {
		t.Errorf("ASKED rows after the order: %s, want cccccc aaaaaa eeeeee", got)
	}
	var ns []int
	var a task.Task
	for _, tk := range m.all {
		if tk.ID == "aaaaaa" {
			a = tk
		}
	}
	for _, q := range m.askedAll(a) {
		ns = append(ns, q.n)
	}
	if len(ns) != 2 || ns[0] != 2 || ns[1] != 1 {
		t.Errorf("aaaaaa's questions in the order %v, want [2 1]", ns)
	}
}

// s789h7 check 4: a new order while the person has a question open leaves
// their cursor on that question.
func TestNewOrderKeepsTheCursor(t *testing.T) {
	m := askedOrderBoard(t)
	m.width, m.height = 100, 30
	m.resize()
	m.setView("overview")
	m = openTask(t, m, "aaaaaa")
	if _, err := m.store.OrderQuestions("jhf", []task.QuestionRef{{ID: "cccccc", N: 1}, {ID: "aaaaaa", N: 2}, {ID: "aaaaaa", N: 1}}, false); err != nil {
		t.Fatal(err)
	}
	m.refresh("")
	if got := askedRowIDs(m); got != "cccccc aaaaaa eeeeee" {
		t.Fatalf("the order did not change the rows (%s), so the cursor test proves nothing", got)
	}
	if sel, ok := m.selected(); !ok || sel.ID != "aaaaaa" || !m.detail {
		t.Errorf("the cursor jumped to %s, want it on aaaaaa", sel.ID)
	}
}
