package run

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/internal/harness"
)

// 4gzfyc check 3: the hook reads AGENTS.md and CLAUDE.md of the repository
// (two small files, no git) and names the ones whose '## Tasks: hug' section
// is an older shipped text.
func TestBoardSourceNamesOlderAgentSections(t *testing.T) {
	old, err := os.ReadFile("../../huginn/internal/task/testdata/section_v0.7.100.md")
	if err != nil {
		t.Fatal(err)
	}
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
	task := "---\nid: \"abc123\"\ntitle: \"X\"\nstate: \"todo\"\n---\n\n## Goal\nG\n\n## Acceptance\n- [ ] one\n"
	if err := os.WriteFile(filepath.Join(repo, ".hug/tasks/a.abc123.x.md"), []byte(task), 0o644); err != nil {
		t.Fatal(err)
	}
	git(filepath.Join(repo, ".hug/tasks"), "add", "-A")
	git(filepath.Join(repo, ".hug/tasks"), "commit", "-q", "-m", "t")
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(repo, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("AGENTS.md", "# Project\n\n"+strings.TrimSpace(string(old))+"\n\n## Other\nx\n")
	write("CLAUDE.md", "# Project\n\n"+strings.TrimSpace(string(old))+"\nOur own rule.\n")
	read := func() []string {
		bs := boardSource(context.Background(), true, repo, "crab", "", func(time.Time) harness.Activity { return harness.Activity{} })
		in := bs(time.Time{}, false)
		if in == nil {
			t.Fatal("no board input")
		}
		return in.OlderInstructions
	}
	if got := read(); len(got) != 1 || got[0] != "AGENTS.md" {
		t.Fatalf("older sections: %v, want [AGENTS.md] (CLAUDE.md is edited, not older)", got)
	}
	write("AGENTS.md", "# Project\nNo task section.\n")
	if got := read(); len(got) != 0 {
		t.Fatalf("older sections without one: %v", got)
	}
}
