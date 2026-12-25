package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 8jrwgc: the replay folder of a land is one hug can make again, so it lives
// in the user's cache folder, one per repository, where a file sync of the
// repository (and of the home folder's dot folders) does not reach it.

// replayPwd lands one task whose pretest records the folder it ran in, and
// returns that folder, symlinks resolved.
func (f *landFix) replayPwd(cache string) string {
	f.t.Helper()
	f.a.LandCache = cache
	out := filepath.Join(f.root, "pwd.txt")
	f.boardPretest("pwd > " + out)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	if code, text := f.land(id); code != 0 {
		f.t.Fatalf("land: exit %d\n%s", code, text)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		f.t.Fatalf("the pretest did not run: %v", err)
	}
	// The folder is gone after the land: resolve the one above it.
	p := strings.TrimSpace(string(b))
	dir, err := filepath.EvalSymlinks(filepath.Dir(p))
	if err != nil {
		f.t.Fatal(err)
	}
	return filepath.Join(dir, filepath.Base(p))
}

func TestReplayFolderIsUnderTheCacheOnePerRepository(t *testing.T) {
	t.Parallel()
	cache, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	f1 := newLandFix(t, "")
	f2 := newLandFix(t, "")
	p1, p2 := f1.replayPwd(cache), f2.replayPwd(cache)
	for _, p := range []string{p1, p2} {
		if !strings.HasPrefix(p, cache+string(filepath.Separator)) {
			t.Errorf("the replay folder %s is not under the cache folder %s", p, cache)
		}
	}
	if filepath.Dir(p1) == filepath.Dir(p2) {
		t.Errorf("two repositories share the replay folder %s and %s", p1, p2)
	}
	if strings.Contains(p1, string(filepath.Separator)+".git"+string(filepath.Separator)) {
		t.Errorf("the replay folder %s is inside .git", p1)
	}
}

// An older hug left its replay folder in .git/hug-land: the next land removes
// it and git has no dead entry for it.
func TestLandRemovesTheOldReplayFolderInGit(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	old := filepath.Join(f.a.Cwd, ".git", "hug-land", "replay")
	if err := os.MkdirAll(filepath.Dir(old), 0o755); err != nil {
		t.Fatal(err)
	}
	lgit(t, f.a.Cwd, "worktree", "add", "-q", "--detach", old, "origin/main")
	if !strings.Contains(lgit(t, f.a.Cwd, "worktree", "list"), "hug-land") {
		t.Fatal("the fixture did not make the old worktree")
	}
	f.replayPwd(t.TempDir())
	if exists(old) {
		t.Errorf("the old replay folder %s is still there", old)
	}
	if l := lgit(t, f.a.Cwd, "worktree", "list"); strings.Contains(l, "hug-land") {
		t.Errorf("git worktree list still names a hug-land folder:\n%s", l)
	}
}
