package team

import (
	"testing"
	"time"

	"github.com/veridit/hug/huginn/internal/harness"
)

// g7acmg: a member that waits in a timed sleep is not hung before the sleep
// is over. The tests use the 8hbzkf rig: a bash call that never returns, a
// fake process tree and a clock that moves one look at a time.

// sleepTree is a shell that runs "sleep secs; ...", the sleep started at start.
func sleepTree(start time.Time, secs string) []harness.TreeProc {
	return []harness.TreeProc{
		{Pid: 5000, Ppid: 4242, Start: start, Args: []string{"/bin/bash", "-c", "sleep " + secs + "; gh run view 9"}},
		{Pid: 5001, Ppid: 5000, Start: start, Args: []string{"sleep", secs}},
	}
}

// Check 1: sleep 1750 is 29 minutes. At 16 minutes, and at every look up to
// its end, nothing is told. When it is over and the call still stands with
// nothing working, it is told as for any silence: after the grace, counted
// from the sleep's end, and not before.
func TestRunDoesNotCallASleepHungBeforeItIsOver(t *testing.T) {
	r := newTreeRig(t)
	told := -1
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.openCall()
		r.tree = sleepTree(r.now, "1750")
		r.look(0)
		end := r.now.Add(1750 * time.Second)
		for i := 1; i <= 29; i++ {
			r.look(LivePoll)
			if n, msg := r.hung(); n != 0 {
				t.Fatalf("told %q at minute %d of sleep 1750", msg, i)
			}
		}
		if !r.now.Before(end) {
			t.Fatalf("the clock %v is at or past the sleep's end %v: the test's sleep is over too early", r.now, end)
		}
		r.tree = r.tree[:1] // the sleep ends and its shell goes on
		for i := 1; i <= 20; i++ {
			r.look(LivePoll)
			if n, _ := r.hung(); n > 0 && told < 0 {
				told = i
			}
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if n, msg := r.hung(); n != 1 || told != 15 {
		t.Fatalf("told %d times, first %d minutes after the sleep ended (%q); want once, at 15", n, told, msg)
	}
}

// A sleep that is still there past its own end is not a wait: told as today,
// 15 minutes after its end (sleep 1750 ends at look 29, the first look past
// the end is 30, so the 15th silent look is 44).
func TestRunTellsOfASleepThatOutlivesItsEnd(t *testing.T) {
	r := newTreeRig(t)
	told := -1
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.openCall()
		r.tree = sleepTree(r.now, "1750")
		r.look(0)
		for i := 1; i <= 60; i++ {
			r.look(LivePoll)
			if n, _ := r.hung(); n > 0 && told < 0 {
				told = i
			}
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if n, msg := r.hung(); n != 1 || told != 44 {
		t.Fatalf("told %d times, first at look %d (%q); want once at 44", n, told, msg)
	}
}

// A poll loop's sleep (40 s, with a known start) is shorter than the grace
// and covers nothing: told at 15 minutes as before.
func TestRunTellsOfAPollLoopWhoseSleepHasAKnownStart(t *testing.T) {
	r := newTreeRig(t)
	told := -1
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.openCall()
		r.tree = sleepTree(r.now, "40")
		r.look(0)
		for i := 1; i <= 20; i++ {
			at := r.now.Add(LivePoll - 10*time.Second) // a new sleep at each look, 10 s old at it
			r.tree[0].Start, r.tree[1].Start = at, at
			r.look(LivePoll)
			if n, _ := r.hung(); n > 0 && told < 0 {
				told = i
			}
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if n, msg := r.hung(); n != 1 || told != 15 {
		t.Fatalf("told %d times, first at look %d (%q); want once at 15", n, told, msg)
	}
}

// Check 2: a call idle in another process for 16 minutes is told as today,
// also when its command line holds a sleep the process is not, and when it
// takes a number like sleep does.
func TestRunTellsOfAnIdleProcessThatIsNotASleep(t *testing.T) {
	r := newTreeRig(t)
	told := -1
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.openCall()
		r.tree = []harness.TreeProc{
			{Pid: 5000, Ppid: 4242, Start: r.now, Args: []string{"/bin/bash", "-c", "sleep 1750; gh run watch 9"}},
			{Pid: 5001, Ppid: 5000, Start: r.now, Args: []string{"waiter", "1750"}},
		}
		r.look(0)
		for i := 1; i <= 20; i++ {
			r.look(LivePoll)
			if n, _ := r.hung(); n > 0 && told < 0 {
				told = i
			}
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if n, msg := r.hung(); n != 1 || told != 15 {
		t.Fatalf("told %d times, first at look %d (%q); want once at 15", n, told, msg)
	}
}
