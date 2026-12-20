package cli

import (
	"strings"
	"testing"

	"github.com/veridit/hug/internal/cond"
)

// h31csj: hug task wait ID --ci RUN parks the task and writes the condition
// hug team run checks with gh; a read says who checks it, lint does not call
// it unknown, and a run id that is no number is refused with the fix.
func TestWaitCIWritesTheWaitAndTheCondition(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	id := execute(t, a, "new", "Wait", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	execute(t, a, "take", id, "--as", "nautilus", "--model", "m")
	code, out := runText(a, "wait", id, "--ci", "50608783763", "--as", "nautilus")
	if code != 0 {
		t.Fatalf("wait --ci: exit %d\n%s", code, out)
	}
	file := taskFile(t, a, id)
	for _, want := range []string{`stage: "waiting"`, `waiting_on: "CI run 50608783763"`, "when ci run 50608783763 finished"} {
		if !strings.Contains(file, want) {
			t.Fatalf("wait --ci did not write %q:\n%s", want, file)
		}
	}
	if _, out = runText(a, "show", id); !strings.Contains(out, "ci run 50608783763 finished") || !strings.Contains(out, "checked by hug team run") {
		t.Fatalf("show does not say the wait and who checks it:\n%s", out)
	}
	if _, out = runText(a, "lint", id); strings.Contains(out, "unknown-condition") {
		t.Fatalf("lint calls a CI wait unknown:\n%s", out)
	}
	code, out = runText(a, "wait", id, "--ci", "latest", "--as", "nautilus")
	if code != 2 || !strings.Contains(out, "fix: hug task wait "+id+" --ci 50608783763\n") {
		t.Fatalf("--ci latest: exit %d\n%s", code, out)
	}
}

func TestCICondition(t *testing.T) {
	c, err := cond.Parse("ci run 50608783763 finished")
	if err != nil || c.Kind != cond.CI || c.Ref != "50608783763" || c.Text != "ci run 50608783763 finished" {
		t.Fatalf("parse: %+v %v", c, err)
	}
	if met, seen := c.Met(cond.State{}); met || !strings.HasPrefix(seen, "unknown: ") {
		t.Fatalf("a read: met %v seen %q; want unknown", met, seen)
	}
	st := cond.State{CI: func(run string) (bool, string, bool) { return run == "50608783763", "completed: success", true }}
	if met, seen := c.Met(st); !met || seen != "completed: success" {
		t.Fatalf("finished: met %v seen %q", met, seen)
	}
	st.CI = func(string) (bool, string, bool) { return false, "gh is not installed", false }
	if met, seen := c.Met(st); met || seen != "unknown: gh is not installed" {
		t.Fatalf("gh down: met %v seen %q", met, seen)
	}
}
