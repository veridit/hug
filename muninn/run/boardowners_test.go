package run

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/piginbox"
	"github.com/veridit/hug/muninn/internal/harness"
)

// 03jf9f round 2 (tm3f64, finch H): the recall hook itself (boardSource), not
// board.Owners, reads the live pig runs: a closed jcode finch and a live pig
// run finch in the pig agent folder is not gone. The pig folder is a scratch
// one (PIG_CODING_AGENT_DIR and HOME), never this machine's.
func TestHookGoneReadsPigRuns(t *testing.T) {
	repo := t.TempDir()
	git := func(dir string, args ...string) {
		t.Helper()
		c := exec.Command("git", append([]string{"-C", dir}, args...)...)
		c.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@e", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@e")
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git(repo, "init", "-q", "-b", "main")
	git(repo, "commit", "-q", "--allow-empty", "-m", "init")
	git(repo, "worktree", "add", "-q", "--orphan", "-b", "hug/tasks", ".hug/tasks")
	task := "---\nid: \"abc123\"\ntitle: \"X\"\nstate: \"doing\"\nassignee: [\"finch\"]\n---\n\n## Goal\nG\n\n## Acceptance\n- [x] one\n"
	if err := os.WriteFile(filepath.Join(repo, ".hug/tasks/a.abc123.x.md"), []byte(task), 0o644); err != nil {
		t.Fatal(err)
	}
	git(filepath.Join(repo, ".hug/tasks"), "add", "-A")
	git(filepath.Join(repo, ".hug/tasks"), "commit", "-q", "-m", "t")

	jh := t.TempDir()
	if err := os.MkdirAll(filepath.Join(jh, "sessions"), 0o700); err != nil {
		t.Fatal(err)
	}
	wd, _ := json.Marshal(repo)
	session := func(name, status string, ago time.Duration) {
		file := "session_" + name + "_1794905151412_33a1"
		p := filepath.Join(jh, "sessions", file+".json")
		body := `{"id":"` + file + `","title":"t","messages":[],"working_dir":` + string(wd) + `,"short_name":"` + name + `","status":"` + status + `","last_pid":1}`
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		at := time.Now().Add(-ago)
		_ = os.Chtimes(p, at, at)
	}
	session("macaque", "Active", time.Minute)
	session("finch", "Closed", 6*time.Hour)

	pig := filepath.Join(t.TempDir(), "agent")
	if err := os.MkdirAll(pig, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", t.TempDir())
	t.Setenv("PIG_CODING_AGENT_DIR", pig)
	if _, err := piginbox.RegisterRun(pig, piginbox.Presence{PID: os.Getpid(), Session: "01a", Name: "finch", Cwd: repo, Started: time.Now()}); err != nil {
		t.Fatal(err)
	}
	bs := boardSource(context.Background(), true, repo, "crab", jh, func(time.Time) harness.Activity { return harness.Activity{} })
	in := bs(time.Time{}, false)
	if in == nil || in.Gone == nil {
		t.Fatalf("no board input: %v", in)
	}
	if gone, known := in.Gone("finch", time.Now()); gone || !known {
		t.Errorf("the hook calls a live pig run gone: gone=%v known=%v", gone, known)
	}
}
