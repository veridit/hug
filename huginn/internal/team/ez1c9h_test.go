package team

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/piginbox"
)

// ez1c9h: a member whose model stream died shows a Working pane, a log that
// grows only by usage kind=cache_warm lines (they bump the mtime every ~4.5
// min) and no tool call open. These tests write the logs with entry
// timestamps, as pig does: activity is the newest entry that is not a
// cache_warm line, never the file mtime.

func logTS(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z") }

func assistantAt(t time.Time) string {
	return fmt.Sprintf(`{"type":"message","id":"a1","timestamp":%q,"message":{"role":"assistant","content":[{"type":"text","text":"ok"}]}}`+"\n", logTS(t))
}

func cacheWarmAt(t time.Time) string {
	return fmt.Sprintf(`{"type":"usage","id":"w1","timestamp":%q,"kind":"cache_warm","provider":"anthropic","model":"m","usage":{"input":2,"output":1}}`+"\n", logTS(t))
}

// deadStreamRig is a member whose last real entry is `silent` old and whose
// log was touched a moment ago by a cache_warm line. StopPig is recorded.
func deadStreamRig(t *testing.T, silent time.Duration) (*liveRig, *int) {
	r := newLiveRig(t)
	r.rows, r.waits = activeRow, nil
	stops := new(int)
	old := StopPig
	StopPig = func() error { *stops++; return nil }
	t.Cleanup(func() { StopPig = old })
	r.writeLog(assistantAt(r.now.Add(-silent))+cacheWarmAt(r.now.Add(-30*time.Second)), r.now)
	return r, stops
}

// check 1: the log grew a moment ago, by cache_warm only; the last real entry
// is 10 min old. The member is not working: it is stalled and poked.
func TestCacheWarmEntriesAreNotLogGrowth(t *testing.T) {
	r, _ := deadStreamRig(t, 10*time.Minute)
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.step()
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if len(r.pokes) != 1 {
		t.Fatalf("pokes %q; want one: a log that grew only by cache_warm (mtime now, last real entry 10 min old) is not working", r.pokes)
	}
}

// check 2: Working, no assistant output for 15 min, no tool call open: a dead
// turn. Not at 14 min. At 15 min the pig is stopped (no Escape, no poke) and
// started again on the same log with the same name and the message naming the
// time and the task; the coordinator is told once, naming member, task, the
// last activity and the action.
func TestDeadTurnRestartsTheMemberOnItsSessionLog(t *testing.T) {
	r, stops := deadStreamRig(t, 14*time.Minute)
	var calls [][]string
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		calls = append(calls, a)
		if len(calls) == 1 {
			r.step()
			if *stops != 0 || len(r.notices()) != 0 {
				t.Errorf("stopped %d, told %q at 14 min of silence", *stops, r.notices())
			}
			r.now = r.now.Add(time.Minute)
			r.writeLog(assistantAt(r.now.Add(-15*time.Minute))+cacheWarmAt(r.now.Add(-30*time.Second)), r.now)
			r.step()
			r.step() // the same episode: no second stop, no second notice
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if *stops != 1 || len(calls) != 2 {
		t.Fatalf("stopped %d, pig started %d times; want 1 stop and a second start", *stops, len(calls))
	}
	second := strings.Join(calls[1], " ")
	last := calls[1][len(calls[1])-1]
	if !strings.Contains(second, "--session "+r.log) || !strings.Contains(second, "--name wren") || strings.Contains(second, "--fork") ||
		!strings.Contains(last, "your model stream died at") || !strings.Contains(last, "02:50") || !strings.Contains(last, "continue abc123 from where you were") {
		t.Fatalf("restart args %q; want --session %s --name wren and the message naming 02:50 and abc123", calls[1], r.log)
	}
	if len(r.pokes) != 1 {
		t.Fatalf("poked %q; want only the stall poke of the 14th minute (a dead turn is restarted, not poked)", r.pokes)
	}
	got := r.notices()
	if len(got) != 1 || !strings.Contains(got[0], "wren") || !strings.Contains(got[0], "abc123") || !strings.Contains(got[0], "02:50") || !strings.Contains(got[0], "restart") || !strings.Contains(got[0], "\nfix: ") {
		t.Fatalf("told %q; want one message naming wren, abc123, 02:50 and the restart, with a fix: line", got)
	}
}

// A turn that has ended (the extension's idle marker is newer than the last
// activity) is not a dead turn, however old: it is the idle member of h31csj.
func TestDeadTurnIsNotAnEndedTurn(t *testing.T) {
	r, stops := deadStreamRig(t, time.Hour)
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		writeIdleMarker(t, r, env, r.now.Add(-20*time.Minute))
		r.step()
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if *stops != 0 {
		t.Fatalf("stopped the pig %d times of a member whose turn ended 20 min ago", *stops)
	}
}

// ruling 3: at most 2 restarts per task per hour; the third dead turn within
// the hour tells the coordinator once and stops restarting.
func TestDeadTurnRestartsAreCappedAtTwoPerTaskPerHour(t *testing.T) {
	r, stops := deadStreamRig(t, 16*time.Minute)
	execs := 0
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		execs++
		if execs > 3 {
			return nil // the cap failed: stop here and let the counts say so
		}
		r.now = r.now.Add(16 * time.Minute)
		r.step()
		if execs == 3 {
			r.now = r.now.Add(16 * time.Minute)
			r.step() // still dead: the cap holds, and it is told once
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if *stops != 2 || execs != 3 {
		t.Fatalf("stopped %d, pig started %d times; want 2 restarts then no more (3 starts)", *stops, execs)
	}
	n, msg := r.told("restart")
	if n != 3 || !strings.Contains(msg, "abc123") || !strings.Contains(msg, "no more") {
		t.Fatalf("told %q; want 2 restart notices and one naming abc123 that restarts stop", r.notices())
	}
}

// The hour is a window: a dead turn more than an hour after the first
// restart is restarted again.
func TestDeadTurnRestartCapIsPerHour(t *testing.T) {
	r, stops := deadStreamRig(t, 16*time.Minute)
	execs := 0
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		execs++
		if execs >= 4 {
			return nil
		}
		r.now = r.now.Add(31 * time.Minute)
		r.step()
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if *stops != 3 || execs != 4 {
		t.Fatalf("stopped %d, pig started %d times; want a third restart once the first is over an hour old (3 stops, 4 starts)", *stops, execs)
	}
}

// check 4: hug cannot see a session in its first 2 minutes: the pig log is
// not written yet (2026-12-21 09:12Z sloth). Not told then; told once after.
func TestBlindIsNotReportedInTheFirstTwoMinutes(t *testing.T) {
	r := newLiveRig(t)
	SessionLog = func() string { return "" }
	r.rows, r.waits = activeRow, nil
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		start := r.now
		r.now = start.Add(time.Minute)
		r.step()
		if len(r.notices()) != 0 {
			t.Errorf("told %q 1 min after the pig started", r.notices())
		}
		r.now = start.Add(2 * time.Minute)
		r.step()
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if got := r.notices(); len(got) != 1 || !strings.Contains(got[0], "cannot see wren's session") {
		t.Fatalf("told %q; want one blind notice at 2 min", got)
	}
}

func writeIdleMarker(t *testing.T, r *liveRig, env []string, at time.Time) {
	t.Helper()
	if err := piginbox.WriteIdle(idlePath(t, env), piginbox.Idle{Member: "wren", Task: "abc123", At: at}); err != nil {
		t.Fatal(err)
	}
}

// After a restart the new pig has not written to the log yet: its quiet is
// not a dead turn until DeadGrace has passed since the restart.
func TestDeadTurnQuietRightAfterARestartIsNotAnotherDeadTurn(t *testing.T) {
	r, stops := deadStreamRig(t, 16*time.Minute)
	execs := 0
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		execs++
		switch execs {
		case 1:
			r.step() // dead: restart
		case 2:
			r.now = r.now.Add(time.Minute)
			r.step() // the log is as it was: the new pig is only starting
			r.now = r.now.Add(DeadGrace - time.Minute - 1)
			r.step()
			if *stops != 1 {
				t.Errorf("stopped %d times %s after a restart, want 1", *stops, DeadGrace-1)
			}
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if *stops != 1 || execs != 2 {
		t.Fatalf("stopped %d, pig started %d times; want 1 and 2", *stops, execs)
	}
}

// A task that waits on a live CI run is not a turn that died: the member's
// turn ended and the extension leaves no marker then. Never restarted.
func TestDeadTurnIsNotAMemberWaitingOnALiveCIRun(t *testing.T) {
	r, stops := deadStreamRig(t, time.Hour)
	r.rows, r.waits = waitingRow, []CIWait{{Task: "abc123", Run: "777"}}
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.ciAnswer("in_progress", r.now.UTC().Format(time.RFC3339))
		r.step()
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if *stops != 0 {
		t.Fatalf("stopped the pig %d times of a member waiting on a run in progress", *stops)
	}
}
