package task

import (
	"strings"
	"testing"
)

// coordinatedReview is a task nautilus took and ticked, in review by the
// board's coordinator crab (7f21nd).
func coordinatedReview(t *testing.T) (*Store, string) {
	t.Helper()
	s, id := answerStore(t)
	if e := SetCoordinator(s.Root, "crab"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.TakeAs(id, "nautilus", "claude-opus-5-5"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Check(id, 1); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Review(id, "crab", ""); e != nil {
		t.Fatal(e)
	}
	return s, id
}

// 7f21nd check 1: the assignee's done on a task in review by the
// coordinator is refused, and the task stays in doing/review.
func TestAssigneeDoneRefusedInCoordinatorReview(t *testing.T) {
	s, id := coordinatedReview(t)
	_, e := doneAs(s, id, "nautilus")
	if e == nil {
		t.Fatal("assignee's done closed a task in review by the coordinator")
	}
	if !strings.Contains(e.Error(), "in review by crab") || !strings.Contains(e.Error(), "crab closes it") || !strings.Contains(e.Error(), "fix: hug task next") {
		t.Fatalf("refusal: %v", e)
	}
	d, _ := s.Get(id)
	if d.Task.State != "doing" || d.Task.Stage != "review" {
		t.Fatalf("task is %s/%s after the refused done", d.Task.State, d.Task.Stage)
	}
}

// 7f21nd check 2: the coordinator's APPROVE answer, then the coordinator's
// done, closes it. The coordinator's done while it is still in review also
// closes it (the reviewer's step).
func TestCoordinatorApproveThenDoneCloses(t *testing.T) {
	s, id := coordinatedReview(t)
	if _, e := s.Answer(id, "APPROVE", "crab"); e != nil {
		t.Fatal(e)
	}
	if _, e := doneAs(s, id, "crab"); e != nil {
		t.Fatalf("coordinator's done after APPROVE: %v", e)
	}
	if d, _ := s.Get(id); d.Task.State != "done" {
		t.Fatalf("state %s", d.Task.State)
	}
	s, id = coordinatedReview(t)
	if _, e := doneAs(s, id, "crab"); e != nil {
		t.Fatalf("coordinator's done in review: %v", e)
	}
}

// 7f21nd check 3: an AMEND answer returns the task to doing/active for the
// same member, who is still its assignee; done stays refused until the next review.
func TestAmendReturnsToMember(t *testing.T) {
	s, id := coordinatedReview(t)
	if _, e := s.Answer(id, "AMEND: the holder path is open", "crab"); e != nil {
		t.Fatal(e)
	}
	d, _ := s.Get(id)
	if d.Task.State != "doing" || d.Task.Stage != "active" || !IsAssignee(d.Task, "nautilus") {
		t.Fatalf("after AMEND: %s/%s assignee %v", d.Task.State, d.Task.Stage, d.Task.Assignee)
	}
	if _, e := doneAs(s, id, "nautilus"); e == nil || !strings.Contains(e.Error(), "AMEND") {
		t.Fatalf("member's done after AMEND: %v", e)
	}
}

// A task in review by a person, or a board with no coordinator, keeps
// today's rule: the guard is for the coordinator's review only.
func TestDoneByOutsideCoordinatorReview(t *testing.T) {
	s, id := reviewedStore(t) // review by jhf, no coordinator
	if _, e := doneAs(s, id, "nautilus"); e != nil {
		t.Fatalf("done in review by a person: %v", e)
	}
}

// The guard names who may not close it: the assignee, not the reviewer, and
// not someone who is neither (a person's done, no name).
func TestReviewDoneRefusalWho(t *testing.T) {
	in := Task{ID: "abc123", State: "doing", Stage: "review", Assignee: []string{"nautilus"}, Fields: map[string]string{"review_by": "crab"}}
	for who, refused := range map[string]bool{"nautilus": true, "@Nautilus": true, "crab": false, "jhf": false, "": false} {
		if got := reviewDoneRefusal(in, who, "crab") != nil; got != refused {
			t.Errorf("done by %q in review by crab: refused %v, want %v", who, got, refused)
		}
	}
	// The coordinator reviews its own task: its done is the reviewer's step.
	own := in
	own.Assignee = []string{"crab"}
	if e := reviewDoneRefusal(own, "crab", "crab"); e != nil {
		t.Errorf("coordinator's done on its own task in review: %v", e)
	}
	// A task past review (a stale review_by on an active one) is not refused.
	active := in
	active.Stage = "active"
	if e := reviewDoneRefusal(active, "nautilus", "crab"); e != nil {
		t.Errorf("done on an active task: %v", e)
	}
}

// doneAs runs done as who, the way the CLI sets the store's actor.
func doneAs(s *Store, id, who string) (Result, error) {
	s.Actor = who
	return s.Done(id)
}

// Set --state done is the same close: the guard is in the store write.
func TestAssigneeSetStateDoneRefusedInCoordinatorReview(t *testing.T) {
	s, id := coordinatedReview(t)
	s.Actor = "nautilus"
	if _, e := s.Set(id, "state", "done"); e == nil || !strings.Contains(e.Error(), "in review by crab") {
		t.Fatalf("set state done by the assignee: %v", e)
	}
	if d, _ := s.Get(id); d.Task.State != "doing" {
		t.Fatalf("state %s", d.Task.State)
	}
}
