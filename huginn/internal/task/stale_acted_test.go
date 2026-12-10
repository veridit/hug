package task

import (
	"os"
	"strings"
	"testing"
	"time"
)

// edevmf check 1 (fxd9xd live check 9: ta6fy6 said "jhf answered
// 11-25; act on it" though crab noted after it, 13:02 vs 10:23): a
// person's answer the holder wrote on after, in a later minute, was acted
// on; the step falls through. The take itself reads the answer (History
// "crab read the answer: hug task take ID"), it does not act on it, and a
// write in the answer's own minute is not after it.
func TestStaleAnswerActedOnFallsThrough(t *testing.T) {
	start := time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)
	s, later := staleStore(t, start)
	id := newTaskIn(t, s, "Release", "c")
	taken := newTaskIn(t, s, "Taken after", "c")
	mustOK(t)(s.Take(id, "crab"))
	mustOK(t)(s.Ask(id, Question{What: "right?", For: "jhf"}, "crab"))
	mustOK(t)(s.Ask(taken, Question{What: "right too?", For: "jhf"}, "crab"))
	later(time.Hour)
	s.Actor = "jhf"
	mustOK(t)(s.Answer(id, "yes", "jhf"))
	mustOK(t)(s.Answer(taken, "yes too", "jhf"))
	s.Actor = ""
	later(2 * time.Hour)
	mustOK(t)(s.TakeWith(taken, id, "crab"))
	answered, took := start.Add(time.Hour), start.Add(2*time.Hour)
	later(5 * 24 * time.Hour)
	act := func(x string) string { return "hug task note " + x + ` "what I did on jhf's answer"` }
	where := func(x string) string { return "hug task note " + x + ` "where it stands"` }
	for _, c := range []struct {
		name string
		last map[string]time.Time
		want map[string]string
	}{
		{"no write after", map[string]time.Time{}, map[string]string{id: act(id), taken: act(taken)}},
		{"a note an hour after the answer", map[string]time.Time{id: answered.Add(time.Hour)}, map[string]string{id: where(id)}},
		{"a write in the answer's minute", map[string]time.Time{id: answered.Add(30 * time.Second)}, map[string]string{id: act(id)}},
		{"the take after the answer", map[string]time.Time{taken: took.Add(30 * time.Second)}, map[string]string{taken: act(taken)}},
		{"a note after the take", map[string]time.Time{taken: took.Add(2 * time.Minute)}, map[string]string{taken: where(taken)}},
	} {
		got := staleByID(t, s, "crab", c.last)
		for x, fix := range c.want {
			if got[x].Fix != fix {
				t.Errorf("%s: %s fix %q, want %q (why %q)", c.name, x, got[x].Fix, fix, got[x].Why)
			}
		}
	}
}

// edevmf check 2 (fxd9xd live check 9: hya1st and 32ym01 said "ask jhf
// check 3" though Jørgen said yes to the same on parent a2k4r5 check 1;
// Jørgen: don't ask the same question in two tickets). The rule (crab
// 21:43Z, conservative): the parent's ticked check has a question on it
// (ask --check N) answered by the same person in a later minute than the
// child's last seen. Then the step is to tick it from that answer.
func TestStaleChildConfirmedOnParent(t *testing.T) {
	start := time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)
	s, later := staleStore(t, start)
	people := append([]Person{{Short: "kari", Name: "Kari Nordmann"}}, jhf...)
	type kid struct{ id, parent string }
	kids := map[string]kid{}
	first := ""
	for _, name := range []string{"confirmed", "unticked", "nocheck", "otherperson", "agent", "touchedafter", "sameminute", "twoopen", "openq", "struck", "childstruck"} {
		p := newTaskIn(t, s, "Release "+name, "Jørgen confirms the page", "the notes are written")
		firstCheck := "built"
		if name == "twoopen" {
			firstCheck = "Jørgen confirms the colours"
		}
		c := newTaskIn(t, s, "Page "+name, firstCheck, "Jørgen confirms on his board after release")
		if _, e := s.Set(c, "parent", p); e != nil {
			t.Fatal(e)
		}
		if first == "" {
			first = c
			mustOK(t)(s.Take(c, "crab"))
		} else {
			mustOK(t)(s.TakeWith(c, first, "crab"))
		}
		switch name {
		case "twoopen":
		// childstruck: its one open check is jhf's, the other struck, not ticked.
		case "childstruck":
			mustOK(t)(s.Strike(c, 1, "not this release", "crab", false))
		default:
			mustOK(t)(s.CheckWith(c, 1, ""))
		}
		kids[name] = kid{c, p}
	}
	later(2 * 24 * time.Hour)
	answered := Now()
	for name, k := range kids {
		q, by := Question{What: "the page?", For: "jhf", Check: 1}, "jhf"
		switch name {
		case "nocheck":
			q.Check = 0
		case "otherperson":
			q.For, by = "kari", "kari"
		case "agent":
			q.For, by = "wyvern", "wyvern"
		}
		mustOK(t)(s.Ask(k.parent, q, "crab"))
		// openq: the parent's check is ticked with its question still open.
		if name != "openq" {
			s.Actor = by
			mustOK(t)(s.Answer(k.parent, "yes", by))
			s.Actor = ""
		}
		switch name {
		case "unticked":
		// struck: the parent check jhf answered on is struck, not ticked.
		case "struck":
			mustOK(t)(s.Strike(k.parent, 1, "not this release", "crab", false))
		default:
			mustOK(t)(s.CheckWith(k.parent, 1, ""))
		}
		// The parent's other check is ticked with no question on it, so
		// "nocheck" has a ticked check, just not the asked one.
		mustOK(t)(s.CheckWith(k.parent, 2, ""))
	}
	later(5 * 24 * time.Hour)
	ts, err := s.Tasks()
	if err != nil {
		t.Fatal(err)
	}
	// sameminute: worked in the answer's own minute, so not before it.
	last := map[string]time.Time{kids["touchedafter"].id: answered.Add(time.Hour), kids["sameminute"].id: answered}
	got := map[string]Stale{}
	for _, x := range StaleTasks(ts, "crab", last, StepConfig{People: people}, Now()) {
		got[x.Task.ID] = x
	}
	day := answered.Format("2006-01-02")
	for _, name := range []string{"confirmed", "childstruck"} {
		c, p := kids[name].id, kids[name].parent
		if x := got[c]; x.Why != "check 2 is jhf's; jhf confirmed it on parent "+p+" check 1 ("+day+")" || x.Fix != "hug task check "+c+` 2 "jhf on `+p+" check 1, "+day+`"` {
			t.Errorf("%s: confirmed on the parent: why %q fix %q", name, x.Why, x.Fix)
		}
	}
	for _, name := range []string{"unticked", "nocheck", "otherperson", "agent", "touchedafter", "sameminute", "openq", "struck"} {
		k := kids[name]
		if x := got[k.id]; x.Fix != "hug task ask "+k.id+` --to jhf --check 2 "Jørgen confirms on his board after release"` {
			t.Errorf("%s: not confirmed on the parent, want the ask: why %q fix %q", name, x.Why, x.Fix)
		}
	}
	// Two open checks of jhf's (crab 21:48Z): which one the parent covered
	// is a guess, so the first is asked as before.
	if k := kids["twoopen"]; got[k.id].Fix != "hug task ask "+k.id+` --to jhf --check 1 "Jørgen confirms the colours"` {
		t.Errorf("twoopen: want the ask of check 1: why %q fix %q", got[k.id].Why, got[k.id].Fix)
	}
}

// edevmf (crab 22:31Z, mutant c_badstamp): an answer whose stamp hug
// cannot read (a hand-edited date) is never hidden: the holder's later
// work does not count as acting on it, so the step stays "act on it".
func TestStaleAnswerUnreadableStampNotHidden(t *testing.T) {
	start := time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)
	s, later := staleStore(t, start)
	id := newTaskIn(t, s, "Release", "c")
	mustOK(t)(s.Take(id, "crab"))
	mustOK(t)(s.Ask(id, Question{What: "right?", For: "jhf"}, "crab"))
	later(time.Hour)
	s.Actor = "jhf"
	mustOK(t)(s.Answer(id, "yes", "jhf"))
	s.Actor = ""
	path, err := s.diskPath(taskPath(t, s, id))
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(string(b), "  answered "+start.Add(time.Hour).Format("2006-01-02T15:04")+" by jhf:", "  answered 2026-12-01 by jhf:", 1)
	if edited == string(b) {
		t.Fatalf("no answer line in:\n%s", b)
	}
	if err := os.WriteFile(path, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	later(5 * 24 * time.Hour)
	got := staleByID(t, s, "crab", map[string]time.Time{id: start.Add(3 * time.Hour)})
	if x := got[id]; x.Fix != "hug task note "+id+` "what I did on jhf's answer"` || !strings.Contains(x.Why, `jhf answered 2026-12-01 "yes"`) {
		t.Errorf("unreadable answer stamp: why %q fix %q, want act on it", x.Why, x.Fix)
	}
}
