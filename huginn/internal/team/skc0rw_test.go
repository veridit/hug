//go:build !windows

package team

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// second runs hug team ARGS with no terminal and returns what it said and
// whether it failed.
func (h *hostRig) second(env []string, args ...string) (string, bool) {
	h.t.Helper()
	cmd := exec.Command(h.hug, append([]string{"team"}, args...)...)
	cmd.Dir, cmd.Env = h.repo, env
	cmd.Stdin = strings.NewReader("")
	out, err := cmd.CombinedOutput()
	return string(out), err != nil
}

func (h *hostRig) noTmuxPath() string {
	only := filepath.Join(h.dir, "notmux")
	os.MkdirAll(only, 0o755)
	for _, tool := range []string{"git", "sh", "env", "ps", "uname", "cat", "sed", "tr", "head", "sleep", "bash"} {
		if p, err := exec.LookPath(tool); err == nil {
			os.Symlink(p, filepath.Join(only, tool))
		}
	}
	return h.bin + ":" + only
}

// skc0rw check 1: maple runs in a pane of another tmux server (crab's
// tmux -L team), or in a plain window with no tmux. hug team run maple and
// hug team run engineer --name maple, typed in a terminal or without one, start
// nothing, say where maple runs, and end with a fix: line and a non-zero status.
func TestARunOfAMemberThatLivesElsewhereStartsNothingAndSaysWhere(t *testing.T) {
	t.Parallel()
	for _, where := range []string{"another tmux", "a plain window"} {
		t.Run(where, func(t *testing.T) {
			h := newHostRig(t)
			var env []string
			var want []string
			if where == "another tmux" {
				sock, _ := h.tm(h.outLabel, "display-message", "-p", "#{socket_path}")
				env = h.starterEnv("TMUX="+sock+",1,0", "TMUX_PANE=%0")
				want = []string{"maple runs already, in another window (tmux pane %0). Nothing was started.", "hug team stop maple, then hug team run maple"}
			} else {
				env = h.starterEnv("PATH=" + h.noTmuxPath())
				want = []string{"maple runs already, in a plain window (pid ", "Nothing was started.", "hug team stop maple, then hug team run maple"}
			}
			h.terminal(env, "run", "engineer", "--name", "maple")
			h.wait(h.outLabel, "up-maple")
			first := h.out("pid-maple")
			for _, args := range [][]string{{"run", "maple"}, {"run", "engineer", "--name", "maple"}} {
				out, failed := h.second(h.starterEnv(), args...)
				if !failed {
					t.Fatalf("hug team %v with maple alive exited 0:\n%s", args, out)
				}
				for _, w := range want {
					if !strings.Contains(out, w) {
						t.Errorf("hug team %v said no %q:\n%s", args, w, out)
					}
				}
				lines := strings.Split(strings.TrimSpace(out), "\n")
				if !strings.HasPrefix(lines[len(lines)-1], "fix: ") {
					t.Errorf("the last line is not a fix: line:\n%s", out)
				}
				// The fix: line is one an agent may run unread: it ends nobody.
				if fix := lines[len(lines)-1]; strings.Contains(fix, "team stop") || !strings.Contains(fix, `hug msg send maple "`) {
					t.Errorf("the fix: line must write to maple and never stop it (no terminal here): %q", fix)
				}
			}
			// The same from a terminal: the hosted path starts no server and no second run.
			w := h.terminal(h.starterEnv(), "run", "engineer", "--name", "maple")
			h.wait(h.outLabel, "done-"+w.id)
			if code := w.exit(); code == "" || code == "0" {
				t.Errorf("from a terminal the second run exited %q, want non-zero", code)
			}
			if out, err := h.tm(h.hugLabel, "list-sessions"); err == nil {
				t.Errorf("a second run started hug's tmux server: %s", out)
			}
			if got := h.out("pid-maple"); got != first {
				t.Errorf("maple's pid went from %s to %s: a second run started", first, got)
			}
		})
	}
}

// skc0rw check 2: a live file whose pid is gone, or is another program's,
// does not stop a start, and the start takes the name.
func TestAStaleLiveFileDoesNotStopAStart(t *testing.T) {
	t.Parallel()
	for _, stale := range []string{"pid gone", "another program's pid"} {
		t.Run(stale, func(t *testing.T) {
			h := newHostRig(t)
			pid := os.Getppid() // alive, and not a hug team run
			if stale == "pid gone" {
				p := exec.Command("true")
				if err := p.Run(); err != nil {
					t.Fatal(err)
				}
				pid = p.Process.Pid
			}
			dir := filepath.Join(h.dir, "hughome", "data", "team", "live")
			os.MkdirAll(dir, 0o755)
			b, _ := json.Marshal(Live{Name: "maple", Pid: pid, Role: "engineer", Board: filepath.Join(h.repo, ".git")})
			if err := os.WriteFile(filepath.Join(dir, "maple.json"), b, 0o644); err != nil {
				t.Fatal(err)
			}
			h.terminal(h.starterEnv(), "run", "engineer", "--name", "maple")
			h.wait(h.outLabel, "up-maple")
			if !h.alive("maple") {
				t.Fatal("maple did not start over a stale live file")
			}
		})
	}
}

// skc0rw: the two places that judge a name are each tested on their own, so
// that neither hides the other: hostRun, which answers before any tmux server
// or window is made, and register, which decides under the lock.
func TestHostRunAndRegisterRefuseANameThatLives(t *testing.T) {
	hostDisabled = false // the seam of the Main tests; this test is not parallel
	t.Cleanup(func() { hostDisabled = true })
	r := newStopRig(t)
	a := startMember(t, r.dir, "ant")
	r.live("ant", a.run, "%1")
	c := r.c
	c.Name = "ant"
	var errOut strings.Builder
	code, done := c.hostRun("engineer", &errOut)
	if !done || code == 0 || !strings.Contains(errOut.String(), "ant runs already") || !strings.Contains(errOut.String(), "in another window (tmux pane %1)") {
		t.Errorf("hostRun with ant alive: code=%d done=%v said %q", code, done, errOut.String())
	}
	_, _, err := c.register("engineer")
	if err == nil || !strings.Contains(err.Error(), "ant runs already") || !strings.Contains(err.Error(), "\nfix: ") {
		t.Errorf("register with ant alive: %v", err)
	}
	if n := len(c.liveFiles()); n != 1 {
		t.Errorf("%d live files after the refusals, want ant's alone", n)
	}
}

// skc0rw: this process's own file (a run that replaced itself with the
// installed hug keeps its pid, b5xz4c) and another repository's run of the
// same name are not twins.
func TestOwnFileAndAnotherRepositorysRunAreNoTwin(t *testing.T) {
	r := newStopRig(t)
	r.c.Procs = procsOf(map[int]string{
		os.Getpid():  "/opt/bin/hug team run engineer --name ant",
		os.Getppid(): "/opt/bin/hug team run engineer --name bee",
	})
	r.live("ant", os.Getpid(), "")
	other := r.c
	other.Board = filepath.Join(r.dir, "elsewhere", ".git")
	b, _ := json.Marshal(Live{Pid: os.Getppid(), Role: "engineer", Board: other.Board})
	if err := os.WriteFile(filepath.Join(r.c.liveDir(), "bee.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	if l := r.c.twinOf("ant", "bee"); l != nil {
		t.Errorf("twinOf says %s (pid %d) is a twin", l.Name, l.Pid)
	}
}

// skc0rw amend, 1: with a terminal and a pane the fix: line opens the member;
// in no form does it hold team stop.
func TestTheFixLineOfARefusalNeverStopsAMember(t *testing.T) {
	for _, tc := range []struct {
		l        Live
		terminal bool
		fix      string
	}{
		{Live{Name: "sheep", Pid: 1, Pane: "%3", Socket: "/tmp/tmux-1/team"}, true, "fix: tmux -S /tmp/tmux-1/team attach -t %3"},
		{Live{Name: "sheep", Pid: 1, Pane: "%3", Socket: "/tmp/tmux-1/team"}, false, `fix: hug msg send sheep "your text"`},
		{Live{Name: "sheep", Pid: 1}, true, `fix: hug msg send sheep "your text"`},
	} {
		msg := twinError(&tc.l, tc.terminal, false).Error()
		lines := strings.Split(msg, "\n")
		if got := lines[len(lines)-1]; got != tc.fix || strings.Contains(got, "team stop") {
			t.Errorf("%+v: fix line %q, want %q", tc, got, tc.fix)
		}
		if !strings.Contains(lines[0], "To move it into hug's own window when it has finished its task: hug team stop sheep, then hug team run sheep") {
			t.Errorf("the words for moving it are missing: %q", lines[0])
		}
	}
}

// forkRig: a rig whose live file of member ant belongs to pid.
func forkRig(t *testing.T, pid int, procs []Proc) *rig {
	hostDisabled = false
	t.Cleanup(func() { hostDisabled = true })
	r := newRig(t)
	r.c.Name = "ant"
	r.c.Procs = func() ([]Proc, error) { return procs, nil }
	os.MkdirAll(r.c.liveDir(), 0o755)
	b, _ := json.Marshal(Live{Name: "ant", Pid: pid, Role: "engineer", Board: r.c.Board})
	if err := os.WriteFile(filepath.Join(r.c.liveDir(), "ant.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	return r
}

const antRun = "/opt/bin/hug team run engineer --name ant"

// skc0rw amend, 2: hug team fork of a name that lives elsewhere starts no pig.
func TestForkOfAMemberThatLivesStartsNothing(t *testing.T) {
	other := os.Getpid() + 100000
	r := forkRig(t, other, []Proc{{Pid: os.Getpid(), Ppid: 1, Args: []string{"go", "test"}}, {Pid: other, Ppid: 1, Args: strings.Fields(antRun)}})
	err := r.c.Fork("engineer")
	if err == nil || !strings.Contains(err.Error(), "ant runs already") || !strings.Contains(err.Error(), "Nothing was started.") {
		t.Fatalf("Fork with ant alive elsewhere: %v", err)
	}
	if len(r.exec) != 0 {
		t.Fatalf("a pig was started: %v", r.exec)
	}
}

// skc0rw amend, 2: the member's own next session is no twin: its run's own
// process forks it (Run forks in-process: the restart after hug task done, a
// handover), and a re-exec keeps the pid.
func TestForkOfTheMembersOwnNextSessionStarts(t *testing.T) {
	r := forkRig(t, os.Getpid(), []Proc{{Pid: os.Getpid(), Ppid: 1, Args: strings.Fields(antRun)}})
	if err := r.c.Fork("engineer"); err != nil {
		t.Fatal(err)
	}
	if len(r.exec) != 1 {
		t.Fatalf("forks: %v", r.exec)
	}
}

// skc0rw amend 3: a member's pig, a child of its run, types hug team run or
// hug team fork under its own name (tried on a scratch board: a second maple
// started inside the first). Nothing starts; it is told it runs already, and
// its fix: line is the next step of a member, not writing to itself.
func TestAMembersOwnPigCannotStartItselfAgain(t *testing.T) {
	ppid := os.Getppid()
	procs := []Proc{
		{Pid: os.Getpid(), Ppid: ppid + 1, Args: []string{"hug", "team", "run"}},
		{Pid: ppid + 1, Ppid: ppid, Args: []string{"sh", "-c", "hug team run engineer --name ant"}},
		{Pid: ppid, Ppid: 1, Args: strings.Fields(antRun)},
	}
	r := forkRig(t, ppid, procs)
	for name, do := range map[string]func() error{
		"register": func() error { _, _, err := r.c.register("engineer"); return err },
		"fork":     func() error { return r.c.Fork("engineer") },
	} {
		err := do()
		if err == nil || !strings.Contains(err.Error(), "ant runs already") {
			t.Fatalf("%s: %v", name, err)
		}
		lines := strings.Split(err.Error(), "\n")
		if got := lines[len(lines)-1]; got != "fix: hug task next" {
			t.Errorf("%s: fix line %q, want %q", name, got, "fix: hug task next")
		}
	}
	if len(r.exec) != 0 {
		t.Fatalf("a pig was started: %v", r.exec)
	}
}
