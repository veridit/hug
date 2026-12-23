package land

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// repoWith makes a repository with the files committed and returns it and the commit.
func repoWith(t *testing.T, files ...string) (dir, sha string) {
	t.Helper()
	dir = t.TempDir()
	if r, err := filepath.EvalSymlinks(dir); err == nil {
		dir = r
	}
	run := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.invalid"}, args...)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	run("init", "-q")
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(dir, f), []byte(f+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run("add", "-A")
	run("commit", "-q", "-m", "x")
	return dir, run("rev-parse", "HEAD")
}

// Crab's change 1: three tracked files deleted and one changed are named
// exactly, with exact counts (Env.git trims the output: a status line lost
// its first letter).
func TestFolderInspectNamesExactFilesAndCounts(t *testing.T) {
	dir, sha := repoWith(t, "alpha.txt", "beta.txt", "gamma.txt", "delta.txt")
	fd := &folder{wt: dir, common: dir, sha: sha}
	if got := fd.inspectDamage(context.Background()).String(); got != "" {
		t.Fatalf("a whole folder reads as %q", got)
	}
	for _, f := range []string{"alpha.txt", "beta.txt", "gamma.txt"} {
		if err := os.Remove(filepath.Join(dir, f)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "delta.txt"), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "untracked.txt"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	want := "lost 3 tracked files (alpha.txt, beta.txt, gamma.txt); 1 changed (delta.txt)"
	if got := fd.inspectDamage(context.Background()).String(); got != want {
		t.Fatalf("inspect = %q, want %q", got, want)
	}
}

// One changed file, none missing: it reads as changed, not as lost.
func TestFolderInspectOneChangedFile(t *testing.T) {
	dir, sha := repoWith(t, "alpha.txt", "beta.txt")
	fd := &folder{wt: dir, common: dir, sha: sha}
	if err := os.WriteFile(filepath.Join(dir, "beta.txt"), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	want := "has 1 changed tracked file (beta.txt)"
	if got := fd.inspectDamage(context.Background()).String(); got != want {
		t.Fatalf("inspect = %q, want %q", got, want)
	}
}

// Crab's change 5: a rebuild that fails after one emptying is not 'emptied
// twice'.
func TestFolderRebuildFailureIsNotEmptiedTwice(t *testing.T) {
	dir, sha := repoWith(t, "alpha.txt")
	gone := filepath.Join(t.TempDir(), "hug-land", "replay") // never made
	fd := &folder{wt: gone, common: dir, sha: sha, log: filepath.Join(t.TempDir(), "folder.log")}
	// The common dir is not the one that holds the worktree: the rebuild cannot succeed.
	fd.common = filepath.Join(dir, "no", "such")
	runs := 0
	err := fd.guardLogged(context.Background(), "macOS tests", "", func() error { runs++; return os.ErrNotExist })
	x := emptied(err)
	if x == nil {
		t.Fatalf("want an emptied stop, got %v", err)
	}
	if runs != 1 || strings.Contains(x.Error(), "twice") || !strings.Contains(x.Error(), "could not be rebuilt") {
		t.Fatalf("ran %d times; message %q: a failed rebuild after one emptying must not say 'twice'", runs, x.Error())
	}
}

// Crab's change 6: a rebuild by one check while another runs is not that
// check's attempt. A (the pretest) fails with a changed file and rebuilds;
// B (the macOS run), which started before, ends red with a changed file under
// A's second run. B runs again without counting it and does not rebuild; A's
// second failure is an ordinary one naming the file, never 'emptied twice'.
func TestFolderRebuildUnderAnotherChecksRunIsNotItsAttempt(t *testing.T) {
	dir, sha := repoWith(t, "alpha.txt", "beta.txt")
	wt := filepath.Join(t.TempDir(), "hug-land", "replay")
	if out, err := exec.Command("git", "-C", dir, "worktree", "add", "--quiet", "--detach", wt, sha).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	fd := &folder{wt: wt, common: dir, sha: sha, log: filepath.Join(t.TempDir(), "folder.log")}
	touch := func() { _ = os.WriteFile(filepath.Join(wt, "alpha.txt"), []byte("rewritten\n"), 0o644) }
	bIn, aRun2, bRun2 := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var aRuns, bRuns int
	var errA, errB error
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		errB = fd.guardLogged(context.Background(), "macOS tests", "", func() error {
			if bRuns++; bRuns == 1 {
				close(bIn)
				<-aRun2
				touch()
				return errors.New("b first red")
			}
			close(bRun2)
			return nil
		})
	}()
	<-bIn
	go func() {
		defer wg.Done()
		errA = fd.guardLogged(context.Background(), "pretest", "", func() error {
			if aRuns++; aRuns == 1 {
				touch()
				return errors.New("a first red")
			}
			close(aRun2)
			<-bRun2
			return errors.New("a second red")
		})
	}()
	wg.Wait()
	if errB != nil || bRuns != 2 {
		t.Fatalf("B: err %v after %d runs, want green after 2 (rebuilt under it: run again, uncounted)", errB, bRuns)
	}
	if emptied(errA) != nil || errA == nil || !strings.Contains(errA.Error(), "alpha.txt") || aRuns != 2 {
		t.Fatalf("A: err %v after %d runs, want an ordinary failure naming alpha.txt after 2", errA, aRuns)
	}
	if fd.gen != 1 {
		t.Fatalf("the folder was rebuilt %d times, want 1", fd.gen)
	}
}
