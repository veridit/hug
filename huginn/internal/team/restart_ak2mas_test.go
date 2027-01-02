package team

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/piginbox"
)

// ak2mas: hug team restart NAME; the same conversation goes on. The run
// restarts its own pig on the session log, so no second process exists.

// restartRig is a member that lives in hug's own tmux server (its pane's
// socket is named like hug's), with a session log in this project.
type restartRig struct {
	*liveRig
	logCwd string
}

func newRestartRig(t *testing.T) *restartRig {
	r := &restartRig{liveRig: newLiveRig(t)}
	r.c.Socket, r.c.HostLabel, r.c.Pane = "/tmp/x/hugtest", "hugtest", "%1"
	r.logCwd = filepath.Join(filepath.Dir(r.c.Board), "wt")
	os.MkdirAll(r.logCwd, 0o755)
	r.writeSession(r.log, r.logCwd)
	r.c.Notify = func(text string) error { r.sent = append(r.sent, text); return nil }
	return r
}

// writeSession leaves a pig session log whose first line names cwd, as pig does.
func (r *restartRig) writeSession(path, cwd string) {
	r.t.Helper()
	first := fmt.Sprintf(`{"type":"session","version":3,"id":"s1","timestamp":"2030-01-02T03:04:00.000Z","cwd":%q}`+"\n", cwd)
	if err := os.WriteFile(path, []byte(first+assistantAt(r.now.Add(-time.Minute))), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

// resumeMarker is what hug team restart does for a pig that was told where
// (HUG_TEAM_RESUME): it leaves the marker there.
func (r *restartRig) resumeMarker(env []string) {
	r.t.Helper()
	for _, e := range env {
		if p, ok := strings.CutPrefix(e, piginbox.ResumeEnv+"="); ok {
			if _, err := piginbox.LeaveResume(p, r.c.MarkerPath(), "wren", r.now); err != nil {
				r.t.Fatal(err)
			}
			return
		}
	}
	r.t.Fatal("the pig is not told where to leave a resume marker (HUG_TEAM_RESUME)")
}

func argsHave(args []string, words ...string) bool {
	return strings.Contains(" "+strings.Join(args, " ")+" ", " "+strings.Join(words, " ")+" ")
}

// check 1 (the run's part): a resume marker at the end of a turn starts the
// same pig on the same session log, in the same run: --session LOG, no --fork.
func TestAResumeMarkerRestartsThePigOnItsSessionLogInPlace(t *testing.T) {
	r := newRestartRig(t)
	var calls [][]string
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		calls = append(calls, a)
		if len(calls) == 1 {
			r.step() // the watcher sees the session log of this pig
			r.resumeMarker(env)
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 2 {
		t.Fatalf("the pig was started %d times, want 2 (one, then again on its log)\n%s", len(calls), r.out.String())
	}
	if !argsHave(calls[1], "--session", r.log) || !argsHave(calls[1], "--name", "wren") || argsHave(calls[1], "--fork") {
		t.Fatalf("second start %q: want --session %s --name wren and no --fork", calls[1], r.log)
	}
	if !strings.Contains(r.out.String(), "wren restarts on its session log") {
		t.Fatalf("the run said nothing of the restart:\n%s", r.out.String())
	}
	if _, err := os.Stat(r.c.ResumePath()); !os.IsNotExist(err) {
		t.Fatal("the resume marker was left behind")
	}
}

// A run sees a resume marker even when the member is the foreman: a foreman's
// done restarts nothing, its resume does (the board is its state, the log its conversation).
func TestAForemansResumeMarkerRestartsIt(t *testing.T) {
	r := newRestartRig(t)
	foremanRepo(t, r.rig, foremanToml)
	var calls [][]string
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		calls = append(calls, a)
		if len(calls) == 1 {
			r.step()
			r.resumeMarker(env)
		}
		return nil
	}
	if err := r.c.Run("foreman"); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 2 || !argsHave(calls[1], "--session", r.log) {
		t.Fatalf("starts %q: a foreman's resume marker must start its pig on the log", calls)
	}
}

// A done's marker wins: that start is fresh, not a resume.
func TestADoneMarkerBeatsAResumeMarkerInTheRun(t *testing.T) {
	r := newRestartRig(t)
	var calls [][]string
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		calls = append(calls, a)
		if len(calls) == 1 {
			r.step()
			r.resumeMarker(env)
			endsTask(t, env, "abc123") // a done after the resume marker
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(r.c.ResumePath()); !os.IsNotExist(err) {
		t.Error("the resume marker stood after the done won")
	}
	if len(calls) != 2 {
		t.Fatalf("%d starts, want 2 (the done restarted it fresh)", len(calls))
	}
	for i, a := range calls {
		if i > 0 && argsHave(a, "--session", r.log) {
			t.Fatalf("start %d resumed the session although a done came after the resume marker: %q", i, a)
		}
	}
}

// check 1, step 3b: a run outside hug's server is moved: its live file is gone
// before the hosted start, and this process starts the pig no more.
func TestAResumeMarkerOfARunOutsideHugsServerMovesIt(t *testing.T) {
	r := newRestartRig(t)
	r.c.Socket, r.c.Pane = "", "" // a plain window
	var moved []string
	r.c.Move = func(c Config, role, session string) error {
		if _, err := os.Stat(c.livePath("wren")); !os.IsNotExist(err) {
			t.Error("the old run's live file was still there when the new one was started: two runs of one name")
		}
		moved = append(moved, role+"|"+session)
		// the new run has registered by the time this run returns: its file is its own
		os.MkdirAll(c.liveDir(), 0o755)
		os.WriteFile(c.livePath("wren"), []byte(`{"name":"wren","pid":1,"restart":1}`+"\n"), 0o644)
		return nil
	}
	calls := 0
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		calls++
		r.step()
		r.resumeMarker(env)
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || len(moved) != 1 || moved[0] != "mechanic|"+r.log {
		t.Fatalf("pig started %d times, moved %q; want 1 and [mechanic|%s]", calls, moved, r.log)
	}
	if _, err := os.Stat(r.c.livePath("wren")); err != nil {
		t.Fatal("the old run removed the live file of the run that replaced it (its deferred unregister)")
	}
}

// check 4: a move that fails names the session and the command that opens it.
func TestAMoveThatFailsNamesTheSessionAndTheCommand(t *testing.T) {
	r := newRestartRig(t)
	r.c.Socket, r.c.Pane = "", ""
	r.c.Move = func(c Config, role, session string) error { return fmt.Errorf("no tmux") }
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.step()
		r.resumeMarker(env)
		return nil
	}
	err := r.c.Run("mechanic")
	msg := r.out.String()
	if err != nil {
		msg += err.Error()
	}
	if !strings.Contains(msg, "could not move wren into hug's window (no tmux)") || !strings.Contains(msg, r.log) || !strings.Contains(msg, "fix: hug team run wren --session "+r.log) {
		t.Fatalf("a failed move must say which session it was and the command that opens it:\n%s", msg)
	}
}

// check 4: a resumed pig that fails at once says which session it was.
func TestAResumedPigThatFailsNamesItsSession(t *testing.T) {
	r := newRestartRig(t)
	n := 0
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		n++
		if n == 1 {
			r.step()
			r.resumeMarker(env)
			return nil
		}
		return fmt.Errorf("pig: exit status 1")
	}
	err := r.c.Run("mechanic")
	msg := r.out.String()
	if err != nil {
		msg += err.Error()
	}
	if !strings.Contains(msg, r.log) || !strings.Contains(msg, "hug team run wren --session "+r.log) {
		t.Fatalf("a failed restart must name the session and the command that opens it:\n%s", msg)
	}
}

// The run says what it can do in its live file: an older run has no mark.
func TestARunRegistersThatItCanRestartItself(t *testing.T) {
	r := newRestartRig(t)
	var live Live
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		b, err := os.ReadFile(r.c.livePath("wren"))
		if err != nil {
			t.Fatal(err)
		}
		json.Unmarshal(b, &live)
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if live.Restart != 1 {
		t.Fatalf("live file %+v: want restart 1", live)
	}
}

func (r *restartRig) liveFile(name string, restart int) {
	r.t.Helper()
	os.MkdirAll(r.c.liveDir(), 0o755)
	b, _ := json.Marshal(Live{Name: name, Pid: os.Getpid(), Role: "mechanic", Board: r.c.Board, Restart: restart, Started: "2030-01-02T03:00:00Z"})
	if err := os.WriteFile(r.c.livePath(name), append(b, '\n'), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

// crab's point 1: a run older than this command knows no resume marker. The
// command changes nothing but the record of the session, and says the
// person's way (stop would cut the turn off: it signals at once).
func TestRestartOfARunThatCannotRestartItselfChangesNothingButTheRecord(t *testing.T) {
	r := newRestartRig(t)
	r.liveFile("wren", 0)
	r.c.Procs = func() ([]Proc, error) {
		return []Proc{{Pid: os.Getpid(), Ppid: 1, Args: []string{"hug", "team", "run", "mechanic", "--name", "wren"}}, {Pid: 4242, Ppid: os.Getpid(), Args: []string{"pig", "--name", "wren"}}}, nil
	}
	old := SessionOfPig
	SessionOfPig = func(pid int) string {
		if pid == 4242 {
			return r.log
		}
		return ""
	}
	t.Cleanup(func() { SessionOfPig = old })
	err := r.c.RestartMember("wren")
	if err == nil {
		t.Fatal("a run that cannot restart itself was said to restart")
	}
	for _, want := range []string{"wren runs on an older hug that cannot restart itself", "/quit", "hug team run wren"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal lacks %q:\n%s", want, err)
		}
	}
	if _, serr := os.Stat(r.c.ResumePath()); !os.IsNotExist(serr) {
		t.Error("a marker was left for a run that does not read it")
	}
	rec, ok := r.c.readSessionRecord("wren")
	if !ok || rec.Path != r.log {
		t.Fatalf("the record of the session: %+v ok=%v; want path %s", rec, ok, r.log)
	}
	if fi, _ := os.Stat(r.c.sessionRecordPath("wren")); fi == nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("the record must be 0600: %v", fi)
	}
}

func TestRestartLeavesTheMarkerOfARunThatCan(t *testing.T) {
	r := newRestartRig(t)
	r.liveFile("wren", 1)
	if err := r.c.RestartMember("wren"); err != nil {
		t.Fatal(err)
	}
	if !piginbox.RestartPending(r.c.ResumePath()) {
		t.Fatal("no marker was left")
	}
	if !strings.Contains(r.out.String(), "wren restarts after this turn") {
		t.Fatalf("said %q", r.out.String())
	}
}

// A marker already there (a done's) is never overwritten, and it is said.
func TestRestartNeverOverwritesADoneMarker(t *testing.T) {
	r := newRestartRig(t)
	r.liveFile("wren", 1)
	piginbox.WriteRestart(r.c.MarkerPath(), piginbox.Restart{Member: "wren", Task: "abc123", At: r.now})
	if err := r.c.RestartMember("wren"); err != nil {
		t.Fatal(err)
	}
	if m, ok := piginbox.TakeRestart(r.c.MarkerPath()); !ok || m.Resume || m.Task != "abc123" {
		t.Fatalf("the done marker was changed: %+v", m)
	}
	if piginbox.RestartPending(r.c.ResumePath()) {
		t.Fatal("a resume marker was left beside the done marker")
	}
	if !strings.Contains(r.out.String(), "already restarting") {
		t.Fatalf("it did not say that a restart is already on its way: %q", r.out.String())
	}
}

func TestRestartOfAMemberThatDoesNotRunSaysHowToStartIt(t *testing.T) {
	r := newRestartRig(t)
	err := r.c.RestartMember("wren")
	if err == nil || !strings.Contains(err.Error(), "fix: hug team run wren") {
		t.Fatalf("got %v; want a refusal with fix: hug team run wren", err)
	}
}

// step 5: a member that does not run resumes its last session while its task
// is still its own and not finished; --new and a finished or other task start fresh.
func TestRunOfAMemberThatDoesNotRunResumesItsLastSession(t *testing.T) {
	for _, tc := range []struct {
		name     string
		rows     string
		task     string // --task
		new      bool
		resume   bool
		sayAlso  string
		sayNever string
	}{
		{"its task goes on", activeRow, "", false, true, "resuming wren's last session", "starting fresh"},
		{"--new", activeRow, "", true, false, "", "resuming"},
		{"the task is finished", "", "", false, false, "task abc123 is finished", "resuming wren"},
		{"another task is asked", activeRow, "zzz999", false, false, "starting fresh", "resuming wren"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newRestartRig(t)
			r.rows = tc.rows
			r.c.Task, r.c.New = tc.task, tc.new
			if err := r.c.writeSessionRecord("wren", r.log, "abc123"); err != nil {
				t.Fatal(err)
			}
			if err := r.c.Run("mechanic"); err != nil {
				t.Fatal(err)
			}
			var first []string
			for _, a := range r.exec {
				if !argsHave(a, "-p") {
					first = a
					break
				}
			}
			if got := argsHave(first, "--session", r.log); got != tc.resume {
				t.Fatalf("resumed=%v, want %v: %q\n%s", got, tc.resume, first, r.out.String())
			}
			if tc.sayAlso != "" && !strings.Contains(r.out.String(), tc.sayAlso) {
				t.Errorf("the run did not say %q:\n%s", tc.sayAlso, r.out.String())
			}
			if tc.sayNever != "" && strings.Contains(r.out.String(), tc.sayNever) {
				t.Errorf("the run said %q:\n%s", tc.sayNever, r.out.String())
			}
			if !strings.Contains(r.out.String(), "--new") && tc.resume {
				t.Errorf("a resume must say how to start fresh (--new):\n%s", r.out.String())
			}
			if !tc.resume && !tc.new && !strings.Contains(r.out.String(), "hug team run wren --session "+r.log) {
				t.Errorf("a fresh start must say how to resume the old session:\n%s", r.out.String())
			}
		})
	}
}

// --session FILE is refused when a live run holds the log, when the file
// cannot be read, and when it belongs to another project's folder.
func TestSessionFlagRefusals(t *testing.T) {
	for _, tc := range []struct {
		name string
		do   func(r *restartRig) string // returns the log to give
		want string
	}{
		{"held by a live run", func(r *restartRig) string {
			r.liveFile("oak", 1)
			r.c.writeSessionRecord("oak", r.log, "abc123")
			return r.log
		}, "is in use by oak"},
		{"unreadable", func(r *restartRig) string { return filepath.Join(filepath.Dir(r.log), "nothing.jsonl") }, "cannot be read"},
		{"another project", func(r *restartRig) string {
			p := filepath.Join(filepath.Dir(r.log), "other.jsonl")
			r.writeSession(p, "/somewhere/else")
			return p
		}, "belongs to /somewhere/else"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newRestartRig(t)
			r.c.Session = tc.do(r)
			err := r.c.Run("mechanic")
			if err == nil || !strings.Contains(err.Error(), tc.want) || !strings.Contains(err.Error(), "fix:") {
				t.Fatalf("got %v; want a refusal with %q and a fix: line", err, tc.want)
			}
			if len(r.exec) != 0 {
				t.Fatalf("a pig was started: %q", r.exec)
			}
		})
	}
}

func TestSessionFlagResumesThatLog(t *testing.T) {
	r := newRestartRig(t)
	r.c.Session = r.log
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if len(r.exec) == 0 || !argsHave(r.exec[0], "--session", r.log) || argsHave(r.exec[0], "--fork") {
		t.Fatalf("starts %q; want --session %s", r.exec, r.log)
	}
}
