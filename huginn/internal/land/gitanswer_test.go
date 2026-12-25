//go:build !windows

package land

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

// fakeGit puts a git first on PATH that runs body (a shell script in which
// $GIT is the real git) and returns a file body may write to.
func fakeGit(t *testing.T, body string) (file string) {
	t.Helper()
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	file = filepath.Join(t.TempDir(), "pids")
	script := "#!/bin/sh\nGIT='" + real + "'\nFILE='" + file + "'\n" + body
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return file
}

// d3hy1v: a git that exited 0 is its answer, however long another process
// holds its output open. On a loaded Mac a commit that landed was reported as
// 'not landed: git commit ... :' with no reason (os/exec's WaitDelay over
// pipes). Judged by order, not by time: the holder still lives when the
// answer is in.
func TestGitThatSucceededIsNoFailureWhileItsOutputIsHeld(t *testing.T) {
	pids := fakeGit(t, "\"$GIT\" \"$@\"\ncode=$?\nsleep 30 &\necho $! >> \"$FILE\"\nexit $code\n")
	t.Cleanup(func() {
		b, _ := os.ReadFile(pids)
		for _, f := range strings.Fields(string(b)) {
			if p, err := strconv.Atoi(f); err == nil {
				syscall.Kill(p, syscall.SIGKILL)
			}
		}
	})
	dir := t.TempDir()
	if out, err := (Env{}).git(context.Background(), dir, "init", "-q"); err != nil {
		t.Fatalf("a git init that exited 0: %q, %v", out, err)
	}
	out, err := (Env{}).git(context.Background(), dir, "rev-parse", "--is-inside-work-tree")
	if err != nil || out != "true" {
		t.Fatalf("rev-parse: %q, %v; want true", out, err)
	}
	b, _ := os.ReadFile(pids)
	holders := strings.Fields(string(b))
	if len(holders) != 2 {
		t.Fatalf("%d processes held git's output, want 2: the test does not exercise the hold", len(holders))
	}
	for _, f := range holders {
		p, _ := strconv.Atoi(f)
		if syscall.Kill(p, 0) != nil {
			t.Fatalf("pid %d, which held git's output, is gone: the answer waited for it", p)
		}
	}
}

// d3hy1v: a git that fails without a word still says how it ended.
func TestASilentGitFailureSaysHowItEnded(t *testing.T) {
	for _, c := range []struct{ body, want string }{
		{"exit 3\n", "exit status 3"},
		{"kill -9 $$\n", "signal: killed"},
	} {
		fakeGit(t, c.body)
		_, err := (Env{}).git(context.Background(), t.TempDir(), "commit", "-q", "-m", "x")
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q: error %v, want it to say %q", c.body, err, c.want)
		}
	}
	// One with its own words keeps them, and only them.
	fakeGit(t, "echo 'fatal: no' >&2\nexit 128\n")
	_, err := (Env{}).git(context.Background(), t.TempDir(), "status")
	if err == nil || err.Error() != "git status: fatal: no" {
		t.Errorf("error %v, want git's own words", err)
	}
}
