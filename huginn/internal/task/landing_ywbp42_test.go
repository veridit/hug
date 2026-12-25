package task

import (
	"strings"
	"testing"
)

// ywbp42: an approved task waiting for the land is in the stage landing, as
// the row, the show and every reader of the stage see it, not active; an
// answer asking for changes or a new review makes it active again. No git:
// a bare new tip changes nothing (crab's ruling on check 2).
func TestStageIsLandingForAnApprovedTask(t *testing.T) {
	const sha = "a4f1e4f41234567"
	head := "- 2026-12-23T10:00 answered review, by crab, for robin (doing/review -> doing/active):\n  > review by crab\n  "
	approve := head + "APPROVE " + sha + " tests green\n"
	amend := strings.Replace(head, "10:00", "10:40", 1) + "AMEND: rename X\n"
	review := "- 2026-12-23T10:30 doing/active -> doing/review (review by crab)\n"
	cases := []struct{ name, stageLine, history, want string }{
		{"approved", "active", approve, "landing"},
		{"approved, the line already says landing", "landing", approve, "landing"},
		{"approved, then AMEND", "landing", approve + amend, "active"},
		{"approved, then a new review", "active", approve + review, "active"},
		{"no approval, a stale landing line", "landing", "- 2026-12-23T09:00 todo/ready -> doing/active (take)\n", "active"},
		{"not approved", "active", "- 2026-12-23T09:00 todo/ready -> doing/active (take)\n", "active"},
	}
	for _, c := range cases {
		doc := "---\nid: \"ywbp42\"\ntitle: \"T\"\nstate: \"doing\"\nstage: \"" + c.stageLine + "\"\ntype: \"feature\"\npriority: \"high\"\nlabels: []\nassignee: [\"robin\"]\ncreated: \"2026-12-23\"\nupdated: \"2026-12-23\"\n---\n\n## Goal\ng\n\n## Purpose\np\n\n## Principle\nq\n\n## Acceptance\n- [x] a\n\n## History\n" + c.history
		d := Parse("0k.ywbp42.t.md", []byte(doc))
		if d.Task.Stage != c.want {
			t.Errorf("%s: Stage = %q, want %q", c.name, d.Task.Stage, c.want)
		}
		if got := Stage(d.Task, nil); got != c.want {
			t.Errorf("%s: Stage() = %q, want %q", c.name, got, c.want)
		}
		if c.want == "landing" && d.Task.Fields["review_by"] != "" {
			t.Errorf("%s: review_by %q is set, so the reviewer's list would still hold it", c.name, d.Task.Fields["review_by"])
		}
		for _, f := range append(d.Findings, derivedFindings([]Task{d.Task})...) {
			if strings.Contains(f.Problem, "stage") {
				t.Errorf("%s: lint says %q", c.name, f.Problem)
			}
		}
	}
}
