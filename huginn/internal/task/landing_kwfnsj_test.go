package task

import (
	"strings"
	"testing"
)

// kwfnsj: a task is landing when its newest review answer approves with a
// SHA and no land note names that SHA, read from the file alone.
func TestLandingFromBoard(t *testing.T) {
	const sha = "a4f1e4f41234567"
	head := "- 2026-12-23T10:00 answered review, by crab, for robin (doing/review -> doing/active):\n  > review by crab\n  "
	approve := head + "APPROVE " + sha + " tests green\n"
	review := "- 2026-12-23T10:30 doing/active -> doing/review (review by crab)\n"
	amend := strings.Replace(head, "10:00", "10:40", 1) + "AMEND: rename X\n"
	cases := []struct {
		name, history, notes, want string
	}{
		{"approved, not landed", approve, "", sha},
		{"later AMEND", approve + amend, "", ""},
		{"a new review after the approval", approve + review, "", ""},
		{"approved again after an AMEND", approve + amend + strings.Replace(approve, "10:00", "10:50", 1), "", sha},
		{"landed note names it", approve, "hug land: on main a4f1e4f on 2026-12-23\n", ""},
		{"landed note, short sha of a 40", strings.Replace(approve, sha, "a4f1e4f41234567890a4f1e4f41234567890abcd", 1), "landed a4f1e4f on main 2026-12-23: x\n", ""},
		{"shipped note names it", approve, "shipped in v1 (a4f1e4f)\n", ""},
		{"a note naming another commit", approve, "landed 0123456 on main 2026-12-01: older round\n", sha},
		{"APPROVE with no SHA", head + "APPROVE looks right\n", "", ""},
		{"malformed: a word that is no SHA", head + "APPROVE zzzzzzz\n", "", ""},
		{"plain approval words, no SHA", head + "looks right\n", "", ""},
		{"no answer", "- 2026-12-23T09:00 todo/ready -> doing/active (take)\n", "", ""},
	}
	for _, c := range cases {
		doc := "---\nid: \"kwfnsj\"\ntitle: \"T\"\nstate: \"doing\"\nstage: \"active\"\ntype: \"feature\"\npriority: \"high\"\nlabels: []\nassignee: [\"robin\"]\ncreated: \"2026-12-23\"\nupdated: \"2026-12-23\"\n---\n\n## Goal\ng\n\n## Purpose\np\n\n## Principle\nq\n\n## Acceptance\n- [x] a\n\n## Notes\n" + c.notes + "\n## History\n" + c.history
		d := Parse("0k.kwfnsj.t.md", []byte(doc))
		if d.Task.Landing != c.want {
			t.Errorf("%s: Landing = %q, want %q", c.name, d.Task.Landing, c.want)
		}
	}
}
