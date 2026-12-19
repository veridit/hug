package tui

import (
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/task"
)

// pyb4x1 check 6: the list view shows the plan numbered on top, under a
// PLAN heading, then the rest; the overview is unchanged.
func TestListViewShowsThePlanNumberedOnTop(t *testing.T) {
	t.Parallel()
	s := &task.Store{Root: t.TempDir()}
	ids := map[string]string{}
	for _, title := range []string{"Alpha", "Bravo", "Charlie", "Delta"} {
		r, err := s.New(task.NewOptions{Title: title, Goal: "g", Acceptance: []string{"a"}})
		if err != nil {
			t.Fatal(err)
		}
		ids[title] = r.Task.ID
	}
	for _, title := range []string{"Delta", "Bravo"} {
		if _, err := s.Tag(ids[title], task.PlanTag); err != nil {
			t.Fatal(err)
		}
	}
	// Plan order is rank order: Bravo is 1, Delta 2, though Alpha ranks above both.
	m := newModel(s, Options{User: "tester"})
	m.width, m.height = 100, 24
	m.resize()
	m.setView("list")
	view := screen(m)
	at := func(x string) int { return strings.Index(view, x) }
	if !(at("PLAN  [2]") >= 0 && at("PLAN  [2]") < at("1. ") && at("1. ") < at("Bravo") && at("Bravo") < at("2. ") && at("2. ") < at("Delta") && at("Delta") < at("Alpha") && at("Alpha") < at("Charlie")) {
		t.Fatalf("list view:\n%s", view)
	}
	m.setView("overview")
	if out := screen(m); strings.Contains(out, "PLAN  [") {
		t.Fatalf("overview has a PLAN heading:\n%s", out)
	}
}
