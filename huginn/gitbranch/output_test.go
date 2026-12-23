//go:build !windows

package gitbranch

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

// lingeringGit puts a git first on PATH that runs the real git and, when its
// arguments contain sub, leaves a process holding its stdout and stderr open
// for 30 s after it exits. It returns the file that lists each such
// process's pid, one per line; the processes are killed when the test ends.
func lingeringGit(t *testing.T, sub string) (pids string) {
	t.Helper()
	real, e := exec.LookPath("git")
	if e != nil {
		t.Fatal(e)
	}
	bin := t.TempDir()
	pids = filepath.Join(t.TempDir(), "pids")
	script := "#!/bin/sh\n'" + real + "' \"$@\"\ncode=$?\ncase \" $* \" in *' " + sub + " '*) sleep 30 & echo $! >> '" + pids + "' ;; esac\nexit $code\n"
	t.Cleanup(func() {
		b, _ := os.ReadFile(pids)
		for _, f := range strings.Fields(string(b)) {
			if p, e := strconv.Atoi(f); e == nil {
				syscall.Kill(p, syscall.SIGKILL)
			}
		}
	})
	if e := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o755); e != nil {
		t.Fatal(e)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return pids
}

// ad62aa: a git that exited 0 is its answer, however long anything else
// holds its output open. Under load 300-700 the test binary's goroutines
// that copy git's output pipes did not run within WaitDelay (2 s) after git
// exited, and os/exec returned "exec: WaitDelay expired before I/O complete"
// with the output dropped: a commit that landed was reported failed
// (34r1ft-full2.txt, TestTakeRecordsBranchAndWorktree), and a lost rev-parse
// made Locate fail, "hug task needs a Git checkout as its working directory"
// (TestDeduceTwoClonesOneLine). A process left holding the pipe opens the
// same 2 s window without needing load.
//
// Judged by order (967881), not by how long Locate took: every process left
// holding git's output is still alive when the answers are in, so none of
// them was waited for (30 s against calls that take milliseconds).
func TestGitAnswerOnceGitExits(t *testing.T) {
	r := bornRepo(t, "main")
	pids := lingeringGit(t, "rev-parse")
	l, e := Locate(r.Dir)
	if e != nil {
		t.Fatalf("Locate after a git that exited 0: %v", e)
	}
	want, _ := filepath.EvalSymlinks(r.Dir)
	if got, _ := filepath.EvalSymlinks(l.Root); got != want {
		t.Fatalf("Locate root %q, want %q", l.Root, r.Dir)
	}
	out, e := r.git("rev-parse", "--abbrev-ref", "HEAD")
	if e != nil || out != "main" {
		t.Fatalf("rev-parse: %q, %v", out, e)
	}
	// Errors still carry git's own stderr.
	_, e = r.git("rev-parse", "--verify", "no-such-ref")
	if e == nil || !strings.Contains(e.Error(), "Needed a single revision") {
		t.Fatalf("a failing git's error lacks its stderr: %v", e)
	}
	b, _ := os.ReadFile(pids)
	holders := strings.Fields(string(b))
	if len(holders) < 2 {
		t.Fatalf("the wrapper left %d processes holding git's output, want at least 2 (Locate's rev-parse and the test's): the test does not exercise the hold", len(holders))
	}
	for _, f := range holders {
		p, _ := strconv.Atoi(f)
		if syscall.Kill(p, 0) != nil {
			t.Fatalf("pid %d, a process holding git's output, is gone: the answers waited for it", p)
		}
	}
}

// bzyt7r: under WithPaths the top level and common dir are asked once, but the
// worktree list is read again: a command that adds a checkout sees it.
func TestLocateUnderWithPathsKeepsPlacesAndRereadsTheWorktreeList(t *testing.T) {
	r := bornRepo(t, "main")
	ctx := WithPaths(context.Background())
	first, e := LocateContext(ctx, r.Dir)
	if e != nil {
		t.Fatal(e)
	}
	extra := filepath.Join(t.TempDir(), "extra")
	run(t, r.Dir, "worktree", "add", "-q", "-b", "extra", extra)
	second, e := LocateContext(ctx, r.Dir)
	if e != nil {
		t.Fatal(e)
	}
	if first.Root != second.Root || first.Common != second.Common {
		t.Fatalf("places changed: %q %q -> %q %q", first.Root, first.Common, second.Root, second.Common)
	}
	if len(second.list) != len(first.list)+1 {
		t.Fatalf("the worktree list was not read again: %d entries before the add, %d after", len(first.list), len(second.list))
	}
}
