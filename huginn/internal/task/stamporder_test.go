package task

import "testing"

// ss51aj ruling 3: where two stamps are compared, the moments are compared,
// not the text: an old zoneless stamp beside a new one with a Z, an hour
// apart, both ways round. In Oslo 23:10 is 22:10Z and 23:30 is 22:30Z.

type stampPair struct{ name, zone, early, late string }

// pairs are stamps whose moment order is against their text order (1, 2) or
// with it (3, 4), an old zoneless one and a new one with a Z, in a zone east
// of UTC (Oslo) and one west (New York).
func pairs() []stampPair {
	return []stampPair{
		{"Oslo, old stamp earlier, text says later", "Europe/Oslo", "2027-01-01T23:10", "2027-01-01T22:30Z"},
		{"New York, new stamp earlier, text says later", "America/New_York", "2027-01-01T22:30Z", "2027-01-01T18:10"},
		{"Oslo, new stamp earlier, text agrees", "Europe/Oslo", "2027-01-01T22:10Z", "2027-01-01T23:30"},
		{"New York, old stamp earlier, text agrees", "America/New_York", "2027-01-01T17:30", "2027-01-01T22:45Z"},
	}
}

func TestStampCmpOrdersByMoment(t *testing.T) {
	for _, p := range pairs() {
		t.Setenv("TZ", p.zone)
		if StampCmp(p.early, p.late) >= 0 || StampCmp(p.late, p.early) <= 0 || !StampBefore(p.early, p.late) || StampBefore(p.late, p.early) {
			t.Errorf("%s: %s must be before %s", p.name, p.early, p.late)
		}
	}
	t.Setenv("TZ", "Europe/Oslo")
	if StampCmp("2027-01-01T23:10", "2027-01-01T22:10Z") != 0 {
		t.Error("the same moment in two forms is equal")
	}
	if StampCmp("junk", "2027-01-01T22:10Z") == 0 || StampCmp("a", "b") >= 0 {
		t.Error("a stamp that does not read falls back to text order")
	}
}

// Counting: an approval before the review (tip "": work with no commit) is
// not counted, one after it is; the record and the legacy APPROVE both.
func TestCountingComparesMoments(t *testing.T) {
	t.Setenv("TZ", "Europe/Oslo")
	base := Task{ID: "t", Assignee: []string{"panda"}}
	for _, c := range []struct {
		name, at, since string
		want            bool
	}{
		{"approved 22:10Z, review began 22:30Z (old form approval)", "2027-01-01T23:10", "2027-01-01T22:30Z", false},
		{"approved 22:50Z, review began 22:30Z (old form approval)", "2027-01-01T23:50", "2027-01-01T22:30Z", true},
		{"approved 22:10Z, review began 22:30Z (old form review)", "2027-01-01T22:10Z", "2027-01-01T23:30", false},
		{"approved 22:50Z, review began 22:30Z (old form review)", "2027-01-01T22:50Z", "2027-01-01T23:30", true},
	} {
		rec := with(base, func(t *Task) {
			t.Reviews = []ReviewRecord{{N: 1, At: c.at, By: "sheep", Verdict: "approve", SHA: "none", Context: ContextSeparate}}
		})
		if _, got := Counting(rec, "", nil, c.since); got != c.want {
			t.Errorf("record, %s: counts %v, want %v", c.name, got, c.want)
		}
		legacy := with(base, func(t *Task) { t.ApprovedBy, t.ApprovedAt, t.ApprovedSHA = "sheep", c.at, "none" })
		if _, got := Counting(legacy, "", nil, c.since); got != c.want {
			t.Errorf("legacy, %s: counts %v, want %v", c.name, got, c.want)
		}
	}
	// The newest answer is the record's: a later amend (22:40Z) after the
	// approval (22:20Z given old, 23:20) stops it counting.
	amended := with(base, func(t *Task) {
		t.Reviews = []ReviewRecord{{N: 1, At: "2027-01-01T22:40Z", By: "sheep", Verdict: "amend", SHA: "none", Context: ContextSeparate}}
		t.ApprovedBy, t.ApprovedAt, t.ApprovedSHA = "sheep", "2027-01-01T23:20", "none"
	})
	if _, got := Counting(amended, "", nil, "2027-01-01T20:00Z"); got {
		t.Error("an amend at 22:40Z after an approval at 23:20 (22:20Z) must end it")
	}
}

func with(t Task, f func(*Task)) Task { f(&t); return t }

func TestPersonAnswerIsTheNewestByMoment(t *testing.T) {
	people := []Person{{Short: "jhf"}}
	for _, p := range pairs() {
		t.Setenv("TZ", p.zone)
		tk := Task{ID: "t", Questions: []AskedQuestion{
			{N: 1, To: "jhf", Answer: &Resolution{By: "jhf", At: p.late, Text: "later"}},
			{N: 2, To: "jhf", Answer: &Resolution{By: "jhf", At: p.early, Text: "earlier"}},
		}}
		if a, _ := personAnswer(tk, people); a.Text != "later" {
			t.Errorf("%s: the newest answer is %q, want the one at %s", p.name, a.Text, p.late)
		}
	}
}

// nextWith: the oldest open request, new task, question and the newest
// answer are by moment.
func TestNextOrdersByMoment(t *testing.T) {
	f := Filter{Me: "crab", Coordinator: "crab"}
	for _, p := range pairs() {
		t.Setenv("TZ", p.zone)
		req := func(id, at string) Task {
			return Task{ID: id, State: "todo", Requests: []Request{{N: 1, By: "jhf", At: at}}}
		}
		if r, _ := nextWith([]Task{req("late00", p.late), req("early0", p.early)}, f, nil); r.Task.ID != "early0" {
			t.Errorf("requests, %s: next is %s, want the request at %s", p.name, r.Task.ID, p.early)
		}
		nt := func(id, at string) Task {
			return Task{ID: id, State: "todo", NewTask: &NewTask{N: 1, By: "jhf", At: at, Receipt: Receipt{State: ReceiptPending}}}
		}
		if r, _ := nextWith([]Task{nt("late00", p.late), nt("early0", p.early)}, f, nil); r.Task.ID != "early0" {
			t.Errorf("new tasks, %s: next is %s, want the one at %s", p.name, r.Task.ID, p.early)
		}
		// A request and a new task: the older comes first.
		if r, _ := nextWith([]Task{req("reqreq", p.late), nt("newnew", p.early)}, f, nil); r.Task.ID != "newnew" {
			t.Errorf("new task before request, %s: next is %s", p.name, r.Task.ID)
		}
		if r, _ := nextWith([]Task{req("reqreq", p.early), nt("newnew", p.late)}, f, nil); r.Task.ID != "reqreq" {
			t.Errorf("request before new task, %s: next is %s", p.name, r.Task.ID)
		}
		q := func(id, at string) Task {
			return Task{ID: id, State: "doing", Stage: "asked", Questions: []AskedQuestion{{N: 1, By: "wolf", To: "crab", At: at, Text: "?"}}}
		}
		if r, _ := nextWith([]Task{q("late00", p.late), q("early0", p.early)}, f, nil); r.Task.ID != "early0" {
			t.Errorf("questions, %s: next is %s, want the one at %s", p.name, r.Task.ID, p.early)
		}
		ans := func(id, at string) Task {
			return Task{ID: id, State: "todo", Answer: &Answer{For: "wolf", By: "jhf", At: at, Text: "x"}}
		}
		g := Filter{Mine: "wolf"}
		if r, _ := nextWith([]Task{ans("early0", p.early), ans("late00", p.late)}, g, nil); r.Task.ID != "late00" {
			t.Errorf("answers, %s: next is %s, want the newest at %s", p.name, r.Task.ID, p.late)
		}
	}
}
