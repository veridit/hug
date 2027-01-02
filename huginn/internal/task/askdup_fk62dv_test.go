package task

import (
	"strings"
	"testing"
	"time"
)

// askedStore is a store with a doing task of two checks, taken by nautilus.
func askedStore(t *testing.T) (*Store, string) {
	t.Helper()
	t.Setenv("TZ", "UTC") // the refusal shows the time in the machine's zone
	old := Now
	Now = func() time.Time { return time.Date(2026, 11, 17, 13, 30, 0, 0, time.UTC) }
	t.Cleanup(func() { Now = old })
	s := &Store{Root: t.TempDir()}
	r, e := s.New(NewOptions{Title: "Tags", Goal: "G", Acceptance: []string{"first", "second"}, Type: "chore"})
	if e != nil {
		t.Fatal(e)
	}
	id := r.Task.ID
	if _, e := s.TakeAs(id, "nautilus", "claude-opus-5-5"); e != nil {
		t.Fatal(e)
	}
	return s, id
}

func rawTask(t *testing.T, s *Store, id string) string {
	t.Helper()
	_, raw := readTask(t, s, id)
	return raw
}

// fk62dv check 1: a second open question on a check is refused, naming the
// first, with the withdraw as the fix; nothing is written. A question with
// no check, another check, the same question again, and a check whose
// question was withdrawn are not judged.
func TestAskRefusesSecondOpenQuestionOnCheck(t *testing.T) {
	s, id := askedStore(t)
	if _, e := s.Ask(id, Question{What: "Is it right?", For: "jhf", Check: 1}, "nautilus"); e != nil {
		t.Fatal(e)
	}
	before := rawTask(t, s, id)
	_, e := s.Ask(id, Question{What: "Is it really right?", For: "erik", Check: 1}, "crab")
	if e == nil {
		t.Fatalf("a second open question on check 1 was accepted:\n%s", rawTask(t, s, id))
	}
	if want := "question 1 already asks check 1 (to jhf, since 2026-11-17 13:30)"; !strings.Contains(e.Error(), want) {
		t.Fatalf("refusal %q lacks %q", e.Error(), want)
	}
	te, ok := e.(*Error)
	if !ok || te.Fix != "hug task ask "+id+" --withdraw 1" {
		t.Fatalf("fix = %+v, want hug task ask %s --withdraw 1", e, id)
	}
	if !strings.Contains(te.Value, "hug task ask order") {
		t.Fatalf("refusal does not name hug task ask order for the wish to reorder: %q", te.Value)
	}
	if after := rawTask(t, s, id); after != before {
		t.Fatalf("a refused ask wrote the task:\n%s", after)
	}
	// Not judged: the same question again, another check, no check.
	for _, q := range []Question{{What: "Is it right?", For: "jhf", Check: 1}, {What: "Second one?", For: "jhf", Check: 2}, {What: "No check?", For: "jhf"}, {What: "No check either?", For: "jhf"}} {
		if _, e := s.Ask(id, q, "crab"); e != nil {
			t.Fatalf("ask %+v: %v", q, e)
		}
	}
	if tk, _ := readTask(t, s, id); len(OpenQuestions(tk)) != 4 {
		t.Fatalf("want 4 open questions (1 again is no change), got %d", len(OpenQuestions(tk)))
	}
}

// fk62dv check 2: only the asker or the coordinator withdraws an open
// question; it stays in the record with who, when and why; an answered one
// is refused; the number is not reused and the check can be asked again.
func TestWithdrawQuestion(t *testing.T) {
	s, id := askedStore(t)
	if e := SetCoordinator(s.Root, "crab"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Ask(id, Question{What: "Is it right?", For: "jhf", Check: 1}, "nautilus"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Ask(id, Question{What: "Is two right?", For: "jhf", Check: 2}, "nautilus"); e != nil {
		t.Fatal(e)
	}
	// Someone else: refused, nothing written.
	before := rawTask(t, s, id)
	if _, e := s.Withdraw(id, 1, "piglet", ""); e == nil || !strings.Contains(e.Error(), "nautilus") {
		t.Fatalf("a stranger withdrew question 1, or the refusal does not name the asker: %v", e)
	}
	if rawTask(t, s, id) != before {
		t.Fatal("a refused withdraw wrote the task")
	}
	// The asker withdraws question 1; question 2 keeps the stage asked and
	// the mirror moves to it.
	if _, e := s.Withdraw(id, 1, "nautilus", "wrong check"); e != nil {
		t.Fatal(e)
	}
	tk, raw := readTask(t, s, id)
	if tk.State != "doing" || tk.Stage != "asked" || tk.Fields["asked_what"] != "Is two right?" {
		t.Fatalf("another open question must keep it asked on question 2: %s/%s %q\n%s", tk.State, tk.Stage, tk.Fields["asked_what"], raw)
	}
	w := tk.Questions[0].Withdrawn
	if w == nil || !strings.Contains(w.Text, "nautilus") || !strings.Contains(w.Text, "wrong check") || w.At == "" {
		t.Fatalf("question 1 not marked withdrawn with who, when and why: %+v\n%s", w, raw)
	}
	if len(OpenQuestions(tk)) != 1 || OpenQuestions(tk)[0].N != 2 {
		t.Fatalf("open: %+v", OpenQuestions(tk))
	}
	// The coordinator withdraws the last: the stage goes back to active.
	if _, e := s.Withdraw(id, 2, "crab", ""); e != nil {
		t.Fatal(e)
	}
	tk, raw = readTask(t, s, id)
	if tk.State != "doing" || tk.Stage != "active" || tk.Fields["asked_what"] != "" || len(OpenQuestions(tk)) != 0 {
		t.Fatalf("not back to doing/active: %s/%s %q\n%s", tk.State, tk.Stage, tk.Fields["asked_what"], raw)
	}
	// Withdrawn again: refused, says so.
	if _, e := s.Withdraw(id, 2, "crab", ""); e == nil || !strings.Contains(e.Error(), "already withdrawn") {
		t.Fatalf("withdraw of a withdrawn question: %v", e)
	}
	// Check 1 can be asked again, as question 3.
	if _, e := s.Ask(id, Question{What: "Is it right now?", For: "jhf", Check: 1}, "nautilus"); e != nil {
		t.Fatal(e)
	}
	tk, _ = readTask(t, s, id)
	if len(tk.Questions) != 3 || tk.Questions[2].N != 3 || !tk.Questions[2].Open() {
		t.Fatalf("question numbers reused or not asked: %+v", tk.Questions)
	}
	// Answered: refused.
	if _, e := s.Answer(id, "yes", "jhf"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Withdraw(id, 3, "nautilus", ""); e == nil || !strings.Contains(e.Error(), "answered") {
		t.Fatalf("withdraw of an answered question: %v", e)
	}
	if _, e := s.Withdraw(id, 9, "nautilus", ""); e == nil || !strings.Contains(e.Error(), "no question 9") {
		t.Fatalf("withdraw of a question that is not there: %v", e)
	}
}

// fk62dv: the correction in place (the same text, another check) is judged
// too: it must not move question 2 onto a check question 1 already asks.
func TestAskCorrectionOntoAskedCheckRefused(t *testing.T) {
	s, id := askedStore(t)
	for _, q := range []Question{{What: "Is one right?", For: "jhf", Check: 1}, {What: "Is two right?", For: "jhf", Check: 2}} {
		if _, e := s.Ask(id, q, "nautilus"); e != nil {
			t.Fatal(e)
		}
	}
	before := rawTask(t, s, id)
	_, e := s.Ask(id, Question{What: "Is two right?", For: "jhf", Check: 1}, "nautilus")
	if e == nil || !strings.Contains(e.Error(), "question 1 already asks check 1") {
		t.Fatalf("correction onto check 1: %v", e)
	}
	if rawTask(t, s, id) != before {
		t.Fatal("a refused correction wrote the task")
	}
}

// fk62dv: the same text to another person on the check it already asks
// corrects that question in place; the question is not its own duplicate.
func TestAskCorrectionOfOwnCheckAllowed(t *testing.T) {
	s, id := askedStore(t)
	if _, e := s.Ask(id, Question{What: "Is one right?", For: "jhf", Check: 1}, "nautilus"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Ask(id, Question{What: "Is one right?", For: "erik", Check: 1}, "nautilus"); e != nil {
		t.Fatalf("correcting question 1 to erik: %v", e)
	}
	if tk, _ := readTask(t, s, id); len(tk.Questions) != 1 || tk.Questions[0].To != "erik" {
		t.Fatalf("not corrected in place: %+v", tk.Questions)
	}
}

// fk62dv AMEND (crab): withdrawing the last open question works while the
// owner is active on another task, as an answer does: the question leaves
// the open list and the task is no longer asked.
func TestWithdrawWhileOwnerActiveOnAnotherTask(t *testing.T) {
	s, id := askedStore(t)
	if _, e := s.Ask(id, Question{What: "Is one right?", For: "jhf", Check: 1}, "nautilus"); e != nil {
		t.Fatal(e)
	}
	r, e := s.New(NewOptions{Title: "Other", Goal: "G", Acceptance: []string{"x"}, Type: "chore"})
	if e != nil {
		t.Fatal(e)
	}
	other := r.Task.ID
	if _, e := s.TakeAs(other, "nautilus", "claude-opus-5-5"); e != nil {
		t.Fatalf("owner cannot take another task while asked: %v", e)
	}
	if tk, _ := readTask(t, s, other); tk.Stage != "active" {
		t.Fatalf("the other task is %s/%s, the test needs it active", tk.State, tk.Stage)
	}
	if _, e := s.Withdraw(id, 1, "nautilus", "wrong check"); e != nil {
		t.Fatalf("withdraw refused while the owner is active elsewhere: %v", e)
	}
	tk, raw := readTask(t, s, id)
	if len(OpenQuestions(tk)) != 0 || tk.Stage == "asked" || tk.Fields["asked_what"] != "" {
		t.Fatalf("still asked after the withdraw: %s/%s\n%s", tk.State, tk.Stage, raw)
	}
}
