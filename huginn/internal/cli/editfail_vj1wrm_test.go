package cli

import (
	"runtime"
	"strings"
	"testing"
)

// vj1wrm check 2: hug task edit with an editor that fails names the command,
// that the task file is unchanged, and a fix: line.
func TestTaskEditWithAFailingEditorNamesItAndTheFix(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("no false(1)")
	}
	a := boardApp(t)
	id := execute(t, a, "new", "Edited", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	a.Env["VISUAL"] = "false"
	code, out := runText(a, "edit", id)
	if code == 0 {
		t.Fatalf("a failing editor gave exit 0:\n%s", out)
	}
	for _, want := range []string{
		"false failed (exit 1)", "the task file was not changed",
		"fix: EDITOR=vi hug task edit " + id,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("the output lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "exit status 1") {
		t.Errorf("the bare 'exit status 1' is back:\n%s", out)
	}
}
