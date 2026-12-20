package task

import "testing"

// 7n03x9: resume withdraws the asker's open question on a todo task (asked
// without taking it, yphbra): the stage goes back to ready, nobody takes it.
func TestResumeWithdrawsQuestionOnTodo(t *testing.T) {
	s, _ := newStore(t)
	a := stagedTask(t, s, "aaaaaa", `state: "todo"`)
	if _, e := s.Ask(a, Question{What: "rerun?", For: "jhf"}, "crab"); e != nil {
		t.Fatal(e)
	}
	if tk, _ := readTask(t, s, a); tk.Stage != "design" {
		t.Fatalf("after ask, stage = %q, want design", tk.Stage)
	}
	if _, e := s.Resume(a); e != nil {
		t.Fatalf("resume of a todo task with an open question: %v", e)
	}
	tk, raw := readTask(t, s, a)
	if tk.State != "todo" || tk.Stage != "ready" || len(tk.Assignee) != 0 {
		t.Fatalf("after resume: %s/%s assignee %v, want todo/ready and nobody", tk.State, tk.Stage, tk.Assignee)
	}
	if len(OpenQuestions(tk)) != 0 || tk.Fields["design_question"] != "" {
		t.Fatalf("question still open:\n%s", raw)
	}
}

// Resume on a todo task with nothing of the asker's to withdraw still
// refuses, and its fix works.
func TestResumeTodoWithoutQuestionRefuses(t *testing.T) {
	s, _ := newStore(t)
	a := stagedTask(t, s, "aaaaaa", `state: "todo"`)
	_, e := s.Resume(a)
	if e == nil {
		t.Fatal("resume of a todo task with no question went through")
	}
	if te, ok := e.(*Error); !ok || te.Fix == "" {
		t.Fatalf("refusal has no fix: %v", e)
	}
}

// A plain design question (hug task design, no ## Questions entry) is not
// a question resume withdraws: design --clear does that.
func TestResumeLeavesPlainDesignQuestion(t *testing.T) {
	s, _ := newStore(t)
	a := stagedTask(t, s, "aaaaaa", `state: "todo"`)
	if _, e := s.Design(a, "which way?", "jhf", "crab"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Resume(a); e == nil {
		t.Fatal("resume withdrew a plain design question")
	}
	if tk, _ := readTask(t, s, a); tk.Fields["design_question"] == "" {
		t.Fatal("design question was cleared")
	}
}
