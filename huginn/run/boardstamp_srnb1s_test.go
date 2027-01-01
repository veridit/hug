package run

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/cli"
)

// srnb1s: the stamp the team run's passes look at is the same while nothing is
// written, differs after a task note, and after the first call starts no git.
func TestBoardStampChangesOnlyWithTheBoardAndStartsNoGit(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("HUG_HOME", home+"/hug")
	for _, k := range []string{"GIT_AUTHOR_NAME", "GIT_COMMITTER_NAME"} {
		t.Setenv(k, "T")
	}
	for _, k := range []string{"GIT_AUTHOR_EMAIL", "GIT_COMMITTER_EMAIL"} {
		t.Setenv(k, "t@example.invalid")
	}
	dir := t.TempDir()
	for _, g := range [][]string{{"init", "-q"}, {"-c", "user.name=T", "-c", "user.email=t@example.invalid", "commit", "-q", "--allow-empty", "-m", "init"}} {
		if o, err := exec.Command("git", append([]string{"-C", dir}, g...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s %v", g, o, err)
		}
	}
	var out bytes.Buffer
	do := func(args ...string) string {
		out.Reset()
		a := &cli.App{Cwd: dir, Out: &out, Err: &out, Env: map[string]string{"HUG_USER": "wren", "HUG_MODEL": "m"}}
		if code := a.Run(context.Background(), args); code != 0 {
			t.Fatalf("hug task %v: exit %d\n%s", args, code, out.String())
		}
		return out.String()
	}
	do("init")
	o := do("new", "Stamp", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a", "--json")
	i := strings.Index(o, `"id":"`)
	id := o[i+6 : i+12]
	first, err := boardStamp(dir)
	if err != nil || first == "" {
		t.Fatalf("boardStamp = %q, %v", first, err)
	}
	path := os.Getenv("PATH") // the PATH the test started with: Windows finds git in it
	t.Setenv("PATH", "")      // from here a git start fails
	again, err := boardStamp(dir)
	if err != nil || again != first {
		t.Fatalf("second stamp %q, %v; want %q with no git to start", again, err, first)
	}
	t.Setenv("PATH", path)
	do("note", id, "a change")
	t.Setenv("PATH", "")
	changed, err := boardStamp(dir)
	if err != nil || changed == first {
		t.Fatalf("stamp after a note = %q, %v; it must differ from %q", changed, err, first)
	}
}
