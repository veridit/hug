package team

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// bz2ae8 check 1: a built-in text names no scratch folder and no absolute
// home path: wren checked out a task inside the foreman's release worktree
// because common.md named it. Paths come from the first message instead.
func TestBuiltInTextsNameNoPath(t *testing.T) {
	texts := map[string]string{"common": defaultCommon}
	for _, role := range Roles {
		texts[role] = defaultText(role)
	}
	for name, text := range texts {
		for _, bad := range []string{"/.jcode/scratch/", "/Users/", "/home/", "rel-"} {
			if strings.Contains(text, bad) {
				t.Errorf("%s.md names %q", name, bad)
			}
		}
	}
}

// bz2ae8 check 2: the first message of a member shows the worktree command
// with this project's folder, the member's name and the task.
func TestFirstMessageShowsTheWorktreeCommand(t *testing.T) {
	r := newRig(t)
	repo := filepath.Join(filepath.Dir(r.c.Cwd), "proj")
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	r.c.Cwd, r.c.Task = repo, "wm44xf"
	if err := r.c.Fork("mechanic"); err != nil {
		t.Fatal(err)
	}
	msg := r.exec[0][len(r.exec[0])-1]
	want := "git -C " + repo + " fetch origin && git -C " + repo + " worktree add " + filepath.Join(filepath.Dir(repo), "wt-wren-wm44xf") + " -b wm44xf origin/main"
	if !strings.Contains(msg, want) || !strings.Contains(msg, "The project folder is "+repo+";") {
		t.Fatalf("first message lacks %q:\n%s", want, msg)
	}
	// Without a task the command says ID.
	if m := startMessage("wren", "engineer", "", repo, false, false); !strings.Contains(m, "wt-wren-ID -b ID origin/main") {
		t.Fatalf("no task: %s", m)
	}
	// No repository: no command to run.
	if m := startMessage("wren", "engineer", "", "", false, false); strings.Contains(m, "worktree add") {
		t.Fatalf("no repo, yet a worktree command: %s", m)
	}
}

// A member started from its own linked worktree is told the main checkout,
// never its own worktree, as the project folder.
func TestRepoRootOfALinkedWorktree(t *testing.T) {
	dir := t.TempDir()
	main := filepath.Join(dir, "main")
	wt := filepath.Join(dir, "wt")
	if err := os.MkdirAll(filepath.Join(main, ".git", "worktrees", "wt"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(wt, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	gitdir := filepath.Join(main, ".git", "worktrees", "wt")
	if err := os.WriteFile(filepath.Join(wt, ".git"), []byte("gitdir: "+gitdir+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := repoRoot(filepath.Join(wt, "sub")); got != main {
		t.Fatalf("repoRoot from a linked worktree = %q, want %q", got, main)
	}
	if got := repoRoot(filepath.Join(main, ".git")); got != main {
		t.Fatalf("repoRoot in the main checkout = %q, want %q", got, main)
	}
	if got := repoRoot(t.TempDir()); got != "" {
		t.Fatalf("repoRoot outside a repository = %q", got)
	}
}
