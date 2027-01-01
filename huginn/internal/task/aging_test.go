package task

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// yh3hpt: of every N tasks taken, at least one is an old one. These tests
// pin the rule as a pure function (Lift), the History it reads, hug.toml
// [next], and what Next says when age lifted its pick.

var agingNow = time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)

func at(days int) string { return agingNow.AddDate(0, 0, -days).Format("2006-01-02T15:04Z") }

// aged is an open task that has waited days since its WaitSince.
func aged(id string, days int, labels ...string) Task {
	return Task{ID: id, State: "todo", Labels: labels, WaitSince: at(days)}
}

// takenTask is a closed task taken days ago after waiting waited days.
func takenTask(id string, takenDays, waited int) Task {
	return Task{ID: id, State: "done", TakenAt: at(takenDays), TakenWaited: waited * 24 * 60}
}

func ids(ts []Task) string {
	var out []string
	for _, t := range ts {
		out = append(out, t.ID)
	}
	return strings.Join(out, ",")
}

// Check 1, as a pure function over tasks and now.
func TestLiftTable(t *testing.T) {
	a := Aging{Days: 7, Every: 5, Skip: []string{"later"}}
	four := func(waited ...int) []Task { // the last four taken, newest first
		var out []Task
		for i, w := range waited {
			out = append(out, takenTask("t"+string(rune('a'+i)), i+1, w))
		}
		return out
	}
	cases := []struct {
		name  string
		ts    []Task
		aging Aging
		want  string // the lifted id, "" for none
		days  int
	}{
		{"old one beats fresh ones", []Task{aged("fresh1", 1), aged("old000", 23), aged("fresh2", 0)}, a, "old000", 23},
		{"the longest waiting of several old ones", []Task{aged("old008", 8), aged("old030", 30), aged("old020", 20)}, a, "old030", 30},
		{"nothing has waited the span", []Task{aged("a", 6), aged("b", 0)}, a, "", 0},
		{"exactly the span counts", []Task{aged("a", 7)}, a, "a", 7},
		{"an old one was taken in the last four: no lift", append([]Task{aged("old000", 23)}, four(0, 0, 9, 0)...), a, "", 0},
		{"the last four were all young: lift", append([]Task{aged("old000", 23)}, four(0, 1, 6, 2)...), a, "old000", 23},
		{"an old take five back is outside the window: lift", append([]Task{aged("old000", 23), takenTask("t5", 9, 40)}, four(0, 0, 0, 0)...), a, "old000", 23},
		{"fewer than four taken, all young: lift", append([]Task{aged("old000", 23)}, four(0, 0)...), a, "old000", 23},
		{"a skipped tag is put off on purpose", []Task{aged("old030", 30, "later"), aged("old010", 10)}, a, "old010", 10},
		{"only skipped ones are old", []Task{aged("old030", 30, "later")}, a, "", 0},
		{"aging_every 0 turns it off", []Task{aged("old000", 23)}, Aging{Days: 7, Every: 0}, "", 0},
		{"aging_every 1 lifts every time", append([]Task{aged("old000", 23)}, four(30, 30, 30, 30)...), Aging{Days: 7, Every: 1}, "old000", 23},
		{"closed and doing tasks are never lifted", []Task{{ID: "d", State: "doing", WaitSince: at(40)}, {ID: "x", State: "done", WaitSince: at(40)}}, a, "", 0},
	}
	for _, c := range cases {
		got, days, ok := Lift(c.ts, c.aging, agingNow, func(Task) bool { return true })
		if (c.want == "") == ok || got.ID != c.want || days != c.days {
			t.Errorf("%s: lifted %q (%d days, %v), want %q (%d days)", c.name, got.ID, days, ok, c.want, c.days)
		}
	}
}

// writeAged writes an open task created on a day, with History lines.
func writeAged(t *testing.T, s *Store, id, created string, labels string, history ...string) {
	t.Helper()
	body := "---\nid: \"" + id + "\"\ntitle: \"T " + id + "\"\nstate: \"todo\"\nstage: \"ready\"\ntype: \"feature\"\npriority: \"low\"\nlabels: [" + labels + "]\nassignee: []\ncreated: \"" + created + "\"\nupdated: \"" + created + "\"\n---\n\n## Goal\ng\n\n## Acceptance\n- [ ] a\n"
	if len(history) > 0 {
		body += "\n## History\n- " + strings.Join(history, "\n- ") + "\n"
	}
	if e := os.WriteFile(filepath.Join(s.Root, id+".t.md"), []byte(body), 0o644); e != nil {
		t.Fatal(e)
	}
}

func day(days int) string { return agingNow.AddDate(0, 0, -days).Format("2006-01-02") }

func withClock(t *testing.T) {
	t.Helper()
	t.Setenv("TZ", "UTC") // created days are read in the machine's zone
	old := Now
	Now = func() time.Time { return agingNow }
	t.Cleanup(func() { Now = old })
}

// Check 1, through Next: a low task untouched for the span comes before
// a fresh medium one, which holds the rank it always had.
func TestNextLiftsTheOldestWaiting(t *testing.T) {
	withClock(t)
	s := &Store{Root: t.TempDir()}
	writeAged(t, s, "aaaaaa", day(0), "")
	writeAged(t, s, "bbbbbb", day(23), "")
	writeAged(t, s, "cccccc", day(9), "")
	a := Aging{Days: 7, Every: 5, Skip: []string{"later"}}
	r, e := Next(all(t, s), Filter{Aging: &a, Now: agingNow})
	if e != nil || r.Task.ID != "bbbbbb" {
		t.Fatalf("next: %s, %v; want bbbbbb, the one that waited 23 days", r.Task.ID, e)
	}
	// Check 2: it says why.
	if want := "lifted: waited 23 days; none of the last 4 taken had; to leave it: hug task set bbbbbb --tag later"; r.Lifted != want {
		t.Fatalf("lifted %q, want %q", r.Lifted, want)
	}
	// Off: the order is as today.
	r, e = Next(all(t, s), Filter{Now: agingNow})
	if e != nil || r.Task.ID != "aaaaaa" || r.Lifted != "" {
		t.Fatalf("without aging: %s %q %v, want aaaaaa and no reason", r.Task.ID, r.Lifted, e)
	}
}

// Whom it does not touch: --mine, a request, a plan, a filter.
func TestLiftKeepsWhatComesFirst(t *testing.T) {
	withClock(t)
	s := &Store{Root: t.TempDir()}
	writeAged(t, s, "aaaaaa", day(0), `"plan"`)
	writeAged(t, s, "bbbbbb", day(23), "")
	a := &Aging{Days: 7, Every: 5}
	if r, e := Next(all(t, s), Filter{Aging: a, Now: agingNow}); e != nil || r.Task.ID != "bbbbbb" {
		t.Fatalf("the lift comes before the plan: %s, %v", r.Task.ID, e)
	}
	if r, e := Next(all(t, s), Filter{Aging: a, Now: agingNow, Type: "bug"}); e == nil {
		t.Fatalf("--type bug matches nothing, but next gave %s (%q)", r.Task.ID, r.Lifted)
	}
	// An epic is never picked, a task someone holds is not unassigned.
	writeAged(t, s, "cccccc", day(40), "")
	d, e := s.Get("cccccc")
	if e != nil {
		t.Fatal(e)
	}
	if e = d.SetField("assignee", []string{"kestrel"}); e != nil {
		t.Fatal(e)
	}
	if _, e = s.finish(d, true); e != nil {
		t.Fatal(e)
	}
	if r, e := Next(all(t, s), Filter{Aging: a, Now: agingNow}); e != nil || r.Task.ID != "bbbbbb" {
		t.Fatalf("a held task is not lifted: %s, %v", r.Task.ID, e)
	}
	if r, e := Next(all(t, s), Filter{Aging: a, Now: agingNow, Mine: "kestrel", Me: "kestrel"}); r.Lifted != "" {
		t.Fatalf("--mine is not touched: %s %q %v", r.Task.ID, r.Lifted, e)
	}
}

// The data Lift reads comes from History: created, a give back, a reopen; a note alone does not make a task young.
func TestWaitSinceFromHistory(t *testing.T) {
	withClock(t)
	s := &Store{Root: t.TempDir()}
	writeAged(t, s, "aaaaaa", day(30), "")
	writeAged(t, s, "bbbbbb", day(30), "", at(10)+" todo/ready -> todo/ready (rank)", at(9)+" moved by hand")
	writeAged(t, s, "cccccc", day(30), "", at(20)+" todo/ready -> doing/active (take)", at(12)+" doing/active -> todo/ready (give back; was assignee: kestrel)")
	writeAged(t, s, "dddddd", day(30), "", at(3)+" todo/ready -> todo/ready (note)", at(5)+" answered design")
	got := map[string]Task{}
	for _, tk := range all(t, s) {
		got[tk.ID] = tk
	}
	for id, want := range map[string]string{"aaaaaa": day(30) + "T00:00Z", "bbbbbb": day(30) + "T00:00Z", "cccccc": at(12), "dddddd": day(30) + "T00:00Z"} {
		if got[id].WaitSince != want {
			t.Errorf("%s waits since %q, want %q", id, got[id].WaitSince, want)
		}
	}
	// Created day(30) at 00:00, taken 20 days ago at 09:00: 10 days 9 hours.
	if c := got["cccccc"]; c.TakenAt != at(20) || c.TakenWaited != 10*24*60+9*60 {
		t.Errorf("cccccc taken %q after %d minutes, want %q after %d", c.TakenAt, c.TakenWaited, at(20), 10*24*60+9*60)
	}
}

// A move by hand writes nothing and does not restart the wait (crab).
func TestMoveByHandKeepsTheWait(t *testing.T) {
	withClock(t)
	s := &Store{Root: t.TempDir()}
	writeAged(t, s, "aaaaaa", day(30), "")
	writeAged(t, s, "bbbbbb", day(30), "")
	_, before := load(t, s, "bbbbbb")
	if _, e := s.Move("bbbbbb", MoveOptions{Top: true}); e != nil {
		t.Fatal(e)
	}
	b, raw := load(t, s, "bbbbbb")
	if b.WaitSince != day(30)+"T00:00Z" || strings.Contains(raw, "moved by hand") || strings.Contains(raw, "History") {
		t.Fatalf("bbbbbb waits since %q after a move; file:\n%s\nbefore:\n%s", b.WaitSince, raw, before)
	}
}

// A reopened task waits from the reopen.
func TestReopenRestartsTheWait(t *testing.T) {
	withClock(t)
	s := &Store{Root: t.TempDir()}
	writeAged(t, s, "aaaaaa", day(30), "", at(4)+" done -> todo/ready (reopen)")
	if a, _ := load(t, s, "aaaaaa"); a.WaitSince != at(4) {
		t.Fatalf("waits since %q, want %q", a.WaitSince, at(4))
	}
}

// Check 3: [next] in hug.toml, a default that brings a low task up within
// about a week.
func TestAgingConfig(t *testing.T) {
	def := Aging{Days: 7, Every: 5, Skip: []string{"later"}}
	if got := DefaultAging(); got.Days != def.Days || got.Every != def.Every || strings.Join(got.Skip, ",") != "later" {
		t.Fatalf("default %+v, want %+v", got, def)
	}
	root := t.TempDir()
	if got, e := ReadAging(root); e != nil || got.Days != 7 || got.Every != 5 {
		t.Fatalf("no hug.toml: %+v, %v", got, e)
	}
	toml := "[board]\ncoordinator = \"crab\"\n\n[next]\naging_days = 3\naging_every = 0\naging_skip = [\"later\", \"parked\"]\n"
	if e := os.WriteFile(filepath.Join(root, "hug.toml"), []byte(toml), 0o644); e != nil {
		t.Fatal(e)
	}
	got, e := ReadAging(root)
	if e != nil || got.Days != 3 || got.Every != 0 || strings.Join(got.Skip, ",") != "later,parked" {
		t.Fatalf("read %+v, %v", got, e)
	}
	if c, _ := Coordinator(root); c != "crab" {
		t.Fatalf("[next] broke the coordinator: %q", c)
	}
	// A key left out keeps its default.
	if e := os.WriteFile(filepath.Join(root, "hug.toml"), []byte("[next]\naging_days = 14\n"), 0o644); e != nil {
		t.Fatal(e)
	}
	if got, e := ReadAging(root); e != nil || got.Days != 14 || got.Every != 5 || strings.Join(got.Skip, ",") != "later" {
		t.Fatalf("partial %+v, %v", got, e)
	}
	// A value that is no number is an error with a fix, never silently off.
	if e := os.WriteFile(filepath.Join(root, "hug.toml"), []byte("[next]\naging_days = soon\n"), 0o644); e != nil {
		t.Fatal(e)
	}
	if _, e := ReadAging(root); e == nil || !strings.Contains(e.Error(), "aging_days") {
		t.Fatalf("aging_days = soon: %v", e)
	}
}

// The store reads hug.toml: the same board, the span changes the pick.
func TestStoreNextReadsTheSpan(t *testing.T) {
	withClock(t)
	s := &Store{Root: t.TempDir()}
	writeAged(t, s, "aaaaaa", day(0), "")
	writeAged(t, s, "bbbbbb", day(5), "")
	if r, e := s.Next(Filter{}); e != nil || r.Task.ID != "aaaaaa" {
		t.Fatalf("5 days is under the default week: %s, %v", r.Task.ID, e)
	}
	if e := os.WriteFile(filepath.Join(s.Root, "hug.toml"), []byte("[next]\naging_days = 4\n"), 0o644); e != nil {
		t.Fatal(e)
	}
	if r, e := s.Next(Filter{}); e != nil || r.Task.ID != "bbbbbb" || !strings.HasPrefix(r.Lifted, "lifted: waited 5 days") {
		t.Fatalf("with aging_days = 4: %s %q %v", r.Task.ID, r.Lifted, e)
	}
}
