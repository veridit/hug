package cli

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/task"
)

// formatBoardFixture is a board whose hug.toml, committed, says layout 3 and
// toml's format line (mmfw71).
func formatBoardFixture(t *testing.T, format string) (*App, string, string) {
	t.Helper()
	a := app(t)
	execute(t, a, "init")
	id := execute(t, a, "new", "Look", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	dir := filepath.Join(a.Cwd, TaskDir)
	text := "layout = 3\n" + format
	if e := os.WriteFile(filepath.Join(dir, "hug.toml"), []byte(text), 0o644); e != nil {
		t.Fatal(e)
	}
	git(t, dir, "add", "hug.toml")
	git(t, dir, "commit", "-q", "-m", "test: hug.toml")
	return a, id, dir
}

// mmfw71: a hug whose task format is below the board's writes nothing, from
// the shell, MCP and the TUI alike (they share the file writer); it says the
// restart.
func TestOlderFormatRefusesToWrite(t *testing.T) {
	t.Parallel()
	a, id, dir := formatBoardFixture(t, "format = 99\n")
	head, file := git(t, dir, "rev-parse", "HEAD"), taskFile(t, a, id)
	for _, args := range [][]string{
		{"note", id, "evidence"},
		{"take", id, "--model", "m"},
		{"new", "Other", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a"},
		{"set", id, "--priority", "high"},
	} {
		code, out := runText(a, args...)
		if code != 1 || !strings.Contains(out, "task format is newer than this hug") || !strings.Contains(out, "format 99") || !strings.HasSuffix(out, "fix: brew upgrade veridit/tap/hug, then R in hug tui\n") {
			t.Fatalf("%v: exit %d, want 1 with the format refusal and the restart fix:\n%s", args, code, out)
		}
	}
	if got := git(t, dir, "rev-parse", "HEAD"); got != head {
		t.Fatalf("the board moved: %s -> %s", head, got)
	}
	if got := taskFile(t, a, id); got != file {
		t.Fatalf("the task file changed:\n%s", got)
	}
	if st := git(t, dir, "status", "--porcelain"); st != "" {
		t.Fatalf("the board worktree is dirty:\n%s", st)
	}
	// A read still works.
	if code, out := runText(a, "show", id); code != 0 || !strings.Contains(out, id) {
		t.Fatalf("show: exit %d\n%s", code, out)
	}
}

// mmfw71: the first write by a newer hug raises the board's format, in the
// same commit as the write; hug task init writes it on a new board.
func TestFirstWriteRaisesFormat(t *testing.T) {
	t.Parallel()
	a, id, dir := formatBoardFixture(t, "")
	if code, out := runText(a, "note", id, "evidence"); code != 0 {
		t.Fatalf("note: exit %d\n%s", code, out)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "hug.toml"))
	if n, e := task.FormatOf(string(b)); e != nil || n != task.Format {
		t.Fatalf("hug.toml %q reads format %d, %v; want %d", b, n, e, task.Format)
	}
	if st := git(t, dir, "status", "--porcelain"); st != "" {
		t.Fatalf("the raise was not committed:\n%s", st)
	}
	if files := git(t, dir, "show", "--name-only", "--format=", "HEAD"); !strings.Contains(files, "hug.toml") {
		t.Fatalf("the note's commit does not carry hug.toml:\n%s", files)
	}
	// A new board starts at this hug's format.
	fresh := app(t)
	execute(t, fresh, "init")
	if b, _ := os.ReadFile(filepath.Join(fresh.Cwd, TaskDir, "hug.toml")); !strings.Contains(string(b), "format = "+strconv.Itoa(task.Format)+"\n") {
		t.Fatalf("hug task init wrote %q, want format = %d", b, task.Format)
	}
}
