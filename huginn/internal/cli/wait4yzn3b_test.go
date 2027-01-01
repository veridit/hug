package cli

import (
	"strings"
	"testing"
)

// 4yzn3b: hug task wait on a task with a question open to a person took the
// question back without a word (d2vn0m question 1, 2 January), and the
// answer was refused. Refuse and say why; only ask --withdraw withdraws.
func TestWaitWithAnOpenQuestionIsRefusedAndTheAnswerArrives(t *testing.T) {
	a := boardApp(t)
	execute(t, a, "people", "add", "jhf", "jorgen@veridit.no", "--name", "Jørgen H. Fjeld")
	id := newStaleTask(t, a, "Asks", "built")
	execute(t, a, "take", id, "--as", "crab", "--model", "m")
	execute(t, a, "ask", id, "--to", "jhf", "Shall I?", "--as", "crab", "--model", "m")
	// Badger's own words were "crab answers question 1"; a person's name in
	// the words must not change the answer.
	for _, on := range []string{"CI run 1", "jhf answers question 1"} {
		code, out := runText(a, "wait", id, on, "--as", "crab", "--model", "m")
		if code == 0 {
			t.Fatalf("wait %q went through over an open question:\n%s", on, out)
		}
		for _, want := range []string{id + " already waits", "question 1 is open to jhf", "fix: hug task show " + id, "fix: hug task ask " + id + " --withdraw 1"} {
			if !strings.Contains(out, want) {
				t.Errorf("wait %q: refusal misses %q:\n%s", on, want, out)
			}
		}
	}
	tk := stateOf(t, a, id)
	if tk.Stage != "asked" || len(tk.Questions) != 1 || tk.Questions[0].Answer != nil {
		t.Fatalf("the question did not stay open: stage %q, questions %+v", tk.Stage, tk.Questions)
	}
	// Step changes something: the answer arrives.
	execute(t, a, "answer", id, "yes", "--as", "jhf", "--model", "human")
	if tk := stateOf(t, a, id); len(tk.Questions) != 1 || tk.Questions[0].Answer == nil {
		t.Fatalf("the answer did not arrive: %+v", tk.Questions)
	}
}

// A wait with no question open is unchanged.
func TestWaitWithNoQuestionStillWaits(t *testing.T) {
	a := boardApp(t)
	id := newStaleTask(t, a, "Waits", "built")
	execute(t, a, "take", id, "--as", "crab", "--model", "m")
	if code, out := runText(a, "wait", id, "CI run 1", "--as", "crab", "--model", "m"); code != 0 {
		t.Fatalf("plain wait refused: exit %d\n%s", code, out)
	}
	if tk := stateOf(t, a, id); tk.Stage != "waiting" {
		t.Fatalf("stage %q, want waiting", tk.Stage)
	}
}
