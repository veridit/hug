package tmux

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/internal/tui/testfixture"
	"github.com/veridit/hug/internal/gitquiet"
	"github.com/veridit/hug/internal/tmuxtest"
)

// hahr3c in a real terminal at 80x24: N from the overview, a title and two
// Enters (prompt, confirm) open the new task's page; Esc shows the overview
// with the cursor on the new task.
func TestTmuxNFromTheOverviewOpensTheNewTask(t *testing.T) {
	if testing.Short() {
		t.Skip("real tmux acceptance disabled by -short")
	}
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("tmux required")
	}
	loadGuard(t)
	root, err := os.MkdirTemp(os.Getenv("JCODE_SCRATCH_DIR"), "hug-hahr3c-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(root) })
	binary := filepath.Join(root, "hug")
	buildHug(t, binary, "./huginn/cmd/huginn", "")
	home, repo := filepath.Join(root, "home"), filepath.Join(root, "repo")
	for _, p := range []string{home, repo} {
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	frames := os.Getenv("HAHR3C_FRAMES")
	env := append([]string{"HOME=" + home, "XDG_CONFIG_HOME=" + filepath.Join(home, ".config"), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "GIT_AUTHOR_NAME=Synthetic", "GIT_AUTHOR_EMAIL=synthetic@example.invalid", "GIT_COMMITTER_NAME=Synthetic", "GIT_COMMITTER_EMAIL=synthetic@example.invalid", "HUG_USER=jhf", "HUG_MODEL=", "HUG_SYNC=off", "NO_COLOR=1", "TERM=xterm-256color", "GOMAXPROCS=2"}, gitquiet.Env()...)
	if frames != "" {
		env = append(env[:len(env)-3], "TERM=xterm-256color", "COLORTERM=truecolor", "GOMAXPROCS=2")
	}
	run := func(name string, args ...string) string {
		t.Helper()
		cmd := exec.Command(name, args...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), env...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s %v: %v\n%s", name, args, err, out)
		}
		return string(out)
	}
	run("git", "init", "-q", "-b", "main")
	run("git", "commit", "-q", "--allow-empty", "-m", "fixture")
	run(binary, "init")
	tasks := filepath.Join(repo, ".hug", "tasks")
	if err := testfixture.Seed(tasks); err != nil {
		t.Fatal(err)
	}
	run("git", "-C", tasks, "add", "-A")
	run("git", "-C", tasks, "commit", "-q", "-m", "fixture tasks")

	socket := tmuxtest.Label("hahr3c")
	stop := startTmuxServer(t, socket)
	tmux := func(args ...string) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, "tmux", append([]string{"-N", "-L", socket, "-f", "/dev/null"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("tmux %v: %v\n%s", args, err, out)
		}
		return string(out)
	}
	quoted := make([]string, len(env))
	for i, e := range env {
		quoted[i] = shellQuote(e)
	}
	tmux("new-session", "-d", "-s", "r", "-x", "80", "-y", "24", "-c", repo, "/bin/sh -c "+shellQuote("env "+strings.Join(quoted, " ")+" "+shellQuote(binary)+" tui"))
	tmux("set-option", "-s", "exit-empty", "off")
	t.Cleanup(func() {
		exec.Command("tmux", "-N", "-L", socket, "kill-session", "-t", "r").Run()
		stop()
	})
	screen := func() string { return tmux("capture-pane", "-p", "-t", "r:0.0") }
	wait := func(what string, want []string, gone ...string) string {
		t.Helper()
		last := ""
		for deadline := time.Now().Add(12 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
			last = screen()
			ok := boardRead(last)
			for _, w := range want {
				ok = ok && strings.Contains(last, w)
			}
			for _, g := range gone {
				ok = ok && !strings.Contains(last, g)
			}
			if ok {
				if frames != "" {
					ans := tmux("capture-pane", "-e", "-p", "-t", "r:0.0")
					if err := os.WriteFile(filepath.Join(frames, "after-"+what+".ans"), []byte(ans), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				return last
			}
		}
		t.Fatalf("%s: never showed %q without %q:\n%s", what, want, gone, last)
		return ""
	}
	send := func(keys ...string) { tmux(append([]string{"send-keys", "-t", "r:0.0"}, keys...)...) }

	wait("start", []string{"HUG · repo"})
	send("N")
	wait("prompt", []string{"new title "})
	send("Tmux fresh", "Enter")
	wait("confirm", []string{"Tmux fresh"})
	send("Enter")
	wait("page", []string{"overview › NEXT UP", "no dependencies"}, "new title", "Confirm")
	escape(t, screen, send)
	rows := wait("rows", []string{"Tmux fresh"}, "no dependencies")
	cursor := ""
	for _, l := range strings.Split(rows, "\n") {
		if strings.HasPrefix(l, "> ") {
			cursor = l
		}
	}
	if !strings.Contains(cursor, "Tmux fresh") {
		t.Fatalf("Esc: the cursor row is %q, want the new task:\n%s", cursor, rows)
	}
}

// w5bgjj in a real terminal at 80x24: on the page of a task inside an epic, N
// says 'new task ID waits for, in the same epic (EPIC short title…): '; a title and two Enters make a
// task in the epic that the page's task depends on; Esc comes back to the page,
// which lists it.
func TestTmuxNOnAnEpicChildMakesATaskItWaitsFor(t *testing.T) {
	if testing.Short() {
		t.Skip("real tmux acceptance disabled by -short")
	}
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("tmux required")
	}
	loadGuard(t)
	root, err := os.MkdirTemp(os.Getenv("JCODE_SCRATCH_DIR"), "hug-hahr3c-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(root) })
	binary := filepath.Join(root, "hug")
	buildHug(t, binary, "./huginn/cmd/huginn", "")
	home, repo := filepath.Join(root, "home"), filepath.Join(root, "repo")
	for _, p := range []string{home, repo} {
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	frames := os.Getenv("HAHR3C_FRAMES")
	env := append([]string{"HOME=" + home, "XDG_CONFIG_HOME=" + filepath.Join(home, ".config"), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "GIT_AUTHOR_NAME=Synthetic", "GIT_AUTHOR_EMAIL=synthetic@example.invalid", "GIT_COMMITTER_NAME=Synthetic", "GIT_COMMITTER_EMAIL=synthetic@example.invalid", "HUG_USER=jhf", "HUG_MODEL=", "HUG_SYNC=off", "NO_COLOR=1", "TERM=xterm-256color", "GOMAXPROCS=2"}, gitquiet.Env()...)
	if frames != "" {
		env = append(env[:len(env)-3], "TERM=xterm-256color", "COLORTERM=truecolor", "GOMAXPROCS=2")
	}
	run := func(name string, args ...string) string {
		t.Helper()
		cmd := exec.Command(name, args...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), env...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s %v: %v\n%s", name, args, err, out)
		}
		return string(out)
	}
	run("git", "init", "-q", "-b", "main")
	run("git", "commit", "-q", "--allow-empty", "-m", "fixture")
	run(binary, "init")
	tasks := filepath.Join(repo, ".hug", "tasks")
	if err := testfixture.Seed(tasks); err != nil {
		t.Fatal(err)
	}
	run("git", "-C", tasks, "add", "-A")
	run("git", "-C", tasks, "commit", "-q", "-m", "fixture tasks")
	run(binary, "set", "000002", "--parent", "000001")

	socket := tmuxtest.Label("hahr3c")
	stop := startTmuxServer(t, socket)
	tmux := func(args ...string) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, "tmux", append([]string{"-N", "-L", socket, "-f", "/dev/null"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("tmux %v: %v\n%s", args, err, out)
		}
		return string(out)
	}
	quoted := make([]string, len(env))
	for i, e := range env {
		quoted[i] = shellQuote(e)
	}
	tmux("new-session", "-d", "-s", "r", "-x", "80", "-y", "24", "-c", repo, "/bin/sh -c "+shellQuote("env "+strings.Join(quoted, " ")+" "+shellQuote(binary)+" tui"))
	tmux("set-option", "-s", "exit-empty", "off")
	t.Cleanup(func() {
		exec.Command("tmux", "-N", "-L", socket, "kill-session", "-t", "r").Run()
		stop()
	})
	screen := func() string { return tmux("capture-pane", "-p", "-t", "r:0.0") }
	wait := func(what string, want []string, gone ...string) string {
		t.Helper()
		last := ""
		for deadline := time.Now().Add(12 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
			last = screen()
			ok := boardRead(last)
			for _, w := range want {
				ok = ok && strings.Contains(last, w)
			}
			for _, g := range gone {
				ok = ok && !strings.Contains(last, g)
			}
			if ok {
				if frames != "" {
					ans := tmux("capture-pane", "-e", "-p", "-t", "r:0.0")
					if err := os.WriteFile(filepath.Join(frames, "after-"+what+".ans"), []byte(ans), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				return last
			}
		}
		t.Fatalf("%s: never showed %q without %q:\n%s", what, want, gone, last)
		return ""
	}
	send := func(keys ...string) { tmux(append([]string{"send-keys", "-t", "r:0.0"}, keys...)...) }

	wait("start", []string{"HUG · repo"})
	send("#", "000002", "Enter")
	wait("page", []string{"000002", "ACCEPTANCE"}, "new title")
	send("N")
	goldenFile(t, filepath.Join(testdataDir, "hahr3c", "prompt-waits.txt"), wait("prompt", []string{"new task 000002 waits for, in the same epic (000001 "}))
	send("Tmux needed", "Enter")
	wait("confirm", []string{"Tmux needed"})
	send("Enter")
	wait("created", []string{"Tmux needed"}, "waits for, in the same epic", "Confirm")
	file := strings.TrimSpace(run("grep", "-rl", "--include=*.md", "title: \"Tmux needed\"", tasks))
	if got := strings.TrimSpace(run("grep", "^parent:", file)); strings.Trim(strings.TrimPrefix(got, "parent:"), " \"") != "000001" {
		t.Fatalf("%s: %q, want parent: 000001", file, got)
	}
	escape(t, screen, send)
	// The page names what it now waits for: its stage line 'depends on ID'
	// at 80x24, where the DEPENDENCIES list sits below the fold since the
	// epic line (y5hkqc) took a header row; the model test checks the list.
	// Wait on that line itself (354mbd): the new task's own page also holds
	// '000002' (needed by 000002) and ACCEPTANCE, so a wait on those
	// captured before the page changed.
	id := strings.TrimSuffix(filepath.Base(file), ".md")
	back := wait("back", []string{"000002", "ACCEPTANCE", "depends on " + id}, "Tmux needed (new")
	if !strings.Contains(back, "depends on "+id) {
		t.Fatalf("the page does not say it depends on the new task %s:\n%s", id, back)
	}
}
