package piginbox

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

// 0971dm: a pig run is live while hug's extension (its runner) runs; when
// only the runner is gone and the pig runs on, the run is kept and marked
// ExtensionGone; a pid another process took since (a different start) is
// not the run's.
func TestRunLivenessByStartTimes(t *testing.T) {
	dir := t.TempDir()
	const pig, runner = 4100001, 4100002
	procs := map[int]Proc{pig: {PPID: 1, Start: "pig start"}, runner: {PPID: pig, Start: "runner start"}}
	realProcs := Procs
	t.Cleanup(func() { Procs = realProcs })
	Procs = func() map[int]Proc { return procs }
	p := Presence{PID: runner, PPID: pig, Session: "s1", Started: time.Now(), PigStart: "pig start", RunnerStart: "runner start"}
	if _, err := RegisterRun(dir, p); err != nil {
		t.Fatal(err)
	}
	state := func() string {
		rs := Runs([]string{dir})
		switch {
		case len(rs) == 0:
			return "dead"
		case rs[0].ExtensionGone:
			return "gone"
		}
		return "live"
	}
	if got := state(); got != "live" {
		t.Fatalf("runner and pig running: %s, want live", got)
	}
	procs[runner] = Proc{PPID: 99, Start: "another process"} // the runner's pid taken by another process
	if got := state(); got != "gone" {
		t.Fatalf("runner pid reused, pig running: %s, want gone", got)
	}
	procs[runner] = Proc{PPID: pig, Start: "another child of pig"} // taken by a later child of the same pig
	if got := state(); got != "gone" {
		t.Fatalf("runner pid reused by another child of pig: %s, want gone", got)
	}
	procs[runner] = Proc{PPID: 1, Start: "runner start"} // the runner itself, but no longer pig's child
	if got := state(); got != "gone" {
		t.Fatalf("runner no longer pig's child: %s, want gone", got)
	}
	delete(procs, runner)
	if got := state(); got != "gone" {
		t.Fatalf("runner ended, pig running: %s, want gone", got)
	}
	if r, ok := RunOf([]string{dir}, "s1"); !ok || !r.ExtensionGone {
		t.Fatalf("RunOf of a run whose extension stopped: %+v %v", r, ok)
	}
	procs[pig] = Proc{PPID: 1, Start: "a later pig"} // the pig's pid taken by another process
	if got := state(); got != "dead" {
		t.Fatalf("pig pid reused: %s, want dead", got)
	}
	if _, err := os.Stat(filepath.Join(runsDir(dir), strconv.Itoa(runner)+".json")); !os.IsNotExist(err) {
		t.Fatalf("a dead run's record was kept: %v", err)
	}
}

// A record written before the start times keeps the old rule: its
// extension's pid running.
func TestRunLivenessOldRecord(t *testing.T) {
	dir := t.TempDir()
	realProcs := Procs
	t.Cleanup(func() { Procs = realProcs })
	Procs = func() map[int]Proc { return map[int]Proc{} }
	if _, err := RegisterRun(dir, Presence{PID: os.Getpid(), PPID: os.Getppid(), Session: "old"}); err != nil {
		t.Fatal(err)
	}
	if rs := Runs([]string{dir}); len(rs) != 1 || rs[0].ExtensionGone {
		t.Fatalf("an old record of a running process: %+v", rs)
	}
}

// finch's H2: a /reload starts hug's extension again in the same pig as a
// new process: registering it removes the old one's record, hands what
// waits in its inbox to the new one, and RunOf finds the live one.
func TestReloadedExtensionReplacesItsOldRecord(t *testing.T) {
	dir := t.TempDir()
	const pig, oldRunner, newRunner = 4200001, 4200002, 4200003
	procs := map[int]Proc{pig: {PPID: 1, Start: "pig"}, newRunner: {PPID: pig, Start: "new"}}
	realProcs := Procs
	t.Cleanup(func() { Procs = realProcs })
	Procs = func() map[int]Proc { return procs }
	if _, err := RegisterRun(dir, Presence{PID: oldRunner, PPID: pig, Session: "s1", PigStart: "pig", RunnerStart: "old", Started: time.Now().Add(-time.Hour)}); err != nil {
		t.Fatal(err)
	}
	waiting := filepath.Join(InboxDir(dir, oldRunner), "msg-abc123.json")
	os.MkdirAll(filepath.Dir(waiting), 0o700)
	os.WriteFile(waiting, []byte(`{"message":"for s1"}`), 0o600)
	if _, err := RegisterRun(dir, Presence{PID: newRunner, PPID: pig, Session: "s1", PigStart: "pig", RunnerStart: "new", Started: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if rs := Runs([]string{dir}); len(rs) != 1 || rs[0].PID != newRunner || rs[0].ExtensionGone {
		t.Fatalf("after the reload: %+v, want only the new extension's run", rs)
	}
	if _, err := os.Stat(filepath.Join(InboxDir(dir, newRunner), "msg-abc123.json")); err != nil {
		t.Fatalf("what waited for the old extension was not handed to the new one: %v", err)
	}
}

// Nothing is pushed to a run whose extension stopped: the reason says so
// and names what restores it.
func TestDeliverToAGoneRunPushesNothing(t *testing.T) {
	dir := t.TempDir()
	p := Presence{PID: 4300002, PPID: 4300001, Session: "s9", Dir: dir, ExtensionGone: true}
	_, via, reason := DeliverTo(p, "kite", "msg-x", "hello", nil, time.Second)
	if via != "" || !strings.Contains(reason, "/reload") || !strings.Contains(reason, "pig --session s9") {
		t.Fatalf("delivery to a gone run: via %q reason %q", via, reason)
	}
	if ents, _ := os.ReadDir(InboxDir(dir, p.PID)); len(ents) != 0 {
		t.Fatalf("an inbox item was written for a run nobody takes from: %v", ents)
	}
}

// The fix for a stopped extension may be starting the session again
// (pig --session ID) while the old pig is still open: RunOf gives the run
// whose extension runs, even when the stopped one is newer.
func TestRunOfPrefersTheRunningExtension(t *testing.T) {
	dir := t.TempDir()
	const oldPig, oldRunner, newPig, newRunner = 4400001, 4400002, 4400003, 4400004
	realProcs := Procs
	t.Cleanup(func() { Procs = realProcs })
	Procs = func() map[int]Proc {
		return map[int]Proc{oldPig: {PPID: 1, Start: "a"}, newPig: {PPID: 1, Start: "b"}, newRunner: {PPID: newPig, Start: "d"}}
	}
	if _, err := RegisterRun(dir, Presence{PID: newRunner, PPID: newPig, Session: "s1", PigStart: "b", RunnerStart: "d", Started: time.Now().Add(-time.Minute)}); err != nil {
		t.Fatal(err)
	}
	if _, err := RegisterRun(dir, Presence{PID: oldRunner, PPID: oldPig, Session: "s1", PigStart: "a", RunnerStart: "c", Started: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if r, ok := RunOf([]string{dir}, "s1"); !ok || r.PID != newRunner || r.ExtensionGone {
		t.Fatalf("RunOf with a stopped and a running extension of one session: %+v %v, want pid %d running", r, ok, newRunner)
	}
}

// finch's M1 (0971dm review of d3e542e5): a start time must read the same
// whoever reads it. ps prints lstart in the reader's local time, so a hug
// run with another TZ found no start equal and removed every live run.
func TestStartTimesReadTheSameInAnyTZ(t *testing.T) {
	dir := t.TempDir()
	c := exec.Command("sleep", "60")
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Process.Kill(); c.Wait() })
	all := Procs()
	if all == nil {
		t.Skip("no process list here (Windows): records keep the pid rule")
	}
	p := Presence{PID: c.Process.Pid, PPID: os.Getpid(), Session: "s1", Started: time.Now(), PigStart: all[os.Getpid()].Start, RunnerStart: all[c.Process.Pid].Start}
	if _, err := RegisterRun(dir, p); err != nil {
		t.Fatal(err)
	}
	for _, tz := range []string{"America/New_York", "Asia/Tokyo", "UTC"} {
		t.Setenv("TZ", tz)
		if got := Procs()[c.Process.Pid].Start; got != p.RunnerStart {
			t.Errorf("TZ=%s: the runner's start reads %q, recorded %q", tz, got, p.RunnerStart)
		}
		if rs := Runs([]string{dir}); len(rs) != 1 || rs[0].ExtensionGone {
			ents, _ := os.ReadDir(runsDir(dir))
			t.Fatalf("a hug run with TZ=%s: Runs = %+v, record files left %d; want the one live run", tz, rs, len(ents))
		}
	}
}

// finch's M2: a name the session gave itself (hug msg name) goes with its
// pig across /reload: the new extension's record carries it, and delivery
// by that name reaches the new extension.
func TestReloadKeepsTheSessionsName(t *testing.T) {
	dir := t.TempDir()
	const pig, oldRunner, newRunner = 4700001, 4700002, 4700003
	procs := map[int]Proc{pig: {PPID: 1, Start: "pig"}, oldRunner: {PPID: pig, Start: "old"}}
	realProcs := Procs
	t.Cleanup(func() { Procs = realProcs })
	Procs = func() map[int]Proc { return procs }
	old := Presence{PID: oldRunner, PPID: pig, Session: "s1", Cwd: "/repo", PigStart: "pig", RunnerStart: "old", Started: time.Now().Add(-time.Hour), Dir: dir}
	if _, err := RegisterRun(dir, old); err != nil {
		t.Fatal(err)
	}
	if err := Name(old, "", "kite"); err != nil {
		t.Fatal(err)
	}
	delete(procs, oldRunner) // the extension stops
	procs[newRunner] = Proc{PPID: pig, Start: "new"}
	if _, err := RegisterRun(dir, Presence{PID: newRunner, PPID: pig, Session: "s1", Cwd: "/repo", PigStart: "pig", RunnerStart: "new", Started: time.Now()}); err != nil { // /reload; HUG_USER unset
		t.Fatal(err)
	}
	ns := Named([]string{dir}, "kite")
	if len(ns) != 1 || ns[0].PID != newRunner || ns[0].ExtensionGone || ns[0].Name != "kite" {
		t.Fatalf("after /reload, Named(kite) = %+v; want the new extension's record (pid %d), live, named kite", ns, newRunner)
	}
	stop := make(chan struct{})
	got := make(chan string, 1)
	go func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			if Take(dir, newRunner, "s1", func(m string) error { got <- m; return nil }) > 0 {
				return
			}
			runtime.Gosched()
		}
	}()
	defer close(stop)
	found, session, via, reason := Deliver([]string{dir}, "kite", "task-x", "hello", nil, 10*time.Second, func(string) bool { return true })
	if !found || session != "s1" || !strings.Contains(via, strconv.Itoa(newRunner)) || reason != "" {
		t.Fatalf("delivery to kite after /reload: found %v session %q via %q reason %q", found, session, via, reason)
	}
	if m := <-got; m != "hello" {
		t.Fatalf("the new extension was handed %q", m)
	}
}

// finch's M3: a dead pig's record whose pig pid a new pig took is not the
// new pig's: registering removes it and hands it nothing of the old
// session's, and leaves the old session's name to that dead run.
func TestAnotherPigWithTheSamePidGetsNothingOfTheOld(t *testing.T) {
	dir := t.TempDir()
	const pig, oldRunner, newRunner = 4600001, 4600002, 4600003
	procs := map[int]Proc{pig: {PPID: 1, Start: "new pig"}, newRunner: {PPID: pig, Start: "new"}}
	realProcs := Procs
	t.Cleanup(func() { Procs = realProcs })
	Procs = func() map[int]Proc { return procs }
	old := Presence{PID: oldRunner, PPID: pig, Session: "old-session", PigStart: "old pig", RunnerStart: "old", Started: time.Now().Add(-time.Hour), Dir: dir}
	if _, err := RegisterRun(dir, old); err != nil {
		t.Fatal(err)
	}
	if err := Name(old, "", "kite"); err != nil {
		t.Fatal(err)
	}
	waiting := filepath.Join(InboxDir(dir, oldRunner), "msg-secret.json")
	os.MkdirAll(filepath.Dir(waiting), 0o700)
	os.WriteFile(waiting, []byte(`{"message":"for old-session only"}`), 0o600)
	if _, err := RegisterRun(dir, Presence{PID: newRunner, PPID: pig, Session: "new-session", PigStart: "new pig", RunnerStart: "new", Started: time.Now()}); err != nil {
		t.Fatal(err)
	}
	var got []string
	Take(dir, newRunner, "new-session", func(m string) error { got = append(got, m); return nil })
	if len(got) != 0 {
		t.Fatalf("the new pig's session was sent another session's item: %q", got)
	}
	if ns := Named([]string{dir}, "kite"); len(ns) != 0 {
		t.Fatalf("the new pig took the dead session's name kite: %+v", ns)
	}
	if rs := Runs([]string{dir}); len(rs) != 1 || rs[0].Session != "new-session" {
		t.Fatalf("runs: %+v, want only the new pig's", rs)
	}
}

// finch's F3, F4 and S1, S2: Stopped is about the asking pig only, and a
// runner pid another process took is no running extension.
func TestStoppedIsAboutThisPigOnly(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("PiG runs on macOS and Linux; on Windows every pid counts as running (pid_other.go) and records have no start times")
	}
	dir := t.TempDir()
	const pigA, runnerA, pigB, pigC, runnerC, pigD, pigG = 4800001, 4800002, 4800003, 4800005, 4800006, 4800007, 4800010
	me := os.Getpid() // a pid that runs: pig B's extension
	procs := map[int]Proc{pigA: {PPID: 1, Start: "a"}, pigB: {PPID: 1, Start: "b"}, me: {PPID: pigB, Start: "b ext"}, pigD: {PPID: 1, Start: "d"}}
	realProcs, realProcOf := Procs, ProcOf
	t.Cleanup(func() { Procs, ProcOf = realProcs, realProcOf })
	Procs = func() map[int]Proc { return procs }
	ProcOf = func(pid int) (Proc, bool) { p, ok := procs[pid]; return p, ok }
	reg := func(p Presence) {
		t.Helper()
		if _, err := RegisterRun(dir, p); err != nil {
			t.Fatal(err)
		}
	}
	reg(Presence{PID: runnerA, PPID: pigA, Session: "sa", PigStart: "a", RunnerStart: "a ext", Started: time.Now()}) // A: extension stopped
	reg(Presence{PID: me, PPID: pigB, Session: "sb", PigStart: "b", RunnerStart: "b ext", Started: time.Now()})      // B: extension runs
	reg(Presence{PID: runnerC, PPID: pigC, Session: "sc", Started: time.Now()})                                      // C: an old record, extension stopped
	os.WriteFile(filepath.Join(runsDir(dir), ".x.json.tmp"), []byte(`{"pid":1,"ppid":4800001}`), 0o600)              // S2: not a record
	// Asked first: the Runs that Stopped reads removes C's dead record.
	if p, ok := Stopped([]string{dir}, pigC); ok {
		t.Errorf("pig C's old record, A's extension stopped: Stopped(C) = %+v (F4: another pig's stopped run noted to C)", p)
	}
	reg(Presence{PID: os.Getppid(), PPID: pigG, Session: "sg", Started: time.Now()}) // G: an old record whose pid runs
	if _, ok := Stopped([]string{dir}, pigA); !ok {
		t.Errorf("pig A's extension stopped, B's and G's run: Stopped(A) = false (F3: another pig's running extension, or S2: a file that is no record, silenced A's note)")
	}
	if _, ok := Stopped([]string{dir}, pigB); ok {
		t.Errorf("pig B's extension runs: Stopped(B) = true")
	}
	// S1: D's extension stopped and another process took its pid (one
	// that runs: this test's parent).
	runnerD := os.Getppid()
	procs[runnerD] = Proc{PPID: 1, Start: "a stranger"}
	reg(Presence{PID: runnerD, PPID: pigD, Session: "sd", PigStart: "d", RunnerStart: "d ext", Started: time.Now()})
	if _, ok := Stopped([]string{dir}, pigD); !ok {
		t.Errorf("pig D's runner pid is another process's: Stopped(D) = false (S1)")
	}
	procs[runnerD] = Proc{PPID: 1, Start: "d ext"} // D's runner, no longer D's child
	if _, ok := Stopped([]string{dir}, pigD); !ok {
		t.Errorf("pig D's runner is no longer its child: Stopped(D) = false")
	}
	// E's runner pid runs, but the system says nothing of it (ps failed):
	// no note on a guess.
	const pigE = 4800009
	procs[pigE] = Proc{PPID: 1, Start: "e"}
	reg(Presence{PID: 1, PPID: pigE, Session: "se", PigStart: "e", RunnerStart: "e ext", Started: time.Now()})
	if p, ok := Stopped([]string{dir}, pigE); ok {
		t.Errorf("pig E's runner pid runs and ps says nothing of it: Stopped(E) = %+v", p)
	}
}

// A record without start times (an older extension's) of the same pig
// pid is not taken for the new extension's pig: it keeps the old rule.
func TestRecordWithoutStartsIsLeftToTheOldRule(t *testing.T) {
	dir := t.TempDir()
	const pig, newRunner = 4900001, 4900002
	oldRunner := os.Getpid() // runs: the old rule keeps it
	realProcs := Procs
	t.Cleanup(func() { Procs = realProcs })
	Procs = func() map[int]Proc {
		return map[int]Proc{pig: {PPID: 1, Start: "pig"}, newRunner: {PPID: pig, Start: "new"}}
	}
	if _, err := RegisterRun(dir, Presence{PID: oldRunner, PPID: pig, Session: "old", Started: time.Now().Add(-time.Hour)}); err != nil {
		t.Fatal(err)
	}
	waiting := filepath.Join(InboxDir(dir, oldRunner), "msg-old.json")
	os.MkdirAll(filepath.Dir(waiting), 0o700)
	os.WriteFile(waiting, []byte(`{"message":"for old"}`), 0o600)
	if _, err := RegisterRun(dir, Presence{PID: newRunner, PPID: pig, Session: "new", PigStart: "pig", RunnerStart: "new", Started: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(waiting); err != nil {
		t.Errorf("the old record's inbox was handed over on a pid alone: %v", err)
	}
	if rs := Runs([]string{dir}); len(rs) != 2 {
		t.Errorf("runs: %+v, want the old record kept beside the new", rs)
	}
}

// 5cmkj5: a clean /reload ends the old extension first (its run record and its
// names go: Unname) and then starts the new one in the same pig and session.
// The name the session gave itself (hug msg name) belongs to the session, so
// the new run has it again; a session that is another one in that pig (/new),
// or a pig that is another one, does not get it.
func TestCleanReloadKeepsTheSessionsName(t *testing.T) {
	setup := func(t *testing.T) (dir string, procs map[int]Proc, old Presence, remove func()) {
		dir = t.TempDir()
		const pig, oldRunner = 4800001, 4800002
		procs = map[int]Proc{pig: {PPID: 1, Start: "pig"}, oldRunner: {PPID: pig, Start: "old"}}
		realProcs := Procs
		t.Cleanup(func() { Procs = realProcs })
		Procs = func() map[int]Proc { return procs }
		old = Presence{PID: oldRunner, PPID: pig, Session: "s1", Cwd: "/repo", PigStart: "pig", RunnerStart: "old", Started: time.Now().Add(-time.Hour), Dir: dir}
		var err error
		if remove, err = RegisterRun(dir, old); err != nil {
			t.Fatal(err)
		}
		if err := Name(old, "", "kite"); err != nil {
			t.Fatal(err)
		}
		// The extension's end: its run record goes, then its names.
		remove()
		Unname(dir, oldRunner)
		delete(procs, oldRunner)
		if ns := Named([]string{dir}, "kite"); len(ns) != 0 {
			t.Fatalf("setup: a stopped extension still has a name: %+v", ns)
		}
		return
	}
	reload := func(dir string, procs map[int]Proc, session, pigStart string) {
		const newRunner = 4800003
		procs[newRunner] = Proc{PPID: 4800001, Start: "new"}
		if _, err := RegisterRun(dir, Presence{PID: newRunner, PPID: 4800001, Session: session, Cwd: "/repo", PigStart: pigStart, RunnerStart: "new", Started: time.Now(), Dir: dir}); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("same pig, same session", func(t *testing.T) {
		dir, procs, _, _ := setup(t)
		reload(dir, procs, "s1", "pig")
		ns := Named([]string{dir}, "kite")
		if len(ns) != 1 || ns[0].PID != 4800003 || ns[0].Name != "kite" || ns[0].Session != "s1" {
			t.Fatalf("after a clean /reload Named(kite) = %+v; want the new run (pid 4800003) of session s1", ns)
		}
	})
	t.Run("same pig, another session (/new)", func(t *testing.T) {
		dir, procs, _, _ := setup(t)
		reload(dir, procs, "s2", "pig")
		if ns := Named([]string{dir}, "kite"); len(ns) != 0 {
			t.Fatalf("a new session of the pig got the old session's name: %+v", ns)
		}
	})
	t.Run("another pig", func(t *testing.T) {
		dir, procs, _, _ := setup(t)
		procs[4800001] = Proc{PPID: 1, Start: "another pig"}
		reload(dir, procs, "s1", "another pig")
		if ns := Named([]string{dir}, "kite"); len(ns) != 0 {
			t.Fatalf("another pig process got the name: %+v", ns)
		}
	})
	t.Run("another pig, process list unreadable", func(t *testing.T) {
		dir, procs, _, _ := setup(t)
		Procs = func() map[int]Proc { return nil } // cannot tell which pigs live: the record's own pig start decides
		reload(dir, procs, "s1", "another pig")
		// Named would judge liveness by the process list, which is unreadable
		// here: look at the record files themselves.
		if ents, _ := os.ReadDir(pigLiveDir(dir, "kite")); len(ents) != 0 {
			t.Fatalf("a pig with another start got the name: %v", ents)
		}
	})
	t.Run("another live session holds the name", func(t *testing.T) {
		dir, procs, _, _ := setup(t)
		// Much later another pig's session took the name kite.
		const otherPig, otherRunner = 4800010, 4800011
		procs[otherPig] = Proc{PPID: 1, Start: "other pig"}
		procs[otherRunner] = Proc{PPID: otherPig, Start: "other"}
		other := Presence{PID: otherRunner, PPID: otherPig, Session: "s9", Cwd: "/repo", PigStart: "other pig", RunnerStart: "other", Started: time.Now(), Dir: dir}
		if _, err := RegisterRun(dir, other); err != nil {
			t.Fatal(err)
		}
		if err := Name(other, "", "kite"); err != nil {
			t.Fatal(err)
		}
		reload(dir, procs, "s1", "pig")
		ns := Named([]string{dir}, "kite")
		if len(ns) != 1 || ns[0].Session != "s9" {
			t.Fatalf("two sessions would get kite's messages: Named(kite) = %+v; want only s9", ns)
		}
		if ents, _ := os.ReadDir(parkedDir(dir)); len(ents) != 0 {
			t.Fatalf("the parked name was kept for later: %v", ents)
		}
	})
	t.Run("the name is held only by this session's earlier run", func(t *testing.T) {
		dir, procs, _, _ := setup(t)
		reload(dir, procs, "s1", "pig")
		if ns := Named([]string{dir}, "kite"); len(ns) != 1 || ns[0].Session != "s1" {
			t.Fatalf("Named(kite) = %+v; want s1's new run", ns)
		}
	})
	t.Run("a session unknown at load, known a moment later", func(t *testing.T) {
		dir, procs, _, _ := setup(t)
		reload(dir, procs, "", "pig")
		if ns := Named([]string{dir}, "kite"); len(ns) != 0 {
			t.Fatalf("named before the session is known: %+v", ns)
		}
		reload(dir, procs, "s1", "pig") // the extension registers again once it has the session id
		if ns := Named([]string{dir}, "kite"); len(ns) != 1 {
			t.Fatalf("not named once the session is known: %+v", ns)
		}
	})
}
