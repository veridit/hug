package run

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/project"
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
