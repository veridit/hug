package cli

import (
	"os"
	"path/filepath"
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
	code, out := runText(a, "edit", id, "--open")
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

// crab's AMEND 3: a file the editor changed before it failed is kept, checked
// and committed as a good exit's is; the exit stays an error.
func TestTaskEditWithAnEditorThatWroteThenFailedKeepsAndCommits(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("the editor is a sh script")
	}
	a := boardApp(t)
	id := execute(t, a, "new", "Edited", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	script := filepath.Join(t.TempDir(), "ed.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nsed -i.bak 's/^Edited$/Edited twice/' \"$1\"\nrm -f \"$1.bak\"\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	a.Env["VISUAL"] = script
	code, out := runText(a, "edit", id, "--open")
	if code == 0 || !strings.Contains(out, "the task file was changed and is kept") {
		t.Fatalf("edit (exit %d):\n%s", code, out)
	}
	board := filepath.Join(a.Cwd, TaskDir)
	if st := git(t, board, "status", "--porcelain"); st != "" {
		t.Errorf("the change was left uncommitted:\n%s", st)
	}
	if log := git(t, board, "log", "-1", "--format=%s"); !strings.Contains(log, "hug task edit "+id) {
		t.Errorf("last commit %q, want the edit's", log)
	}
}
