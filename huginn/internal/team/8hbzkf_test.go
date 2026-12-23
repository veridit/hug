package team

import (
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/internal/harness"
)

// 8hbzkf: "it may be hung" is told only when no process under the member's
// open tool call works. The tests give the tool call (a bash call that never
// returns), a fake process tree whose CPU times the test sets, and a clock
// that moves one look (LivePoll) per step, as the classifier does.

// bashCallAt is the log entry of a bash call written at t that never gets a result.
func bashCallAt(t time.Time) string {
	return `{"type":"message","timestamp":"` + t.UTC().Format(time.RFC3339Nano) + `","message":{"role":"assistant","content":[{"type":"toolCall","id":"c1","name":"bash","arguments":{"command":"scripts/pretest"}}]}}` + "\n"
}

type treeRig struct {
	*liveRig
	tree []harness.TreeProc
	ok   bool
	read int // how many times the tree was read
}

func newTreeRig(t *testing.T) *treeRig {
	r := &treeRig{liveRig: newLiveRig(t), ok: true}
	r.rows = activeRow
	r.waits = nil
	r.c.Tree = func(root int) ([]harness.TreeProc, bool) {
		r.read++
		if root != 4242 {
			t.Errorf("tree read below %d; want the member's pig, 4242", root)
		}
		return append([]harness.TreeProc(nil), r.tree...), r.ok
	}
	pigPID.Store(4242)
	t.Cleanup(func() { pigPID.Store(0) })
	// A shell in a poll loop, and the sleep it waits in.
	r.tree = []harness.TreeProc{
		{Pid: 5000, Ppid: 4242, Args: []string{"/bin/bash", "-c", "while ! gh run view 123; do sleep 40; done"}},
		{Pid: 5001, Ppid: 5000, Args: []string{"sleep", "40"}},
	}
	return r
}

// openCall writes the log with the tool call opened now.
func (r *treeRig) openCall() { r.writeLog(bashCallAt(r.now), r.now) }

// look moves the clock by d (one look is LivePoll) and lets the classifier look.
func (r *treeRig) look(d time.Duration) {
	r.now = r.now.Add(d)
	r.step()
}

// burn adds d of CPU time to every process of the tree.
func (r *treeRig) burn(d time.Duration) {
	for i := range r.tree {
		r.tree[i].CPU += d
	}
}

func (r *treeRig) hung() (n int, last string) { return r.told("may be hung") }

// Check 1, the case of the report: pretest runs a child that uses CPU the
// whole time. 40 looks, 40 minutes, the log silent: nothing is told.
func TestRunDoesNotCallAToolCallHungWhileAChildUsesCPU(t *testing.T) {
	r := newTreeRig(t)
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.writeLog(bashCallAt(r.now), r.now)
		r.look(0) // the first look: nothing to compare with
		for i := 0; i < 40; i++ {
			r.burn(10 * time.Second) // 10 s in 60 s: far over 1%
			r.look(LivePoll)
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if n, msg := r.hung(); n != 0 {
		t.Fatalf("told %q after 40 minutes of a child at 17%% CPU; want nothing", msg)
	}
	if r.read == 0 {
		t.Fatal("the process tree was never read")
	}
}

// Check 2: the processes all idle (a poll loop in sleep, a few milliseconds of
// CPU a minute: under 1%): told once at 15 minutes, with what it waits in, the
// loop's whole command and the fix.
func TestRunTellsOnceOfAToolCallWhoseProcessesAreAllIdle(t *testing.T) {
	r := newTreeRig(t)
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.writeLog(bashCallAt(r.now), r.now)
		r.look(0)
		for i := 1; i <= 40; i++ {
			r.burn(100 * time.Millisecond) // 0.17% of a minute: noise
			r.look(LivePoll)
			if n, _ := r.hung(); i < 15 && n != 0 {
				t.Errorf("told after %d minutes; the grace is 15", i)
			}
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	n, msg := r.hung()
	if n != 1 || len(r.notices()) != 1 {
		t.Fatalf("told %d times (%q); want once", n, r.sent)
	}
	for _, want := range []string{"wren", "idle for 15m in: sleep 40", "while ! gh run view 123", "abc123", "\nfix: hug task show abc123"} {
		if !strings.Contains(msg, want) {
			t.Errorf("message %q lacks %q", msg, want)
		}
	}
	if len(r.pokes) != 0 {
		t.Fatalf("poked %q a member that is busy", r.pokes)
	}
}

// The leaf command is cut to 100 characters.
func TestRunCutsTheIdleCommandToAHundredCharacters(t *testing.T) {
	r := newTreeRig(t)
	long := strings.Repeat("x", 300)
	r.tree = []harness.TreeProc{{Pid: 5001, Ppid: 4242, Args: []string{"sleep", long}}}
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.writeLog(bashCallAt(r.now), r.now)
		r.look(0)
		for i := 0; i < 15; i++ {
			r.look(LivePoll)
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	_, msg := r.hung()
	if !strings.Contains(msg, "in: sleep "+strings.Repeat("x", 100-len("sleep "))) || strings.Contains(msg, strings.Repeat("x", 100)) {
		t.Fatalf("message %q; want the command cut to 100 characters", msg)
	}
}

// A poll loop: every look finds a new sleep with a new pid, and the loop's
// shell has waited for the last ones, so its CPU time (own plus reaped
// children) grows by 0.3 s a minute, 0.5%: under the 1%. Told at 15 minutes,
// naming the sleep it waits in and the loop it is under.
func TestRunTellsOfAPollLoopWhoseSleepHasANewPidAtEveryLook(t *testing.T) {
	r := newTreeRig(t)
	at := 0
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.openCall()
		r.look(0)
		for i := 1; i <= 30; i++ {
			r.tree[0].CPU += 300 * time.Millisecond
			r.tree[1].Pid = 5001 + i // the sleep of this look
			r.look(LivePoll)
			if n, _ := r.hung(); n > 0 && at == 0 {
				at = i
			}
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	n, msg := r.hung()
	if at != 15 || n != 1 || !strings.Contains(msg, "idle for 15m in: sleep 40") || !strings.Contains(msg, "while ! gh run view 123") {
		t.Fatalf("told %d times, first at look %d: %q; want once, at 15, naming sleep 40 and the loop", n, at, msg)
	}
}

// Many short children, none alive at two looks, each busy: the shell has
// waited for them, so its CPU time grows 10 s a minute: working.
func TestRunDoesNotCallAToolCallHungWhileShortBusyChildrenComeAndGo(t *testing.T) {
	r := newTreeRig(t)
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.openCall()
		r.look(0)
		for i := 1; i <= 40; i++ {
			r.tree[0].CPU += 10 * time.Second
			r.tree[1].Pid = 5001 + i
			r.look(LivePoll)
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if n, msg := r.hung(); n != 0 {
		t.Fatalf("told %q though the loop's children used 17%% CPU", msg)
	}
}

// The pig has children that are not the tool call and started before it: here
// a runner with a child of its own, deeper, at 5% CPU. Their CPU is not the
// tool's work and they are not what it waits in: an idle poll loop is told at
// 15 minutes naming sleep 40, not the neighbour.
func TestRunLooksOnlyAtTheProcessesThatStartedWithTheToolCall(t *testing.T) {
	r := newTreeRig(t)
	before := r.now.Add(-time.Hour)
	after := r.now.Add(time.Second)
	r.tree[0].Start, r.tree[1].Start = after, after
	neighbour := []harness.TreeProc{
		{Pid: 6000, Ppid: 4242, Start: before, Args: []string{"npm", "exec", "@playwright/mcp"}},
		{Pid: 6001, Ppid: 6000, Start: before, Args: []string{"node", "playwright-mcp"}},
		{Pid: 6002, Ppid: 6001, Start: before, Args: []string{"chrome", "--headless"}},
	}
	r.tree = append(r.tree, neighbour...)
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.openCall()
		r.look(0)
		for i := 1; i <= 20; i++ {
			r.tree[4].CPU += 3 * time.Second // 5% of a minute, in the deepest neighbour
			r.look(LivePoll)
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	n, msg := r.hung()
	if n != 1 || !strings.Contains(msg, "idle for 15m in: sleep 40") || strings.Contains(msg, "playwright") || strings.Contains(msg, "chrome") {
		t.Fatalf("told %d times: %q; want once, in sleep 40, no neighbour named", n, msg)
	}
}

// No process started with the call: the whole tree is looked at (the work of
// a neighbour counts, nothing is named). Busy: not told; idle: told, without a
// command.
func TestRunLooksAtTheWholeTreeWhenNothingStartedWithTheToolCall(t *testing.T) {
	for _, busy := range []bool{true, false} {
		r := newTreeRig(t)
		before := r.now.Add(-time.Hour)
		for i := range r.tree {
			r.tree[i].Start = before
		}
		r.c.Exec = func(p string, a []string, d string, env []string) error {
			r.openCall()
			r.look(0)
			for i := 1; i <= 20; i++ {
				if busy {
					r.tree[1].CPU += 3 * time.Second
				}
				r.look(LivePoll)
			}
			return nil
		}
		if err := r.c.Run("mechanic"); err != nil {
			t.Fatal(err)
		}
		n, msg := r.hung()
		switch {
		case busy && n != 0:
			t.Errorf("busy: told %q", msg)
		case !busy && (n != 1 || !strings.Contains(msg, "idle for 15m") || strings.Contains(msg, " in: ")):
			t.Errorf("idle: told %d times: %q; want once, 'idle for 15m' and no command", n, msg)
		}
	}
}

// The Mac sleeps. The wall clock jumps 20 minutes between two looks while the
// log stays silent and nothing works: that adds one look to the silence, not
// 20 minutes. Told at the 15th look with nothing working, not at the look
// after the jump.
func TestRunCountsOneLookForAWallClockJump(t *testing.T) {
	r := newTreeRig(t)
	at := 0
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.writeLog(bashCallAt(r.now), r.now)
		r.look(0)
		for i := 1; i <= 30; i++ {
			d := LivePoll
			if i == 5 {
				d = 20 * time.Minute // asleep, then the next look
			}
			r.look(d)
			if n, _ := r.hung(); n > 0 && at == 0 {
				at = i
			}
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if at != 15 {
		t.Fatalf("told at look %d; want 15: 15 looks with nothing working, the jump counting one", at)
	}
}

// No reading of the process tree (Windows, a table that cannot be read): the
// rule of pg9hn8, wall time since the log last grew.
func TestRunWithNoTreeReadingKeepsTheFifteenMinuteRule(t *testing.T) {
	r := newTreeRig(t)
	r.ok = false
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.writeLog(bashCallAt(r.now), r.now)
		r.look(14 * time.Minute)
		if n, _ := r.hung(); n != 0 {
			t.Errorf("told at 14 minutes with no reading")
		}
		r.look(time.Minute)
		r.look(time.Hour)
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	n, msg := r.hung()
	if n != 1 || !strings.Contains(msg, "bash") || !strings.Contains(msg, "15m") || !strings.Contains(msg, "\nfix: hug task show abc123") {
		t.Fatalf("told %d times (%q); want once, naming bash and 15m", n, r.sent)
	}
}

// The log growing is work too: a tool call that prints is not idle however
// still its processes are.
func TestRunCountsALogThatGrowsAsWork(t *testing.T) {
	r := newTreeRig(t)
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.writeLog(bashCallAt(r.now), r.now)
		r.look(0)
		for i := 1; i <= 40; i++ {
			if i%10 == 0 {
				r.writeLog(bashCallAt(r.now.Add(LivePoll)), r.now.Add(LivePoll)) // written in the minute the next look is at
			}
			r.look(LivePoll)
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if n, msg := r.hung(); n != 0 {
		t.Fatalf("told %q though the log grew every 10 minutes", msg)
	}
}

// The first look after the Mac slept (or after hug team run started late):
// the log is 20 minutes old on the wall clock, and that is one look of
// silence, not 20 minutes. Told 14 looks later, at the 15th.
func TestRunCountsOneLookForALogOlderThanTheFirstLook(t *testing.T) {
	r := newTreeRig(t)
	at := 0
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.writeLog(bashCallAt(r.now), r.now)
		r.look(20 * time.Minute) // the first look
		if n, _ := r.hung(); n != 0 {
			t.Errorf("told at the first look, 20 wall minutes after the log grew")
		}
		for i := 2; i <= 30; i++ {
			r.look(LivePoll)
			if n, _ := r.hung(); n > 0 && at == 0 {
				at = i
			}
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if at != 15 {
		t.Fatalf("told at look %d; want 15", at)
	}
}
