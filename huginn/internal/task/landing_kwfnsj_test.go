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
	oneLine := func(at, text string) string {
		return "- 2026-12-23T" + at + " answered review: \"review by crab\" -> \"" + text + "\", by crab, for robin (doing/review -> doing/active)\n"
	}
	cases := []struct {
		name, history, notes, want string
	}{
		{"approved, not landed", approve, "", sha},
		{"later AMEND", approve + amend, "", ""},
		{"a new review after the approval", approve + review, "", ""},
		{"approved again after an AMEND", approve + amend + strings.Replace(approve, "10:00", "10:50", 1), "", sha},
		{"landed note names it", approve, "hug land: on main a4f1e4f on 2026-12-23\n", ""},
		{"landed note, short sha of a 40", strings.Replace(approve, sha, "a4f1e4f41234567890a4f1e4f41234567890abcd", 1), "landed a4f1e4f on main 2026-12-23: x\n", ""},
		{"hug land's note names the replay of the approved tip", approve, "hug land (crab): step: replayed a4f1e4f41234567 as eff43272ff8d9201aa3a838f7133dc29a981a82d onto origin/main aca3249\nhug land (crab): on main eff43272ff8d9201aa3a838f7133dc29a981a82d (CI RUN 1, 15 jobs green)\n", ""},
		{"a red land attempt: replayed, not on main", approve, "hug land (crab): step: replayed a4f1e4f41234567 as eff43272ff8d9201aa3a838f7133dc29a981a82d onto origin/main aca3249\nhug land (crab): not landed: CI run 1 is red\n", sha},
		{"an earlier round's land note does not excuse a new approval", approve, "hug land (crab): step: replayed 1111111aaaa as 2222222bbbb onto origin/main aca3249\nhug land (crab): on main 2222222bbbb (CI RUN 1)\n", sha},
		{"shipped note names it", approve, "shipped in v1 (a4f1e4f)\n", ""},
		{"a note naming another commit", approve, "landed 0123456 on main 2026-12-01: older round\n", sha},
		{"APPROVE with no SHA", head + "APPROVE looks right\n", "", ""},
		{"malformed: a word that is no SHA", head + "APPROVE zzzzzzz\n", "", ""},
		{"plain approval words, no SHA", head + "looks right\n", "", ""},
		{"one-line form approves", oneLine("10:00", "APPROVE "+sha), "", sha},
		{"one-line AMEND after an approval", approve + oneLine("10:40", "AMEND: x"), "", ""},
		{"an answer line that does not read, after an approval", approve + "- 2026-12-23T10:40 answered review: \"q\" -> \"\\q\", by crab, for robin (doing/review -> doing/active)\n", "", ""},
		{"state done", approve, "", ""},
		{"no answer", "- 2026-12-23T09:00 todo/ready -> doing/active (take)\n", "", ""},
	}
	for _, c := range cases {
		state, stage := "doing", "active"
		if c.name == "state done" {
			state, stage = "done", ""
		}
		doc := "---\nid: \"kwfnsj\"\ntitle: \"T\"\nstate: \"" + state + "\"\nstage: \"" + stage + "\"\ntype: \"feature\"\npriority: \"high\"\nlabels: []\nassignee: [\"robin\"]\ncreated: \"2026-12-23\"\nupdated: \"2026-12-23\"\n---\n\n## Goal\ng\n\n## Purpose\np\n\n## Principle\nq\n\n## Acceptance\n- [x] a\n\n## Notes\n" + c.notes + "\n## History\n" + c.history
		d := Parse("0k.kwfnsj.t.md", []byte(doc))
		if d.Task.Landing != c.want {
			t.Errorf("%s: Landing = %q, want %q", c.name, d.Task.Landing, c.want)
		}
	}
}
