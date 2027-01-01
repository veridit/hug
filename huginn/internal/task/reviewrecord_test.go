package task

import (
	"strings"
	"testing"
)

// 33yvtg step A: the review record, the separate context, the marker.

// who is a session a test switches between.
type who struct {
	s  RunSession
	ok bool
}

func (w *who) of() (RunSession, bool) { return w.s, w.ok }

func workedStore(t *testing.T) (*Store, string, *who) {
	t.Helper()
	s, id := answerStore(t)
	cur := &who{s: RunSession{ID: "pig:w1"}, ok: true}
	s.SessionOf = cur.of
	s.Model = "claude-opus-5-6/high"
	s.Actor = "nautilus"
	if _, e := s.TakeAs(id, "nautilus", "claude-opus-5-5"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Check(id, 1); e != nil {
		t.Fatal(e)
	}
	return s, id, cur
}

func TestAnswerWritesTheReviewRecord(t *testing.T) {
	s, id, cur := workedStore(t)
	s.Actor, cur.s = "sheep", RunSession{ID: "pig:rev1", Ancestors: []string{"pig:base"}}
	if _, e := s.Review(id, "sheep", ""); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Answer(id, "APPROVE abc1234def", "sheep"); e != nil {
		t.Fatal(e)
	}
	tk, text := readTask(t, s, id)
	want := "- 2026-11-17T13:30Z review 1 by sheep: approve abc1234def, findings unknown, model claude-opus-5-6/high, session pig:rev1, context separate"
	if !strings.Contains(text, "## Reviews\n"+want+"\n") {
		t.Fatalf("no record line in:\n%s", text)
	}
	if len(tk.Reviews) != 1 || tk.Reviews[0] != (ReviewRecord{N: 1, At: "2026-11-17T13:30Z", By: "sheep", Verdict: "approve", SHA: "abc1234def", Findings: "unknown", Model: "claude-opus-5-6/high", Session: "pig:rev1", Context: "separate"}) {
		t.Fatalf("parsed: %+v", tk.Reviews)
	}
}

func TestAmendRecordsTheShaAndTheFindingsItCounts(t *testing.T) {
	s, id, cur := workedStore(t)
	s.Actor, cur.s = "sheep", RunSession{ID: "pig:rev1"}
	if _, e := s.Review(id, "sheep", ""); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Answer(id, "AMEND f94c8f585, 2 findings\n1. the test proves nothing", "sheep"); e != nil {
		t.Fatal(e)
	}
	tk, _ := readTask(t, s, id)
	if len(tk.Reviews) != 1 || tk.Reviews[0].Verdict != "amend" || tk.Reviews[0].SHA != "f94c8f585" || tk.Reviews[0].Findings != "2" {
		t.Fatalf("record: %+v", tk.Reviews)
	}
	// A second review is number 2.
	if _, e := s.Review(id, "sheep", ""); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Answer(id, "looks right", "sheep"); e != nil {
		t.Fatal(e)
	}
	tk, _ = readTask(t, s, id)
	if len(tk.Reviews) != 2 || tk.Reviews[1].N != 2 || tk.Reviews[1].Verdict != "approve" || tk.Reviews[1].SHA != "none" {
		t.Fatalf("second record: %+v", tk.Reviews)
	}
}

func TestTheWorkingSessionIsRecordedOncePerHolderSession(t *testing.T) {
	s, id, cur := workedStore(t) // the tick above wrote it
	note := func() {
		t.Helper()
		if _, e := s.Note(id, "x"); e != nil {
			t.Fatal(e)
		}
	}
	note()
	tk, _ := readTask(t, s, id)
	if len(tk.Sessions) != 1 || tk.Sessions[0].Session != "pig:w1" || tk.Sessions[0].By != "nautilus" {
		t.Fatalf("after two writes by one session: %+v", tk.Sessions)
	}
	cur.s = RunSession{ID: "pig:w2", Ancestors: []string{"pig:w1", "pig:base"}}
	note()
	tk, text := readTask(t, s, id)
	if len(tk.Sessions) != 2 || strings.Join(tk.Sessions[1].Ancestors, ",") != "pig:w1,pig:base" || !strings.Contains(text, " session pig:w2 by nautilus from pig:w1,pig:base\n") {
		t.Fatalf("a second session: %+v\n%s", tk.Sessions, text)
	}
	// Not a holder: nothing is recorded.
	s.Actor, cur.s = "sheep", RunSession{ID: "pig:rev1"}
	note()
	if tk, _ = readTask(t, s, id); len(tk.Sessions) != 2 {
		t.Fatalf("a writer who does not hold the task was recorded: %+v", tk.Sessions)
	}
}

func TestContextOf(t *testing.T) {
	workers := []WorkSession{{Session: "pig:w1"}, {Session: "jcode:session_panda_1_ab"}}
	for _, c := range []struct {
		name string
		r    RunSession
		ok   bool
		want string
	}{
		{"the same session", RunSession{ID: "pig:w1"}, true, "same"},
		{"the same session under another name is still the same", RunSession{ID: "jcode:session_panda_1_ab"}, true, "same"},
		{"a fork of a working session", RunSession{ID: "pig:r", Ancestors: []string{"pig:x", "pig:w1"}}, true, "same"},
		{"a fork of the base the worker was also forked from", RunSession{ID: "pig:r", Ancestors: []string{"pig:base"}}, true, "separate"},
		{"a fresh session", RunSession{ID: "claude:r"}, true, "separate"},
		{"a person", RunSession{ID: "person:jhf", Person: true}, true, "separate"},
		{"none found", RunSession{}, false, "unknown"},
		{"found but empty", RunSession{}, true, "unknown"},
	} {
		if got := ContextOf(workers, c.r, c.ok); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	if got := ContextOf(nil, RunSession{ID: "pig:r"}, true); got != "separate" {
		t.Errorf("a task with no recorded work session: %q, want separate", got)
	}
}

func TestAReviewFromTheWorkersSessionIsRecordedSame(t *testing.T) {
	s, id, cur := workedStore(t)
	s.Actor = "sheep" // another name, the same session pig:w1
	if _, e := s.Review(id, "sheep", ""); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Answer(id, "APPROVE abc1234", "sheep"); e != nil {
		t.Fatal(e)
	}
	tk, _ := readTask(t, s, id)
	if len(tk.Reviews) != 1 || tk.Reviews[0].Context != "same" || cur.s.ID != tk.Reviews[0].Session {
		t.Fatalf("record: %+v", tk.Reviews)
	}
}

func TestAReviewWithNoSessionIsUnknownAndSaysHowToFixIt(t *testing.T) {
	s, id, cur := workedStore(t)
	s.Actor, cur.ok = "sheep", false
	if _, e := s.Review(id, "sheep", ""); e != nil {
		t.Fatal(e)
	}
	r, e := s.Answer(id, "APPROVE abc1234", "sheep")
	if e != nil {
		t.Fatal(e)
	}
	tk, _ := readTask(t, s, id)
	if len(tk.Reviews) != 1 || tk.Reviews[0].Context != "unknown" || tk.Reviews[0].Session != "unknown" {
		t.Fatalf("record: %+v", tk.Reviews)
	}
	if !strings.Contains(r.Said, "does not count") || !strings.Contains(r.Said, "fix: ") {
		t.Fatalf("said %q", r.Said)
	}
}

func TestACoordinatorCanReviewAParkedTaskWithoutResumingIt(t *testing.T) {
	s, id, _ := workedStore(t)
	if _, e := s.Wait(id, "CI run 9", "nautilus"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Review(id, "sheep", ""); e != nil {
		t.Fatalf("review of a waiting task refused: %v", e)
	}
	tk, _ := readTask(t, s, id)
	if tk.Stage != "waiting" || tk.Fields["review_by"] != "sheep" {
		t.Fatalf("after review: stage %q, review_by %q (it must stay parked and ask sheep)", tk.Stage, tk.Fields["review_by"])
	}
	if d, _ := s.Get(id); len(d.Findings) != 0 || len(derivedFindings([]Task{d.Task})) != 0 {
		t.Fatalf("a parked task under review is a lint finding: %+v %+v", d.Findings, derivedFindings([]Task{d.Task}))
	}
	if _, e := s.Answer(id, "APPROVE abc1234", "sheep"); e != nil {
		t.Fatalf("answer on a waiting task: %v", e)
	}
	tk, _ = readTask(t, s, id)
	if tk.Stage != "waiting" || tk.Fields["review_by"] != "" || tk.Fields["waiting_on"] == "" {
		t.Fatalf("after answer: stage %q, fields %v (it must still wait on CI)", tk.Stage, tk.Fields)
	}
}

func TestAnAskedTaskStillCannotBeReviewed(t *testing.T) {
	s, id, _ := workedStore(t)
	if _, e := s.Ask(id, Question{What: "which?", For: "jhf"}, "nautilus"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Review(id, "sheep", ""); e == nil || !strings.Contains(e.Error(), "fix: hug task resume "+id) {
		t.Fatalf("review of an asked task: %v", e)
	}
}

func TestCounting(t *testing.T) {
	has := func(anc, desc string) bool { return anc == "c1c1c1c" && desc == "d2d2d2d" } // d2 contains c1
	rec := func(by, verdict, sha, ctx, at string) ReviewRecord {
		return ReviewRecord{N: 1, At: at, By: by, Verdict: verdict, SHA: sha, Findings: "0", Model: "m", Session: "pig:r", Context: ctx}
	}
	base := Task{ID: "t", Assignee: []string{"panda"}, HeldBy: []string{"panda", "snake"}}
	with := func(f func(*Task)) Task { t := base; f(&t); return t }
	cases := []struct {
		name  string
		t     Task
		tip   string
		since string
		want  bool
	}{
		{"no review", base, "c1c1c1c", "", false},
		{"a separate approval of the tip", with(func(t *Task) {
			t.Reviews = []ReviewRecord{rec("sheep", "approve", "c1c1c1c", "separate", "2026-12-25T10:00")}
		}), "c1c1c1c", "", true},
		{"an approval of a commit that contains the tip", with(func(t *Task) {
			t.Reviews = []ReviewRecord{rec("sheep", "approve", "d2d2d2d", "separate", "2026-12-25T10:00")}
		}), "c1c1c1c", "", true},
		{"a commit made after the approval", with(func(t *Task) {
			t.Reviews = []ReviewRecord{rec("sheep", "approve", "c1c1c1c", "separate", "2026-12-25T10:00")}
		}), "e3e3e3e", "", false},
		{"the author's own approval", with(func(t *Task) {
			t.Reviews = []ReviewRecord{rec("panda", "approve", "c1c1c1c", "separate", "2026-12-25T10:00")}
		}), "c1c1c1c", "", false},
		{"a name that once held the task, in a separate context (a fresh session)", with(func(t *Task) {
			t.Reviews = []ReviewRecord{rec("snake", "approve", "c1c1c1c", "separate", "2026-12-25T10:00")}
		}), "c1c1c1c", "", true},
		{"a name that once held the task, in the same context", with(func(t *Task) {
			t.Reviews = []ReviewRecord{rec("snake", "approve", "c1c1c1c", "same", "2026-12-25T10:00")}
		}), "c1c1c1c", "", false},
		{"an old APPROVE by a name that once held the task", with(func(t *Task) {
			t.ApprovedSHA, t.ApprovedBy, t.ApprovedAt = "c1c1c1c", "snake", "2026-12-25T10:00"
		}), "c1c1c1c", "", false},
		{"the same context", with(func(t *Task) {
			t.Reviews = []ReviewRecord{rec("sheep", "approve", "c1c1c1c", "same", "2026-12-25T10:00")}
		}), "c1c1c1c", "", false},
		{"an unknown context", with(func(t *Task) {
			t.Reviews = []ReviewRecord{rec("sheep", "approve", "c1c1c1c", "unknown", "2026-12-25T10:00")}
		}), "c1c1c1c", "", false},
		{"an amend after an approval", with(func(t *Task) {
			t.Reviews = []ReviewRecord{rec("sheep", "approve", "c1c1c1c", "separate", "2026-12-25T10:00"), rec("sheep", "amend", "c1c1c1c", "separate", "2026-12-25T11:00")}
		}), "c1c1c1c", "", false},
		{"an approval that names no commit, for work with a commit", with(func(t *Task) {
			t.Reviews = []ReviewRecord{rec("sheep", "approve", "none", "separate", "2026-12-25T10:00")}
		}), "c1c1c1c", "", false},
		{"work with no commit, reviewed after the request", with(func(t *Task) {
			t.Reviews = []ReviewRecord{rec("sheep", "approve", "none", "separate", "2026-12-25T10:00")}
		}), "", "2026-12-25T09:00", true},
		{"work with no commit, reviewed before the request", with(func(t *Task) {
			t.Reviews = []ReviewRecord{rec("sheep", "approve", "none", "separate", "2026-12-25T10:00")}
		}), "", "2026-12-25T10:30", false},
		{"an old APPROVE with a SHA by another name", with(func(t *Task) {
			t.ApprovedSHA, t.ApprovedBy, t.ApprovedAt = "c1c1c1c", "crab", "2026-12-25T10:00"
		}), "c1c1c1c", "", true},
		{"an old APPROVE by the assignee", with(func(t *Task) {
			t.ApprovedSHA, t.ApprovedBy, t.ApprovedAt = "c1c1c1c", "panda", "2026-12-25T10:00"
		}), "c1c1c1c", "", false},
		{"an old APPROVE of an older commit", with(func(t *Task) {
			t.ApprovedSHA, t.ApprovedBy, t.ApprovedAt = "a0a0a0a", "crab", "2026-12-25T10:00"
		}), "c1c1c1c", "", false},
		{"a record newer than an old APPROVE decides", with(func(t *Task) {
			t.ApprovedSHA, t.ApprovedBy, t.ApprovedAt = "c1c1c1c", "crab", "2026-12-25T10:00"
			t.Reviews = []ReviewRecord{rec("sheep", "amend", "c1c1c1c", "separate", "2026-12-25T11:00")}
		}), "c1c1c1c", "", false},
	}
	for _, c := range cases {
		if _, got := Counting(c.t, c.tip, has, c.since); got != c.want {
			t.Errorf("%s: counts %v, want %v", c.name, got, c.want)
		}
	}
}

func TestReviewsAndSessionsMergeLikeHistory(t *testing.T) {
	line := func(n, by string) string {
		return "- 2026-12-25T10:0" + n + " review " + n + " by " + by + ": approve abc1234, findings 0, model m, session pig:r" + n + ", context separate\n"
	}
	file := func(extra ...string) []byte {
		return []byte("---\nid: zzzzzz\nstate: doing\n---\n\n# T\n\n## Goal\n\nG\n\n## Acceptance\n\n- [x] one\n\n## Reviews\n\n" + strings.Join(extra, "") + "\n## History\n\n- 2026-12-25T09:00 todo -> doing/active (take)\n")
	}
	base, ours, theirs := file(), file(line("1", "sheep")), file(line("2", "crab"))
	got, kept, err := MergeTask("z/zzzzzz.md", base, ours, theirs, MergeSide{})
	if err != nil || len(kept) != 0 {
		t.Fatalf("merge: %v kept %v", err, kept)
	}
	if !strings.Contains(string(got), line("1", "sheep")) || !strings.Contains(string(got), line("2", "crab")) {
		t.Fatalf("a review line was lost:\n%s", got)
	}
}

// The ancestors of a session are looked up (they list session files) only
// when the session is recorded, not on every write of a recorded one.
func TestAncestorsAreReadOnlyWhenASessionIsRecorded(t *testing.T) {
	s, id := answerStore(t)
	cur := &who{s: RunSession{ID: "pig:w1"}, ok: true}
	s.SessionOf, s.Actor = cur.of, "nautilus"
	var asked []string
	s.AncestorsOf = func(id string) []string { asked = append(asked, id); return []string{"pig:base"} }
	if _, e := s.TakeAs(id, "nautilus", "claude-opus-5-5"); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 3; i++ {
		if _, e := s.Note(id, "x"); e != nil {
			t.Fatal(e)
		}
	}
	if len(asked) != 1 || asked[0] != "pig:w1" {
		t.Fatalf("ancestors asked %v, want once for pig:w1", asked)
	}
	tk, _ := readTask(t, s, id)
	if len(tk.Sessions) != 1 || strings.Join(tk.Sessions[0].Ancestors, ",") != "pig:base" {
		t.Fatalf("sessions %+v", tk.Sessions)
	}
	// A reviewer forked from the worker's session reads as the same context.
	s.Actor, cur.s = "sheep", RunSession{ID: "pig:r"}
	s.AncestorsOf = func(string) []string { return []string{"pig:w1"} }
	if _, e := s.Review(id, "sheep", ""); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Answer(id, "APPROVE abc1234", "sheep"); e != nil {
		t.Fatal(e)
	}
	if tk, _ = readTask(t, s, id); len(tk.Reviews) != 1 || tk.Reviews[0].Context != "same" {
		t.Fatalf("a fork of the worker's session: %+v", tk.Reviews)
	}
}

// A parked task under review keeps the review through everything that ends
// its wait, until the reviewer answers (33yvtg, crab's finding 4).
func parkedUnderReview(t *testing.T, plain bool) (*Store, string) {
	t.Helper()
	setClock(t, 2026, 11, 18)
	s := &Store{Root: t.TempDir()}
	id := doingTask(t, s, "zzzzzz", "kestrel")
	if plain {
		if _, e := s.WaitUntil(id, "look again", "2026-11-20", "kestrel"); e != nil {
			t.Fatal(e)
		}
	} else if _, e := s.AskAfter(id, Question{What: "still wanted?", For: "crab"}, "2026-11-20", "kestrel"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Review(id, "sheep", ""); e != nil {
		t.Fatal(e)
	}
	return s, id
}

func stillUnderReview(t *testing.T, s *Store, id, what string) {
	t.Helper()
	tk, raw := load(t, s, id)
	if tk.Fields["review_by"] != "sheep" || tk.Fields["review_since"] == "" {
		t.Fatalf("%s lost the review: %v\n%s", what, tk.Fields, raw)
	}
	d, _ := s.Get(id)
	if f := derivedFindings([]Task{d.Task}); len(f) != 0 || len(d.Findings) != 0 {
		t.Fatalf("%s: lint findings %+v %+v", what, f, d.Findings)
	}
}

func TestResumeKeepsAPendingReview(t *testing.T) {
	s, id := parkedUnderReview(t, true)
	if _, e := s.Resume(id); e != nil {
		t.Fatal(e)
	}
	stillUnderReview(t, s, id, "resume")
	if tk, _ := load(t, s, id); tk.Stage != "review" {
		t.Fatalf("after resume the stage is %q, want review", tk.Stage)
	}
	if _, e := s.Answer(id, "APPROVE abc1234", "sheep"); e != nil {
		t.Fatalf("the reviewer cannot answer after the resume: %v", e)
	}
}

func TestAWakeKeepsAPendingReview(t *testing.T) {
	s, id := parkedUnderReview(t, true)
	setClock(t, 2026, 11, 21)
	if r, e := s.Wake(id); e != nil || !r.Changed {
		t.Fatalf("wake: changed %v, %v", r.Changed, e)
	}
	stillUnderReview(t, s, id, "a wake")
	if tk, _ := load(t, s, id); tk.Stage != "review" || tk.Fields["waiting_on"] != "" {
		t.Fatalf("after the wake: stage %q, fields %v", tk.Stage, tk.Fields)
	}
}

func TestAWakeIntoAQuestionKeepsAPendingReview(t *testing.T) {
	s, id := parkedUnderReview(t, false)
	setClock(t, 2026, 11, 21)
	if r, e := s.Wake(id); e != nil || !r.Changed {
		t.Fatalf("wake: changed %v, %v", r.Changed, e)
	}
	stillUnderReview(t, s, id, "a wake into a question")
	tk, _ := load(t, s, id)
	if tk.Stage != "asked" || tk.Fields["waiting_on"] != "" {
		t.Fatalf("after the wake: stage %q, fields %v (the question is asked, the wait is over)", tk.Stage, tk.Fields)
	}
	// Answering the question leaves the review for its reviewer.
	if _, e := s.Answer(id, "yes, still wanted", "crab"); e != nil {
		t.Fatal(e)
	}
	stillUnderReview(t, s, id, "the answer to the question")
	if tk, _ = load(t, s, id); tk.Stage != "review" {
		t.Fatalf("after the answer: stage %q, want review", tk.Stage)
	}
}
