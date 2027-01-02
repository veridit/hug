package tmux

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/veridit/hug/huginn/internal/tui/testfixture"
	"github.com/veridit/hug/internal/cpuidle"
	"github.com/veridit/hug/internal/gitquiet"
	"github.com/veridit/hug/internal/tmuxtest"
)

func loadGuard(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "darwin" {
		return
	}
	theLoadGate.guard(t, readIdle, time.Sleep)
}

// readIdle is the CPU idle share, read by the helper scripts/pretest uses too (r1vgmr).
var readIdle = cpuidle.Read

// loadWait is how long the guard waits, once per test binary, for the CPU to
// free up (9zmq16): a test fails only for a defect, never for a busy machine.
const loadWait = 3 * time.Minute

// loadGate holds the tmux tests while the CPU is busy (idle under
// cpuidle.MinIdle). After loadWait it gives up: that test and every later one
// skips at once while the CPU stays busy, so the suite never meets go test's
// timeout. The load average is not read: on macOS it counts threads waiting on
// I/O and stays high on an idle CPU (r1vgmr).
type loadGate struct {
	mu      sync.Mutex
	waited  time.Duration
	skipped []string // top-level tests the gate skipped (hx6xj7)
}

// skippedTests are the tests the gate skipped, once each.
func (g *loadGate) skippedTests() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]string(nil), g.skipped...)
}

// skipReport says what a busy CPU skipped and how to run just those: go test
// shows a skip only with -v, so "ok" alone does not mean the screens were
// checked (hx6xj7).
func skipReport(names []string) string {
	if len(names) == 0 {
		return ""
	}
	noun := "tests"
	if len(names) == 1 {
		noun = "test"
	}
	return fmt.Sprintf("hug: %d screen %s skipped: CPU busy: %s\nfix: go test ./huginn/internal/tui/tmux/ -run '^(%s)$' -v   (when the CPU is freer; HUG_TMUX_STRICT=1 makes a skip exit 1)",
		len(names), noun, strings.Join(names, ", "), strings.Join(names, "|"))
}

// strictExit is the exit code of the test binary: a run that skipped screen
// tests exits 1 when strict (HUG_TMUX_STRICT=1, which scripts/pretest and
// scripts/ci-local-macos set), so a skip is never read as a pass. An ordinary
// run keeps its code: a test fails for a defect, never for a busy machine.
func strictExit(code int, skipped []string, strict bool) int {
	if code == 0 && strict && len(skipped) > 0 {
		return 1
	}
	return code
}

var theLoadGate = &loadGate{}

func (g *loadGate) guard(t testing.TB, read func() (float64, error), sleep func(time.Duration)) {
	t.Helper()
	g.mu.Lock()
	defer g.mu.Unlock()
	for {
		idle, err := read()
		if err != nil {
			t.Fatalf("%v", err)
		}
		if idle >= cpuidle.MinIdle {
			return
		}
		if g.waited >= loadWait {
			top, _, _ := strings.Cut(t.Name(), "/")
			if !slices.Contains(g.skipped, top) {
				g.skipped = append(g.skipped, top)
			}
			t.Skipf("load guard: skipped, CPU %.1f%% idle (< %.0f%%) after waiting %s (tests fail only for defects; rerun when the machine is quieter)", idle, cpuidle.MinIdle, g.waited)
		}
		t.Logf("load guard: paused before heavy work, CPU %.1f%% idle (< %.0f%%)", idle, cpuidle.MinIdle)
		sleep(30 * time.Second)
		g.waited += 30 * time.Second
	}
}

func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }

// ansiColour matches any SGR sequence that sets a foreground or background colour.
var ansiColour = regexp.MustCompile(`\x1b\[(?:[0-9;]*;)?(?:3[0-7]|4[0-7]|9[0-7]|10[0-7]|38;|48;)[0-9;]*m`)

func normalizeCapture(s string) string {
	lines := strings.Split(strings.TrimSuffix(s, "\n"), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " ")
	}
	return strings.Join(lines, "\n") + "\n"
}

// A foreground server gives the test an exact process to wait for and clean up.
// Clients never auto-start a replacement server during startup or shutdown.
//
// Both waits are on the server itself, never on a tmux client (ghycrq): on
// a loaded machine starting a process can take seconds (under 16 CPU hogs
// /bin/echo took up to 11.6 s), so a client run inside a deadline failed
// servers that were fine. Ready is the server's socket taking a connection
// from this process. Cleanup is SIGTERM, which is what tmux kill-server
// does (cmd-kill-server.c: kill(getpid(), SIGTERM)), then the server's exit.
//
// The server dies with the test, however the test ends (wacc33: crab
// found three huginn-golden/reload servers, parent launchd, alive for
// days). The returned cleanup is also a t.Cleanup, so t.Fatal and a panic
// in a subtest (which skips the parent's defers) stop it. A watchdog shell
// holds the server: it reads a pipe only this process writes, and when
// that pipe closes (cleanup, or this process ended by go test -timeout,
// SIGKILL or a cancelled job) it SIGTERMs the server. A server left anyway
// is reaped by the next run (TestMain, tmuxtest.Reap). Every label starts
// with tmuxtest.Prefix.
func startTmuxServer(t *testing.T, socket string) func() {
	t.Helper()
	if !strings.HasPrefix(socket, tmuxtest.Prefix) {
		t.Fatalf("tmux socket %q: a test server's label starts with %q, so the next run can reap it", socket, tmuxtest.Prefix)
	}
	path, err := tmuxSocketPath(socket)
	if err != nil {
		t.Fatal(err)
	}
	// The test process holds the only write end of sh's stdin. sh starts the
	// server and a reader on a copy of that stdin (an asynchronous list
	// would read /dev/null), then waits on the server. The reader gets end
	// of input when cleanup closes the pipe or this process dies, however it
	// dies, and then SIGTERMs the server.
	server := exec.Command("/bin/sh", "-c", `exec 3<&0
tmux -D -L "$1" -f /dev/null </dev/null 3<&- & s=$!
(read _ || :; kill $s 2>/dev/null) <&3 3<&- >/dev/null 2>&1 &
exec 3<&-
wait $s; st=$?
[ $st -eq 143 ] && exit 0 # 128+SIGTERM: our own cleanup
exit $st`, "sh", socket)
	server.Stdout, server.Stderr = os.Stderr, os.Stderr
	lifeline, err := server.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- server.Wait() }()
	// A wait past a minute says what it waits on, then goes on waiting: go
	// test's -timeout ends a server that really hangs, with every stack.
	slow := func(what string) *time.Timer {
		return time.AfterFunc(time.Minute, func() { t.Logf("tmux server %s: still waiting for %s", socket, what) })
	}
	var once sync.Once
	cleanup := func() {
		once.Do(func() {
			lifeline.Close()
			defer slow("its exit after SIGTERM").Stop()
			if err := <-done; err != nil {
				t.Errorf("tmux server cleanup: process %v", err)
			}
			procs, err := tmuxtest.Servers()
			if err != nil {
				t.Errorf("tmux server cleanup: %v", err)
			}
			for _, p := range procs {
				if p.Label == socket {
					t.Errorf("tmux server cleanup: server %d (-L %s) still runs", p.PID, socket)
				}
			}
		})
	}
	t.Cleanup(cleanup)
	defer slow(path + " to take a connection").Stop()
	for {
		select {
		case err := <-done:
			t.Fatalf("foreground tmux server did not become ready: it exited (%v) before %s took a connection", err, path)
		default:
		}
		if conn, err := net.Dial("unix", path); err == nil {
			conn.Close()
			return cleanup
		}
		time.Sleep(25 * time.Millisecond)
	}
}

// tmuxSocketPath is where tmux -L label puts its socket: the real path of
// $TMUX_TMPDIR, else /tmp, then tmux-UID/label (tmux.c, make_label).
func tmuxSocketPath(label string) (string, error) {
	dir := os.Getenv("TMUX_TMPDIR")
	if dir == "" {
		dir = "/tmp"
	}
	dir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, fmt.Sprintf("tmux-%d", os.Getuid()), label), nil
}

// TestTmuxGolden exercises the actual CLI binary, not a copied model renderer.
// Update deliberately with HUG_UPDATE_GOLDEN=1, review the diff, then test normally.
func TestTmuxGolden(t *testing.T) {
	if testing.Short() {
		t.Skip("real tmux acceptance disabled by -short")
	}
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("tmux required for terminal golden acceptance")
	}
	loadGuard(t)
	root, err := os.MkdirTemp(os.Getenv("JCODE_SCRATCH_DIR"), "huginn-tmux-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(root)
	binary := filepath.Join(root, "huginn")
	buildHug(t, binary, "./huginn/cmd/huginn", "-X github.com/veridit/hug/huginn/run.Version=v0.0.0")
	socket := tmuxtest.Label("golden")
	cleanupServer := startTmuxServer(t, socket)
	defer cleanupServer()
	tmux := func(t *testing.T, args ...string) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, "tmux", append([]string{"-N", "-L", socket, "-f", "/dev/null"}, args...)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("tmux %v: %v\n%s", args, err, out)
		}
		return string(out)
	}
	home := filepath.Join(root, "home")
	repo := filepath.Join(root, "repo")
	for _, p := range []string{home, repo} {
		if err := os.MkdirAll(p, 0755); err != nil {
			t.Fatal(err)
		}
	}
	baseEnv := append(os.Environ(), "HOME="+home, "XDG_CONFIG_HOME="+filepath.Join(home, ".config"), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "GIT_AUTHOR_NAME=Synthetic", "GIT_AUTHOR_EMAIL=synthetic@example.invalid", "GIT_COMMITTER_NAME=Synthetic", "GIT_COMMITTER_EMAIL=synthetic@example.invalid", "HUG_USER=terminal-fixture", "GOMAXPROCS=2", "GOFLAGS=-p=2")
	run := func(name string, args ...string) {
		t.Helper()
		cmd := exec.Command(name, args...)
		cmd.Dir = repo
		cmd.Env = baseEnv
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s %v: %v\n%s", name, args, err, out)
		}
	}
	run("git", "init", "-b", "main")
	run("git", "commit", "--allow-empty", "-m", "synthetic fixture")
	run(binary, "init")
	if err := testfixture.Seed(filepath.Join(repo, ".hug", "tasks")); err != nil {
		t.Fatal(err)
	}
	// The fixture is dated long ago: with aging (yh3hpt) the golden would
	// show a lifted task and change with the day.
	toml, err := os.OpenFile(filepath.Join(repo, ".hug", "tasks", "hug.toml"), os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := toml.WriteString("\n[next]\naging_every = 0\n"); err != nil {
		t.Fatal(err)
	}
	if err := toml.Close(); err != nil {
		t.Fatal(err)
	}
	for _, size := range [][2]int{{80, 24}, {140, 40}} {
		for _, noColor := range []bool{false, true} {
			mode := "color"
			if noColor {
				mode = "no-color"
			}
			name := fmt.Sprintf("%dx%d-%s", size[0], size[1], mode)
			t.Run(name, func(t *testing.T) {
				loadGuard(t)
				target := name + ":0.0"
				exitFile := filepath.Join(root, name+".exit")
				env := append([]string{"HOME=" + home, "XDG_CONFIG_HOME=" + filepath.Join(home, ".config"), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "GIT_AUTHOR_NAME=Synthetic", "GIT_AUTHOR_EMAIL=synthetic@example.invalid", "GIT_COMMITTER_NAME=Synthetic", "GIT_COMMITTER_EMAIL=synthetic@example.invalid", "HUG_USER=terminal-fixture", "TERM=xterm-256color", "COLORTERM=truecolor", "COLORFGBG=15;0", "CLICOLOR_FORCE=1", "NO_COLOR=", "GOMAXPROCS=2", "GOFLAGS=-p=2"}, gitquiet.Env()...)
				if noColor {
					env = append(env, "NO_COLOR=1")
				}
				for i := range env {
					env[i] = shellQuote(env[i])
				}
				launch := "/bin/sh -c " + shellQuote("env "+strings.Join(env, " ")+" "+shellQuote(binary)+" tui\nexit_code=$?\nprintf '%s\\n' \"$exit_code\" > "+shellQuote(exitFile+".tmp")+" && mv "+shellQuote(exitFile+".tmp")+" "+shellQuote(exitFile)+"\nexit \"$exit_code\"")
				tmux(t, "new-session", "-d", "-s", name, "-x", strconv.Itoa(size[0]), "-y", strconv.Itoa(size[1]), "-c", repo, launch)
				// Keep the dedicated server alive until explicit cleanup, rather than
				// connecting a cleanup client during automatic last-session shutdown.
				tmux(t, "set-option", "-s", "exit-empty", "off")
				defer exec.Command("tmux", "-N", "-L", socket, "kill-session", "-t", name).Run()
				tmux(t, "set-option", "-g", "status", "off")
				tmux(t, "resize-window", "-t", name, "-x", strconv.Itoa(size[0]), "-y", strconv.Itoa(size[1]))
				dimensions := strings.TrimSpace(tmux(t, "display-message", "-p", "-t", target, "#{pane_width}x#{pane_height}"))
				if dimensions != fmt.Sprintf("%dx%d", size[0], size[1]) {
					t.Fatal("wrong terminal size", dimensions)
				}
				send := func(text string) { tmux(t, "send-keys", "-t", target, "-l", text) }
				special := func(keys ...string) { tmux(t, append([]string{"send-keys", "-t", target}, keys...)...) }
				capture := func() string { return tmux(t, "capture-pane", "-p", "-t", target) }
				wait := func(contains string) string {
					t.Helper()
					deadline := time.Now().Add(12 * time.Second)
					last := ""
					stable := 0
					for time.Now().Before(deadline) {
						current := tmux(t, "capture-pane", "-p", "-t", target)
						if strings.Contains(current, contains) && current == last && boardRead(current) {
							stable++
							if stable >= 2 {
								return current
							}
						} else {
							stable = 0
						}
						last = current
						time.Sleep(45 * time.Millisecond)
					}
					t.Fatalf("screen never settled on %q\n%s", contains, last)
					return ""
				}
				snapshot := func(view, contains string) {
					t.Helper()
					plain := normalizeCapture(wait(contains))
					colored := tmux(t, "capture-pane", "-p", "-e", "-t", target)
					if len(strings.Split(strings.TrimSuffix(plain, "\n"), "\n")) != size[1] {
						t.Fatalf("capture height: %q", plain)
					}
					for _, line := range strings.Split(strings.TrimSuffix(plain, "\n"), "\n") {
						if lipgloss.Width(line) > size[0] {
							t.Fatalf("capture exceeds width: %q", line)
						}
					}
					// Any foreground/background SGR counts: truecolor/256 (38;/48;) on a
					// rich terminal, basic 30-37/90-97/40-47/100-107 on CI's tmux.
					hasColor := ansiColour.MatchString(colored)
					if noColor && hasColor || !noColor && !hasColor {
						t.Fatalf("colour contract noColor=%v hasColor=%v\n%q", noColor, hasColor, colored)
					}
					path := filepath.Join(testdataDir, "tmux", name, view+".txt")
					if os.Getenv("HUG_UPDATE_GOLDEN") == "1" {
						if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
							t.Fatal(err)
						}
						if err := os.WriteFile(path, []byte(plain), 0644); err != nil {
							t.Fatal(err)
						}
					}
					want, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					if string(want) != plain {
						t.Errorf("golden drift %s\nGOT:\n%s\nWANT:\n%s", path, plain, want)
					}
					if artifacts := os.Getenv("HUG_TUI_ARTIFACTS"); artifacts != "" {
						dir := filepath.Join(artifacts, name)
						if err := os.MkdirAll(dir, 0755); err != nil {
							t.Fatal(err)
						}
						if err := os.WriteFile(filepath.Join(dir, view+".txt"), []byte(plain), 0644); err != nil {
							t.Fatal(err)
						}
						if err := os.WriteFile(filepath.Join(dir, view+".ansi"), []byte(colored), 0644); err != nil {
							t.Fatal(err)
						}
					}
				}
				// The first frame is the cache's snapshot without file counts
				// (vnyz8z); ⎘2 appears once the refresh has landed.
				snapshot("overview", "⎘2")
				send("vl")
				snapshot("list", "HUG · repo · list")
				send("vb")
				snapshot("board", "HUG · repo · board")
				// The TEAM page (evkbvm): nobody runs in this scratch project.
				send("vt")
				snapshot("team", "TEAM · nobody runs")
				escape(t, capture, special)
				wait("HUG · repo · overview")
				send("#000001")
				wait("JUMP TO ID")
				special("Enter")
				// # opens over the view it is typed in (ht3cdx): the
				// breadcrumb band names the overview and the section
				// (e3sevr, 24403z), and Esc goes back there.
				snapshot("detail", "HUG · repo · overview › NEXT UP") // the crumb ends at the section; the task's id is in the title block (hhh5fp)
				escape(t, capture, special, "Esc back")
				wait("HUG · repo · overview   ")
				send("vl") // the frames after it are the list's
				wait("HUG · repo · list")
				send("#1785")
				wait("JUMP TO ID")
				special("Enter")
				// 000003 is done: its detail renders the Markdown and shows no
				// finding, since lint judges open tasks only (t01kqm).
				snapshot("markdown-done", "rendered code")
				escape(t, capture, special, "Esc back")
				wait("HUG · repo · list")
				send(":type ")
				snapshot("palette", "GLOBAL")
				escape(t, capture, special) // up a level (05r3pg)
				escape(t, capture, special) // closed
				wait("HUG · repo · list")
				send("#178")
				snapshot("jump", "JUMP TO ID")
				escape(t, capture, special)
				wait("HUG · repo · list")
				send(":todo")
				special("Enter")
				wait("state:todo")
				send("f")
				wait("a letter picks a field")
				send("t")
				snapshot("quick-filter", "counts include your other filters") // the FILTER picker
				send("feature")
				special("Enter")
				wait("type:feature")
				send("/task")
				special("Tab") // keep the search as a filter (mcvfbz)
				snapshot("chips", "[/ task]")
				send("F")
				wait("filter: none")
				send("?")
				snapshot("help", "EVERYWHERE")
				escape(t, capture, special)
				wait("HUG · repo · list")
				// Sort picker (mkzcqr, ahejza): s, priority then type, Enter applies.
				send("s")
				wait("HUG · repo · sort")
				send("p")
				send("t")
				special("Enter")
				snapshot("sort", "sort: priority ↓ · type")
				send(":sort rank")
				special("Enter")
				wait("sort: rank")
				// Grab mode (3xcesq): the grabbed row moves on screen and the
				// key bar shows only the keys that work; Esc writes nothing.
				send("<")
				send("m")
				send("jj")
				snapshot("grab", "(was 1)")
				escape(t, capture, special)
				wait("move cancelled; nothing changed")
				send("q")
				deadline := time.Now().Add(8 * time.Second)
				for time.Now().Before(deadline) {
					if code, err := os.ReadFile(exitFile); err == nil {
						if strings.TrimSpace(string(code)) != "0" {
							t.Fatalf("CLI exit: %s", code)
						}
						return
					}
					time.Sleep(50 * time.Millisecond)
				}
				t.Fatal("TUI did not quit cleanly")
			})
		}
	}
	if !t.Failed() {
		t.Log("tmux: PASS (48 real-binary goldens, 80x24/140x40, colour/NO_COLOR, all sessions cleaned up)")
	}
}
