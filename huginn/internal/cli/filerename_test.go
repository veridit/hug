package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 65kjn8 check 4: hug task file rename ID OLD NEW renames the file, the
// note and the citations follow, lint stays clean, and the refusals end in
// a fix: line.
func TestFileRenameCommand(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	id := execute(t, a, "new", "Files", "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "one")["task"].(Reply)["id"].(string)
	file := filepath.Join(t.TempDir(), "paste-1332.txt")
	if err := os.WriteFile(file, []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	execute(t, a, "attach", id, file)
	execute(t, a, "note", id, "look at file:paste-1332.txt")
	if code, out := runText(a, "file", "rename", id, "paste-1332.txt", "capture-wording.txt"); code != 0 {
		t.Fatalf("file rename: exit %d\n%s", code, out)
	}
	_, shown := runText(a, "show", id)
	if !strings.Contains(shown, "look at file:capture-wording.txt") || strings.Contains(shown, "look at file:paste-1332.txt") {
		t.Fatalf("the note did not follow the rename:\n%s", shown)
	}
	if _, out := runText(a, "lint", id); strings.Contains(out, "missing-file") {
		t.Fatalf("lint after rename:\n%s", out)
	}
	code, out := runText(a, "file", "rename", id, "paste-1332.txt", "other.txt")
	if code == 0 || !strings.Contains(out, "fix: ") {
		t.Fatalf("renaming a missing file: exit %d, want a refusal with a fix: line\n%s", code, out)
	}
}
