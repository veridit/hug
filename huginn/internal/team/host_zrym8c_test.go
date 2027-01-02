//go:build !windows

package team

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/veridit/hug/internal/tmuxtest"
)

// zrym8c: hug team run hosts its member in hug's own tmux server. The tests
// run the test binary as hug (TestMain), a shell script as pig, a second tmux
// server as the terminal, and tmux wait-for channels as the hooks: no sleeps.

func q(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }

type hostRig struct {
	t                  *testing.T
	dir, repo, bin     string
	tmux, hug          string
	hugLabel, outLabel string
	n                  int
}

var rigs atomic.Int32

func newHostRig(t *testing.T) *hostRig {
	t.Helper()
	tmux, err := exec.LookPath("tmux")
	if err != nil {
		t.Skip("tmux required")
	}
	self, _ := os.Executable()
	dir := t.TempDir()
	id := strconv.Itoa(int(rigs.Add(1))) // one label per rig: tests run in parallel
	// ps must show the process as "hug team run ...", as hug team stop checks:
	// the test binary is linked (or copied) to a file called hug.
	hug := filepath.Join(dir, "bin", "hug")
	os.MkdirAll(filepath.Dir(hug), 0o755)
	if err := os.Link(self, hug); err != nil {
		b, err := os.ReadFile(self)
		if err == nil {
			err = os.WriteFile(hug, b, 0o755)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	h := &hostRig{t: t, dir: dir, repo: filepath.Join(dir, "repo"), bin: filepath.Join(dir, "bin"), tmux: tmux, hug: hug,
		hugLabel: tmuxtest.Label("zrym8c-h" + id), outLabel: tmuxtest.Label("zrym8c-o" + id)}
	os.MkdirAll(h.bin, 0o755)
	os.MkdirAll(h.repo, 0o755)
	for _, a := range [][]string{{"init", "-q"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "x"}} {
		cmd := exec.Command("git", a...)
		cmd.Dir = h.repo
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", a, err, out)
		}
	}
	// The stand-in pig: a build (-p) ends at once; a member writes its
	// environment and pid, says it is up on a tmux channel, and answers lines.
	// HUG_TEST_FAILBUILD: the base build waits until a client is attached to hug's
	// server (hook first, then a look, so no order of events loses it), then fails:
	// the run ends with a failure while the window is on it.
	sock := "${TMUX%%,*}"
	waitAttached := "T=" + q(tmux) + "; $T -S " + sock + " set-hook -g client-attached \"run-shell '$T -S " + sock + " wait-for -S attached-build'\"; " +
		"[ \"$($T -S " + sock + " display -p -t $TMUX_PANE '#{session_attached}')\" = 0 ] && $T -S " + sock + " wait-for attached-build\n"
	failBuild := "if [ -n \"$HUG_TEST_FAILBUILD\" ]; then " + strings.TrimSuffix(waitAttached, "\n") + "; exit 1; fi\n"
	// HUG_TEST_ENDS=N: the member says it has no key and ends with N once a client is attached
	ends := "if [ -n \"$HUG_TEST_ENDS\" ]; then " + strings.TrimSuffix(waitAttached, "\n") + "; echo 'no key for this model'; exit $HUG_TEST_ENDS; fi\n"
	pig := "#!/bin/sh\ncase \" $* \" in *\" -p \"*) " + failBuild + "exit 0;; esac\nA=\"$*\"\nname=\"\"\nwhile [ $# -gt 0 ]; do [ \"$1\" = --name ] && name=$2; shift; done\n" +
		"echo \"$A\" >> \"$HUG_TEST_OUT/args-$name\"\nenv > \"$HUG_TEST_OUT/env-$name\"\necho $$ > \"$HUG_TEST_OUT/pid-$name\"\necho READY-$name\n" +
		"[ -n \"$HUG_TEST_TMUXARGS\" ] && " + q(tmux) + " $HUG_TEST_TMUXARGS wait-for -S up-$name\n" + ends +
		"while read l; do echo \"got $l\"; [ -n \"$HUG_TEST_TMUXARGS\" ] && " + q(tmux) + " $HUG_TEST_TMUXARGS wait-for -S got-$name; done\n"
	os.WriteFile(filepath.Join(h.bin, "pig"), []byte(pig), 0o755)
	os.MkdirAll(filepath.Join(dir, "out"), 0o755)
	t.Cleanup(func() {
		exec.Command(tmux, "-L", h.outLabel, "kill-server").Run() // the windows first: see below
		// End every pane's process group: a run that is only hung up
		// would still be writing into the folder the TempDir cleanup removes.
		if out, err := exec.Command(tmux, "-L", h.hugLabel, "list-panes", "-a", "-F", "#{pane_pid}").Output(); err == nil {
			for _, f := range strings.Fields(string(out)) {
				if pid, err := strconv.Atoi(f); err == nil {
					syscall.Kill(-pid, syscall.SIGKILL)
				}
			}
		}
		// The windows first: a window's hug that outlives the server it is attached
		// to would write its exit file into the folder being removed.
		for _, label := range []string{h.outLabel, h.hugLabel} {
			sock, _ := exec.Command(tmux, "-L", label, "display-message", "-p", "#{socket_path}").Output()
			exec.Command(tmux, "-L", label, "kill-server").Run()
			if p := strings.TrimSpace(string(sock)); p != "" {
				os.Remove(p) // a killed server leaves its socket file
			}
		}
	})
	h.tm(h.outLabel, "new-session", "-d", "-s", "keep", "-x", "100", "-y", "30", "sleep 600")
	h.tm(h.outLabel, "set", "-g", "remain-on-exit", "on") // a window shows what hug said after it ended
	return h
}

// tm runs tmux on a server and returns its output.
func (h *hostRig) tm(label string, args ...string) (string, error) {
	out, err := exec.Command(h.tmux, append([]string{"-L", label}, args...)...).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// wait blocks on a wait-for channel of a server; a missing signal fails the
// test after 30 seconds (a defect, not a budget).
func (h *hostRig) wait(label, channel string) {
	h.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if out, err := exec.CommandContext(ctx, h.tmux, "-L", label, "wait-for", channel).CombinedOutput(); err != nil {
		h.t.Fatalf("waiting for %s on %s: %v %s", channel, label, err, out)
	}
}

// waitShowing waits on the outer server's channel and, when it never comes,
// fails with what the window shows.
func (h *hostRig) waitShowing(w *window, channel string) {
	h.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if out, err := exec.CommandContext(ctx, h.tmux, "-L", h.outLabel, "wait-for", channel).CombinedOutput(); err != nil {
		scr, _ := h.tm(h.outLabel, "capture-pane", "-p", "-t", w.session)
		in, _ := h.tm(h.hugLabel, "list-panes", "-a", "-F", "#{session_name} dead=#{pane_dead} status=#{pane_dead_status} clients=#{session_attached}")
		inner, _ := h.tm(h.hugLabel, "capture-pane", "-p", "-t", "run-0")
		h.t.Fatalf("waiting for %s: %v %s\nthe window shows:\n%s\nhug's server: %s\n%s", channel, err, out, scr, in, inner)
	}
}

// starterEnv is what a person's shell has: extra entries win over the base.
func (h *hostRig) starterEnv(extra ...string) []string {
	env := []string{"HOME=" + h.dir, "HUG_HOME=" + filepath.Join(h.dir, "hughome"), "PATH=" + h.bin + ":" + filepath.Dir(h.tmux) + ":/usr/bin:/bin",
		"HUG_TEST_OUT=" + filepath.Join(h.dir, "out"), "HUG_TEAM_HOST_LABEL=" + h.hugLabel, "HUG_TEST_TMUXARGS=-L " + h.outLabel, "TERM=xterm-256color"}
	return append(env, extra...)
}

// terminal starts `hug team ARGS` in a window of the outer server, with env as
// its whole environment. The window's shell signals done-N when the process
// ends or its window is closed, and leaves its exit status in exit-N (a closed
// window leaves none: a shell that only traps HUP would go on and write it into
// the folder the cleanup is removing).
type window struct {
	h       *hostRig
	id      string
	session string
}

func (h *hostRig) terminal(env []string, args ...string) *window {
	h.n++
	id := strconv.Itoa(h.n)
	words := []string{"env", "-i"}
	for _, e := range env {
		words = append(words, q(e))
	}
	words = append(words, q(h.hug), "team")
	for _, a := range args {
		words = append(words, q(a))
	}
	exit := filepath.Join(h.dir, "exit-"+id)
	script := "trap " + q(q(h.tmux)+" -L "+h.outLabel+" wait-for -S done-"+id) + " EXIT; trap 'exit 129' HUP; cd " + q(h.repo) + "; " + strings.Join(words, " ") + "; echo $? > " + q(exit)
	if out, err := h.tm(h.outLabel, "new-session", "-d", "-s", "w"+id, "-x", "100", "-y", "30", "sh -c "+q("read go; "+script)); err != nil {
		h.t.Fatalf("outer terminal: %v %s", err, out)
	}
	// drawn-N is signalled when the window has shown a member's screen (READY-):
	// the attached client has its terminal in raw mode then, and keys sent
	// sooner can be lost. The pipe is set before the script starts.
	h.tm(h.outLabel, "pipe-pane", "-O", "-t", "w"+id, "grep -q READY- ; "+q(h.tmux)+" -L "+h.outLabel+" wait-for -S drawn-"+id)
	h.tm(h.outLabel, "send-keys", "-t", "w"+id, "Enter")
	return &window{h: h, id: id, session: "w" + id}
}

func (w *window) exit() string {
	b, _ := os.ReadFile(filepath.Join(w.h.dir, "exit-"+w.id))
	return strings.TrimSpace(string(b))
}

// ready waits until the window has drawn a member's screen.
func (w *window) ready() { w.h.waitShowing(w, "drawn-"+w.id) }

func (w *window) keys(hex ...string) {
	w.h.t.Helper()
	if out, err := w.h.tm(w.h.outLabel, append([]string{"send-keys", "-t", w.session, "-H"}, hex...)...); err != nil {
		w.h.t.Fatalf("send-keys: %v %s", err, out)
	}
}

func (w *window) close() { w.h.tm(w.h.outLabel, "kill-session", "-t", w.session) }

// attachedHook is the hug-server hook that says on the outer server when a
// client attaches.
func (h *hostRig) attachedHook() string {
	return "run-shell " + q(q(h.tmux)+" -L "+h.outLabel+" wait-for -S attached")
}

func (h *hostRig) out(name string) string {
	b, _ := os.ReadFile(filepath.Join(h.dir, "out", name))
	return strings.TrimSpace(string(b))
}

func (h *hostRig) alive(name string) bool {
	pid, err := strconv.Atoi(h.out("pid-" + name))
	if err != nil {
		return false
	}
	p, _ := os.FindProcess(pid)
	return p.Signal(syscall0()) == nil
}

func (h *hostRig) panes() []string {
	out, err := h.tm(h.hugLabel, "list-panes", "-a", "-F", "#{session_name} #{pane_dead}")
	if err != nil {
		return nil
	}
	return strings.Split(out, "\n")
}

// startHosted starts member name in a window and waits until it is up.
func (h *hostRig) startHosted(name string, extra ...string) *window {
	h.t.Helper()
	w := h.terminal(h.starterEnv(extra...), "run", "engineer", "--name", name)
	h.wait(h.outLabel, "up-"+name)
	return w
}

// A member started in a terminal lives in hug's own server, and closing the
// window leaves it running (zrym8c check 1).
func TestRunHostsTheMemberAndClosingTheWindowLeavesItRunning(t *testing.T) {
	t.Parallel()
	h := newHostRig(t)
	w := h.startHosted("maple")
	if got := h.panes(); len(got) != 1 || !strings.HasSuffix(got[0], " 0") {
		scr, _ := h.tm(h.outLabel, "capture-pane", "-p", "-t", w.session)
		t.Fatalf("hug's server should have one live pane for maple, has %q; the window shows:\n%s", got, scr)
	}
	w.close()
	h.wait(h.outLabel, "done-"+w.id) // the attached hug ended with its window
	if !h.alive("maple") {
		t.Fatalf("closing the window stopped maple's pig (pid %s)", h.out("pid-maple"))
	}
	if got := h.panes(); len(got) != 1 || !strings.HasSuffix(got[0], " 0") {
		t.Fatalf("after the window closed, hug's server should still have maple's live pane, has %q", got)
	}
}

// hug team run NAME of a member that runs there attaches and starts no second
// one (check 2).
func TestRunOfARunningMemberAttachesToIt(t *testing.T) {
	t.Parallel()
	h := newHostRig(t)
	w1 := h.startHosted("maple")
	w1.close()
	h.wait(h.outLabel, "done-"+w1.id)
	pid := h.out("pid-maple")
	h.tm(h.hugLabel, "set-hook", "-g", "client-attached", h.attachedHook())
	w2 := h.terminal(h.starterEnv(), "run", "maple")
	h.wait(h.outLabel, "attached")
	if got := h.panes(); len(got) != 1 {
		t.Fatalf("hug team run maple started a second run: panes %q", got)
	}
	if h.out("pid-maple") != pid {
		t.Fatalf("maple's pig was started again: pid %s, then %s", pid, h.out("pid-maple"))
	}
	w2.close()
	h.wait(h.outLabel, "done-"+w2.id)
}

// Ctrl+Q detaches, as the byte 0x11 and as CSI 113;5u, with exit 0, and the
// member runs on; the setting moves the key (check 3).
func TestCtrlQDetachesAndTheSettingMovesIt(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		keys []string
	}{{"byte", []string{"11"}}, {"csi-u", strings.Fields("1b 5b 31 31 33 3b 35 75")}} {
		t.Run(tc.name, func(t *testing.T) {
			h := newHostRig(t)
			w := h.startHosted("maple")
			h.tm(h.hugLabel, "set-hook", "-g", "client-attached", h.attachedHook())
			w.close()
			h.wait(h.outLabel, "done-"+w.id)
			w = h.terminal(h.starterEnv(), "run", "maple")
			h.wait(h.outLabel, "attached")
			w.ready()
			w.keys("0a") // a first line proves the keys reach the member before the key under test is sent
			h.wait(h.outLabel, "got-maple")
			w.keys(tc.keys...)
			h.wait(h.outLabel, "done-"+w.id)
			if w.exit() != "0" {
				t.Fatalf("detaching with %s ended hug with status %q, want 0", tc.name, w.exit())
			}
			if !h.alive("maple") {
				t.Fatal("detaching stopped maple")
			}
			if scr, _ := h.tm(h.outLabel, "capture-pane", "-p", "-S", "-", "-t", w.session); tc.name == "byte" && !strings.Contains(scr, "Ctrl+Q brings you back") {
				t.Fatalf("the opening line names the key as a person types it (Ctrl+Q); the window shows:\n%s", scr)
			}
		})
	}
	t.Run("moved", func(t *testing.T) {
		h := newHostRig(t)
		// maple starts the server with the default key; oak, started later with
		// the setting, must move the key in the server that already runs.
		h.startHosted("maple")
		w := h.startHosted("oak", "HUG_TEAM_DETACH_KEY=C-e")
		h.tm(h.hugLabel, "set-hook", "-g", "client-attached", h.attachedHook())
		w.close()
		h.wait(h.outLabel, "done-"+w.id)
		w = h.terminal(h.starterEnv(), "run", "oak")
		h.wait(h.outLabel, "attached")
		w.ready()
		w.keys("0a") // a first line proves the keys reach the member
		h.wait(h.outLabel, "got-oak")
		w.keys("11", "0a")          // Ctrl+Q is now the member's: it reads the line
		h.waitShowing(w, "got-oak") // no line reaches the member if Ctrl+Q detached instead
		w.keys("05")                // Ctrl+E detaches
		h.wait(h.outLabel, "done-"+w.id)
		if w.exit() != "0" || !h.alive("oak") {
			t.Fatalf("Ctrl+E: exit %q, oak alive %v", w.exit(), h.alive("oak"))
		}
	})
}

// A second member started from another environment gets its own HUG_*, PI_*
// and PATH, and nothing of the first starter's (check 4).
func TestASecondMemberGetsItsStartersEnvironment(t *testing.T) {
	t.Parallel()
	h := newHostRig(t)
	h.startHosted("maple", "HUG_X=first", "PI_CODING_AGENT_DIR=/first", "FIRST_ONLY=yes")
	other := filepath.Join(h.dir, "other-bin")
	os.MkdirAll(other, 0o755)
	os.Rename(filepath.Join(h.bin, "pig"), filepath.Join(other, "pig"))
	os.WriteFile(filepath.Join(h.bin, "pig"), nil, 0o755) // the first starter's PATH would find this empty one
	env := h.starterEnv("HUG_X=second", "PI_CODING_AGENT_DIR=/second", "PATH="+other+":"+filepath.Dir(h.tmux)+":/usr/bin:/bin")
	w := h.terminal(env, "run", "engineer", "--name", "oak")
	h.wait(h.outLabel, "up-oak")
	_ = w
	oak := h.out("env-oak")
	for _, want := range []string{"HUG_X=second", "PI_CODING_AGENT_DIR=/second", "PATH=" + other + ":" + filepath.Dir(h.tmux) + ":/usr/bin:/bin", "TMUX="} {
		if !strings.Contains(oak, want) {
			t.Errorf("oak's environment lacks %q:\n%s", want, oak)
		}
	}
	for _, bad := range []string{"HUG_X=first", "FIRST_ONLY", "/first"} {
		if strings.Contains(oak, bad) {
			t.Errorf("oak's environment has the first starter's %q", bad)
		}
	}
}

// Where hug cannot or should not host, the run is today's, in its own window
// (check 5). The rule is one function; the three cases below run for real.
func TestHostableRule(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name           string
		goos           string
		tmux, terminal bool
		tmuxEnv        string
		want           bool
	}{
		{"terminal with tmux", "linux", true, true, "", true},
		{"macOS", "darwin", true, true, "", true},
		{"Windows", "windows", true, true, "", false},
		{"no tmux", "linux", false, true, "", false},
		{"no terminal", "linux", true, false, "", false},
		{"inside another tmux", "linux", true, true, "/tmp/tmux-1/team,123,0", false},
		{"inside hug's own: the hosted run itself", "linux", true, true, "/tmp/tmux-1/hug,123,0", false},
	} {
		if got := hostable(tc.goos, tc.tmux, tc.terminal, tc.tmuxEnv, "hug"); got != tc.want {
			t.Errorf("%s: hostable = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestRunWithNoTmuxOrInsideAnotherTmuxRunsInItsOwnWindow(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		path func(h *hostRig) string
		line string // what hug says, "" none
	}{
		{"inside another tmux", func(h *hostRig) string { return h.bin + ":" + filepath.Dir(h.tmux) + ":/usr/bin:/bin" }, ""},
		{"no tmux on PATH", func(h *hostRig) string {
			// /usr/bin holds a tmux on Linux CI: a folder of links to what the run needs
			only := filepath.Join(h.dir, "notmux")
			os.MkdirAll(only, 0o755)
			for _, tool := range []string{"git", "sh", "env", "ps", "uname", "cat", "sed", "tr", "head", "sleep", "bash"} {
				if p, err := exec.LookPath(tool); err == nil {
					os.Symlink(p, filepath.Join(only, tool))
				}
			}
			return h.bin + ":" + only
		}, "tmux"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newHostRig(t)
			sock, _ := h.tm(h.outLabel, "display-message", "-p", "#{socket_path}")
			env := h.starterEnv("PATH=" + tc.path(h))
			if tc.name == "inside another tmux" {
				env = append(env, "TMUX="+sock+",1,0", "TMUX_PANE=%0")
			}
			h.terminal(env, "run", "engineer", "--name", "maple")
			h.wait(h.outLabel, "up-maple")
			if out, err := h.tm(h.hugLabel, "list-sessions"); err == nil {
				t.Fatalf("hug started its own tmux server: %s", out)
			}
			if !strings.Contains(h.out("env-maple"), "TMUX=") && tc.name == "inside another tmux" {
				t.Fatal("the run should be in the outer terminal's own tmux pane")
			}
		})
	}
}

// hug team stop NAME ends that member and leaves the server's others running
// (check 6).
func TestStopEndsOneHostedMemberAndLeavesTheOthers(t *testing.T) {
	t.Parallel()
	h := newHostRig(t)
	h.startHosted("maple")
	h.startHosted("oak")
	cmd := exec.Command(h.hug, "team", "stop", "maple")
	cmd.Dir, cmd.Env = h.repo, h.starterEnv()
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("hug team stop maple: %v %s", err, out)
	}
	got := h.panes()
	if len(got) != 1 {
		t.Fatalf("after stop maple, hug's server should have oak's pane only, has %q", got)
	}
	if !h.alive("oak") {
		t.Fatal("stopping maple ended oak")
	}
}

func syscall0() os.Signal { return syscall.Signal(0) }

// With no terminal (stdin is not one) the run is today's, in this process's
// own output: no tmux server is started (check 5).
func TestRunWithNoTerminalRunsInThisProcess(t *testing.T) {
	t.Parallel()
	h := newHostRig(t)
	cmd := exec.Command(h.hug, "team", "run", "engineer", "--name", "maple")
	cmd.Dir, cmd.Env = h.repo, h.starterEnv()
	cmd.Stdin = strings.NewReader("") // the stand-in pig reads this and ends
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("hug team run with no terminal: %v\n%s", err, out)
	}
	if h.out("env-maple") == "" {
		t.Fatal("the stand-in pig did not run in this process")
	}
	if out, err := h.tm(h.hugLabel, "list-sessions"); err == nil {
		t.Fatalf("hug started its own tmux server with no terminal: %s", out)
	}
}

// A run that fails while the window is on it brings the window back to the
// shell by itself, with the run's status and its last screen: the pane is kept
// by remain-on-exit, and a hook detaches the client (zrym8c, crab's point 1).
func TestAFailingRunBringsTheWindowBackWithoutAKey(t *testing.T) {
	t.Parallel()
	h := newHostRig(t)
	w := h.terminal(h.starterEnv("HUG_TEST_FAILBUILD=1"), "run", "engineer", "--name", "boom")
	h.waitShowing(w, "done-"+w.id)
	if got := w.exit(); got == "" || got == "0" {
		scr, _ := h.tm(h.outLabel, "capture-pane", "-p", "-t", w.session)
		t.Fatalf("hug team run of a run that refused (its base build failed once attached) exited %q; the window shows:\n%s", got, scr)
	}
	if got := h.panes(); len(got) != 0 {
		t.Fatalf("the dead pane should be closed, hug's server has %q", got)
	}
}

// The environment file holds keys. A run that never reads it (here the server
// starts something else in its place) leaves none behind once the run is gone;
// while the run still lives and may yet start, attach leaves the file to it and
// to the sweep of the next start (crab's points 2 and 4).
func TestTheEnvFileOfARunThatNeverReadsItGoesWithTheRun(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, instead string
		keys          bool // Ctrl+Q after the run is up
		left          int  // files left in the folder when attach returned
	}{{"run gone", "exit 1", false, 0}, {"run alive", "sleep 600", true, 1}} {
		t.Run(tc.name, func(t *testing.T) {
			h := newHostRig(t)
			fake := filepath.Join(h.dir, "fake")
			os.MkdirAll(fake, 0o755)
			// a tmux that starts something else in place of the run (the inner hug
			// never starts) and puts the test's attached hook on the new server
			wrapper := "#!/bin/bash\nargs=(\"$@\")\nfor a in \"$@\"; do if [ \"$a\" = new-session ]; then args[$((${#args[@]}-1))]='echo READY-never; " + tc.instead + "'; fi; done\n" +
				q(h.tmux) + " \"${args[@]}\" || exit $?\n" +
				"for a in \"$@\"; do if [ \"$a\" = new-session ]; then " + q(h.tmux) + " -L " + h.hugLabel + " set-hook -g client-attached " + q(h.attachedHook()) + "; fi; done\n"
			os.WriteFile(filepath.Join(fake, "tmux"), []byte(wrapper), 0o755)
			envDir := filepath.Join(h.dir, "hughome", "data", "team", "env")
			env := h.starterEnv("PATH=" + fake + ":" + h.bin + ":/usr/bin:/bin")
			w := h.terminal(env, "run", "engineer", "--name", "maple")
			if tc.keys {
				h.wait(h.outLabel, "attached")
				if left, _ := os.ReadDir(envDir); len(left) != 1 {
					t.Fatalf("while the run waits to read it the starter's environment is one file in %s, has %d", envDir, len(left))
				}
				w.ready()
				w.keys("11")
			}
			h.waitShowing(w, "done-"+w.id)
			if left, _ := os.ReadDir(envDir); len(left) != tc.left {
				t.Fatalf("%s: attach returned; %d file(s) in %s, want %d", tc.name, len(left), envDir, tc.left)
			}
		})
	}
}

// A run that ends while the window is on it, whatever its status, leaves its
// last screen and hug's own lines in the window, as a plain window would; no
// "[exited]", no tmux "Pane is dead" line (crab's point 1). pig ending with 4
// is a run hug answers with 0.
func TestARunThatEndsShowsItsLastScreenWhateverItsStatus(t *testing.T) {
	t.Parallel()
	for _, status := range []string{"0", "4"} {
		t.Run("pig status "+status, func(t *testing.T) {
			h := newHostRig(t)
			w := h.terminal(h.starterEnv("HUG_TEST_ENDS="+status), "run", "engineer", "--name", "maple")
			h.waitShowing(w, "done-"+w.id)
			scr, _ := h.tm(h.outLabel, "capture-pane", "-p", "-S", "-", "-t", w.session)
			if !strings.Contains(scr, "no key for this model") {
				t.Errorf("the window should show the run's last line; it shows:\n%s", scr)
			}
			// (the test's own outer window adds one "Pane is dead" line for hug's end)
			if strings.Contains(scr, "[exited]") || strings.Contains(scr, "[detached") || strings.Count(scr, "Pane is dead") > 1 {
				t.Errorf("the window shows tmux's own words:\n%s", scr)
			}
			if got := h.panes(); len(got) != 0 {
				t.Errorf("the ended run's pane should be closed, hug's server has %q", got)
			}
		})
	}
}

// A refusal that needs no run is said by the outer hug, in full, before any
// server or environment file is made (crab's point 2).
func TestARefusedNameIsSaidInFullBeforeAnyServer(t *testing.T) {
	t.Parallel()
	h := newHostRig(t)
	w := h.terminal(h.starterEnv(), "run", "nosuch")
	h.waitShowing(w, "done-"+w.id)
	scr, _ := h.tm(h.outLabel, "capture-pane", "-p", "-S", "-", "-t", w.session)
	for _, want := range []string{"unknown role nosuch", "fix: hug team fork"} {
		if !strings.Contains(scr, want) {
			t.Errorf("the window should say %q; it shows:\n%s", want, scr)
		}
	}
	if w.exit() == "0" || w.exit() == "" {
		t.Errorf("a refusal exits with a failure, got %q", w.exit())
	}
	if out, err := h.tm(h.hugLabel, "list-sessions"); err == nil {
		t.Errorf("a refusal started hug's tmux server: %s", out)
	}
	if _, err := os.Stat(filepath.Join(h.dir, "hughome", "data", "team", "tmux.conf")); err == nil {
		t.Errorf("a refusal wrote hug's tmux config: the outer hug began to host before it refused")
	}
	if left, _ := os.ReadDir(filepath.Join(h.dir, "hughome", "data", "team", "env")); len(left) != 0 {
		t.Errorf("a refusal left %d environment file(s)", len(left))
	}
}

// The key is named as a person types it (crab's point 3).
func TestTheKeyIsNamedAsAPersonTypesIt(t *testing.T) {
	t.Parallel()
	for k, want := range map[string]string{"C-q": "Ctrl+Q", "C-e": "Ctrl+E", "M-x": "Alt+X", "F12": "F12"} {
		if got := keyWords(k); got != want {
			t.Errorf("keyWords(%q) = %q, want %q", k, got, want)
		}
	}
}

func TestAStartRemovesEnvFilesOlderThanAMinute(t *testing.T) {
	t.Parallel()
	h := newHostRig(t)
	envDir := filepath.Join(h.dir, "hughome", "data", "team", "env")
	os.MkdirAll(envDir, 0o700)
	old, fresh := filepath.Join(envDir, "e-old"), filepath.Join(envDir, "e-fresh")
	os.WriteFile(old, []byte("K=v"), 0o600)
	os.WriteFile(fresh, []byte("K=v"), 0o600)
	when := time.Now().Add(-2 * time.Minute)
	os.Chtimes(old, when, when)
	h.startHosted("maple")
	if _, err := os.Stat(old); err == nil {
		t.Error("an environment file two minutes old stays after a start")
	}
	if _, err := os.Stat(fresh); err != nil {
		t.Errorf("an environment file just written was removed by a start: %v", err)
	}
}

// A member that runs is opened before the question whether this window may
// host (crab's point 3). With no terminal it is not attached: today's answer.
func TestOpeningARunningMemberWithNoTerminalDoesNotAttach(t *testing.T) {
	t.Parallel()
	h := newHostRig(t)
	w := h.startHosted("maple")
	w.close()
	h.wait(h.outLabel, "done-"+w.id)
	h.tm(h.hugLabel, "set-hook", "-g", "client-attached", h.attachedHook())
	cmd := exec.Command(h.hug, "team", "run", "maple")
	cmd.Dir, cmd.Env = h.repo, h.starterEnv()
	cmd.Stdin = strings.NewReader("")
	out, err := cmd.CombinedOutput()
	if strings.Contains(string(out), "opening it") {
		t.Fatalf("with no terminal hug team run maple opened the running member:\n%s", out)
	}
	if err == nil {
		t.Fatalf("with no terminal hug team run maple of a running member should answer as today (refuse, with a fix: line), it exited 0:\n%s", out)
	}
	if !strings.Contains(string(out), "fix:") {
		t.Fatalf("today's answer ends with a fix: line:\n%s", out)
	}
	if got := h.panes(); len(got) != 1 {
		t.Fatalf("panes after the refusal: %q", got)
	}
}

// Inside a pane (of hug's own server here: the only one tmux refuses to nest
// in) a running member is opened too, with TMUX unset for the attach.
func TestOpeningARunningMemberFromInsideAHugPaneAttaches(t *testing.T) {
	t.Parallel()
	h := newHostRig(t)
	w := h.startHosted("maple")
	w.close()
	h.wait(h.outLabel, "done-"+w.id)
	h.tm(h.hugLabel, "set-hook", "-g", "client-attached", h.attachedHook())
	sock, _ := h.tm(h.hugLabel, "display-message", "-p", "#{socket_path}")
	w2 := h.terminal(h.starterEnv("TMUX="+sock+",1,0", "TMUX_PANE=%0"), "run", "maple")
	h.waitShowing(w2, "attached")
	w2.close()
	h.wait(h.outLabel, "done-"+w2.id)
}

// kbtgaf: a run that ended with nobody attached leaves its last screen in
// hug's server for a day; the next start removes it after that, not before.
func TestTheNextStartRemovesADeadPaneAfterADay(t *testing.T) {
	t.Parallel()
	h := newHostRig(t)
	conf := filepath.Join(h.dir, "tmux.conf")
	os.WriteFile(conf, []byte(hostConf("C-q", h.tmux, h.hugLabel)), 0o644)
	if out, err := h.tm(h.hugLabel, "-f", conf, "new-session", "-d", "-s", "gone", "-x", "100", "-y", "30", "read x; exit 3"); err != nil {
		t.Fatalf("hug's server: %v %s", err, out)
	}
	h.tm(h.hugLabel, "new-session", "-d", "-s", "alive", "-x", "100", "-y", "30", "sleep 600")
	h.tm(h.hugLabel, "set-hook", "-g", "pane-died[1]", "run-shell "+q(q(h.tmux)+" -L "+h.outLabel+" wait-for -S died"))
	h.tm(h.hugLabel, "send-keys", "-t", "gone", "Enter")
	h.wait(h.outLabel, "died")
	c := Config{}
	c.sweepDeadPanes(h.tmux, h.hugLabel, time.Now())
	if got := h.panes(); len(got) != 2 {
		t.Fatalf("a pane that ended a moment ago was swept: %q", got)
	}
	c.sweepDeadPanes(h.tmux, h.hugLabel, time.Now().Add(DeadPaneKeep+time.Minute))
	got := strings.Join(h.panes(), ",")
	if strings.Contains(got, "gone") || !strings.Contains(got, "alive 0") {
		t.Errorf("after a day the dead panes stay or the live one went: %q", got)
	}
}

// kbtgaf (crab's point 1): through startHosted, the real path: a run that
// ended a moment ago is still there after the next member's start.
func TestANewStartKeepsAPaneThatEndedAMomentAgo(t *testing.T) {
	t.Parallel()
	h := newHostRig(t)
	w := h.startHosted("maple")
	w.close()
	h.wait(h.outLabel, "done-"+w.id)
	h.tm(h.hugLabel, "set-hook", "-g", "pane-died[1]", "run-shell "+q(q(h.tmux)+" -L "+h.outLabel+" wait-for -S died"))
	pid, err := strconv.Atoi(strings.TrimSpace(h.out("pid-maple")))
	if err != nil {
		t.Fatalf("maple's pid: %v", err)
	}
	syscall.Kill(-pid, syscall.SIGKILL)
	syscall.Kill(pid, syscall.SIGKILL)
	h.wait(h.outLabel, "died")
	w2 := h.startHosted("oak")
	w2.close()
	got := strings.Join(h.panes(), ",")
	if !strings.Contains(got, " 1") || !strings.Contains(got, " 0") {
		t.Fatalf("after oak's start maple's dead pane should still be there beside oak's live one: %q", got)
	}
}

// kbtgaf (crab's point 3): a dead pane with a client on it is kept, even a
// day after its end.
func TestASweepKeepsADeadPaneWithAClientOnIt(t *testing.T) {
	t.Parallel()
	h := newHostRig(t)
	h.tm(h.hugLabel, "new-session", "-d", "-s", "watched", "-x", "100", "-y", "30", "read x; exit 3")
	h.tm(h.hugLabel, "set", "-g", "remain-on-exit", "on")
	h.tm(h.hugLabel, "set-hook", "-g", "pane-died[1]", "run-shell "+q(q(h.tmux)+" -L "+h.outLabel+" wait-for -S died"))
	h.tm(h.hugLabel, "set-hook", "-g", "client-attached", h.attachedHook())
	script := "unset TMUX; " + q(h.tmux) + " -L " + h.hugLabel + " attach-session -t watched"
	if out, err := h.tm(h.outLabel, "new-session", "-d", "-s", "viewer", "-x", "100", "-y", "30", "sh -c "+q(script)); err != nil {
		t.Fatalf("outer terminal: %v %s", err, out)
	}
	h.wait(h.outLabel, "attached")
	h.tm(h.hugLabel, "send-keys", "-t", "watched", "Enter")
	h.wait(h.outLabel, "died")
	Config{}.sweepDeadPanes(h.tmux, h.hugLabel, time.Now().Add(DeadPaneKeep+time.Minute))
	if got := strings.Join(h.panes(), ","); !strings.Contains(got, "watched 1") {
		t.Fatalf("a dead pane with a client on it was swept: %q", got)
	}
}

// wavzj5: a run that dies while no client is attached fires pane-died with
// nobody to detach; a client that attaches after that (hug team run checks
// the pane, then attaches: the run may die between the two) must be let go
// of at once, not held on a dead screen.
func TestAClientThatAttachesToADeadPaneIsLetGo(t *testing.T) {
	t.Parallel()
	h := newHostRig(t)
	conf := filepath.Join(h.dir, "tmux.conf")
	os.WriteFile(conf, []byte(hostConf("C-q", h.tmux, h.hugLabel)), 0o644)
	if out, err := h.tm(h.hugLabel, "-f", conf, "new-session", "-d", "-s", "run", "-x", "100", "-y", "30", "read x; exit 3"); err != nil {
		t.Fatalf("hug's server: %v %s", err, out)
	}
	h.tm(h.hugLabel, "set-hook", "-g", "pane-died[1]", "run-shell "+q(q(h.tmux)+" -L "+h.outLabel+" wait-for -S died"))
	h.tm(h.hugLabel, "send-keys", "-t", "run", "Enter")
	h.wait(h.outLabel, "died") // dead, and no client was there to let go of
	script := "unset TMUX; " + q(h.tmux) + " -L " + h.hugLabel + " attach-session -t run; " + q(h.tmux) + " -L " + h.outLabel + " wait-for -S done-late"
	if out, err := h.tm(h.outLabel, "new-session", "-d", "-s", "late", "-x", "100", "-y", "30", "sh -c "+q(script)); err != nil {
		t.Fatalf("outer terminal: %v %s", err, out)
	}
	h.wait(h.outLabel, "done-late")
}
