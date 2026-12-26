package cli

import (
	"strings"
	"testing"
)

// tyc8f8 check 1: a take refused by a condition names the command that ends
// the wait, and the command works.
func TestTakeHeldByAConditionNamesTheDepRemoveLine(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	id := execute(t, a, "new", "Held", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	execute(t, a, "dep", id, "--add", "when ci run 50608783763 finished")
	code, out := runText(a, "take", id, "--model", "m")
	want := "fix: hug task dep " + id + " --remove 'when ci run 50608783763 finished'"
	if code == 0 || !strings.Contains(out, want) {
		t.Fatalf("take (exit %d) lacks %q:\n%s", code, want, out)
	}
	execute(t, a, "dep", id, "--remove", "when ci run 50608783763 finished")
	if code, out := runText(a, "take", id, "--model", "m"); code != 0 {
		t.Fatalf("take after the line (exit %d):\n%s", code, out)
	}
}
