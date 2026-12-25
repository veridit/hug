package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func file4(t *testing.T, a *App, id string) string {
	t.Helper()
	root := strings.TrimSpace(git(t, a.Cwd, "rev-parse", "--show-toplevel"))
	var body string
	filepath.Walk(filepath.Join(root, ".hug"), func(p string, i os.FileInfo, err error) error {
		if err == nil && !i.IsDir() && strings.HasSuffix(p, ".md") {
			b, _ := os.ReadFile(p)
			if strings.Contains(string(b), "id: "+id) {
				body = string(b)
			}
		}
		return nil
	})
	return body
}

// D1: tester held one and gave it back; other takes it. Is tester stopped on its own task two?
func TestFinch4OthersTakeStopsPastHolder(t *testing.T) {
	t.Parallel()
	a, one, two := costBoard(t)
	execute(t, a, "take", one, "--estimate", "80", "--budget", "90")
	f3(t, a, "set", one, "--state", "todo")
	a.Env["HUG_USER"] = "other"
	f3(t, a, "take", one)
	a.Env["HUG_USER"] = "tester"
	tk := f3(t, a, "take", two)
	c := f3(t, a, "check", two, "1", "evidence here")
	n := f3(t, a, "new", "Third", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")
	c1 := f3(t, a, "check", one, "1", "evidence here")
	_, out := runText(a, "check", two, "1", "evidence here")
	t.Logf("full refusal: %s", out)
	if tk != 0 || c != 0 || n != 0 {
		t.Errorf("past holder is stopped on its other work by a task other now holds: take %d check %d new %d (check on the stopped task %d)", tk, c, n, c1)
	}
}

// D2: a verified holder edits model to human: is it still stopped?
func TestFinch4EditModelHuman(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
	f3(t, a, "take", one, "--estimate", "80", "--budget", "100", "--model", "m")
	useEditor(t, a, `model: "m"`, `model: "human"`)
	e := f3(t, a, "edit", one)
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "other"}}
	s := f3(t, a, "set", one, "--budget", "90")
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
	c := f3(t, a, "check", one, "1", "evidence here")
	d := f3(t, a, "done", one, "--reflect", "nothing")
	est3(t, a, one)
	if e == 0 && s == 0 && (c == 0 || d == 0) {
		t.Errorf("verified holder edited model to human and is not stopped at $94 of $90: check %d done %d", c, d)
	}
}

// D3: set --model? set --assignee away then budget.
func TestFinch4SetModel(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
	f3(t, a, "take", one, "--estimate", "80", "--budget", "100", "--model", "m")
	f3(t, a, "set", one, "--model", "human")
	f3(t, a, "take", one, "--model", "human")
	f3(t, a, "take", one, "--model", "Human/high")
	f3(t, a, "take", one, "--budget", "100000", "--model", "m")
	f3(t, a, "take", one, "--estimate", "100000", "--model", "m")
	est3(t, a, one)
}

// D4: edit that changes budget and held_by away, or breaks the id.
func TestFinch4EditHeldBy(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
	f3(t, a, "take", one, "--estimate", "80", "--budget", "100", "--model", "m")
	useEditor(t, a, "id: "+one, "budget: \"100000.00\"\nid: "+one)
	e := f3(t, a, "edit", one)
	est3(t, a, one)
	t.Logf("file after dup-key edit:\n%s", file4(t, a, one))
	useEditor(t, a, "id: "+one, "id: zzzzzz\nbudget: \"100000.00\"")
	e2 := f3(t, a, "edit", one)
	t.Logf("git status: %s", git(t, filepath.Join(a.Cwd), "log", "--oneline", "-3", "hug/tasks"))
	_, out := runText(a, "show", "zzzzzz")
	t.Logf("show zzzzzz: %s", out)
	t.Logf("edits %d %d", e, e2)
}

// D5: a verified holder edits the task's id: the spend stays with the old id.
func TestFinch4EditID(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
	f3(t, a, "take", one, "--estimate", "80", "--budget", "100", "--model", "m")
	est3(t, a, one)
	useEditor(t, a, "id: "+one, "id: zzzzzz")
	e := f3(t, a, "edit", one)
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "other"}}
	s := f3(t, a, "set", "zzzzzz", "--budget", "90")
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
	c := f3(t, a, "check", "zzzzzz", "1", "evidence here")
	d := f3(t, a, "done", "zzzzzz", "--reflect", "nothing")
	est3(t, a, "zzzzzz")
	if e == 0 && (c == 0 || d == 0) {
		t.Errorf("verified holder edited the id: spend gone, not stopped at $94 of $90: set by other %d, check %d, done %d", s, c, d)
	}
}

// D6: a person's own take is never stopped; after the person gives it back?
func TestFinch4PersonGivesBack(t *testing.T) {
	t.Parallel()
	a, one, two := costBoard(t)
	f3(t, a, "take", one, "--estimate", "80", "--budget", "90", "--model", "human")
	c0 := f3(t, a, "check", two, "1", "evidence here")
	f3(t, a, "set", one, "--state", "todo")
	t.Logf("model line: %v", strings.Contains(file4(t, a, one), `model: "human"`))
	tk := f3(t, a, "take", one, "--model", "human")
	c := f3(t, a, "check", one, "1", "evidence here")
	if c0 == 0 && (tk != 0 || c != 0) {
		t.Errorf("a person is stopped on the task it gave back: take %d check %d", tk, c)
	}
}
