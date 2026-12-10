package piginbox

import (
	"os"
	"path/filepath"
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
