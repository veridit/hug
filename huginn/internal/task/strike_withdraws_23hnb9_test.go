package task

import (
	"strings"
	"testing"
)

// 23hnb9 check 1: striking a check withdraws the open question that asks
// about it, in the same step, so the task is no longer asked (rkp98x: Jørgen
// said the check was enough, crab struck it, and he was still asked).
func TestStrikeWithdrawsTheQuestionOnThatCheck(t *testing.T) {
	s, id := askedStore(t)
	if e := SetCoordinator(s.Root, "crab"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Ask(id, Question{What: "Is it right?", For: "jhf", Check: 1}, "crab"); e != nil {
		t.Fatal(e)
	}
	if tk, _ := readTask(t, s, id); tk.Stage != "asked" {
		t.Fatalf("setup: the task is not asked: %s", tk.Stage)
	}
	if _, e := s.Strike(id, 1, "Jørgen said it is enough", "crab", false); e != nil {
		t.Fatal(e)
	}
	tk, raw := readTask(t, s, id)
	if n := len(OpenQuestions(tk)); n != 0 {
		t.Fatalf("%d question(s) still open after the check they ask was struck:\n%s", n, raw)
	}
	if tk.State != "doing" || tk.Stage != "active" || tk.Fields["asked_what"] != "" {
		t.Fatalf("the task still shows as asked: %s/%s %q\n%s", tk.State, tk.Stage, tk.Fields["asked_what"], raw)
	}
	w := tk.Questions[0].Withdrawn
	if w == nil || !strings.Contains(w.Text, "check 1") || !strings.Contains(w.Text, "struck") {
		t.Fatalf("the history does not say why the question went: %+v\n%s", w, raw)
	}
	if !strings.Contains(raw, "Is it right?") {
		t.Fatalf("history lost the question text:\n%s", raw)
	}
	// Taking the strike back does not bring the question back.
	if _, e := s.Strike(id, 1, "", "crab", true); e != nil {
		t.Fatal(e)
	}
	if tk, _ := readTask(t, s, id); len(OpenQuestions(tk)) != 0 {
		t.Fatal("undoing the strike reopened the question")
	}
}

// 23hnb9 check 2: a question on another check, or on none, stays open, and
// the task stays asked on it.
func TestStrikeLeavesOtherQuestionsOpen(t *testing.T) {
	s, id := askedStore(t)
	for _, q := range []Question{{What: "One?", For: "jhf", Check: 1}, {What: "Two?", For: "jhf", Check: 2}, {What: "None?", For: "jhf"}} {
		if _, e := s.Ask(id, q, "crab"); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := s.Strike(id, 1, "enough", "crab", false); e != nil {
		t.Fatal(e)
	}
	tk, raw := readTask(t, s, id)
	open := OpenQuestions(tk)
	if len(open) != 2 || open[0].Text != "Two?" || open[1].Text != "None?" {
		t.Fatalf("open questions after striking check 1: %+v\n%s", open, raw)
	}
	if tk.Stage != "asked" {
		t.Fatalf("the task is no longer asked while two questions are open: %s", tk.Stage)
	}
	// A strike on a check nobody asked about changes no question.
	before := len(OpenQuestions(tk))
	if _, e := s.Strike(id, 2, "not needed", "crab", false); e != nil {
		t.Fatal(e)
	}
	tk, _ = readTask(t, s, id)
	if len(OpenQuestions(tk)) != before-1 {
		t.Fatalf("striking check 2 should withdraw only question 2: open %d, was %d", len(OpenQuestions(tk)), before)
	}
}
