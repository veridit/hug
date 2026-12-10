package cli

import (
	"strings"
	"testing"
)

// bgkfat check 1: uncheck clears the tick and records who and why; show lists it.
func TestUncheckClearsTheTickAndRecordsWhoAndWhy(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	id := execute(t, a, "new", "Tick me", "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "first", "--accept", "second")["task"].(Reply)["id"].(string)
	execute(t, a, "check", id, "1", "TestFirst passes: ok pkg 0.1s")
	execute(t, a, "check", id, "2", "TestSecond passes: ok pkg 0.2s")
	if !strings.Contains(taskFile(t, a, id), "[x] first") || !strings.Contains(taskFile(t, a, id), "[x] second") {
		t.Fatalf("both checks are not ticked:\n%s", taskFile(t, a, id))
	}
	// A reason is required, and nothing is written without it.
	before := taskFile(t, a, id)
	if code, out := runText(a, "uncheck", id, "2"); code == 0 || !strings.Contains(out, "needs a reason") || !strings.Contains(out, "fix: hug task uncheck "+id+" 2 --reason") {
		t.Fatalf("uncheck without a reason: exit %d\n%s", code, out)
	}
	if taskFile(t, a, id) != before {
		t.Fatal("uncheck without a reason changed the task")
	}
	a.Env["HUG_USER"] = "hugr"
	execute(t, a, "uncheck", id, "2", "--reason", "ticked by mistake: the CI run is red")
	got := taskFile(t, a, id)
	if !strings.Contains(got, "[ ] second") || !strings.Contains(got, "[x] first") {
		t.Fatalf("item 2 not unticked, or item 1 changed:\n%s", got)
	}
	if !strings.Contains(got, "uncheck 2: ticked by mistake: the CI run is red (hugr)") {
		t.Fatalf("who and why are not noted:\n%s", got)
	}
	if _, out := runText(a, "show", id); !strings.Contains(out, "uncheck 2: ticked by mistake: the CI run is red (hugr)") || !strings.Contains(out, "2. [ ] second") {
		t.Fatalf("show does not list it:\n%s", out)
	}
	// An open item is left as it is: no change, no second note.
	again := taskFile(t, a, id)
	execute(t, a, "uncheck", id, "2", "--reason", "still open")
	if taskFile(t, a, id) != again {
		t.Fatal("unticking an open item changed the task")
	}
	// A bad index is refused with a fix.
	if code, out := runText(a, "uncheck", id, "9", "--reason", "why"); code == 0 || !strings.Contains(out, "fix: ") {
		t.Fatalf("uncheck 9: exit %d\n%s", code, out)
	}
}

// bgkfat check 2: check with text that says it is not done refuses, and says note.
func TestCheckRefusesTextThatSaysNotDone(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	id := execute(t, a, "new", "Not yet", "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "one")["task"].(Reply)["id"].(string)
	before := taskFile(t, a, id)
	for _, text := range []string{"not yet: waits for a released hug", "Not done, the live run is open", "  NOT YET ticked this", "not complete until CI is green"} {
		code, out := runText(a, "check", id, "1", text)
		if code == 0 || !strings.Contains(out, "says the check is not done") || !strings.Contains(out, "fix: hug task note "+id) {
			t.Fatalf("check with %q: exit %d\n%s", text, code, out)
		}
		if taskFile(t, a, id) != before {
			t.Fatalf("check with %q wrote to the task:\n%s", text, taskFile(t, a, id))
		}
	}
	// Evidence that merely contains those words later is fine.
	execute(t, a, "check", id, "1", "TestNotYet passes: the 'not yet' case refuses, ok pkg 0.2s")
	if !strings.Contains(taskFile(t, a, id), "[x] one") {
		t.Fatalf("legitimate evidence did not tick:\n%s", taskFile(t, a, id))
	}
}
