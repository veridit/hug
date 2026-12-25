package task

import "testing"

func TestNotReviewed(t *testing.T) {
	t.Parallel()
	rec := func(by, ctx string) []ReviewRecord {
		return []ReviewRecord{{N: 1, At: "2026-12-25T10:00", By: by, Verdict: "approve", SHA: "c1c1c1c", Findings: "0", Model: "m", Session: "pig:r", Context: ctx}}
	}
	base := Task{ID: "t", State: "done", Assignee: []string{"panda"}, Sessions: []WorkSession{{At: "2026-12-25T09:00", Session: "pig:w1", By: "panda"}}}
	with := func(f func(*Task)) Task { x := base; f(&x); return x }
	cases := []struct {
		name string
		t    Task
		want bool
	}{
		{"done, no review", base, true},
		{"done, worked before sessions were recorded: hug cannot know", with(func(x *Task) { x.Sessions = nil }), false},
		{"done, a separate approval", with(func(x *Task) { x.Reviews = rec("sheep", "separate") }), false},
		{"done, the author's own approval", with(func(x *Task) { x.Reviews = rec("panda", "separate") }), true},
		{"done, an approval from the same context", with(func(x *Task) { x.Reviews = rec("sheep", "same") }), true},
		{"done, an old APPROVE line", with(func(x *Task) { x.ApprovedBy, x.ApprovedAt, x.ApprovedSHA = "sheep", "2026-12-25T10:00", "c1c1c1c" }), false},
		{"doing, no review: not asked yet", with(func(x *Task) { x.State = "doing" }), false},
		{"dropped: nothing was finished", with(func(x *Task) { x.State = "dropped" }), false},
	}
	for _, c := range cases {
		if got := NotReviewed(c.t); got != c.want {
			t.Errorf("%s: NotReviewed = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestCoverage(t *testing.T) {
	t.Parallel()
	has := func(anc, desc string) bool { return anc == "c1c1c1c" && desc == "d2d2d2d" }
	r := func(by, sha string) []ReviewRecord {
		return []ReviewRecord{{N: 1, At: "2026-12-25T10:00", By: by, Verdict: "approve", SHA: sha, Findings: "0", Model: "m", Session: "pig:r", Context: "separate"}}
	}
	base := Task{ID: "t", State: "doing", Assignee: []string{"panda"}}
	with := func(f func(*Task)) Task { x := base; f(&x); return x }
	cases := []struct {
		name string
		t    Task
		tip  string
		want string
	}{
		{"no review", base, "c1c1c1c", CoverNone},
		{"the tip is approved", with(func(x *Task) { x.Reviews = r("sheep", "c1c1c1c") }), "c1c1c1c", CoverCovered},
		{"a later commit contains the tip", with(func(x *Task) { x.Reviews = r("sheep", "d2d2d2d") }), "c1c1c1c", CoverCovered},
		{"a commit after the approval", with(func(x *Task) { x.Reviews = r("sheep", "c1c1c1c") }), "e3e3e3e", CoverOlder},
		{"only the author approved", with(func(x *Task) { x.Reviews = r("panda", "c1c1c1c") }), "c1c1c1c", CoverNone},
	}
	for _, c := range cases {
		got, rec := Coverage(c.t, c.tip, has, "")
		if got != c.want {
			t.Errorf("%s: Coverage = %s, want %s", c.name, got, c.want)
		}
		if got == CoverCovered && rec.By != "sheep" {
			t.Errorf("%s: the covering review is by %q, want sheep", c.name, rec.By)
		}
	}
}
