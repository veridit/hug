package gitbranch

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

// 5dvty2: a command that located the folder already (WithPaths) learns its
// place from that answer; the Place is the one Where reports, in the main
// worktree and in a linked one.
func TestWhereContextEqualsWhere(t *testing.T) {
	main := t.TempDir()
	g := func(dir string, args ...string) {
		t.Helper()
		c := exec.Command("git", append([]string{"-C", dir}, args...)...)
		c.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	g(main, "init", "-q", "-b", "trunk")
	g(main, "commit", "-q", "--allow-empty", "-m", "x")
	linked := filepath.Join(t.TempDir(), "wt")
	g(main, "worktree", "add", "-q", "-b", "feat", linked)
	for _, dir := range []string{main, linked} {
		want, err := Where(dir)
		if err != nil {
			t.Fatal(err)
		}
		got, err := WhereContext(WithPaths(t.Context()), dir)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("WhereContext(%s) = %+v, %v; want %+v", dir, got, err, want)
		}
	}
}
