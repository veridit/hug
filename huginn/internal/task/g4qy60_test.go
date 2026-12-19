package task

import "testing"

// g4qy60: a task taken with the active one (--with) that asks a question
// can withdraw it: resume does not count the task it was taken with as
// other work in doing. A task on its own still waits its turn.
func TestResumeATaskTakenWith(t *testing.T) {
	s, _ := newStore(t)
	a := stagedTask(t, s, "aaaaaa", `state: "todo"`)
	b := stagedTask(t, s, "bbbbbb", `state: "todo"`)
	if _, e := s.Take(a, "crab"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.TakeWith(b, a, "crab"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Ask(b, Question{What: "rerun?", For: "jhf"}, "crab"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Resume(b); e != nil {
		t.Fatalf("resume of a task taken with the active one: %v", e)
	}
	// The other way round: the active one asks, resumes, while b was
	// taken with it.
	if _, e := s.Ask(a, Question{What: "land?", For: "jhf"}, "crab"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Resume(a); e != nil {
		t.Fatalf("resume of the task another was taken with: %v", e)
	}
}

// Resume still refuses when the agent is on unrelated work.
func TestResumeRefusedOnOtherWork(t *testing.T) {
	s, _ := newStore(t)
	a := stagedTask(t, s, "aaaaaa", `state: "todo"`)
	c := stagedTask(t, s, "cccccc", `state: "todo"`)
	if _, e := s.Take(c, "crab"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Ask(c, Question{What: "q?", For: "jhf"}, "crab"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Take(a, "crab"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Resume(c); e == nil {
		t.Fatal("resume while on another task went through")
	}
}
