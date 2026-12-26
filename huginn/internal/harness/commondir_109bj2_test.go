package harness

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// 109bj2: a delivery asks git for a folder's repository once, and not at all
// for a folder that is gone. Board of Seid: 60 to 70 'git rev-parse
// --git-common-dir', one per known session folder, most of them gone or the
// same, cost 1.5 to 2 s on the screen's thread.

// countingGit puts a git first on PATH that logs each call's arguments and
// runs the real one. calls reads the log.
func countingGit(t *testing.T) (calls func() []string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the counting git is a shell script")
	}
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	dir, log := t.TempDir(), filepath.Join(t.TempDir(), "calls")
	script := "#!/bin/sh\necho \"$*\" >> '" + log + "'\nexec '" + real + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func() []string {
		b, _ := os.ReadFile(log)
		return strings.Fields(strings.ReplaceAll(strings.TrimSpace(string(b)), "\n", "\x00"))
	}
}

func repoAt(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if out, err := exec.Command("git", "-C", dir, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	return dir
}

func TestGitCommonDirAsksGitOncePerFolder(t *testing.T) {
	repo := repoAt(t)
	calls := countingGit(t)
	first := GitCommonDir(repo)
	for i := 0; i < 5; i++ {
		if got := GitCommonDir(repo); got != first || got == "" {
			t.Fatalf("call %d: %q, want %q", i, got, first)
		}
	}
	if n := countCalls(calls(), "--git-common-dir"); n != 1 {
		t.Fatalf("git asked %d times for one folder, want 1", n)
	}
	// InRepo asks for the folder and the board: both once, however often.
	other := repoAt(t)
	for i := 0; i < 5; i++ {
		InRepo(other, repo)
		InRepo(repo, repo)
	}
	if n := countCalls(calls(), "--git-common-dir"); n != 2 {
		t.Fatalf("git asked %d times for two folders, want 2", n)
	}
}

func TestGitCommonDirDoesNotAskGitForAFolderThatIsGone(t *testing.T) {
	calls := countingGit(t)
	gone := filepath.Join(t.TempDir(), "no", "such", "folder")
	if got := GitCommonDir(gone); got != "" {
		t.Fatalf("a folder that is gone has common dir %q", got)
	}
	if InRepo(gone, repoAt(t)) {
		t.Fatal("a folder that is gone is in the repository")
	}
	if n := countCalls(calls(), gone); n != 0 {
		t.Fatalf("git was asked %d times about a folder that is gone", n)
	}
}

func countCalls(lines []string, sub string) int {
	n := 0
	for _, l := range lines {
		if strings.Contains(l, sub) {
			n++
		}
	}
	return n
}
