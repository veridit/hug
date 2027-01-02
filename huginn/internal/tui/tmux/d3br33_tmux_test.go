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

// d3br33 in a real terminal at 80x24: on a task's page, scrolled, N opens
// 'new task in this epic: '; a title and two Enters (prompt, confirm) make the task
// with that parent, in a repo whose file says so; Esc comes back to the page
// N was pressed on, scrolled as it was.
func TestTmuxNewChildFromATaskPage(t *testing.T) {
	if testing.Short() {
		t.Skip("real tmux acceptance disabled by -short")
	}
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("tmux required")
	}
	loadGuard(t)
	root, err := os.MkdirTemp(os.Getenv("JCODE_SCRATCH_DIR"), "hug-d3br33-")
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
	frames := os.Getenv("D3BR33_FRAMES")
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

	socket := tmuxtest.Label("d3br33")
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
	send("#", "000001", "Enter")
	// The page opens on its checks, scrolled (the ↑ above the title).
	wait("page", []string{"Task 1 of", "↑"})
	send("N")
	goldenFile(t, filepath.Join(testdataDir, "d3br33", "prompt-child.txt"), wait("prompt", []string{"new task in this epic: "}))
	send("Tab")
	goldenFile(t, filepath.Join(testdataDir, "d3br33", "prompt-plain.txt"), wait("plain", []string{"new title "}, "new task in this epic"))
	escape(t, screen, send)
	// Opening a prompt shifts the page by a row and closing it does not
	// shift it back (seen: 39% before, 42% with the prompt open), so the page
	// N is pressed on for the real run is the one settled after this Esc.
	page := wait("closed", []string{"Task 1 of"}, "new title")
	send("N")
	wait("prompt again", []string{"new task in this epic: "})
	send("Tmux child", "Enter")
	wait("confirm", []string{"Tmux child"})
	send("Enter")
	wait("created", []string{"Tmux child"}, "new task in this epic", "Confirm")
	file := strings.TrimSpace(run("grep", "-rl", "--include=*.md", "title: \"Tmux child\"", tasks))
	if got := strings.TrimSpace(run("grep", "^parent:", file)); strings.Trim(strings.TrimPrefix(got, "parent:"), " \"") != "000001" {
		t.Fatalf("%s: %q, want parent: 000001", file, got)
	}
	escape(t, screen, send)
	back := wait("back", []string{"000001"}, "Tmux child")
	// The page body, not the footer or the message lines.
	body := func(s string) string {
		ls := strings.Split(s, "\n")
		return strings.Join(ls[:len(ls)-4], "\n")
	}
	if body(back) != body(page) {
		t.Fatalf("Esc did not come back to the page as left:\nbefore:\n%s\nafter:\n%s", page, back)
	}
}
