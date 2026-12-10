package run

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/project"
	"github.com/veridit/hug/muninn/internal/recall"
)

// gitRepo makes a repository with one commit at dir and returns it.
func gitRepo(t *testing.T, dir string) string {
	t.Helper()
	for _, args := range [][]string{{"init", "-q", "-b", "main", dir}, {"-C", dir, "-c", "user.email=t@example.invalid", "-c", "user.name=t", "commit", "-q", "--allow-empty", "-m", "root"}} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Skipf("git: %v %s", err, out)
		}
	}
	return dir
}

// jpt1cq: a remember in a git checkout looked the project up with 6 git
// processes (rev-parse --show-toplevel and rev-list --max-parents=0 HEAD,
// three times), a recall with 2. A process forked while hug mcp's heap is
// large keeps that heap in its footprint: on a clone of Jørgen's store, 60 s
// after one remember, 171 MB with the forks, 46 MB without. While the
// checkout is unchanged, a later remember or recall forks no git at all.
func TestRememberForksNoGitWhenProjectUnchanged(t *testing.T) {
	home := memHome(t)
	t.Chdir(gitRepo(t, filepath.Join(home, "repo")))
	if out, errOut, code := runCLI(t, "", "remember", "jpt1cq: the first remember looks the project up"); code != 0 {
		t.Fatalf("remember: %d %s%s", code, out, errOut)
	}
	// Later: past the time a found project used to be kept (2 s), as a
	// remember on a real store or the next call of a session is. Waiting
	// longer can only make the check harder, never pass a fork.
	time.Sleep(2100 * time.Millisecond)
	children := childLog(t)
	before := project.GitRuns.Load()
	if out, errOut, code := runCLI(t, "", "remember", "jpt1cq: a later remember in the same checkout"); code != 0 || !strings.Contains(out, "remembered ") {
		t.Fatalf("remember: %d %s%s", code, out, errOut)
	}
	if _, errOut, code := runCLI(t, "", "recall", "a later remember"); code != 0 {
		t.Fatalf("recall: %d %s", code, errOut)
	}
	if n := project.GitRuns.Load() - before; n != 0 {
		t.Errorf("a remember and a recall in an unchanged checkout started %d git processes, want 0", n)
	}
	if got := children(); len(got) != 0 {
		t.Errorf("a remember and a recall in an unchanged checkout started child processes, want none:\n  %s", strings.Join(got, "\n  "))
	}
}

// childLog puts a logging wrapper first on PATH for every program the
// memory code starts by name (git: project, cond, holds, memshare; ps and
// lsof: harness/stalemcp) and returns what ran since. The other child, the
// detached project sync (project.SpawnSelf), is off under go test. On
// Windows (no sh) it logs nothing; project.GitRuns still counts there.
func childLog(t *testing.T) func() []string {
	t.Helper()
	if runtime.GOOS == "windows" {
		return func() []string { return nil }
	}
	bin, log := t.TempDir(), filepath.Join(t.TempDir(), "children")
	for _, name := range []string{"git", "ps", "lsof"} {
		real, err := exec.LookPath(name)
		if err != nil {
			continue
		}
		script := "#!/bin/sh\nprintf '%s\\n' \"" + name + " $*\" >> '" + log + "'\nexec '" + real + "' \"$@\"\n"
		if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func() []string {
		b, _ := os.ReadFile(log)
		if len(b) == 0 {
			return nil
		}
		return strings.Split(strings.TrimSpace(string(b)), "\n")
	}
}

// crab 08:28 (MUST 3): every child a remember starts runs at the beginning
// of the call, before the store is read, never after: a child started while
// the store's parse is on the heap keeps that heap in hug mcp's footprint.
// GIT_DIR makes every lookup ask git (nothing is read from files then), so
// children do run; none may start after the duplicate check read the store.
func TestRememberStartsChildrenOnlyBeforeTheStoreIsRead(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the child log is a POSIX sh wrapper")
	}
	home := memHome(t)
	repo := gitRepo(t, filepath.Join(home, "repo"))
	t.Chdir(repo)
	t.Setenv("GIT_DIR", filepath.Join(repo, ".git"))
	children, mark := childLogMarked(t)
	// Marked where the read begins, before the duplicate check parses the
	// store (finch's review of dbf631a2: a mark after the parse let a child
	// between the parse and the mark pass).
	real := ingest.SnapshotStarts
	t.Cleanup(func() { ingest.SnapshotStarts = real })
	ingest.SnapshotStarts = func() { mark("--- the store is read") }
	if out, errOut, code := runCLI(t, "", "remember", "jpt1cq: remembered with GIT_DIR set"); code != 0 {
		t.Fatalf("remember: %d %s%s", code, out, errOut)
	}
	log := children()
	at := slices.Index(log, "--- the store is read")
	if at < 0 {
		t.Fatalf("the store was never read? log:\n  %s", strings.Join(log, "\n  "))
	}
	if at == 0 {
		t.Fatalf("precondition: with GIT_DIR set the lookups should start git before the store is read")
	}
	if after := log[at+1:]; len(after) != 0 {
		t.Errorf("children started after the store was read:\n  %s", strings.Join(after, "\n  "))
	}
}

// childLogMarked is childLog with a mark the test writes into the same log.
func childLogMarked(t *testing.T) (func() []string, func(string)) {
	t.Helper()
	children := childLog(t)
	var path string
	for _, d := range filepath.SplitList(os.Getenv("PATH")) {
		if b, err := os.ReadFile(filepath.Join(d, "git")); err == nil && strings.Contains(string(b), ">> '") {
			s := string(b)
			path = s[strings.Index(s, ">> '")+4:]
			path = path[:strings.Index(path, "'")]
			break
		}
	}
	return children, func(m string) {
		f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		f.WriteString(m + "\n")
		f.Close()
	}
}

// The same for a recall: what it asks git (the project lookup) is asked
// before it reads the store, nothing after.
func TestRecallStartsChildrenOnlyBeforeTheStoreIsRead(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the child log is a POSIX sh wrapper")
	}
	home := memHome(t)
	repo := gitRepo(t, filepath.Join(home, "repo"))
	t.Chdir(repo)
	if out, errOut, code := runCLI(t, "", "remember", "jpt1cq: a memory for the recall to find"); code != 0 {
		t.Fatalf("remember: %d %s%s", code, out, errOut)
	}
	t.Setenv("GIT_DIR", filepath.Join(repo, ".git"))
	children, mark := childLogMarked(t)
	real := recall.Reading
	t.Cleanup(func() { recall.Reading = real })
	recall.Reading = func() { mark("--- the store is read") }
	if _, errOut, code := runCLI(t, "", "recall", "a memory for the recall"); code != 0 {
		t.Fatalf("recall: %d %s", code, errOut)
	}
	log := children()
	at := slices.Index(log, "--- the store is read")
	if at < 0 {
		t.Fatalf("the recall never read the store? log:\n  %s", strings.Join(log, "\n  "))
	}
	if at == 0 {
		t.Fatalf("precondition: with GIT_DIR set the project lookup should start git before the store is read")
	}
	if after := log[at+1:]; len(after) != 0 {
		t.Errorf("children started after the recall read the store:\n  %s", strings.Join(after, "\n  "))
	}
}
