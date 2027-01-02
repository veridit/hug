//go:build !windows

package team

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

func TestAMovedRunAttachesOnlyAPlainWindowWithATerminal(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		tmux     string
		terminal bool
		want     bool
	}{{"", true, true}, {"", false, false}, {"/tmp/tmux-1/team,123,0", true, false}, {"/tmp/tmux-1/team,123,0", false, false}} {
		if got := attachesAfterMove(tc.tmux, tc.terminal); got != tc.want {
			t.Errorf("attachesAfterMove(%q, %v) = %v, want %v", tc.tmux, tc.terminal, got, tc.want)
		}
	}
}

// memberRecord leaves what a run of an older version would have: the record of
// the member's session, with a log of this project (the rig's repo).
func (h *hostRig) memberRecord(name string) string {
	h.t.Helper()
	log := filepath.Join(h.dir, "session-"+name+".jsonl")
	hdr := fmt.Sprintf(`{"type":"session","version":3,"id":"s1","timestamp":"2030-01-02T03:04:00.000Z","cwd":%q}`+"\n", h.repo)
	if err := os.WriteFile(log, []byte(hdr), 0o644); err != nil {
		h.t.Fatal(err)
	}
	c := Config{DataDir: filepath.Join(h.dir, "hughome", "data"), Board: canonicalPath(filepath.Join(h.repo, ".git"))}
	if err := c.writeSessionRecord(name, log, ""); err != nil {
		h.t.Fatal(err)
	}
	return log
}

func (h *hostRig) liveOf(name string) (Live, bool) {
	c := Config{DataDir: filepath.Join(h.dir, "hughome", "data")}
	for _, l := range c.liveFiles() {
		if l.Name == name {
			return l, true
		}
	}
	return Live{}, false
}

func (h *hostRig) lines(file string) []string {
	b, _ := os.ReadFile(filepath.Join(h.dir, "out", file))
	return strings.Fields(strings.ReplaceAll(strings.TrimSpace(string(b)), "\n", " \n "))
}

func (h *hostRig) argLines(name string) []string {
	b, _ := os.ReadFile(filepath.Join(h.dir, "out", "args-"+name))
	var out []string
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

func (h *hostRig) restart(name string) string {
	h.t.Helper()
	cmd := exec.Command(h.hug, "team", "restart", name)
	cmd.Dir, cmd.Env = h.repo, h.starterEnv()
	out, err := cmd.CombinedOutput()
	if err != nil {
		h.t.Fatalf("hug team restart %s: %v\n%s", name, err, out)
	}
	return string(out)
}

// endTurn plays the extension at the end of a turn: pig ends (the marker
// stood), with nothing after it.
func (h *hostRig) endPig(name string) {
	h.t.Helper()
	pid, err := strconv.Atoi(strings.TrimSpace(h.out("pid-" + name)))
	if err != nil {
		h.t.Fatalf("pid of %s's pig: %v", name, err)
	}
	if err := syscall.Kill(pid, syscall.SIGTERM); err != nil {
		h.t.Fatal(err)
	}
}

// check 1 (ak2mas): hug team restart NAME of a run in a plain window (here:
// with no terminal) moves it into hug's server, on the same session log, with
// the installed hug, one run of the name; the window is free.
func TestRestartMovesARunOfAPlainWindowIntoHugsServer(t *testing.T) {
	t.Parallel()
	h := newHostRig(t)
	log := h.memberRecord("maple")
	cmd := exec.Command(h.hug, "team", "run", "engineer", "--name", "maple")
	cmd.Dir, cmd.Env = h.repo, h.starterEnv()
	in, _ := cmd.StdinPipe() // a pipe is no terminal: the run stays in this window
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { in.Close(); cmd.Process.Kill() })
	h.wait(h.outLabel, "up-maple")
	old, ok := h.liveOf("maple")
	if !ok || old.Restart != restartAbility || old.Pane != "" {
		t.Fatalf("the plain run's live file: %+v ok=%v", old, ok)
	}
	if said := h.restart("maple"); !strings.Contains(said, "maple restarts after this turn") {
		t.Fatalf("hug team restart said %q", said)
	}
	h.endPig("maple")
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	if err := <-done; err != nil {
		t.Fatalf("the window's run ended with %v:\n%s", err, out.String())
	}
	if !strings.Contains(out.String(), "maple runs on in hug's own window: hug team run maple") {
		t.Fatalf("the window was not told where maple went:\n%s", out.String())
	}
	h.wait(h.outLabel, "up-maple") // the second pig of maple is up
	args := h.argLines("maple")
	if len(args) != 2 || !strings.Contains(args[1], "--session "+log) || strings.Contains(args[1], "--fork") || !strings.Contains(args[1], "--name maple") {
		t.Fatalf("pig starts: %q; want a second one on --session %s", args, log)
	}
	if got := h.panes(); len(got) != 1 || !strings.HasSuffix(got[0], " 0") {
		t.Fatalf("hug's server should have one live pane, has %q", got)
	}
	now, ok := h.liveOf("maple")
	if !ok || now.Pid == old.Pid || now.Pane == "" {
		t.Fatalf("live file after the move: %+v (was %+v)", now, old)
	}
	ps, _ := exec.Command("ps", "-o", "command=", "-p", strconv.Itoa(now.Pid)).Output()
	if !strings.Contains(string(ps), h.hug) {
		t.Fatalf("the moved run is %q, not the installed hug %s", strings.TrimSpace(string(ps)), h.hug)
	}
}

// check 1, in hug's own server: the same run restarts its pig on the same log,
// in the same pane; nothing else is started.
func TestRestartInHugsServerKeepsTheRunAndItsPane(t *testing.T) {
	t.Parallel()
	h := newHostRig(t)
	log := h.memberRecord("maple")
	w := h.startHosted("maple")
	w.close()
	h.wait(h.outLabel, "done-"+w.id)
	before, ok := h.liveOf("maple")
	if !ok || before.Pane == "" {
		t.Fatalf("hosted run's live file: %+v", before)
	}
	h.restart("maple")
	h.endPig("maple")
	h.wait(h.outLabel, "up-maple")
	args := h.argLines("maple")
	if len(args) != 2 || !strings.Contains(args[1], "--session "+log) || strings.Contains(args[1], "--fork") {
		t.Fatalf("pig starts: %q; want a second one on --session %s", args, log)
	}
	after, _ := h.liveOf("maple")
	if after.Pid != before.Pid || after.Pane != before.Pane {
		t.Fatalf("the run or its pane changed: %+v -> %+v", before, after)
	}
	if got := h.panes(); len(got) != 1 {
		t.Fatalf("panes %q; want exactly one", got)
	}
}

// A run that is older than the command: no mark in its live file, nothing is left for it.
func TestRestartOfAnOlderRunLeavesItAlone(t *testing.T) {
	t.Parallel()
	h := newHostRig(t)
	w := h.startHosted("maple")
	w.close()
	h.wait(h.outLabel, "done-"+w.id)
	l, _ := h.liveOf("maple")
	b, _ := json.Marshal(map[string]any{"name": "maple", "pid": l.Pid, "role": l.Role, "board": l.Board, "pane": l.Pane, "socket": l.Socket, "started": l.Started})
	os.WriteFile(l.file, append(b, '\n'), 0o644)
	cmd := exec.Command(h.hug, "team", "restart", "maple")
	cmd.Dir, cmd.Env = h.repo, h.starterEnv()
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "maple runs on an older hug that cannot restart itself") {
		t.Fatalf("err=%v out=%s", err, out)
	}
	if !h.alive("maple") {
		t.Fatal("the older run's pig was ended")
	}
	_ = io.Discard
}
