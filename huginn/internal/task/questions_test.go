package task

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

func strconvItoa(n int64) string { return strconv.FormatInt(n, 10) }

// The at3qep questions left lint (fxd9xd, Jørgen 2026-12-08 21:57Z): what
// they asked a task's owner is the step of a stale task now (StaleTasks).
// These are the same cases, as steps.

var jhf = []Person{{Short: "jhf", Name: "Jørgen H. Fjeld", Email: []string{"jorgen@veridit.no"}}}

// staleStore is a store whose clock is start; later moves it on by d.
func staleStore(t *testing.T, start time.Time) (*Store, func(time.Duration)) {
	t.Helper()
	old := Now
	t.Cleanup(func() { Now = old })
	Now = func() time.Time { return start }
	s := &Store{Root: t.TempDir(), DepsMode: "warn"}
	return s, func(d time.Duration) { Now = func() time.Time { return start.Add(d) } }
}

func newTaskIn(t *testing.T, s *Store, title string, checks ...string) string {
	t.Helper()
	r, err := s.New(NewOptions{Title: title, Goal: "g", Purpose: "p", Principle: "q", Acceptance: checks})
	if err != nil {
		t.Fatal(err)
	}
	return r.Task.ID
}

func mustOK(t *testing.T) func(Result, error) {
	return func(_ Result, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
}

func staleByID(t *testing.T, s *Store, who string, last map[string]time.Time) map[string]Stale {
	t.Helper()
	ts, err := s.Tasks()
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]Stale{}
	for _, x := range StaleTasks(ts, who, last, StepConfig{People: jhf}, Now()) {
		out[x.Task.ID] = x
	}
	return out
}

// fxd9xd: the threshold is StaleAfter (24 hours) from the last of
// doing_since and the holder's touch; a minute under is not stale, at it
// is; an unreadable history (nil) says nothing; another holder's task is
// not listed.
func TestStaleAfterThreshold(t *testing.T) {
	start := time.Date(2026, 12, 7, 9, 0, 0, 0, time.Local)
	s, later := staleStore(t, start)
	id := newTaskIn(t, s, "Work", "c")
	other := newTaskIn(t, s, "Other's", "c")
	mustOK(t)(s.Take(id, "crab"))
	mustOK(t)(s.Take(other, "wyvern"))
	later(StaleAfter - time.Minute)
	if got := staleByID(t, s, "crab", map[string]time.Time{}); len(got) != 0 {
		t.Fatalf("a minute under %v: %v", StaleAfter, got)
	}
	later(StaleAfter)
	got := staleByID(t, s, "crab", map[string]time.Time{})
	if len(got) != 1 || got[id].Fix != "hug task note "+id+` "where it stands"` || !strings.Contains(got[id].Line(Now()), id+" (Work) untouched 24 hours: ") {
		t.Fatalf("at %v: %+v", StaleAfter, got)
	}
	if got := staleByID(t, s, "crab", nil); len(got) != 0 {
		t.Fatalf("no history: %v", got)
	}
	// A touch an hour ago resets it.
	if got := staleByID(t, s, "crab", map[string]time.Time{id: Now().Add(-time.Hour)}); len(got) != 0 {
		t.Fatalf("touched an hour ago: %v", got)
	}
	later(3 * 24 * time.Hour)
	if got := staleByID(t, s, "crab", map[string]time.Time{}); !strings.Contains(got[id].Line(Now()), "untouched 3 days") {
		t.Fatalf("3 days: %q", got[id].Line(Now()))
	}
	// A person's take (model human) is theirs to pace: never stale.
	mine := newTaskIn(t, s, "Jørgen's", "c")
	if _, err := s.TakeAt(mine, "jhf", "human", Place{}); err != nil {
		t.Fatal(err)
	}
	later(3 * 24 * time.Hour)
	if got := staleByID(t, s, "jhf", map[string]time.Time{}); len(got) != 0 {
		t.Fatalf("a person's take: %v", got)
	}
}

// fxd9xd: one step per task, in order: every check holds -> done; a
// person answered -> act on it; every open check a person's, none asked
// -> ask; else note (or give it back). A question open to a person, a
// review, and a dated wait still ahead are not stale; waiting and depends
// are (crab's ruling Q1).
func TestStaleSteps(t *testing.T) {
	start := time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)
	s, later := staleStore(t, start)
	done := newTaskIn(t, s, "All hold", "one")
	person := newTaskIn(t, s, "Person", "built", "Jørgen confirms on his board after release")
	mixed := newTaskIn(t, s, "Mixed", "built", "a tmux test drives it", "Jørgen confirms on his board after release")
	asked := newTaskIn(t, s, "Asked", "c")
	answered := newTaskIn(t, s, "Answered", "c")
	waiting := newTaskIn(t, s, "Waiting", "c")
	dated := newTaskIn(t, s, "Dated", "c")
	dep := newTaskIn(t, s, "Depends", "c")
	blocker := newTaskIn(t, s, "Blocker", "c")
	mustOK(t)(s.Take(done, "crab"))
	for _, id := range []string{person, mixed, asked, answered, waiting, dated, dep} {
		mustOK(t)(s.TakeWith(id, done, "crab"))
	}
	mustOK(t)(s.Check(done, 1))
	mustOK(t)(s.Wait(done, "landing slot", "crab"))
	mustOK(t)(s.Check(person, 1))
	mustOK(t)(s.Check(mixed, 1))
	mustOK(t)(s.Ask(asked, Question{What: "which?", For: "jhf"}, "crab"))
	mustOK(t)(s.Ask(answered, Question{What: "shall I?", For: "jhf"}, "crab"))
	s.Actor = "jhf"
	mustOK(t)(s.Answer(answered, "yes, go ahead", "jhf"))
	s.Actor = ""
	mustOK(t)(s.Wait(waiting, "CI run 7", "crab"))
	mustOK(t)(s.WaitUntil(dated, "the release", start.Add(10*24*time.Hour).Format("2006-01-02"), "crab"))
	mustOK(t)(changeDeps(s, dep, blocker))
	later(2 * 24 * time.Hour)
	got := staleByID(t, s, "crab", map[string]time.Time{})
	want := map[string]string{
		done:     "hug task done " + done,
		person:   "hug task ask " + person + ` --to jhf --check 2 "Jørgen confirms on his board after release"`,
		mixed:    "hug task note " + mixed + ` "where it stands"`,
		answered: "hug task note " + answered + ` "what I did on jhf's answer"`,
		waiting:  "hug task note " + waiting + ` "where it stands"`,
		dep:      "hug task note " + dep + ` "where it stands"`,
	}
	for id, fix := range want {
		if got[id].Fix != fix {
			t.Errorf("%s: fix %q, want %q (%s)", id, got[id].Fix, fix, got[id].Why)
		}
	}
	for what, id := range map[string]string{"question open to jhf": asked, "dated wait ahead": dated} {
		if x, ok := got[id]; ok {
			t.Errorf("%s (%s) is stale: %+v", what, id, x)
		}
	}
	if len(got) != len(want) {
		t.Errorf("%d stale, want %d: %v", len(got), len(want), got)
	}
	for id, why := range map[string]string{done: "every check holds", answered: `jhf answered ` + Now().Format("2006-01-02")[:4], person: "check 2 is jhf's", mixed: "or give it back: hug task set " + mixed + " --state todo"} {
		if !strings.Contains(got[id].Why, why) {
			t.Errorf("%s: why %q lacks %q", id, got[id].Why, why)
		}
	}
	// The dated wait's day comes: stale like any.
	later(11 * 24 * time.Hour)
	if _, ok := staleByID(t, s, "crab", map[string]time.Time{})[dated]; !ok {
		t.Errorf("dated wait past its day: not stale")
	}
}

// changeDeps adds dep to id's Depends on.
func changeDeps(s *Store, id, dep string) (Result, error) {
	return s.AddDependencies(id, []string{dep})
}

// fxd9xd Q5 (crab's ruling): an epic is not stale while a child was touched
// within StaleAfter; once all are idle, it is, with its first open child's
// step.
func TestStaleEpic(t *testing.T) {
	start := time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)
	s, later := staleStore(t, start)
	epic := newTaskIn(t, s, "Epic", "c")
	kid := newTaskIn(t, s, "Child", "c")
	mustOK(t)(s.Set(kid, "parent", epic))
	mustOK(t)(s.Take(epic, "crab"))
	mustOK(t)(s.TakeWith(kid, epic, "crab"))
	later(2 * 24 * time.Hour)
	if got := staleByID(t, s, "crab", map[string]time.Time{kid: Now().Add(-time.Hour)}); len(got) != 0 {
		t.Fatalf("child touched an hour ago: %v", got)
	}
	got := staleByID(t, s, "crab", map[string]time.Time{})
	if x := got[epic]; !strings.HasPrefix(x.Why, "its child "+kid+": ") || x.Fix != "hug task note "+kid+` "where it stands"` {
		t.Fatalf("idle epic: %+v", x)
	}
	// A todo child nobody holds (ta6fy6's hktdgs) gives no step: the
	// epic's own (every check holds but a child is open, so a note).
	mustOK(t)(s.Transition(kid, "todo", ""))
	got = staleByID(t, s, "crab", map[string]time.Time{})
	if x := got[epic]; strings.Contains(x.Why, kid) || x.Fix != "hug task note "+epic+` "where it stands"` {
		t.Fatalf("epic with a todo child: %+v", x)
	}
}

// fxd9xd check 2 (crab's ruling, ta6fy6): the holder's work is hug's own
// write naming the task or a main commit naming it; a commit that only
// changed the file (a rebalance) or a person's write (Model: human) is not.
func TestWorkTouched(t *testing.T) {
	at := func(h int) string { return strconvItoa(time.Date(2026, 12, 8, h, 0, 0, 0, time.UTC).Unix()) }
	got := WorkTouched([]string{
		at(1) + "\thug task note aaaaaa\t",
		at(2) + "\thug task new zzzzzz\t",
		at(3) + "\thug task answer bbbbbb\thuman",
		at(4) + "\thug task check cccccc\tclaude-opus-5-5",
		at(5) + "\tgitbranch: a replay starts no git auto maintenance (dddddd)\tclaude-opus-5-5/high",
		at(6) + "\teeeeee: board notice skips another checkout\t",
		at(7) + "\thug task deduce: ffffff\t",
		at(8) + "\thug task answer 1 on gggggg delivered to crab\t",
	})
	want := map[string]int{"aaaaaa": 1, "zzzzzz": 2, "cccccc": 4, "dddddd": 5, "eeeeee": 6}
	for id, h := range want {
		if w := time.Date(2026, 12, 8, h, 0, 0, 0, time.UTC); !got[id].Equal(w) {
			t.Errorf("%s: %v, want %v", id, got[id], w)
		}
	}
	// hug's own passes and receipts are not the holder's work: an answer
	// delivered or acknowledged (ypfrp3: acknowledged 11-20, then 19 days).
	for _, id := range []string{"bbbbbb", "ffffff", "gggggg"} {
		if _, ok := got[id]; ok {
			t.Errorf("%s marked: %v", id, got[id])
		}
	}
}
