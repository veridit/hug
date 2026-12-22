package harness

import (
	"os"
	"path/filepath"
	"time"
)

// ProcStart is when process pid started, ok false when the system does not
// say (or the process is gone). A variable so that tests inject the reader:
// no test may depend on the pids of the machine it runs on.
var ProcStart = osProcStart

// startGrain is the allowance for clock grain: a file's mtime and a
// process's start time come from clocks of different grain (Linux counts
// jiffies, a file system rounds), so a process that started this much after
// the record was written is still the one that wrote it.
const startGrain = 2 * time.Second

// Same decides "pid is still the process a record named" (k2kvm6): the
// process exists, and it started no later than the record was last written
// (plus startGrain). A pid is reused: the record of a daemon that is gone
// names a pid that now belongs to a process started after the record.
// A zero written, or a start time the system does not give, is the old
// answer: the process exists.
func Same(pid int, written time.Time, running func(int) bool, start func(int) (time.Time, bool)) bool {
	if !running(pid) {
		return false
	}
	if written.IsZero() {
		return true
	}
	st, ok := start(pid)
	if !ok {
		return true
	}
	return !st.After(written.Add(startGrain))
}

// PIDRunningSince is Same on this system's process table.
func PIDRunningSince(pid int, written time.Time) bool {
	return Same(pid, written, PIDRunning, ProcStart)
}

// RecordTime is when path was last written, zero when it cannot be read.
func RecordTime(path string) time.Time {
	fi, err := os.Stat(path)
	if err != nil {
		return time.Time{}
	}
	return fi.ModTime()
}

// OwnerRecord is OwnerPID with the time of the record it came from: the
// mtime of <home>/active_pids/<sid>, or of the session file for last_pid.
func OwnerRecord(home, sid string) (int, time.Time) {
	pid := OwnerPID(home, sid)
	if pid <= 0 {
		return pid, time.Time{}
	}
	if f := filepath.Join(home, "active_pids", sid); ownerFromActive(f) == pid {
		return pid, RecordTime(f)
	}
	return pid, RecordTime(filepath.Join(home, "sessions", sid+".json"))
}
