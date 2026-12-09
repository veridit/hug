package task

import (
	"strings"
	"testing"
	"time"
)

// fxd9xd test gaps (crab's mutants, 2026-12-09): each test below pins one
// rule of StaleTasks / WorkTouched that the first suite let go.

// A person's own take (model human) is never stale, however long it sits;
// the same person's name with an agent's model is (the exemption is the
// model, not the name).
func TestStaleNeverAPersonsOwnTake(t *testing.T) {
	start := time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)
	s, later := staleStore(t, start)
	mine := newTaskIn(t, s, "Jørgen's", "c")
	agent := newTaskIn(t, s, "An agent's", "c")
	if _, err := s.TakeAt(mine, "jhf", "human", Place{}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.TakeAt(agent, "kestrel", "claude-opus-5-5", Place{}); err != nil {
		t.Fatal(err)
	}
	later(5 * 24 * time.Hour)
	if got := staleByID(t, s, "jhf", map[string]time.Time{}); len(got) != 0 {
		t.Errorf("a person's own take is stale after 5 days: %+v", got)
	}
	if got := staleByID(t, s, "kestrel", map[string]time.Time{}); len(got) != 1 {
		t.Errorf("an agent's take untouched 5 days: %d stale, want 1", len(got))
	}
}

// A doing task in review is the reviewer's to move, not stale for its
// holder; given back to active it is.
func TestStaleNotWhileInReview(t *testing.T) {
	start := time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)
	s, later := staleStore(t, start)
	id := newTaskIn(t, s, "Reviewed", "c")
	mustOK(t)(s.Take(id, "crab"))
	mustOK(t)(s.Review(id, "wyvern", ""))
	later(3 * 24 * time.Hour)
	if x, ok := staleByID(t, s, "crab", map[string]time.Time{})[id]; ok {
		t.Errorf("a task in review (review_by wyvern) is stale: %+v", x)
	}
}

// An epic is skipped while a todo child got a touch within StaleAfter (its
// holder's note on it), even though no child is doing.
func TestStaleEpicBusyByATodoChildsTouch(t *testing.T) {
	start := time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)
	s, later := staleStore(t, start)
	epic := newTaskIn(t, s, "Epic", "c")
	kid := newTaskIn(t, s, "Todo child", "c")
	mustOK(t)(s.Set(kid, "parent", epic))
	mustOK(t)(s.Take(epic, "crab"))
	later(2 * 24 * time.Hour)
	if x, ok := staleByID(t, s, "crab", map[string]time.Time{kid: Now().Add(-time.Hour)})[epic]; ok {
		t.Errorf("epic whose todo child was noted an hour ago is stale: %+v", x)
	}
	if _, ok := staleByID(t, s, "crab", map[string]time.Time{})[epic]; !ok {
		t.Errorf("epic with an untouched todo child is not stale")
	}
}

// An epic is skipped while a doing child was taken within StaleAfter:
// doing_since alone, no touch of it in last.
func TestStaleEpicBusyByAChildTakenToday(t *testing.T) {
	start := time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)
	s, later := staleStore(t, start)
	epic := newTaskIn(t, s, "Epic", "c")
	kid := newTaskIn(t, s, "Child", "c")
	mustOK(t)(s.Set(kid, "parent", epic))
	mustOK(t)(s.Take(epic, "crab"))
	later(2 * 24 * time.Hour)
	mustOK(t)(s.TakeWith(kid, epic, "crab"))
	later(2*24*time.Hour + time.Hour)
	if x, ok := staleByID(t, s, "crab", map[string]time.Time{})[epic]; ok {
		t.Errorf("epic whose child was taken an hour ago is stale: %+v", x)
	}
}

// Every check ticked is not "every check holds" while hug task done would
// not go through: an open child or an open dependency.
func TestStaleFinishedNeedsChildrenAndDependencies(t *testing.T) {
	start := time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)
	s, later := staleStore(t, start)
	epic := newTaskIn(t, s, "Epic", "c")
	kid := newTaskIn(t, s, "Open child", "c")
	dep := newTaskIn(t, s, "Depends", "c")
	blocker := newTaskIn(t, s, "Blocker", "c")
	mustOK(t)(s.Set(kid, "parent", epic))
	mustOK(t)(changeDeps(s, dep, blocker))
	mustOK(t)(s.Take(epic, "crab"))
	mustOK(t)(s.TakeWith(dep, epic, "crab"))
	mustOK(t)(s.Check(epic, 1))
	mustOK(t)(s.Check(dep, 1))
	later(2 * 24 * time.Hour)
	got := staleByID(t, s, "crab", map[string]time.Time{})
	for what, id := range map[string]string{"open child " + kid: epic, "open dependency " + blocker: dep} {
		x, ok := got[id]
		if !ok {
			t.Errorf("%s (%s) not stale", id, what)
			continue
		}
		if strings.Contains(x.Why, "every check holds") || x.Fix == "hug task done "+id {
			t.Errorf("%s with an %s: why %q fix %q, want not done", id, what, x.Why, x.Fix)
		}
	}
}

// Only a [people] person's answer is "NAME answered ... act on it"; an
// agent's answer is not. With two answers by a person, the newest is
// quoted.
func TestStalePersonAnswer(t *testing.T) {
	start := time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)
	s, later := staleStore(t, start)
	agent := newTaskIn(t, s, "Agent answered", "c")
	two := newTaskIn(t, s, "Two answers", "c")
	mustOK(t)(s.Take(agent, "crab"))
	mustOK(t)(s.TakeWith(two, agent, "crab"))
	mustOK(t)(s.Ask(agent, Question{What: "which?", For: "wyvern"}, "crab"))
	mustOK(t)(s.Ask(two, Question{What: "first?", For: "jhf"}, "crab"))
	s.Actor = "wyvern"
	mustOK(t)(s.Answer(agent, "the left one", "wyvern"))
	s.Actor = "jhf"
	mustOK(t)(s.Answer(two, "old answer", "jhf"))
	s.Actor = ""
	later(24 * time.Hour)
	mustOK(t)(s.Ask(two, Question{What: "second?", For: "jhf"}, "crab"))
	s.Actor = "jhf"
	mustOK(t)(s.Answer(two, "new answer", "jhf"))
	s.Actor = ""
	later(4 * 24 * time.Hour)
	got := staleByID(t, s, "crab", map[string]time.Time{})
	if x := got[agent]; strings.Contains(x.Why, "answered") || x.Fix != "hug task note "+agent+` "where it stands"` {
		t.Errorf("an agent's answer taken as a person's: why %q fix %q", x.Why, x.Fix)
	}
	if x := got[two]; !strings.Contains(x.Why, `"new answer"`) || strings.Contains(x.Why, "old answer") {
		t.Errorf("two answers by jhf: why %q, want the newest quoted", x.Why)
	}
}

// Stale tasks are listed oldest first, whatever the board's order.
func TestStaleOldestFirst(t *testing.T) {
	start := time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)
	s, later := staleStore(t, start)
	a := newTaskIn(t, s, "A", "c")
	b := newTaskIn(t, s, "B", "c")
	mustOK(t)(s.Take(a, "crab"))
	mustOK(t)(s.TakeWith(b, a, "crab"))
	later(5 * 24 * time.Hour)
	ts, err := s.Tasks()
	if err != nil {
		t.Fatal(err)
	}
	var order []string
	for _, x := range ts {
		if x.ID == a || x.ID == b {
			order = append(order, x.ID)
		}
	}
	// The first on the board was touched later than the second.
	last := map[string]time.Time{order[0]: Now().Add(-30 * time.Hour), order[1]: Now().Add(-50 * time.Hour)}
	got := StaleTasks(ts, "crab", last, StepConfig{People: jhf}, Now())
	if len(got) != 2 || got[0].Task.ID != order[1] || got[1].Task.ID != order[0] {
		var ids []string
		for _, x := range got {
			ids = append(ids, x.Task.ID+"@"+x.Since.Format(time.RFC3339))
		}
		t.Errorf("stale order %v, want oldest first: %s then %s", ids, order[1], order[0])
	}
}

// hug's own write "hug task new abc123 ..." on the task branch names only
// the task it made: another id in the title, even in a trailing group, does
// not reset that task's clock.
func TestWorkTouchedOnlyTheVerbsTask(t *testing.T) {
	at := strconvItoa(time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC).Unix())
	got := WorkTouched([]string{
		at + "\thug task new abc123 \"title naming ta6fy6\"\tclaude-opus-5-5",
		at + "\thug task new abc124 Follow-up (ta6fy6)\tclaude-opus-5-5",
	})
	if _, ok := got["ta6fy6"]; ok {
		t.Errorf("a new task's title reset ta6fy6: %v", got)
	}
	if _, ok := got["abc123"]; !ok {
		t.Errorf("hug task new abc123 did not mark abc123: %v", got)
	}
}
