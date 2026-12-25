package task

import (
	"encoding/json"
	"github.com/veridit/hug/huginn/gitbranch"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// 5dvty2: one command asks "is the approved work on origin/main" for every
// task it looks at (busy.go handedOff, the next: line, done's refusal); the
// answers cost git processes (about 6 ms each) and cannot differ inside one
// process unless this very process moved a ref.

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	c := exec.Command("git", append([]string{"-C", dir}, args...)...)
	c.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	out, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// gitStarts counts the git processes f starts, by Trace2 (as the cli's
// gitCounter does): git's own children carry a SID with a slash.
func gitStarts(t *testing.T, f func()) int {
	t.Helper()
	log := filepath.Join(t.TempDir(), "calls")
	if err := os.WriteFile(log, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_TRACE2_PARENT_SID", "")
	t.Setenv("GIT_TRACE2_EVENT", log)
	f()
	b, _ := os.ReadFile(log)
	n := 0
	for _, line := range strings.Split(string(b), "\n") {
		var e struct{ Event, SID string }
		if json.Unmarshal([]byte(line), &e) == nil && e.Event == "start" && !strings.Contains(e.SID, "/") {
			n++
		}
	}
	return n
}

// approvedUnlanded is a repository whose origin/main lacks the approved
// commit, and the task document that names it.
func approvedUnlanded(t *testing.T) (repo, sha string, d *Document) {
	t.Helper()
	repo = t.TempDir()
	gitIn(t, repo, "init", "-q", "-b", "main")
	gitIn(t, repo, "commit", "-q", "--allow-empty", "-m", "base")
	gitIn(t, repo, "update-ref", "refs/remotes/origin/main", "HEAD")
	gitIn(t, repo, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	gitIn(t, repo, "commit", "-q", "--allow-empty", "-m", "work")
	sha = gitIn(t, repo, "rev-parse", "HEAD")
	hist := "- 2026-12-23T10:00 answered review, by crab, for robin (doing/review -> doing/active):\n  > review by crab\n  APPROVE " + sha + " tests green\n"
	doc := "---\nid: \"5dvtyx\"\ntitle: \"T\"\nstate: \"doing\"\nstage: \"active\"\ntype: \"feature\"\npriority: \"high\"\nlabels: []\nassignee: [\"robin\"]\ncreated: \"2026-12-23\"\nupdated: \"2026-12-23\"\n---\n\n## Goal\ng\n\n## Purpose\np\n\n## Principle\nq\n\n## Acceptance\n- [x] a\n\n## Notes\n\n## History\n" + hist
	return repo, sha, Parse("0k.5dvtyx.t.md", []byte(doc))
}

// The second ask about the same approval starts no git process.
func TestUnlandedApprovalAsksGitOncePerProcess(t *testing.T) {
	repo, sha, d := approvedUnlanded(t)
	var got string
	first := gitStarts(t, func() { got, _ = unlandedApproval(d, repo) })
	if got != sha {
		t.Fatalf("setup: unlandedApproval = %q, want %q", got, sha)
	}
	if first == 0 {
		t.Fatal("setup: the first ask started no git process, so this test measures nothing")
	}
	second := gitStarts(t, func() { got, _ = unlandedApproval(d, repo) })
	if got != sha || second != 0 {
		t.Errorf("second ask: sha %q, %d git processes; want %q and 0 (the first started %d)", got, second, sha, first)
	}
}

// A ref this process moves is asked again: the same command lands the work
// (origin/main now holds the approved commit) and reads the answer once more.
func TestUnlandedApprovalSeesARefThisProcessMoved(t *testing.T) {
	repo, sha, d := approvedUnlanded(t)
	if got, _ := unlandedApproval(d, repo); got != sha {
		t.Fatalf("setup: unlandedApproval = %q, want %q", got, sha)
	}
	if err := moveRef(repo, "update-ref", "refs/remotes/origin/main", sha); err != nil {
		t.Fatal(err)
	}
	if got, _ := unlandedApproval(d, repo); got != "" {
		t.Errorf("after origin/main moved to %s: unlandedApproval = %q, want \"\" (a cached answer outlived the move)", sha[:7], got)
	}
}

func moveRef(repo string, args ...string) error {
	_, err := gitbranch.Ask(repo, args...)
	return err
}
