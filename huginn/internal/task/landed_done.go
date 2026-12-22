package task

import (
	"os/exec"
	"regexp"
	"strings"

	"github.com/veridit/hug/huginn/gitbranch"
	"github.com/veridit/hug/huginn/internal/land"
)

// z31v58: done refuses while the work is not on main. The newest review
// answer is read as hug land reads it: it opens with APPROVE and names a
// SHA. That SHA must be an ancestor of the local origin/main; nothing is
// fetched. A task with no such approval, or a repository with no
// origin/main, closes as it always did. A land that squashed or rebased has
// other SHAs: a note that names a commit ("hug land: on main SHA", deduce's
// "landed SHA on", a release's "shipped in TAG (SHA)") counts when that
// commit is on origin/main and was committed at or after the newest
// approval's minute, so an earlier round's note never excuses a later,
// unlanded approval. A note naming a commit git does not know counts for
// nothing.

var landedNotes = []*regexp.Regexp{
	regexp.MustCompile(`(?m)^hug land(?: \([^)]*\))?: on main ([0-9a-f]{7,40})\b`),
	regexp.MustCompile(`(?m)^landed ([0-9a-f]{7,40}) on `),
	regexp.MustCompile(`(?m)^shipped in \S+ \(([0-9a-f]{7,40})\)`),
}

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
	branch := gitbranch.DefaultBranch(repo)
	if branch == "" {
		return nil
	}
	ref := "refs/remotes/origin/" + branch
	git := func(args ...string) *exec.Cmd { return exec.Command("git", append([]string{"-C", repo}, args...)...) }
	if git("rev-parse", "--verify", "--quiet", ref).Run() != nil {
		return nil
	}
	if git("merge-base", "--is-ancestor", sha, ref).Run() == nil {
		return nil
	}
	notes := d.SectionText("Notes")
	for _, re := range landedNotes {
		for _, m := range re.FindAllStringSubmatch(notes, -1) {
			if git("merge-base", "--is-ancestor", m[1], ref).Run() != nil {
				continue // unknown to git, or not on origin/main
			}
			out, e := git("show", "-s", "--format=%cd", "--date=format-local:%Y-%m-%dT%H:%M", m[1]).Output()
			if e == nil && minute(string(out)) >= minute(a.At) {
				return nil
			}
		}
	}
	id := d.Task.ID
	return &Error{Kind: "not-landed", ID: id,
		Value: id + " is not done: its approved " + sha + " is not on origin/" + branch + " here (nothing is fetched; if it landed from another clone, git fetch origin first)",
		Fix:   "hug land " + id + " --model MODEL"}
}

// minute is a stamp's whole minute, "2006-01-02T15:04".
func minute(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 16 {
		s = s[:16]
	}
	return s
}
