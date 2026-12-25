package task

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/gitbranch"
)

// 5dvty2: one command asks "is the approved work on origin/main" for every
// task it looks at (busy.go handedOff, the next: line, done's refusal); the
// answers cost git processes (about 6 ms each). A pass over the board asks once
// (gitbranch.Facts); nothing is kept past the pass, because another process may
// land the work while this one lives on.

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

// Within one pass over the board the second ask about the same approval
// starts no git process.
func TestUnlandedApprovalAsksGitOncePerPass(t *testing.T) {
	repo, sha, d := approvedUnlanded(t)
	pass := gitbranch.NewFacts()
	var got string
	first := gitStarts(t, func() { got, _ = unlandedApprovalIn(pass, d, repo) })
	if got != sha {
		t.Fatalf("setup: unlandedApproval = %q, want %q", got, sha)
	}
	if first == 0 {
		t.Fatal("setup: the first ask started no git process, so this test measures nothing")
	}
	second := gitStarts(t, func() { got, _ = unlandedApprovalIn(pass, d, repo) })
	if got != sha || second != 0 {
		t.Errorf("second ask in the pass: sha %q, %d git processes; want %q and 0 (the first started %d)", got, second, sha, first)
	}
}

// Another process lands the work between two passes (a long-running hug mcp,
// tui or task wait): the next pass, and an ask outside any pass, see it.
func TestUnlandedApprovalSeesARefAnotherProcessMoved(t *testing.T) {
	repo, sha, d := approvedUnlanded(t)
	pass := gitbranch.NewFacts()
	if got, _ := unlandedApprovalIn(pass, d, repo); got != sha {
		t.Fatalf("setup: %q", got)
	}
	gitIn(t, repo, "update-ref", "refs/remotes/origin/main", sha) // plain git: not this process
	if got, _ := unlandedApprovalIn(gitbranch.NewFacts(), d, repo); got != "" {
		t.Errorf("a new pass: another process landed %s; still told it is not on main", sha[:7])
	}
	if got, _ := unlandedApproval(d, repo); got != "" {
		t.Errorf("outside a pass: another process landed %s; still told it is not on main", sha[:7])
	}
}

// The pass that decides who is busy (Store.Active) looks at every task of the
// name; the coordinator question is asked once for the tasks that share an
// approval, and asked again by the next pass.
func TestHandedOffAsksGitOncePerPass(t *testing.T) {
	repo, sha, d := approvedUnlanded(t)
	if err := os.WriteFile(filepath.Join(repo, "hug.toml"), []byte("[board]\ncoordinator = \"crab\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var tasks []Task
	for _, id := range []string{"5dvtya", "5dvtyb"} {
		b := strings.Replace(string(d.Bytes()), "5dvtyx", id, 1)
		path := "0k." + id + ".t.md"
		if err := os.WriteFile(filepath.Join(repo, path), []byte(b), 0o644); err != nil {
			t.Fatal(err)
		}
		tasks = append(tasks, Parse(path, []byte(b)).Task)
	}
	s := &Store{Root: repo}
	pass := s.handedOff("robin")
	var first, second bool
	n1 := gitStarts(t, func() { first = pass(tasks[0]) })
	n2 := gitStarts(t, func() { second = pass(tasks[1]) })
	if !first || !second || n1 == 0 || n2 != 0 {
		t.Errorf("handedOff pass: %v with %d git processes, then %v with %d; want true with some, then true with 0 (%s unlanded)", first, n1, second, n2, sha[:7])
	}
	if n3 := gitStarts(t, func() { _ = s.handedOff("robin")(tasks[0]) }); n3 == 0 {
		t.Error("the next pass started no git process: an answer outlived its pass")
	}
}
