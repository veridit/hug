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

// startShell runs bin args as a shell does, then reads a line as the shell
// would: leftover says what that line held. The shell stays the terminal's
// session leader, so the terminal outlives the program.
func (f *farEnd) startShell(bin, dir string, env []string, args ...string) <-chan error {
	f.t.Helper()
	script := `"$@"; echo "ENDED:$?"; IFS= read -r line; echo "LEFT:[$line]"`
	return f.startOn("sh", dir, env, append([]string{"-c", script, "hug", bin}, args...)...)
}

// ended waits until the program has ended and returns its exit status.
func (f *farEnd) ended() string {
	f.t.Helper()
	var status string
	f.waitFor("the program's end (ENDED:status)", func(o string) bool {
		i := strings.Index(o, "ENDED:")
		if i < 0 {
			return false
		}
		j := strings.IndexAny(o[i:], "\r\n")
		if j < 0 {
			return false
		}
		status = o[i+len("ENDED:") : i+j]
		return true
	})
	return status
}

// leftover is what the shell reads from the terminal once the program has
// ended: a line typed now, with whatever the program left unread in front.
func (f *farEnd) leftover() string {
	f.t.Helper()
	f.write("\n")
	var left string
	f.waitFor("the shell's line (LEFT:[...])", func(o string) bool {
		i := strings.Index(o, "LEFT:[")
		if i < 0 {
			return false
		}
		j := strings.Index(o[i:], "]\r\n")
		if j < 0 {
			return false
		}
		left = o[i+len("LEFT:[") : i+j]
		return true
	})
	return left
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
		// termenv treats CI as non-interactive even on a real PTY. Model
		// the terminal, not the runner's colour preferences.
		case "CI", "CLICOLOR", "CLICOLOR_FORCE", "TERM", "COLORTERM", "COLORFGBG", "NO_COLOR", "TMUX", "TERM_PROGRAM", "HOME", "HUG_HOME", "JCODE_HOME":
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
			f.startShell(fx.bin, fx.dir, fx.env, "tui")
			f.waitFor("the board", func(o string) bool { return strings.Contains(o, "Colour answer fixture") })
			f.release()
			// ? opens the help page; in a request line it would be typed.
			f.write("?")
			f.waitFor("the help page: the first key after opening must act as a key", func(o string) bool { return strings.Contains(o, "this help (F1 in a text field)") })
			f.write("q")
			if status := f.ended(); status != "0" {
				t.Fatalf("hug tui ended with status %s; the terminal got:\n%q", status, tail(f.output(), 1500))
			}
			if left := f.leftover(); left != "" {
				t.Errorf("the shell would read %q from the terminal: an answer was left unread", left)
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
	// The test runner may be headless, but the child has a truecolour PTY.
	t.Setenv("CI", "true")
	t.Setenv("CLICOLOR", "0")
	t.Setenv("CLICOLOR_FORCE", "0")
	fx := newTUIFixture(t)
	f := newFarEnd(t)
	f.answer = lightBG
	f.startShell(fx.bin, fx.dir, fx.env, "tui")
	f.waitFor("the light accent colour", func(o string) bool { return strings.Contains(o, lightAccent) })
	f.write("q")
	if status := f.ended(); status != "0" {
		t.Fatalf("hug tui ended with status %s", status)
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

// Bubble Tea's init() asks the terminal for its colour, in every command.
// internal/hugquiet answers lipgloss first, because Go runs the init of the
// ready package that sorts first, and its path sorts before bubbletea's. If
// the order changes (a renamed module, a new Go rule), this fails.
func TestHugquietInitsBeforeBubbleTea(t *testing.T) {
	fx := newTUIFixture(t)
	cmd := exec.Command(fx.bin, "version")
	cmd.Dir, cmd.Env = fx.dir, append(fx.env, "GODEBUG=inittrace=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("hug version: %v\n%s", err, out)
	}
	quiet, tea := -1, -1
	for i, line := range strings.Split(string(out), "\n") {
		switch {
		case strings.HasPrefix(line, "init aaa.invalid/hugquiet "):
			quiet = i
		case strings.HasPrefix(line, "init github.com/charmbracelet/bubbletea "):
			tea = i
		}
	}
	if quiet < 0 || tea < 0 || quiet > tea {
		t.Fatalf("hugquiet's init is line %d and bubbletea's line %d of the init trace (-1: missing); hugquiet must come first, or Bubble Tea asks the terminal at start (rkp98x)", quiet, tea)
	}
}

// Quitting before the answer has come leaves nothing for the shell: the
// program holds the quit until the answer is in, reads it as ever, and then
// ends, so the answer is neither echoed nor left unread. The answer is held
// by the far end until the TUI has shown it is still running after q (a ?
// typed after the q opens help: a program that had quit would not), so the
// answer certainly comes after the quit. The window is long so that no slow
// machine ends the wait; the test waits on the events, not on it.
func TestTUIQuitBeforeTheAnswerLeavesNothingForTheShell(t *testing.T) {
	fx := newTUIFixture(t)
	f := newFarEnd(t)
	f.answer, f.late = darkBG, true
	f.startShell(fx.bin, fx.dir, append(fx.env, "HUG_TEST_ASK_WINDOW=60s"), "tui")
	f.waitFor("the colour question", func(o string) bool { return strings.Contains(o, oscQuestion) })
	f.write("q")
	f.write("?")
	f.waitFor("the help page: the program must still run after q, waiting for the answer", func(o string) bool { return strings.Contains(o, "this help (F1 in a text field)") })
	f.release() // the answer comes after the quit
	if status := f.ended(); status != "0" {
		t.Fatalf("hug tui ended with status %s", status)
	}
	if left := f.leftover(); left != "" {
		t.Errorf("the shell would read %q from the terminal: the answer was left for it", left)
	}
	if out := f.output(); strings.Contains(out, "rgb:") {
		t.Errorf("the answer was echoed to the shell:\n%q", tail(out, 500))
	}
}

// A terminal that never answers does not keep the TUI open: q right after the
// question ends it once the answer window is over.
func TestTUIQuitOnATerminalThatNeverAnswers(t *testing.T) {
	fx := newTUIFixture(t)
	f := newFarEnd(t)
	f.startShell(fx.bin, fx.dir, fx.env, "tui")
	f.waitFor("the colour question", func(o string) bool { return strings.Contains(o, oscQuestion) })
	f.write("q")
	if status := f.ended(); status != "0" {
		t.Fatalf("hug tui ended with status %s", status)
	}
	if left := f.leftover(); left != "" {
		t.Errorf("the shell would read %q", left)
	}
}
