package harness

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)

// startsAt injects the process table: every pid in m runs, started when m says.
func startsAt(t *testing.T, m map[int]time.Time) {
	t.Helper()
	old := ProcStart
	ProcStart = func(pid int) (time.Time, bool) { st, ok := m[pid]; return st, ok }
	t.Cleanup(func() { ProcStart = old })
}

// k2kvm6: a pid names the same process only when it started no later than the
// record was written (plus the clock grain); no start time is the old answer.
func TestSameDecidesByStartTime(t *testing.T) {
	up := func(int) bool { return true }
	down := func(int) bool { return false }
	at := func(d time.Duration) func(int) (time.Time, bool) {
		return func(int) (time.Time, bool) { return t0.Add(d), true }
	}
	none := func(int) (time.Time, bool) { return time.Time{}, false }
	for _, c := range []struct {
		name    string
		running func(int) bool
		start   func(int) (time.Time, bool)
		written time.Time
		want    bool
	}{
		{"started before the record", up, at(-time.Hour), t0, true},
		{"a daemon older than every session", up, at(-90 * 24 * time.Hour), t0, true},
		{"started within the clock grain after it", up, at(time.Second), t0, true},
		{"started a minute after it: the pid was reused", up, at(time.Minute), t0, false},
		{"gone", down, at(-time.Hour), t0, false},
		{"start time unknown: the process exists", up, none, t0, true},
		{"no record time: the process exists", up, at(time.Hour), time.Time{}, true},
	} {
		if got := Same(4242, c.written, c.running, c.start); got != c.want {
			t.Errorf("%s: Same = %v, want %v", c.name, got, c.want)
		}
	}
}

// The real reader gives the start of a process this test started.
func TestProcStartReadsARealProcess(t *testing.T) {
	if _, ok := ProcStart(os.Getpid()); !ok && ownerSupported {
		t.Fatal("ProcStart gave no start time for this test process")
	}
	if !ownerSupported {
		t.Skip("no process start time on this system")
	}
	before := time.Now()
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	st, ok := ProcStart(cmd.Process.Pid)
	if !ok {
		t.Fatal("no start time for the child")
	}
	if st.Before(before.Add(-startGrain)) || st.After(time.Now().Add(startGrain)) {
		t.Fatalf("child started %v, test began it between %v and now", st, before)
	}
	if own, _ := ProcStart(os.Getpid()); !own.Before(st) {
		t.Fatalf("this process (%v) did not start before its child (%v)", own, st)
	}
}

// OwnerRecord says when the record it read was written: active_pids' file,
// else the session file that holds last_pid.
func TestOwnerRecordIsTheFileThePidCameFrom(t *testing.T) {
	if !ownerSupported {
		t.Skip("no owner lookup on this system")
	}
	home := t.TempDir()
	sid := "session_wolf_1_ab"
	os.MkdirAll(filepath.Join(home, "sessions"), 0o700)
	os.MkdirAll(filepath.Join(home, "active_pids"), 0o700)
	sf := filepath.Join(home, "sessions", sid+".json")
	os.WriteFile(sf, []byte(`{"short_name":"wolf","last_pid": 777}`), 0o600)
	os.Chtimes(sf, t0, t0)
	if pid, at := OwnerRecord(home, sid); pid != 777 || !at.Equal(t0) {
		t.Fatalf("last_pid: OwnerRecord = %d, %v; want 777, %v", pid, at, t0)
	}
	af := filepath.Join(home, "active_pids", sid)
	os.WriteFile(af, []byte("4242"), 0o644)
	t1 := t0.Add(time.Hour)
	os.Chtimes(af, t1, t1)
	if pid, at := OwnerRecord(home, sid); pid != 4242 || !at.Equal(t1) {
		t.Fatalf("active_pids: OwnerRecord = %d, %v; want 4242, %v", pid, at, t1)
	}
}

// reusedHome is a jcode home with one session whose owner pid (this test
// process, so it exists) is written at t0 into active_pids, and the process
// table says that pid started at start.
func reusedHome(t *testing.T, start time.Time) (home, sid string) {
	t.Helper()
	if !ownerSupported {
		t.Skip("no owner lookup on this system")
	}
	home = t.TempDir()
	sid = "session_unicorn_1792079933837_d6f20cf9971236ea"
	os.MkdirAll(filepath.Join(home, "sessions"), 0o700)
	os.MkdirAll(filepath.Join(home, "active_pids"), 0o700)
	os.WriteFile(filepath.Join(home, "sessions", sid+".json"), []byte(`{"short_name":"unicorn","status":"Active","working_dir":"/nowhere"}`), 0o600)
	af := filepath.Join(home, "active_pids", sid)
	os.WriteFile(af, []byte(strconv.Itoa(os.Getpid())), 0o644)
	os.Chtimes(af, t0, t0)
	startsAt(t, map[int]time.Time{os.Getpid(): start})
	return home, sid
}

// k2kvm6 check 4: a session whose owner pid now belongs to a process started
// after the record is not live (Candidate.Live and Choose); one whose daemon
// started before it is.
func TestCandidateWithAReusedPidIsNotLive(t *testing.T) {
	for _, c := range []struct {
		name  string
		start time.Time
		live  bool
	}{{"reused", t0.Add(24 * time.Hour), false}, {"the daemon", t0.Add(-24 * time.Hour), true}} {
		t.Run(c.name, func(t *testing.T) {
			home, _ := reusedHome(t, c.start)
			cs := Candidates([]string{home}, "unicorn")
			if len(cs) != 1 {
				t.Fatalf("candidates = %d, want 1", len(cs))
			}
			if got := cs[0].Live(); got != c.live {
				t.Errorf("Live() = %v, want %v", got, c.live)
			}
			ch := Choose(cs, "")
			if got := len(ch.Live)+len(ch.Elsewhere) > 0; got != c.live {
				t.Errorf("Choose: live or elsewhere = %v, want %v (%+v)", got, c.live, ch)
			}
		})
	}
}

// k2kvm6: a message is not delivered through a pid that is another process now.
func TestDeliverToRefusesAReusedPid(t *testing.T) {
	home, sid := reusedHome(t, t0.Add(24*time.Hour))
	ss := SessionsNamed([]string{home}, "unicorn")
	if len(ss) != 1 {
		t.Fatalf("sessions = %d", len(ss))
	}
	d, err := Push(ss[0], func(string) string { return "" }, "hello")
	if err != nil {
		t.Fatal(err)
	}
	want := "the session " + sid + " is owned by jcode daemon " + strconv.Itoa(os.Getpid()) + ", which is not running"
	if d.OK || d.Reason != want {
		t.Fatalf("Push = %+v; want not delivered, reason %q", d, want)
	}
}
