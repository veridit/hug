package board_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// hnax43: a fixture commit in this package starts no detached
// `git maintenance run --auto`. Without it a repository in t.TempDir can
// still be written by that process when the test ends, and the cleanup finds
// ".git: directory not empty".
func TestFixtureGitStartsNoMaintenance(t *testing.T) {
	trace := filepath.Join(t.TempDir(), "trace")
	t.Setenv("GIT_TRACE2_EVENT", trace)
	repo := t.TempDir()
	git(t, repo, "init", "-q", "-b", "main")
	git(t, repo, "commit", "-q", "--allow-empty", "-m", "init")
	b, err := os.ReadFile(trace)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"commit"`) {
		t.Fatalf("trace names no commit, the test would prove nothing:\n%s", b)
	}
	if n := strings.Count(string(b), `"git","maintenance","run","--auto"`); n != 0 {
		t.Fatalf("the fixture commit started git maintenance run --auto %d times; fix: call gitquiet.Setenv() in this package's TestMain (internal/gitquiet)", n)
	}
}
