package team

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/piginbox"
)

// idleRig drives Run with a fake clock and a tick channel the test feeds:
// no sleeps. step() returns when the watcher has finished that one step.
type idleRig struct {
	*rig
	now  time.Time
	tick chan chan struct{}
	sent []string
	// rows is what hug task ls --state doing --mine --jsonl says; pokes are
	// what the team run sent the member.
	rows    string
	pokes   []string
	senders []string // who each poke said it was from
}

func newIdleRig(t *testing.T) *idleRig {
	r := &idleRig{rig: newRig(t), now: time.Date(2030, 1, 2, 3, 4, 0, 0, time.UTC), tick: make(chan chan struct{})}
	r.c.Task = "abc123"
	r.c.Now = func() time.Time { return r.now }
	r.c.IdleTick = r.tick
	r.c.Notify = func(text string) error { r.sent = append(r.sent, text); return nil }
	// pg9hn8: the classifier reads the member's doing rows; this member has an
	// active task with no check of its own, so a stall has nothing to poke with.
	r.rows = `{"id":"abc123","state":"doing","stage":"active","notes":"","acceptance":[]}` + "\n"
	oldR, oldS, oldP := DoingRows, SessionLog, PokeMember
	DoingRows = func(name, dir string) ([]byte, error) { return []byte(r.rows), nil }
	SessionLog, PokeMember = nil, func(sender, name, dir, text string) error {
		r.senders = append(r.senders, sender)
		r.pokes = append(r.pokes, text)
		return nil
	}
	t.Cleanup(func() { DoingRows, SessionLog, PokeMember = oldR, oldS, oldP })
	return r
}

func (r *idleRig) step() {
	ack := make(chan struct{})
	r.tick <- ack
	<-ack
}

func (r *idleRig) idleTold() (n int, last string) {
	for _, s := range r.sent {
		if strings.Contains(s, "idle") {
			n, last = n+1, s
		}
	}
	return
}

func idlePath(t *testing.T, env []string) string {
	t.Helper()
	for _, e := range env {
		if p, ok := strings.CutPrefix(e, piginbox.IdleEnv+"="); ok {
			return p
		}
	}
	t.Fatal("the fork has no " + piginbox.IdleEnv + ": the extension has nowhere to say the member is idle")
	return ""
}

// h31csj check 1: a member whose turn ended with its task active and no wait,
// and stayed so for the grace, is told to the coordinator once, naming the
// member and the task; sooner than the grace, nothing.
func TestRunTellsTheCoordinatorOfAnIdleMemberAfterTheGrace(t *testing.T) {
	r := newIdleRig(t)
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		path := idlePath(t, env)
		piginbox.WriteIdle(path, piginbox.Idle{Member: "wren", Task: "abc123", At: r.now})
		r.now = r.now.Add(piginbox.IdleGrace - time.Second)
		r.step()
		if n, _ := r.idleTold(); n != 0 {
			t.Errorf("told %q one second before the grace", r.sent)
		}
		r.now = r.now.Add(time.Second)
		r.step()
		r.now = r.now.Add(time.Hour)
		r.step() // the same episode never tells twice
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	n, msg := r.idleTold()
	if n != 1 || !strings.Contains(msg, "wren") || !strings.Contains(msg, "abc123") || !strings.Contains(msg, "\nfix: hug task show abc123") {
		t.Fatalf("told %q; want one idle message naming wren and abc123 with a fix: line", r.sent)
	}
}

// A member woken inside the grace (its own wait, a message) starts a turn,
// which removes the marker: nothing is told. A later idle is a new episode.
func TestRunSaysNothingWhenTheMemberWakesInsideTheGrace(t *testing.T) {
	r := newIdleRig(t)
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		path := idlePath(t, env)
		piginbox.WriteIdle(path, piginbox.Idle{Member: "wren", Task: "abc123", At: r.now})
		r.now = r.now.Add(piginbox.IdleGrace - time.Second)
		r.step()
		piginbox.ClearIdle(path) // before_agent_start
		r.now = r.now.Add(time.Hour)
		r.step()
		if n, _ := r.idleTold(); n != 0 {
			t.Errorf("told %q for a member that woke", r.sent)
		}
		piginbox.WriteIdle(path, piginbox.Idle{Member: "wren", Task: "abc123", At: r.now})
		r.now = r.now.Add(piginbox.IdleGrace)
		r.step()
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if n, _ := r.idleTold(); n != 1 {
		t.Fatalf("told %q; want one message, for the second episode", r.sent)
	}
}

// A marker an earlier pig left is not this run's, and a stopped run leaves none.
func TestRunClearsAnIdleMarkerOfAnEarlierRun(t *testing.T) {
	r := newIdleRig(t)
	p := r.c.IdleMarkerPath()
	piginbox.WriteIdle(p, piginbox.Idle{Member: "wren", Task: "old", At: r.now.Add(-time.Hour)})
	r.c.Exec = func(_ string, _ []string, _ string, env []string) error {
		if _, ok := piginbox.ReadIdle(idlePath(t, env)); ok {
			t.Error("the fork starts with an old idle marker")
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); err == nil {
		t.Fatal("marker left after the run")
	}
	_ = filepath.Join
}

// A member that stalled, was told, then worked and stalled again is a new
// episode: the coordinator hears of it again (the notice is once per stall).
func TestRunTellsAgainWhenAMemberStallsAgainAfterWorking(t *testing.T) {
	r := newIdleRig(t)
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		path := idlePath(t, env)
		piginbox.WriteIdle(path, piginbox.Idle{Member: "wren", Task: "abc123", At: r.now})
		r.now = r.now.Add(piginbox.IdleGrace)
		r.step()
		if n, _ := r.idleTold(); n != 1 {
			t.Fatalf("told %q after the first stall; want 1", r.sent)
		}
		// a turn ran and ended a minute ago: the marker is new, the member was working
		r.now = r.now.Add(time.Minute)
		piginbox.WriteIdle(path, piginbox.Idle{Member: "wren", Task: "abc123", At: r.now})
		r.now = r.now.Add(time.Minute)
		r.step()
		r.now = r.now.Add(piginbox.IdleGrace)
		r.step()
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if n, _ := r.idleTold(); n != 2 {
		t.Fatalf("told %q; want one notice per stall, 2", r.sent)
	}
}
