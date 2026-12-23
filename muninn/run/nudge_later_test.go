package run

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/veridit/hug/internal/gitquiet"
	"github.com/veridit/hug/muninn/internal/project"
)

// sharedRepo is a checkout with a remote whose hug/tasks hug.toml shares
// memories ([memory] share = true): a write there starts a project sync.
func sharedRepo(t *testing.T, base string) string {
	t.Helper()
	remote := filepath.Join(base, "remote.git")
	repo := gitRepo(t, filepath.Join(base, "repo"))
	run := func(dir, stdin string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.email=t@example.invalid", "-c", "user.name=t"}, args...)...)
		cmd.Stdin = strings.NewReader(stdin)
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
		return strings.TrimSpace(string(out))
	}
	run(base, "", "init", "-q", "--bare", remote)
	gitquiet.Remote(t, remote)
	run(repo, "", "remote", "add", "origin", remote)
	blob := run(repo, "layout = 3\n\n[memory]\nshare = true\n", "hash-object", "-w", "--stdin")
	tree := run(repo, "100644 blob "+blob+"\thug.toml\n", "mktree")
	commit := run(repo, "", "commit-tree", tree, "-m", "board")
	run(repo, "", "update-ref", "refs/heads/hug/tasks", commit)
	return repo
}

// crab 08:43 (jpt1cq): a write to a shared project scope in hug mcp still
// starts its project sync, later but never dropped: its git questions are
// asked as the write starts (BeforeWrite), the write only queues it
// (OnWrite), and the child starts when hug mcp has given the call's memory
// back (the idle release calls FlushNudges), or when hug mcp ends first
// (close).
func TestSharedWriteSyncStartsLaterNeverDropped(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in syncer is /bin/sh")
	}
	home := memHome(t)
	realSpawn := project.Spawn
	t.Cleanup(func() { project.Spawn = realSpawn })
	project.Spawn = []string{"/bin/sh", "-c", "true"} // a syncer that leaves its queue mark
	for _, end := range []string{"the idle release", "hug mcp ending first"} {
		t.Run(end, func(t *testing.T) {
			base := filepath.Join(home, strings.ReplaceAll(end, " ", "-"))
			os.MkdirAll(base, 0o755)
			repo := sharedRepo(t, base)
			nudges.prepare(repo) // as memory_remember starts
			n := nudges.prepared[repo]
			if n == nil {
				t.Fatal("no sync prepared for a shared repository with a remote")
			}
			nudges.queue(repo) // as the write lands (OnWrite)
			if n.Queued() {
				t.Fatal("the sync started with the write, before hug mcp gave its memory back")
			}
			if end == "the idle release" {
				FlushNudges()
			} else {
				(&mcpMemory{}).close()
			}
			if !n.Queued() {
				t.Fatalf("after %s the write's sync was not started", end)
			}
			// The syncer finished (its pending mark gone): with no write
			// since, a second flush starts nothing (the queue was emptied).
			marks, _ := filepath.Glob(filepath.Join(repo, ".git", "hug", "sync", "*.pending"))
			if len(marks) == 0 {
				t.Fatal("precondition: the started sync left a pending mark")
			}
			for _, m := range marks {
				os.Remove(m)
			}
			FlushNudges()
			if n.Queued() {
				t.Fatal("a second flush with no write since started the sync again")
			}
		})
	}
}
