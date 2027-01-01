package tmux

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/internal/tui/testfixture"
	"github.com/veridit/hug/internal/gitquiet"
	"github.com/veridit/hug/internal/tmuxtest"
)

// pzxk8s in a real terminal at 80x24: on a task's page scrolled mid-way,
// opening a prompt (N, :, /) and closing it with Esc leaves the page as it
// was: the same first line and the same scroll percent (tern saw 39% before
// a prompt and 42% after closing it).
func TestTmuxPromptLeavesTheTaskPageScrolled(t *testing.T) {
	if testing.Short() {
		t.Skip("real tmux acceptance disabled by -short")
	}
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("tmux required")
	}
	loadGuard(t)
	root, err := os.MkdirTemp(os.Getenv("JCODE_SCRATCH_DIR"), "hug-pzxk8s-")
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
	frames := os.Getenv("PZXK8S_FRAMES")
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

	socket := tmuxtest.Label("pzxk8s")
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
	settled := wait("page", []string{"Task 1 of", "↑"})
	for _, k := range []struct{ key, want string }{{"N", "new task in this epic: "}, {":", ":"}, {"/", "/"}} {
		send(k.key)
		wait("open "+k.key, []string{k.want})
		escape(t, screen, send)
		after := wait("closed "+k.key, []string{"Task 1 of"}, "new task in this epic")
		if first, want := firstLine(after), firstLine(settled); first != want {
			t.Errorf("after %s Esc the first line is %q, want %q", k.key, first, want)
		}
		if p, want := percent(after), percent(settled); p != want {
			t.Errorf("after %s Esc the page is at %q, want %q", k.key, p, want)
		}
		if after != settled {
			t.Errorf("after %s Esc the screen differs:\nbefore:\n%s\nafter:\n%s", k.key, settled, after)
		}
	}
}

// firstLine is the first row of the page, the one under the top rule.
func firstLine(s string) string {
	ls := strings.Split(s, "\n")
	for i, l := range ls {
		if strings.HasPrefix(l, "↑") || strings.HasPrefix(l, "─") && i > 0 && strings.Contains(ls[i-1], "Feature task") {
			if i+1 < len(ls) {
				return strings.TrimSpace(ls[i+1])
			}
		}
	}
	return ""
}

// percent is the scroll percent the screen shows, "" when none.
func percent(s string) string {
	return regexp.MustCompile(`\d+%`).FindString(s)
}
