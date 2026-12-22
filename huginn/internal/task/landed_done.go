package task

import (
	"os/exec"
	"regexp"

	"github.com/veridit/hug/huginn/gitbranch"
	"github.com/veridit/hug/huginn/internal/land"
)

// z31v58: done refuses while the work is not on main. The newest review
// answer is read as hug land reads it: it opens with APPROVE and names a
// SHA. That SHA must be an ancestor of the local origin/main; nothing is
// fetched. A task with no such approval, or a repository with no
// origin/main, closes as it always did. A land that squashed or rebased
// has other SHAs, so the note hug land writes ("on main SHA"), a deduce
// "landed" note or a release's "shipped in" counts as landed too.

var landNote = regexp.MustCompile(`(?m)^hug land( \([^)]*\))?: on main [0-9a-f]{7,40}\b`)

// notLandedRefusal is done's refusal of d, nil when done may go on.
func notLandedRefusal(d *Document, repo string) error {
	a := d.LastAnswer()
	if a == nil || a.Stage != "review" {
		return nil
	}
	sha, ok := land.ApprovedSHA(a.Text)
	if !ok || sha == "" {
		return nil
	}
	notes := d.SectionText("Notes")
	if d.Task.Landed || landNote.MatchString(notes) {
		return nil
	}
	branch := gitbranch.DefaultBranch(repo)
	if branch == "" {
		return nil
	}
	ref := "refs/remotes/origin/" + branch
	if exec.Command("git", "-C", repo, "rev-parse", "--verify", "--quiet", ref).Run() != nil {
		return nil
	}
	if exec.Command("git", "-C", repo, "merge-base", "--is-ancestor", sha, ref).Run() == nil {
		return nil
	}
	id := d.Task.ID
	return &Error{Kind: "not-landed", ID: id,
		Value: id + " is not done: its approved " + sha + " is not on origin/" + branch + " here (nothing is fetched; if it landed from another clone, git fetch origin first)",
		Fix:   "hug land " + id + " --model MODEL"}
}
