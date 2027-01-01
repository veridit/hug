//go:build !windows

package team

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// member is a live fake member: a process "hug team run engineer --name N"
// (a script named hug) with a child "pig --name N" (a script named pig), as
// ps shows a real one. gone closes when both have ended: they are the only
// holders of the output pipe, so its end is the proof, with no polling.
type member struct {
	name     string
	run, pig int
	gone     chan struct{}
}

func (m *member) alive(pid int) bool { return syscall.Kill(pid, 0) == nil }

func startMember(t *testing.T, dir, name string) *member { return startMemberWith(t, dir, name, false) }

// startMemberWith with pigEnded: the run's pig has already ended (a member at
// its context limit) and the run sits waiting, as in its pane.
func startMemberWith(t *testing.T, dir, name string, pigEnded bool) *member {
	t.Helper()
	bin := filepath.Join(dir, "bin-"+name)
	os.MkdirAll(bin, 0o755)
	os.WriteFile(filepath.Join(bin, "pig"), []byte("#!/bin/sh\necho $$\nsleep 300 >/dev/null 2>&1 &\nwait\n"), 0o755)
	hug := "#!/bin/sh\n\"$(dirname \"$0\")/pig\" --name " + name + " &\nwait\n"
	if pigEnded {
		os.WriteFile(filepath.Join(bin, "pig"), []byte("#!/bin/sh\necho $$\n"), 0o755)
		hug = "#!/bin/sh\n\"$(dirname \"$0\")/pig\" --name " + name + "\necho pigended\nsleep 300 >/dev/null 2>&1 &\nwait\n"
	}
	os.WriteFile(filepath.Join(bin, "hug"), []byte(hug), 0o755)
	cmd := exec.Command(filepath.Join(bin, "hug"), "team", "run", "engineer", "--name", name)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	m := &member{name: name, run: cmd.Process.Pid, gone: make(chan struct{})}
	t.Cleanup(func() { syscall.Kill(-m.run, syscall.SIGKILL) })
	br := bufio.NewReader(out)
	line, err := br.ReadString('\n') // the pig is running
	if err != nil {
		t.Fatalf("fake pig of %s said nothing: %v", name, err)
	}
	fmt.Sscanf(line, "%d", &m.pig)
	if pigEnded {
		if line, err = br.ReadString('\n'); err != nil || line != "pigended\n" { // the run has reaped its pig
			t.Fatalf("run of %s said %q, %v; want pigended", name, line, err)
		}
		m.pig = 0
	}
	go func() {
		io.Copy(io.Discard, br) // returns at EOF: every holder of the pipe has ended
		cmd.Wait()
		close(m.gone)
	}()
	return m
}

type stopRig struct {
	t     *testing.T
	c     Config
	out   *bytes.Buffer
	calls string
	dir   string
}

// newStopRig has a fake tmux that logs its arguments and answers a
// session-name query with "sess-" and the pane's number.
func newStopRig(t *testing.T) *stopRig {
	dir := t.TempDir()
	r := &stopRig{t: t, out: &bytes.Buffer{}, dir: dir, calls: filepath.Join(dir, "tmux.calls")}
	tmux := filepath.Join(dir, "tmux")
	script := "#!/bin/sh\necho \"$*\" >> '" + r.calls + "'\ncase \"$*\" in *display-message*) echo \"$*\" | sed -n 's/.*-t %\\([0-9]*\\) .*/sess-\\1/p';; esac\n"
	if err := os.WriteFile(tmux, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	// 8ppt3y: stop ends the members of one repository; outside every repository it ends none.
	r.c = Config{DataDir: filepath.Join(dir, "data"), Cwd: dir, Out: r.out, Tmux: tmux, Board: filepath.Join(dir, "repo", ".git")}
	return r
}

func (r *stopRig) live(name string, pid int, pane string) {
	if err := os.MkdirAll(r.c.liveDir(), 0o755); err != nil {
		r.t.Fatal(err)
	}
	b, _ := json.Marshal(Live{Pid: pid, Role: "engineer", Board: r.c.Board, Pane: pane, Socket: "/tmp/sock"})
	if err := os.WriteFile(filepath.Join(r.c.liveDir(), name+".json"), b, 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func (r *stopRig) tmuxCalls() string {
	b, _ := os.ReadFile(r.calls)
	return string(b)
}

func (r *stopRig) liveFile(name string) bool {
	_, err := os.Stat(filepath.Join(r.c.liveDir(), name+".json"))
	return err == nil
}

// bzw0e0 check 1: with two members live, hug team stop A ends A's run, its pig
// and its pane, says what it ended, and leaves B's run, pig and pane alone.
func TestStopEndsOneMemberAndLeavesTheOtherRunning(t *testing.T) {
	r := newStopRig(t)
	a, b := startMember(t, r.dir, "ant"), startMember(t, r.dir, "bee")
	r.live("ant", a.run, "%1")
	r.live("bee", b.run, "%2")
	if err := r.c.Stop("ant"); err != nil {
		t.Fatal(err)
	}
	<-a.gone // both of ant's processes ended
	if want := fmt.Sprintf("ended ant (pid %d, session sess-1)", a.run); !strings.Contains(r.out.String(), want) {
		t.Errorf("said %q, want it to contain %q", r.out.String(), want)
	}
	if !b.alive(b.run) || !b.alive(b.pig) {
		t.Errorf("bee's run (%d) or pig (%d) was ended by stopping ant", b.run, b.pig)
	}
	calls := r.tmuxCalls()
	if !strings.Contains(calls, "-S /tmp/sock kill-pane -t %1") {
		t.Errorf("tmux calls %q lack the kill of ant's pane %%1", calls)
	}
	if strings.Contains(calls, "%2") || strings.Contains(calls, "kill-server") || strings.Contains(calls, "kill-session") {
		t.Errorf("tmux calls %q touch more than ant's pane", calls)
	}
	if r.liveFile("ant") || !r.liveFile("bee") {
		t.Errorf("live files after the stop: ant %v, bee %v; want false, true", r.liveFile("ant"), r.liveFile("bee"))
	}
}

// bzw0e0 check 2: an unknown name and a dead one are refused with a fix:
// line that works, and nothing is killed or sent to tmux.
func TestStopRefusesAnUnknownOrDeadName(t *testing.T) {
	r := newStopRig(t)
	b := startMember(t, r.dir, "bee")
	r.live("bee", b.run, "%2")
	dead := exec.Command("true")
	if err := dead.Run(); err != nil {
		t.Fatal(err)
	}
	r.live("emu", dead.ProcessState.Pid(), "%3")
	for _, name := range []string{"yak", "emu"} {
		err := r.c.Stop(name)
		if err == nil || !strings.Contains(err.Error(), "fix: hug team ls") {
			t.Errorf("Stop(%q) = %v, want a refusal ending in 'fix: hug team ls'", name, err)
		}
		// crab 2gx6fz: a pig resumed by hand has no live file; the refusal names that case.
		if err != nil && !strings.Contains(err.Error(), "pig --session") {
			t.Errorf("Stop(%q) = %v, want it to name a pig resumed by hand (pig --session) as having no live file", name, err)
		}
	}
	if !b.alive(b.run) || !b.alive(b.pig) || r.tmuxCalls() != "" {
		t.Errorf("a refused stop touched something: bee alive %v/%v, tmux calls %q", b.alive(b.run), b.alive(b.pig), r.tmuxCalls())
	}
}

// bzw0e0 ruling: the recorded pid must still be that member's run (a pid is
// reused): a file for ant whose pid is bee's run, or a bystander, is refused
// and nothing is killed.
func TestStopRefusesAPidThatIsNotThatMembersRun(t *testing.T) {
	r := newStopRig(t)
	b := startMember(t, r.dir, "bee")
	bystander := exec.Command("sleep", "300")
	if err := bystander.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { bystander.Process.Kill(); bystander.Wait() })
	r.live("ant", b.run, "%1")                 // bee's run under ant's name
	r.live("cat", bystander.Process.Pid, "%3") // not a hug team run at all
	for _, name := range []string{"ant", "cat"} {
		err := r.c.Stop(name)
		if err == nil || !strings.Contains(err.Error(), "fix: hug team ls") {
			t.Errorf("Stop(%q) = %v, want a refusal ending in 'fix: hug team ls'", name, err)
		}
	}
	if !b.alive(b.run) || !b.alive(b.pig) || bystander.Process.Signal(syscall.Signal(0)) != nil || r.tmuxCalls() != "" {
		t.Errorf("a refused stop touched something; tmux calls %q", r.tmuxCalls())
	}
}

// bzw0e0 ruling: no name lists the live members and refuses.
func TestStopWithoutANameListsLiveMembersAndRefuses(t *testing.T) {
	r := newStopRig(t)
	b := startMember(t, r.dir, "bee")
	r.live("bee", b.run, "%2")
	err := r.c.Stop("")
	if err == nil || !strings.Contains(err.Error(), "bee") || !strings.Contains(err.Error(), "fix: hug team stop bee") {
		t.Errorf("Stop(\"\") = %v, want a refusal naming bee with 'fix: hug team stop bee'", err)
	}
	if !b.alive(b.run) {
		t.Error("a nameless stop ended bee")
	}
}

// crab's amend on bzw0e0: a run that is verified as hug team run but whose pig
// has ended (the member hit its context limit) is ended with its pane, and
// the line says the pig had already ended.
func TestStopEndsARunWhosePigHasAlreadyEnded(t *testing.T) {
	r := newStopRig(t)
	a := startMemberWith(t, r.dir, "ant", true)
	b := startMember(t, r.dir, "bee")
	r.live("ant", a.run, "%1")
	r.live("bee", b.run, "%2")
	if err := r.c.Stop("ant"); err != nil {
		t.Fatal(err)
	}
	<-a.gone
	if want := fmt.Sprintf("ended ant (pid %d, session sess-1; its pig had already ended)", a.run); !strings.Contains(r.out.String(), want) {
		t.Errorf("said %q, want it to contain %q", r.out.String(), want)
	}
	if !strings.Contains(r.tmuxCalls(), "-S /tmp/sock kill-pane -t %1") || strings.Contains(r.tmuxCalls(), "%2") {
		t.Errorf("tmux calls %q: want ant's pane %%1 killed and not bee's", r.tmuxCalls())
	}
	if !b.alive(b.run) || !b.alive(b.pig) || r.liveFile("ant") {
		t.Error("bee was ended or ant's live file is left")
	}
}
