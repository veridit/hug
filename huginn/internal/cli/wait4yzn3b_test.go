package cli

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// 4yzn3b: hug task wait on a task with a question open to a person took the
// question back without a word (d2vn0m question 1, 2 January), and the
// answer was refused. Refuse and say why; only ask --withdraw withdraws.
func TestWaitWithAnOpenQuestionIsRefusedAndTheAnswerArrives(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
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

// crab, review of 4e8210c32: a task asked before q2adr8 has asked_* fields
// and no ## Questions section; a wait must refuse on it too.
func TestWaitOverAnOldFormQuestionIsRefused(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	execute(t, a, "people", "add", "jhf", "jorgen@veridit.no", "--name", "Jørgen H. Fjeld")
	id := newStaleTask(t, a, "Asks old", "built")
	execute(t, a, "take", id, "--as", "crab", "--model", "m")
	execute(t, a, "ask", id, "--to", "jhf", "Shall I?", "--as", "crab", "--model", "m")
	path := taskPath(t, a, id)
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	body := string(b)
	i := strings.Index(body, "## Questions")
	if i < 0 {
		t.Fatalf("no ## Questions section to strip:\n%s", body)
	}
	end := len(body)
	if j := strings.Index(body[i+2:], "\n## "); j >= 0 {
		end = i + 2 + j + 1
	}
	if e := os.WriteFile(path, []byte(body[:i]+body[end:]), 0o644); e != nil {
		t.Fatal(e)
	}
	if tk := stateOf(t, a, id); len(tk.Questions) != 0 || tk.Stage != "asked" {
		t.Fatalf("fixture is not the old form: stage %q, %d questions", tk.Stage, len(tk.Questions))
	}
	code, out := runText(a, "wait", id, "CI run 1", "--as", "crab", "--model", "m")
	if code == 0 || !strings.Contains(out, id+" already waits") || !strings.Contains(out, "fix: hug task show "+id) {
		t.Fatalf("wait over an old-form question: exit %d\n%s", code, out)
	}
	if tk := stateOf(t, a, id); tk.Stage != "asked" {
		t.Fatalf("stage %q: the question was taken back", tk.Stage)
	}
}

// crab, review of 4e8210c32: resume, set --state todo and drop may withdraw
// a question, but say so, one line per open question, in text and JSON.
func TestLeavingAskedSaysEachWithdrawnQuestion(t *testing.T) {
	t.Parallel()
	steps := map[string][]string{"resume": {"resume"}, "set-todo": {"set", "--state", "todo"}, "drop": {"drop"}}
	for name, step := range steps {
		a := boardApp(t)
		execute(t, a, "people", "add", "jhf", "jorgen@veridit.no", "--name", "Jørgen H. Fjeld")
		id := newStaleTask(t, a, "Asks", "built")
		execute(t, a, "take", id, "--as", "crab", "--model", "m")
		execute(t, a, "ask", id, "--to", "jhf", "Shall I?", "--as", "crab", "--model", "m")
		execute(t, a, "ask", id, "--to", "jhf", "And then?", "--as", "crab", "--model", "m")
		args := append([]string{step[0], id}, step[1:]...)
		if name == "drop" {
			args = append(args, "no longer needed")
		}
		code, out := runText(a, append(append([]string{}, args...), "--json")...)
		if code != 0 {
			t.Fatalf("%s: exit %d\n%s", name, code, out)
		}
		var r struct {
			Withdrawn []string `json:"withdrawn"`
		}
		if e := json.Unmarshal([]byte(out), &r); e != nil || len(r.Withdrawn) != 2 || r.Withdrawn[0] != "question 1 to jhf is withdrawn, unanswered" || r.Withdrawn[1] != "question 2 to jhf is withdrawn, unanswered" {
			t.Errorf("%s --json: %v %+v\n%s", name, e, r, out)
		}
		// Text: a fresh board, the same step.
		b := boardApp(t)
		execute(t, b, "people", "add", "jhf", "jorgen@veridit.no", "--name", "Jørgen H. Fjeld")
		id = newStaleTask(t, b, "Asks", "built")
		execute(t, b, "take", id, "--as", "crab", "--model", "m")
		execute(t, b, "ask", id, "--to", "jhf", "Shall I?", "--as", "crab", "--model", "m")
		args = append([]string{step[0], id}, step[1:]...)
		if name == "drop" {
			args = append(args, "no longer needed")
		}
		if code, out := runText(b, args...); code != 0 || !strings.Contains(out, "\nquestion 1 to jhf is withdrawn, unanswered\n") {
			t.Errorf("%s text: exit %d\n%s", name, code, out)
		}
	}
}

// A task with no open question prints nothing new on the same steps.
func TestLeavingWithoutAQuestionSaysNothingOfWithdrawing(t *testing.T) {
	t.Parallel()
	for name, step := range map[string][]string{"resume": {"resume"}, "set-todo": {"set", "--state", "todo"}, "drop": {"drop"}} {
		a := boardApp(t)
		id := newStaleTask(t, a, "Waits", "built")
		execute(t, a, "take", id, "--as", "crab", "--model", "m")
		execute(t, a, "wait", id, "CI run 1", "--as", "crab", "--model", "m")
		args := append([]string{step[0], id}, step[1:]...)
		if name == "drop" {
			args = append(args, "no longer needed")
		}
		code, out := runText(a, args...)
		if code != 0 || strings.Contains(out, "withdrawn") {
			t.Errorf("%s: exit %d, says withdrawn:\n%s", name, code, out)
		}
	}
}
