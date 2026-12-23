//go:build darwin || linux

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// rkp98x: the terminal's answer to a colour question is never typed into the
// TUI. These tests run the real binary on a pseudo-terminal whose far end is
// the test: it sees every question hug writes and answers (or does not) the
// way each kind of terminal does.

const (
	oscQuestion = "\x1b]11;?" // OSC 11 ; ? : what is the background colour?
	cprQuestion = "\x1b[6n"   // where is the cursor?
	cprAnswer   = "\x1b[1;1R" // the answer to cprQuestion
	focusIn     = "\x1b[I"    // a focus event, waiting in the input
	mouseMove   = "\x1b[<35;10;10M"
	darkBG      = "\x1b]11;rgb:0000/0000/0000\x1b\\"
	lightBG     = "\x1b]11;rgb:ffff/ffff/ffff\x1b\\"
	lightAccent = "38;2;0;108;156" // the light theme's accent (render.go)
	darkAccent  = "38;2;0;191;255" // the dark theme's accent
	// failBound is how long a step may take before the test calls it
	// failed: no pass waits for it, only a failure does.
	failBound = 20 * time.Second
)

// farEnd is the terminal side of a pseudo-terminal: it records what the
// program writes and answers questions as the mode says.
type farEnd struct {
	t      *testing.T
	master *os.File
	slave  *os.File
	answer string // what an OSC 11 question gets ("" never)
	late   bool   // hold the answer until release
	swap   bool   // a cursor report comes before the answer

	mu       sync.Mutex
	out      []byte
	osc, cpr int // questions seen
	held     int // answers waiting for release
	released bool
	changed  chan struct{}
}

func newFarEnd(t *testing.T) *farEnd {
	t.Helper()
	m, s, err := openPty()
	if err != nil {
		t.Skipf("no pseudo-terminal: %v", err)
	}
	ws := &unix.Winsize{Row: 40, Col: 130}
	if err := unix.IoctlSetWinsize(int(m.Fd()), unix.TIOCSWINSZ, ws); err != nil {
		t.Fatal(err)
	}
	f := &farEnd{t: t, master: m, slave: s, changed: make(chan struct{}, 1)}
	t.Cleanup(func() { m.Close(); s.Close() })
	go f.readLoop()
	return f
}

func (f *farEnd) readLoop() {
	buf := make([]byte, 4096)
	for {
		n, err := f.master.Read(buf)
		if n > 0 {
			f.mu.Lock()
			f.out = append(f.out, buf[:n]...)
			s := string(f.out)
			osc, cpr := strings.Count(s, oscQuestion), strings.Count(s, cprQuestion)
			newOSC, newCPR := osc-f.osc, cpr-f.cpr
			f.osc, f.cpr = osc, cpr
			f.mu.Unlock()
			// A terminal answers in the order it was asked: the colour
			// first (termenv asks it first), then the cursor.
			for i := 0; i < newOSC; i++ {
				f.answerOSC()
			}
			for i := 0; i < newCPR; i++ {
				f.write(cprAnswer)
			}
			select {
			case f.changed <- struct{}{}:
			default:
			}
		}
		if err != nil {
			return
		}
	}
}

func (f *farEnd) answerOSC() {
	if f.answer == "" {
		return
	}
	f.mu.Lock()
	if f.late && !f.released {
		f.held++
		f.mu.Unlock()
		return
	}
	f.mu.Unlock()
	if f.swap {
		f.write(cprAnswer)
	}
	f.write(f.answer)
}

// release lets the held answers through, and every later one at once.
func (f *farEnd) release() {
	f.mu.Lock()
	f.released = true
	n := f.held
	f.held = 0
	f.mu.Unlock()
	for i := 0; i < n; i++ {
		f.answerOSC()
	}
}

func (f *farEnd) write(s string) {
	if _, err := f.master.WriteString(s); err != nil && !errors.Is(err, os.ErrClosed) && !errors.Is(err, syscall.EIO) {
		f.t.Errorf("write to the terminal: %v", err)
	}
}

func (f *farEnd) output() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return string(f.out)
}

func (f *farEnd) questions() (osc, cpr int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.osc, f.cpr
}

// waitFor returns when the output satisfies ok; it fails after failBound.
func (f *farEnd) waitFor(what string, ok func(out string) bool) {
	f.t.Helper()
	deadline := time.NewTimer(failBound)
	defer deadline.Stop()
	for {
		if ok(f.output()) {
			return
		}
		select {
		case <-f.changed:
		case <-deadline.C:
			f.t.Fatalf("never saw %s; the terminal got:\n%q", what, tail(f.output(), 1500))
		}
	}
}

func tail(s string, n int) string {
	if len(s) > n {
		return s[len(s)-n:]
	}
	return s
}

// startOn runs bin with args on the pseudo-terminal as its controlling
// terminal (so a question to the terminal is asked, as in a shell).
func (f *farEnd) startOn(bin, dir string, env []string, args ...string) <-chan error {
	f.t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir, cmd.Env = dir, env
	cmd.Stdin, cmd.Stdout, cmd.Stderr = f.slave, f.slave, f.slave
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}
	if err := cmd.Start(); err != nil {
		f.t.Fatal(err)
	}
	f.t.Cleanup(func() { cmd.Process.Kill() })
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	return done
}

// tuiFixture is a project with one task and the environment the TUI runs in.
type tuiFixture struct {
	bin, dir string
	env      []string
}

func newTUIFixture(t *testing.T) tuiFixture {
	t.Helper()
	if testing.Short() {
		t.Skip("builds the hug binary")
	}
	base := t.TempDir()
	home := filepath.Join(base, "home")
	bin := filepath.Join(base, "bin", "hug")
	cachedHug(t, bin, "0.0.1-pty")
	var env []string
	for _, kv := range os.Environ() {
		switch strings.SplitN(kv, "=", 2)[0] {
		case "TERM", "COLORTERM", "COLORFGBG", "NO_COLOR", "TMUX", "TERM_PROGRAM", "HOME", "HUG_HOME", "JCODE_HOME":
			continue
		}
		env = append(env, kv)
	}
	env = append(env, "TERM=xterm-256color", "COLORTERM=truecolor", "HOME="+home, "USERPROFILE="+home, "HUG_HOME="+filepath.Join(base, "mem"),
		"JCODE_HOME="+filepath.Join(home, "no-jcode"), "HUG_NO_EMBED=1", "HUG_SYNC=off", "HUG_USER=tester", "HUG_MODEL=test-model", "GOMAXPROCS=2",
		"GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1", "GIT_AUTHOR_NAME=Synthetic", "GIT_AUTHOR_EMAIL=synthetic@example.invalid",
		"GIT_COMMITTER_NAME=Synthetic", "GIT_COMMITTER_EMAIL=synthetic@example.invalid")
	dir := filepath.Join(base, "repo")
	os.MkdirAll(dir, 0o755)
	run := func(name string, args ...string) {
		t.Helper()
		c := exec.Command(name, args...)
		c.Dir, c.Env = dir, env
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("%s %v: %v\n%s", name, args, err, out)
		}
	}
	run("git", "init", "-q", "-b", "main")
	run("git", "commit", "-q", "--allow-empty", "-m", "code")
	run(bin, "task", "init")
	run(bin, "task", "new", "Colour answer fixture", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")
	return tuiFixture{bin: bin, dir: dir, env: env}
}

// terminals are the kinds of far end rkp98x names. before is typed into the
// terminal before hug starts (it waits in the input, in front of the answer).
var terminals = []struct {
	name   string
	answer string
	before string
	late   bool
	swap   bool
}{
	{name: "normal", answer: darkBG},
	{name: "swapped", answer: darkBG, swap: true},
	{name: "late", answer: darkBG, late: true},
	{name: "focus", answer: darkBG, before: focusIn},
	{name: "mouse", answer: darkBG, before: mouseMove + mouseMove},
	{name: "never"},
}

// The TUI opens clean on every kind of terminal: no request line opens, the
// first keys act as keys, and q quits.
func TestTUIOpensCleanOnEveryTerminal(t *testing.T) {
	fx := newTUIFixture(t)
	for _, tc := range terminals {
		t.Run(tc.name, func(t *testing.T) {
			f := newFarEnd(t)
			f.answer, f.late, f.swap = tc.answer, tc.late, tc.swap
			f.write(tc.before)
			done := f.startOn(fx.bin, fx.dir, fx.env, "tui")
			f.waitFor("the board", func(o string) bool { return strings.Contains(o, "Colour answer fixture") })
			f.release()
			// ? opens the help page; in a request line it would be typed.
			f.write("?")
			f.waitFor("the help page: the first key after opening must act as a key", func(o string) bool { return strings.Contains(o, "this help (F1 in a text field)") })
			f.write("q")
			select {
			case err := <-done:
				if err != nil {
					t.Fatalf("hug tui ended with %v; the terminal got:\n%q", err, tail(f.output(), 1500))
				}
			case <-time.After(failBound):
				t.Fatalf("q did not quit; the terminal got:\n%q", tail(f.output(), 1500))
			}
			out := f.output()
			for _, bad := range []string{"0000/0000", "ffff/ffff", "rgb:"} {
				if strings.Contains(out, bad) {
					t.Errorf("the terminal got %q: the colour answer was typed or echoed:\n%q", bad, tail(out, 1500))
				}
			}
			osc, cpr := f.questions()
			if osc > 1 || cpr != 0 {
				t.Errorf("hug asked %d colour questions and %d cursor questions; want at most one colour question and no cursor question", osc, cpr)
			}
		})
	}
}

// A light terminal still gets the light colours, though the first frame is
// drawn before the answer is read.
func TestTUILightTerminalGetsLightColours(t *testing.T) {
	fx := newTUIFixture(t)
	f := newFarEnd(t)
	f.answer = lightBG
	done := f.startOn(fx.bin, fx.dir, fx.env, "tui")
	f.waitFor("the light accent colour", func(o string) bool { return strings.Contains(o, lightAccent) })
	f.write("q")
	if err := <-done; err != nil {
		t.Fatalf("hug tui ended with %v", err)
	}
	if out := f.output(); strings.Contains(out, "ffff/ffff") || strings.Contains(out, "rgb:") {
		t.Errorf("the answer was typed:\n%q", tail(out, 1500))
	}
}

// No command but the TUI asks the terminal anything.
func TestCommandsAskTheTerminalNothing(t *testing.T) {
	fx := newTUIFixture(t)
	for _, args := range [][]string{{"version"}, {"task", "ls"}, {"task", "next"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			f := newFarEnd(t) // never answers
			done := f.startOn(fx.bin, fx.dir, fx.env, args...)
			if err := <-done; err != nil {
				t.Logf("hug %v ended with %v", args, err)
			}
			if osc, cpr := f.questions(); osc != 0 || cpr != 0 {
				t.Errorf("hug %v asked the terminal %d colour and %d cursor questions; the terminal got:\n%q", args, osc, cpr, tail(f.output(), 500))
			}
		})
	}
}
