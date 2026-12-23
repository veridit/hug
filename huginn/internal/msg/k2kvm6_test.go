package msg

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/internal/harness"
)

// k2kvm6 rulings 3 and 4, check 4: whether a jcode session's name is in use
// is ONE answer: hug team run (LiveNames) and hug msg name / hug task take
// (nameBlock) agree for every name, whether the session's daemon is in
// active_pids or only in last_pid, and a pid reused by a process that started
// after the record is nobody's daemon. The process table is injected.
func TestLiveNamesAndNameBlockAgreeAboutJcodeSessions(t *testing.T) {
	w := newWorld(t)
	oldDaemon := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC) // before every record
	newProc := time.Now().Add(time.Hour)                      // after every record
	other := os.Getppid()                                     // a pid that runs, and is not the daemon
	old := harness.ProcStart
	harness.ProcStart = func(pid int) (time.Time, bool) {
		switch pid {
		case w.daemon:
			return oldDaemon, true
		case other:
			return newProc, true
		}
		return time.Time{}, false
	}
	t.Cleanup(func() { harness.ProcStart = old })

	w.addSession("viaactive", w.repoA, w.daemon)           // daemon in active_pids: live
	lastOnly := w.addSession("vialast", w.repoA, w.daemon) // daemon only in last_pid: live
	os.Remove(filepath.Join(w.jhome, "active_pids", lastOnly))
	w.addSession("reusedactive", w.repoA, other)             // active_pids names a pid now another process: free
	reusedLast := w.addSession("reusedlast", w.repoA, other) // last_pid likewise: free
	os.Remove(filepath.Join(w.jhome, "active_pids", reusedLast))

	e := w.env(w.repoA)
	live := e.LiveNames()
	for name, want := range map[string]bool{"viaactive": true, "vialast": true, "reusedactive": false, "reusedlast": false} {
		inUse := slices.Contains(live, name)
		kind, _, _ := e.nameBlock(w.repoA, name)
		blocked := kind == blockJcode
		if inUse != want || blocked != want {
			t.Errorf("%s: LiveNames has it %v, nameBlock refuses it %v; want both %v (LiveNames = %v)", name, inUse, blocked, want, live)
		}
	}
}

// k2kvm6: an Antigravity or PiG record's pid is still its process only when
// it started no later than the record was written; Env.Running, when a test
// sets it, decides alone.
func TestRunningAsksForTheRecordsTime(t *testing.T) {
	written := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	old := harness.ProcStart
	t.Cleanup(func() { harness.ProcStart = old })
	var e Env
	for _, c := range []struct {
		name  string
		start time.Time
		want  bool
	}{{"agy older than the record", written.Add(-time.Hour), true}, {"pid reused after it", written.Add(time.Hour), false}} {
		harness.ProcStart = func(int) (time.Time, bool) { return c.start, true }
		if got := e.running(os.Getpid(), written); got != c.want {
			t.Errorf("%s: running = %v, want %v", c.name, got, c.want)
		}
	}
	e.Running = func(int) bool { return true }
	if !e.running(os.Getpid(), written) {
		t.Error("Env.Running did not decide")
	}
}
