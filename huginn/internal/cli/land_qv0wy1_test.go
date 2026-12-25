package cli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/internal/land"
)

// qv0wy1: when a task's work is on main, hug land and hug task done remove
// its worktree, its local branch and the remote branches of the task; hug
// task drop only lists them. Never-lose-work: a dirty or unpushed worktree, a
// branch with a newer tip, another task's longer name and a worktree a live
// member works in are kept and named with a fix: line.

// worktree adds the member's worktree for task id's branch, as hug team does.
func (f *landFix) worktree(id string) string {
	f.t.Helper()
	wt := filepath.Join(f.a.Cwd, ".hug", "wt", "w"+id+"-"+id)
	lgit(f.t, f.a.Cwd, "worktree", "add", "-q", wt, f.prefix+id)
	return wt
}

// pushRef pushes sha to the remote branch name.
func (f *landFix) pushRef(sha, name string) {
	f.t.Helper()
	lgit(f.t, f.a.Cwd, "push", "-q", "origin", sha+":refs/heads/"+name)
}

func (f *landFix) remoteHas(name string) bool {
	return lgit(f.t, f.origin, "for-each-ref", "refs/heads/"+name) != ""
}

func (f *landFix) localHas(name string) bool {
	return lgit(f.t, f.a.Cwd, "for-each-ref", "refs/heads/"+name) != ""
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

// Check 1: land removes the worktree, the local branch, ci/ID, ci/ID-failfirst
// and ci/ID-land, and keeps another task's ci/<ID>x.
func TestLandRemovesTheTasksWorktreeAndBranches(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, tip := f.task("Feature", "feature.txt", "feature\n")
	wt := f.worktree(id)
	f.pushRef(tip, "ci/"+id)
	f.pushRef(tip, "ci/"+id+"-failfirst")
	f.pushRef(tip, "ci/"+id+"x") // another task's branch, a longer name
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if exists(wt) {
		t.Fatalf("the worktree %s is still there after the land:\n%s", wt, out)
	}
	if f.localHas(id) {
		t.Fatalf("the local branch %s is still there:\n%s", id, out)
	}
	for _, n := range []string{id, "ci/" + id, "ci/" + id + "-failfirst", "ci/" + id + "-land"} {
		if f.remoteHas(n) {
			t.Fatalf("origin still has %s:\n%s", n, f.ciRefs())
		}
	}
	if !f.remoteHas("ci/" + id + "x") {
		t.Fatalf("ci/%sx belongs to another task and must stay:\n%s", id, out)
	}
}

// Check 2: what could be lost is kept and named, with a fix: line.
func TestLandKeepsWhatWouldLoseWork(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		setup func(f *landFix, id, wt string)
		busy  string
		// kept: the local worktree stays; remote: origin's branch ID stays
		remote bool
		want   string
	}{
		{name: "dirty", setup: func(f *landFix, id, wt string) {
			if err := os.WriteFile(filepath.Join(wt, "base.txt"), []byte("edited\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}, want: "dirty"},
		{name: "untracked", setup: func(f *landFix, id, wt string) {
			if err := os.WriteFile(filepath.Join(wt, "scratch.txt"), []byte("x\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}, want: "untracked"},
		{name: "unpushed", setup: func(f *landFix, id, wt string) {
			if err := os.WriteFile(filepath.Join(wt, "more.txt"), []byte("more\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			lgit(t, wt, "add", "-A")
			lgit(t, wt, "commit", "-q", "-m", "after the approval")
		}, want: "not on main"},
		{name: "a process in it", setup: func(f *landFix, id, wt string) {}, busy: "koala", want: "koala"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newLandFix(t, "")
			id, _ := f.task("Feature", "feature.txt", "feature\n")
			wt := f.worktree(id)
			c.setup(f, id, wt)
			if c.busy != "" {
				f.a.LandBusy = func(dir string) string {
					if strings.HasPrefix(dir, f.a.Cwd) {
						return c.busy
					}
					return ""
				}
			}
			code, out := f.land(id)
			if code != 0 {
				t.Fatalf("land: exit %d\n%s", code, out)
			}
			if !exists(wt) || !f.localHas(id) {
				t.Fatalf("the worktree or the local branch was removed; work could be lost:\n%s", out)
			}
			noDestructiveFix(t, out)
			if !strings.Contains(out, "kept "+wt) || !strings.Contains(out, c.want) || !strings.Contains(out, "fix: ") {
				t.Fatalf("the output must say kept %s, why (%q) and a fix: line:\n%s", wt, c.want, out)
			}
		})
	}
}

// A branch on origin with a newer tip than main has is kept and named; the
// ci/ branches at the old tip go.
func TestLandKeepsABranchWithANewerTip(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, tip := f.task("Feature", "feature.txt", "feature\n")
	f.pushRef(tip, "ci/"+id)
	f.pending(701, 1)
	f.onWait = func(n int) { // while CI runs, the worker pushes one more commit
		lgit(t, f.other, "fetch", "-q", "origin")
		lgit(t, f.other, "checkout", "-q", "-B", "newer", "origin/"+id)
		if err := os.WriteFile(filepath.Join(f.other, "newer.txt"), []byte("n\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		lgit(t, f.other, "add", "-A")
		lgit(t, f.other, "commit", "-q", "-m", "newer")
		lgit(t, f.other, "push", "-q", "origin", "HEAD:refs/heads/"+id)
	}
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if !f.remoteHas(id) {
		t.Fatalf("origin's %s has a commit main lacks and must stay:\n%s", id, out)
	}
	if !strings.Contains(out, "kept origin/"+id) || !strings.Contains(out, "fix: ") {
		t.Fatalf("the output must say kept origin/%s and a fix: line:\n%s", id, out)
	}
	if f.remoteHas("ci/" + id) {
		t.Fatalf("ci/%s is at the landed tip and must go", id)
	}
}

// Check 2, done: a task that landed by hand is cleaned by hug task done, and
// done says what it keeps.
func TestDoneCleansAfterALandByHandAndNamesWhatItKeeps(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	wt := f.worktree(id)
	if err := os.WriteFile(filepath.Join(wt, "base.txt"), []byte("edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out := f.land(id); code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	code, out := runText(f.a, "done", id, "--as", "w"+id, "--reflect", "none")
	if code != 0 {
		t.Fatalf("done: exit %d\n%s", code, out)
	}
	if !exists(wt) || !strings.Contains(out, "kept "+wt) || !strings.Contains(out, "dirty") || !strings.Contains(out, "fix: ") {
		t.Fatalf("done must keep the dirty worktree and say so with a fix: line:\n%s", out)
	}
	lgit(t, wt, "checkout", "--", ".")
	if code, out = runText(f.a, "done", id, "--as", "w"+id, "--reflect", "none"); code != 0 {
		t.Fatalf("done again: exit %d\n%s", code, out)
	}
	if exists(wt) || f.localHas(id) {
		t.Fatalf("done must remove the clean worktree and the local branch of a landed task:\n%s", out)
	}
}

// Check 3: drop lists the worktree and the branches and the command that
// removes them; it removes nothing.
func TestDropListsWhatExistsAndRemovesNothing(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, tip := f.task("Feature", "feature.txt", "feature\n")
	wt := f.worktree(id)
	f.pushRef(tip, "ci/"+id)
	code, out := runText(f.a, "drop", id, "not needed")
	if code != 0 {
		t.Fatalf("drop: exit %d\n%s", code, out)
	}
	for _, want := range []string{wt, "branch " + id, "origin/" + id, "origin/ci/" + id, "remove: "} {
		if !strings.Contains(out, want) {
			t.Fatalf("drop must list %q:\n%s", want, out)
		}
	}
	if !exists(wt) || !f.localHas(id) || !f.remoteHas(id) || !f.remoteHas("ci/"+id) {
		t.Fatalf("drop removed something; it must keep everything by default")
	}
}

// A task whose approved tip is not on main loses nothing: not its worktree,
// its branches or its ci/ branches, even when they sit at the approved tip.
func TestCleanupKeepsAnUnlandedTask(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, tip := f.task("Feature", "feature.txt", "feature\n")
	wt := f.worktree(id)
	f.pushRef(tip, "ci/"+id)
	got := f.a.cleanEnv().Cleanup(context.Background(), land.Clean{ID: id, Branch: id, Approved: tip})
	if len(got) != 1 || !strings.HasPrefix(got[0], "kept everything of "+id) || !strings.Contains(got[0], "fix: hug land "+id) {
		t.Fatalf("want one kept line with a fix for the unlanded %s, got %q", id, got)
	}
	if !exists(wt) || !f.localHas(id) || !f.remoteHas(id) || !f.remoteHas("ci/"+id) {
		t.Fatalf("something of an unlanded task was removed: %q", got)
	}
}

// A local branch with a commit main lacks is kept, though no worktree has it.
func TestLandKeepsALocalBranchWithCommitsMainLacks(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	wt := f.worktree(id)
	if err := os.WriteFile(filepath.Join(wt, "more.txt"), []byte("more\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	lgit(t, wt, "add", "-A")
	lgit(t, wt, "commit", "-q", "-m", "after the approval")
	lgit(t, f.a.Cwd, "worktree", "remove", wt) // the worktree is gone; the commit is only on the local branch
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if !f.localHas(id) || !strings.Contains(out, "kept branch "+id) || !strings.Contains(out, "fix: ") {
		t.Fatalf("the local branch has a commit main lacks: keep it, say so with a fix: line:\n%s", out)
	}
}

// Only a worktree under .hug/wt/ is hug's to remove: one the owner made
// elsewhere for the branch is kept.
func TestLandKeepsAWorktreeOutsideHugWt(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	// The land names the path git gives, with links followed: on a Mac the
	// system's temp folder is one, /var -> /private/var (sggx9p).
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	wt := filepath.Join(dir, "mine")
	lgit(t, f.a.Cwd, "worktree", "add", "-q", wt, id)
	f.a.LandBusy = func(string) string { return "" }
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if !exists(wt) || !f.localHas(id) || !strings.Contains(out, "kept "+wt) || !strings.Contains(out, "fix: ") {
		t.Fatalf("a worktree outside .hug/wt/ must stay, named with a fix: line:\n%s", out)
	}
}

// The branch recorded at take is whatever branch the taker was on. Only a
// branch named for the task (its id as a whole token) is the task's: develop,
// and abc123x beside abc123, stay, are not named, and drop lists nothing.
func TestCleanupLeavesAForeignBranchAlone(t *testing.T) {
	for _, kind := range []string{"develop", "id+x"} {
		t.Run(kind, func(t *testing.T) {
			f := newLandFix(t, "")
			id := newTicket(t, f.a, "Feature")
			br := "develop"
			if kind == "id+x" {
				br = id + "x"
			}
			lgit(t, f.a.Cwd, "checkout", "-q", "-b", br, "main")
			if err := os.WriteFile(filepath.Join(f.a.Cwd, "feature.txt"), []byte("f\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			lgit(t, f.a.Cwd, "add", "-A")
			lgit(t, f.a.Cwd, "commit", "-q", "-m", "Feature ("+id+")")
			lgit(t, f.a.Cwd, "push", "-q", "origin", br)
			tip := lgit(t, f.a.Cwd, "rev-parse", "HEAD")
			lgit(t, f.a.Cwd, "checkout", "-q", "main")
			wt := filepath.Join(f.a.Cwd, ".hug", "wt", "w-"+br)
			lgit(t, f.a.Cwd, "worktree", "add", "-q", wt, br)
			f.a.LandBusy = func(string) string { return "" }
			w := "w" + id
			execute(t, f.a, "take", id, "--model", "test-model", "--as", w, "--branch", br)
			execute(t, f.a, "check", id, "1", "--as", w)
			execute(t, f.a, "review", id, "--by", "crab", "--as", w)
			f.answer(id, "APPROVE "+tip[:10]+" (CI 1 3/3)")
			code, out := f.land(id)
			if code != 0 {
				t.Fatalf("land: exit %d\n%s", code, out)
			}
			count := gitCounter(t)
			var dout string
			calls := count(func() { code, dout = runText(f.a, "done", id, "--as", w, "--reflect", "none") })
			for _, c := range calls {
				if strings.Contains(c, "ls-remote") || strings.Contains(c, "fetch") {
					t.Fatalf("done of a task on a branch that is not its own talked to origin: %q\n%s", c, strings.Join(calls, "\n"))
				}
			}
			if code != 0 {
				t.Fatalf("done: exit %d\n%s", code, dout)
			}
			if !f.remoteHas(br) || !f.localHas(br) || !exists(wt) {
				t.Fatalf("%s is not the task's branch and must stay (origin %v, here %v, worktree %v)\n%s\n%s", br, f.remoteHas(br), f.localHas(br), exists(wt), out, dout)
			}
			for _, o := range []string{out, dout} {
				for _, l := range strings.Split(o, "\n") {
					if (strings.HasPrefix(l, "removed") || strings.HasPrefix(l, "kept")) && strings.Contains(l, br) {
						t.Fatalf("the output names %s: %q", br, l)
					}
				}
			}
			if lines, rm := f.a.cleanEnv().Leftovers(context.Background(), land.Clean{ID: id, Branch: br}); len(lines) > 0 || rm != "" {
				t.Fatalf("drop would list %q and %q for a branch that is not the task's", lines, rm)
			}
		})
	}
}

// done is written before the cleanup; a git that hangs on origin costs the
// cleanup, not the done, and it says so with a fix: line.
func TestDoneCleanupGivesUpWhenOriginDoesNotAnswer(t *testing.T) {
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.worktree(id)
	f.a.LandBusy = func(string) string { return "busy" } // the land keeps the worktree
	if code, out := f.land(id); code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	script := "#!/bin/sh\ncase \"$*\" in *ls-remote*) exec sleep 60;; esac\nexec '" + real + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	f.a.CleanTimeout = 100 * time.Millisecond
	code, out := runText(f.a, "done", id, "--as", "w"+id, "--reflect", "none")
	if code != 0 {
		t.Fatalf("done: exit %d\n%s", code, out)
	}
	if !strings.Contains(out, "cleanup skipped: origin did not answer") || !strings.Contains(out, "fix: hug task done "+id) {
		t.Fatalf("done must say the cleanup was skipped, with a fix: line:\n%s", out)
	}
	if st := execute(t, f.a, "show", id)["task"].(Reply)["state"]; st != "done" {
		t.Fatalf("done was not written before the cleanup: state %v", st)
	}
}
