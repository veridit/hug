package task

import (
	"os"
	"strings"
	"testing"
)

// reviewedStore is a task nautilus took and ticked, handed to jhf for review
// (doing/review), the way the last tick does it.
func reviewedStore(t *testing.T) (*Store, string) {
	t.Helper()
	s, id := answerStore(t)
	if _, e := s.TakeAs(id, "nautilus", "claude-opus-5-5"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Check(id, 1); e != nil {
		t.Fatal(e)
	}
	askReview(t, s, id)
	return s, id
}

func askReview(t *testing.T, s *Store, id string) {
	t.Helper()
	if _, e := s.Review(id, "jhf", ""); e != nil {
		t.Fatal(e)
	}
}

// 8f9j4d: a review answer that starts AMEND or BLOCK is not a green light:
// every check holds, yet next names the amend and done refuses; a later
// APPROVE gives done back.
func TestAmendAnswerStopsDone(t *testing.T) {
	s, id := reviewedStore(t)
	if _, e := s.Answer(id, "AMEND: the holder path is still open", "jhf"); e != nil {
		t.Fatal(e)
	}
	d, _ := s.Get(id)
	if d.Task.Amend == nil || d.Task.Amend.By != "jhf" {
		t.Fatalf("no amend read: %+v", d.Task.Amend)
	}
	st := StepAt(d.Task, s.Root)
	if st.Kind != StepAmend || strings.Contains(st.Next, "task done") || strings.Contains(st.Cue, "Close it") {
		t.Fatalf("step after AMEND: %+v", st)
	}
	_, e := s.Done(id)
	if e == nil || !strings.Contains(e.Error(), "AMEND") || !strings.Contains(e.Error(), "fix: hug task review "+id+" --by jhf") {
		t.Fatalf("done after AMEND: %v", e)
	}
	// A new review answered APPROVE: done is the step again.
	askReview(t, s, id)
	if _, e := s.Answer(id, "APPROVE", "jhf"); e != nil {
		t.Fatal(e)
	}
	d, _ = s.Get(id)
	if d.Task.Amend != nil {
		t.Fatalf("amend survives an approval: %+v", d.Task.Amend)
	}
	if st := StepAt(d.Task, s.Root); st.Kind == StepAmend {
		t.Fatalf("step after APPROVE: %+v", st)
	}
	if _, e := s.Done(id); e != nil {
		t.Fatalf("done after APPROVE: %v", e)
	}
}

func TestReadAmend(t *testing.T) {
	block := func(by, text string) []string {
		return []string{"- 2026-11-27T10:00 answered review, by " + by + ", for wolf (doing/review -> doing/active):", "  > review by " + by, "  " + text}
	}
	cat := func(parts ...[]string) []string {
		var out []string
		for _, p := range parts {
			out = append(out, p...)
		}
		return out
	}
	take := []string{"- 2026-11-27T09:00 todo -> doing/active (take)"}
	cases := []struct {
		name string
		h    []string
		by   string
	}{
		{"amend", cat(take, block("finch", "AMEND, three paths open")), "finch"},
		{"block", cat(take, block("finch", "BLOCK: wrong design")), "finch"},
		{"lower case", cat(take, block("finch", "amend: rename")), "finch"},
		{"approve", cat(take, block("finch", "APPROVE")), ""},
		{"a word that starts with amend", cat(take, block("finch", "amendments are fine, looks right")), ""},
		{"amend in the middle", cat(take, block("finch", "looks right, no AMEND needed")), ""},
		{"amend then approve", cat(take, block("finch", "AMEND: x"), block("crab", "APPROVE")), ""},
		{"approve then amend", cat(take, block("crab", "APPROVE"), block("finch", "AMEND: x")), "finch"},
		{"a new review", cat(take, block("finch", "AMEND: x"), []string{"- 2026-11-27T11:00 doing/active -> doing/review (review)"}), ""},
		{"given back and taken again", cat(take, block("finch", "AMEND: x"), []string{"- 2026-11-27T11:00 doing/active -> todo/ready (give back; was assignee: crab)", "- 2026-11-27T11:01 todo/ready -> doing/active (take)"}), "finch"},
		{"a design answer", cat(take, []string{"- 2026-11-27T10:00 answered asked, by jhf, for wolf (doing/asked -> doing/active):", "  > q", "  AMEND"}), ""},
		{"old one-line answer", cat(take, []string{`- 2026-11-17T14:30 answered review: "review by finch" -> "AMEND: x", by finch, for wolf (doing/review -> doing/active)`}), "finch"},
	}
	for _, c := range cases {
		a := readAmend(c.h)
		got := ""
		if a != nil {
			got = a.By
		}
		if got != c.by {
			t.Errorf("%s: amend by %q, want %q (%+v)", c.name, got, c.by, a)
		}
	}
}

// The stale step and the board cue say the amend, not "every check holds".
func TestStaleStepOfAmendIsNotDone(t *testing.T) {
	tk := Task{ID: "abc123", Title: "T", State: "doing", Assignee: []string{"wolf"}, Acceptance: []Acceptance{{Text: "a", Checked: true}},
		Amend: &Amend{By: "finch", At: "2026-12-18T13:35", Text: "AMEND: x"}}
	why, fix := staleStep(tk, []Task{tk}, ChildIndex([]Task{tk}), StepConfig{}, nil)
	if strings.Contains(why, "every check holds") || strings.Contains(fix, "task done") || !strings.Contains(fix, "hug task review abc123 --by finch") {
		t.Fatalf("stale step: %q / %q", why, fix)
	}
}

// The todo reminder after the last tick does not say "close it" under an AMEND.
func TestGuideAfterLastTickUnderAmend(t *testing.T) {
	tk := Task{ID: "abc123", Title: "T", State: "doing", Assignee: []string{"wolf"}, Acceptance: []Acceptance{{Text: "a", Checked: true}}}
	if g := Guide("check", tk, []Task{tk}); len(g) != 1 || !strings.Contains(g[0], "close it") {
		t.Fatalf("without an amend: %q", g)
	}
	tk.Amend = &Amend{By: "finch", At: "2026-12-18T13:35", Text: "AMEND: x"}
	g := Guide("check", tk, []Task{tk})
	if len(g) != 1 || strings.Contains(g[0], "close it") || !strings.Contains(g[0], "AMEND") || !strings.Contains(g[0], "hug task review abc123 --by finch") {
		t.Fatalf("under an amend: %q", g)
	}
}

// crab's AMEND 2026-12-19: finch answers AMEND, the mechanic stops, the task
// is given back and a fresh mechanic takes it: next still names the amend and
// done is refused. Only a new review request ends it.
func TestAmendSurvivesGiveBackAndTakeByAnother(t *testing.T) {
	s, id := reviewedStore(t)
	if _, e := s.Answer(id, "AMEND: the holder path is still open", "jhf"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Transition(id, "todo", ""); e != nil {
		t.Fatalf("give back: %v", e)
	}
	if _, e := s.TakeAs(id, "otter", "claude-opus-5-5"); e != nil {
		t.Fatalf("take by another: %v", e)
	}
	d, _ := s.Get(id)
	if d.Task.Amend == nil {
		t.Fatalf("a give-back cleared the amend")
	}
	if st := StepAt(d.Task, s.Root); st.Kind != StepAmend || st.For != "otter" {
		t.Fatalf("step after give-back and take: %+v", st)
	}
	if _, e := s.Done(id); e == nil || !strings.Contains(e.Error(), "fix: hug task review "+id+" --by jhf") {
		t.Fatalf("done after give-back and take: %v", e)
	}
	// A new review request ends it.
	askReview(t, s, id)
	d, _ = s.Get(id)
	if d.Task.Amend != nil {
		t.Fatalf("a new review request left the amend: %+v", d.Task.Amend)
	}
}

// The real History of zknz8h (finch's answers 1 and 2 start AMEND, answer 3
// APPROVE, each under a "review by finch" line, with give-backs and takes
// between them), copied byte for byte from the task file.
func TestReadVerdictOnZknz8hHistory(t *testing.T) {
	raw, err := os.ReadFile("testdata/zknz8h_history.md")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
	var heads []int
	for i, l := range lines {
		if strings.Contains(l, " answered review, by finch") {
			heads = append(heads, i)
		}
	}
	if len(heads) != 3 {
		t.Fatalf("fixture has %d review answers, want 3", len(heads))
	}
	endOf := func(h int) int { // the line after the answer's block
		for i := h + 1; i < len(lines); i++ {
			if strings.HasPrefix(lines[i], "- ") {
				return i
			}
		}
		return len(lines)
	}
	retake := func(from int) int { // through the next "todo/ready -> doing/active (take)"
		for i := from; i < len(lines); i++ {
			if strings.Contains(lines[i], "todo/ready -> doing/active (take)") {
				return i + 1
			}
		}
		t.Fatalf("no retake after line %d", from)
		return 0
	}
	check := func(name string, upto int, wantAmend, wantApproval bool) {
		t.Helper()
		ap, am := readVerdict(lines[:upto])
		if (am != nil) != wantAmend || (ap != nil) != wantApproval {
			t.Errorf("%s: amend %+v approval %+v, want amend %v approval %v", name, am, ap, wantAmend, wantApproval)
		}
		if am != nil && (am.By != "finch" || am.Verdict() != "AMEND") {
			t.Errorf("%s: %+v", name, am)
		}
	}
	check("before any answer", heads[0], false, false)
	check("answer 1", endOf(heads[0]), true, false)
	check("answer 1, given back, taken by the next mechanic", retake(endOf(heads[0])), true, false)
	check("answer 1, then the next review request", heads[1], false, false)
	check("answer 2", endOf(heads[1]), true, false)
	check("answer 2, given back, taken again", retake(endOf(heads[1])), true, false)
	// Answer 3 reads "APPROVE a4f1e4f4 (...): ..."; readApproval does not take
	// that as an approval today (Approves wants only approval words), so only
	// the amend is pinned: AMEND, AMEND, then none.
	check("answer 3", len(lines), false, false)
}
