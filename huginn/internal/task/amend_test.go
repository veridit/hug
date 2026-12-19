package task

import (
	"path/filepath"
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
	d, _ := s.Get(id)
	if e := d.SetField("review_by", "jhf"); e != nil {
		t.Fatal(e)
	}
	if e := d.SetField("stage", "review"); e != nil {
		t.Fatal(e)
	}
	if e := AtomicWrite(filepath.Join(s.Root, d.Task.Path), d.Bytes()); e != nil {
		t.Fatal(e)
	}
	s.Invalidate()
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
		{"given back", cat(take, block("finch", "AMEND: x"), []string{"- 2026-11-27T11:00 doing/active -> todo/ready"}), ""},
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
