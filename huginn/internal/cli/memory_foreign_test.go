package cli

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// yffd5b: a memory checkout whose HEAD names an unborn muninn-notes but
// which is another repository's (its own git init, its .git a file naming
// another repository's gitdir, or another repository's worktree) is not
// this repository's to rename. Upgrade leaves that repository
// byte-identical and says what it says for any foreign checkout: nothing
// to do at .hug/memory, and at .muninn-notes the refusal with its fix line.
func TestMemoryLayoutForeignUnbornCheckoutUntouched(t *testing.T) {
	for _, kind := range []string{"init", "separate-gitdir", "worktree"} {
		for _, at := range []string{".hug/memory", ".muninn-notes"} {
			t.Run(kind+" "+at, func(t *testing.T) {
				a := unbornApp(t, true)
				dir := filepath.Join(a.Cwd, filepath.FromSlash(at))
				other := filepath.Join(t.TempDir(), "other")
				gitdir := filepath.Join(dir, ".git") // the other repository's git files
				switch kind {
				case "init":
					git(t, a.Cwd, "init", "-q", "-b", "muninn-notes", dir)
				case "separate-gitdir":
					// .git is a file: "gitdir: <other>", that repository's own gitdir.
					git(t, a.Cwd, "init", "-q", "-b", "muninn-notes", "--separate-git-dir", other, dir)
					gitdir = other
				case "worktree":
					// .git is a file naming <other>/.git/worktrees/NAME.
					git(t, a.Cwd, "init", "-q", "-b", "main", other)
					git(t, other, "-c", "user.name=t", "-c", "user.email=t@e", "commit", "-q", "--allow-empty", "-m", "other")
					git(t, other, "worktree", "add", "-q", "--orphan", "-b", "muninn-notes", dir)
					gitdir = filepath.Join(other, ".git")
				}
				if kind != "init" {
					if b, err := os.ReadFile(filepath.Join(dir, ".git")); err != nil || !strings.HasPrefix(string(b), "gitdir: ") {
						t.Fatalf("fixture: %s/.git is no gitdir file: %v %q", at, err, b)
					}
				}
				if got := git(t, dir, "symbolic-ref", "HEAD"); got != "refs/heads/muninn-notes" {
					t.Fatalf("fixture: %s HEAD is %q", at, got)
				}
				theirs := snapshot(t, gitdir)
				refs := git(t, a.Cwd, "for-each-ref")
				trees := git(t, a.Cwd, "worktree", "list", "--porcelain")
				// The output checks go on to the file checks, so a wrong word and
				// a renamed branch both show.
				for _, args := range [][]string{{"upgrade"}, {"upgrade", "--apply"}} {
					code, out := runText(a, args...)
					if at == ".hug/memory" {
						if code != 0 || !strings.Contains(out, "layout: nothing to do") || strings.Contains(out, "muninn-notes") {
							t.Errorf("%v: exit %d, want layout: nothing to do and no word of muninn-notes:\n%s", args, code, out)
						}
					} else if args[len(args)-1] == "--apply" {
						fix := fixLine(out)
						if code != 1 || !strings.Contains(out, "belongs to another repository") || !strings.Contains(fix, "worktree repair") {
							t.Errorf("%v: exit %d, want the foreign-checkout refusal:\n%s", args, code, out)
						}
					}
					if got := git(t, dir, "symbolic-ref", "HEAD"); got != "refs/heads/muninn-notes" {
						t.Fatalf("%v renamed the other repository's branch: HEAD %q\n%s", args, got, out)
					}
					if got := snapshot(t, gitdir); got != theirs {
						t.Fatalf("%v changed the other repository's git files:\n%s\n---\n%s\n%s", args, theirs, got, out)
					}
					if got := git(t, a.Cwd, "for-each-ref"); got != refs {
						t.Fatalf("%v changed refs:\n%s\n%s", args, refs, got)
					}
					if got := git(t, a.Cwd, "worktree", "list", "--porcelain"); got != trees {
						t.Fatalf("%v changed worktrees:\n%s\n%s", args, trees, got)
					}
					if _, err := os.Lstat(filepath.Join(dir, ".git")); err != nil {
						t.Fatalf("%v moved %s: %v", args, at, err)
					}
				}
			})
		}
	}
}

// snapshot is every file under gitdir, its path and bytes: HEAD, refs,
// packed-refs, worktrees/*/HEAD, config.
func snapshot(t *testing.T, gitdir string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.WalkDir(gitdir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(gitdir, p)
		b.WriteString(filepath.ToSlash(rel) + " " + string(raw) + "\n")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}
