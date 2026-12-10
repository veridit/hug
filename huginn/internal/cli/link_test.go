package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/task"
)

// w40cmk check 12, on a real board branch: a task's path (C/ID.md) and its
// ID/ folder are byte-identical before and after move --top, --before and
// --after, a rebalance and a change of its group (a tag now, 0r39a5; hug task
// mv is refused and changes nothing). A path someone linked to from outside
// hug (git show hug/tasks:C/ID.md, the file on GitHub) still opens the task
// after each. The TUI's J and K are in huginn/internal/tui/link_test.go.
func TestTaskPathAndFolderNeverChange(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	mk := func(title string) string {
		return execute(t, a, "new", title, "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "one")["task"].(Reply)["id"].(string)
	}
	first, linked, last := mk("First"), mk("Linked"), mk("Last")
	file := filepath.Join(t.TempDir(), "ev.txt")
	if err := os.WriteFile(file, []byte("13 ms\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	execute(t, a, "attach", linked, file)
	dir := filepath.Join(a.Cwd, TaskDir)
	path, folder := task.PathFor(linked), task.FolderFor(linked)

	// What must not change: the file's path and every file in the folder, with its bytes.
	state := func() string {
		return git(t, dir, "ls-tree", "-r", "HEAD", "--", folder+"/") + "\n" + git(t, dir, "ls-tree", "--name-only", "HEAD", "--", path)
	}
	want := state()
	if !strings.Contains(want, folder+"/ev.txt") || !strings.Contains(want, path) {
		t.Fatalf("the board does not hold %s and %s/ev.txt:\n%s", path, folder, want)
	}
	opens := func(step string) {
		t.Helper()
		if raw := git(t, dir, "show", "HEAD:"+path); !strings.Contains(raw, "\nid: "+linked+"\n") || !strings.Contains(raw, "Linked") {
			t.Fatalf("%s: HEAD:%s does not open the task:\n%s", step, path, raw)
		}
		if got := execute(t, a, "show", linked)["task"].(Reply)["id"]; got != linked {
			t.Fatalf("%s: hug task show %s found %v", step, linked, got)
		}
	}
	opens("before")
	steps := []struct {
		name string
		args []string
	}{
		{"move --top", []string{"move", linked, "--top"}},
		{"move --before", []string{"move", linked, "--before", last}},
		{"move --after", []string{"move", linked, "--after", last}},
		{"other task --top", []string{"move", last, "--top"}},
		{"other task --after", []string{"move", first, "--after", linked}},
		{"rebalance", []string{"rebalance"}},
		{"tag later", []string{"set", linked, "--tag", "later"}},
		{"tag design", []string{"set", linked, "--tag", "design"}},
	}
	for _, s := range steps {
		before := git(t, dir, "rev-parse", "HEAD")
		execute(t, a, s.args...)
		after := git(t, dir, "rev-parse", "HEAD")
		// Each step really does something: a step that is a no-op would pass for nothing.
		if before == after {
			t.Fatalf("%s made no commit: the step changed nothing, so it proves nothing (order: %s)", s.name, git(t, dir, "log", "-1", "--format=%s"))
		}
		// Every file the step changed is changed in place: no rename, add or delete.
		for _, l := range strings.Split(git(t, dir, "diff", "--name-status", "-M", before, after), "\n") {
			if l != "" && !strings.HasPrefix(l, "M\t") {
				t.Fatalf("%s: %q (a move or a tag only edits files in place)", s.name, l)
			}
		}
		if got := state(); got != want {
			t.Fatalf("%s changed the task's path or folder:\n%s\nwas:\n%s", s.name, got, want)
		}
		opens(s.name)
	}
	// hug task mv is no command: refused, and the board stays as it is.
	head := git(t, dir, "rev-parse", "HEAD")
	if code, out := runText(a, "mv", linked, "later"); code == 0 || !strings.Contains(out, "fix: ") {
		t.Fatalf("hug task mv: exit %d\n%s", code, out)
	}
	if got := git(t, dir, "rev-parse", "HEAD"); got != head || state() != want {
		t.Fatal("hug task mv changed the board")
	}
}
