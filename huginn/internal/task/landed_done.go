package task

import (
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

var landedNotes = []func() *regexp.Regexp{
	lazy(`(?m)^hug land(?: \([^)]*\))?: on main ([0-9a-f]{7,40})\b`),
	lazy(`(?m)^landed ([0-9a-f]{7,40}) on `),
	lazy(`(?m)^shipped in \S+ \(([0-9a-f]{7,40})\)`),
}

// unlandedApproval is the SHA of d's newest approval and the branch it is
// not on, "" when done may go on (no such approval, no origin/main, on
// main, or a land note that counts).
func unlandedApproval(d *Document, repo string) (sha, branch string) {
	return unlandedApprovalIn(nil, d, repo)
}

// unlandedApprovalIn is unlandedApproval with git's answers kept for the
// pass f (nil: asked each time).
func unlandedApprovalIn(f *gitbranch.Facts, d *Document, repo string) (sha, branch string) {
	a := d.LastAnswer()
	if a == nil || a.Stage != "review" {
		return "", ""
	}
	sha, ok := land.ApprovedSHA(a.Text)
	if !ok || sha == "" {
		return "", ""
	}
	branch = gitbranch.DefaultBranchIn(f, repo)
	if branch == "" {
		return "", ""
	}
	ref := "refs/remotes/origin/" + branch
	// A pass over the board asks this for each task it looks at (f).
	asks := func(args ...string) bool {
		return gitbranch.Remember(f, repo+"\x00"+strings.Join(args, "\x00"), func() bool {
			_, e := gitbranch.Ask(repo, args...)
			return e == nil
		})
	}
	if !asks("rev-parse", "--verify", "--quiet", ref) {
		return "", ""
	}
	if asks("merge-base", "--is-ancestor", sha, ref) {
		return "", ""
	}
	notes := d.SectionText("Notes")
	for _, re := range landedNotes {
		for _, m := range re().FindAllStringSubmatch(notes, -1) {
			if !asks("merge-base", "--is-ancestor", m[1], ref) {
				continue // unknown to git, or not on origin/main
			}
			out, e := gitbranch.Ask(repo, "show", "-s", "--format=%cd", "--date=format-local:%Y-%m-%dT%H:%M", m[1])
			if e == nil && minute(out) >= minute(a.At) {
				return "", ""
			}
		}
	}
	return sha, branch
}

// MemberLanding is the one decision behind what a member is told after an
// approval (p6t4r8): the coordinator who lands d's work, when reader is an
// assignee who is not the board's coordinator, the board has one, and the
// approval's SHA is not on main. "" otherwise: the coordinator, a board
// without one, work with no SHA or already on main hear and do as before.
// The delivered answer and done's refusal ask this; the next: line of a write or show reads it through NextOf.
func MemberLanding(d *Document, root, reader string) string {
	return MemberLandingIn(nil, d, root, reader)
}

// MemberLandingIn is MemberLanding within the pass f.
func MemberLandingIn(f *gitbranch.Facts, d *Document, root, reader string) string {
	coord, _ := Coordinator(root)
	coord = strings.TrimSpace(coord)
	if coord == "" || !IsAssignee(d.Task, reader) || SameName(coord, reader) {
		return ""
	}
	if sha, _ := unlandedApprovalIn(f, d, root); sha == "" {
		return ""
	}
	return coord
}

// NextOf is NextAt for a task read as a Document: a member whose approved
// work the coordinator lands is sent to its next own task, whatever the
// approval's words (an APPROVE with a SHA is not Task.Approval, Approves).
func NextOf(d *Document, root, who string) string {
	if MemberLanding(d, root, who) != "" {
		return "hug task next"
	}
	return NextAt(d.Task, root, who)
}

// MemberLandsLine is what the member reads, in the delivered answer and in
// done's refusal.
func MemberLandsLine(coord string) string {
	return "approved: " + coord + " lands it; nothing is left for you on this task."
}

// notLandedRefusal is done's refusal of d by actor, nil when done may go
// on. A member whose approval the coordinator lands is told so, with the
// fix that is true for it.
func notLandedRefusal(d *Document, repo, actor string) error {
	sha, branch := unlandedApproval(d, repo)
	if sha == "" {
		return nil
	}
	id := d.Task.ID
	if coord := MemberLanding(d, repo, actor); coord != "" {
		return &Error{Kind: "not-landed", ID: id,
			Value: id + " is not done here: " + strings.TrimPrefix(MemberLandsLine(coord), "approved: "),
			Fix:   "hug task next"}
	}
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
