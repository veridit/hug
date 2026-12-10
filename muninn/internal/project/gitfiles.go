package project

import (
	"os"
	"path/filepath"
	"strings"
)

// Reading a checkout from its files instead of starting git (jpt1cq): a
// child process started while hug mcp's heap is large keeps that heap in
// the process's footprint, and a remember looked its branch up with five
// git processes right after reading the whole memory store. What cannot be
// read plainly here (GIT_DIR set, a reftable repository, a bare repository
// or submodule layout) reports ok false, and the caller asks git as before.

// gitDirs are the git folders above dir: the .git entry (gp), whether it is
// a folder (a main checkout) or a file (a linked worktree), the worktree's
// git dir and the repository's common git dir.
type gitDirs struct {
	gp, gitdir, common string
	isDir              bool
}

func readGitDirs(dir string) (gitDirs, bool) {
	if os.Getenv("GIT_DIR") != "" {
		return gitDirs{}, false
	}
	var g gitDirs
	for d := dir; ; d = filepath.Dir(d) {
		if fi, err := os.Lstat(filepath.Join(d, ".git")); err == nil {
			g.gp, g.isDir = filepath.Join(d, ".git"), fi.IsDir()
			break
		}
		if filepath.Dir(d) == d {
			return gitDirs{}, false
		}
	}
	g.gitdir = g.gp
	if !g.isDir { // a linked worktree or submodule: "gitdir: PATH"
		b, err := os.ReadFile(g.gp)
		if err != nil {
			return gitDirs{}, false
		}
		rest, found := strings.CutPrefix(strings.TrimSpace(string(b)), "gitdir: ")
		if !found {
			return gitDirs{}, false
		}
		if !filepath.IsAbs(rest) {
			rest = filepath.Join(filepath.Dir(g.gp), rest)
		}
		g.gitdir = rest
	}
	g.common = g.gitdir
	if b, err := os.ReadFile(filepath.Join(g.gitdir, "commondir")); err == nil {
		c := strings.TrimSpace(string(b))
		if !filepath.IsAbs(c) {
			c = filepath.Join(g.gitdir, c)
		}
		g.common = filepath.Clean(c)
	}
	return g, true
}

// refCommit is the commit ref (refs/heads/x) names, from its loose file or
// packed-refs; "" when neither has it.
func refCommit(common, ref string) string {
	if b, err := os.ReadFile(filepath.Join(common, filepath.FromSlash(ref))); err == nil {
		return strings.TrimSpace(string(b))
	}
	if b, err := os.ReadFile(filepath.Join(common, "packed-refs")); err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			if f := strings.Fields(line); len(f) == 2 && f[1] == ref {
				return f[0]
			}
		}
	}
	return ""
}

func physical(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return filepath.Clean(p)
}

// Place is where dir is in git, read from files: as gitbranch.Where reports
// it (the worktree's top level, its branch, empty when detached, the main
// checkout's top level, and whether dir is in a linked worktree). ok false:
// ask git (gitbranch.Where).
type Place struct {
	Branch, Worktree, Main string
	Linked                 bool
}

func ReadPlace(dir string) (Place, bool) {
	g, ok := readGitDirs(dir)
	if !ok || filepath.Base(g.common) != ".git" {
		return Place{}, false // a bare repository, a submodule: git knows
	}
	if _, err := os.Stat(filepath.Join(g.common, "reftable")); err == nil {
		return Place{}, false
	}
	hb, err := os.ReadFile(filepath.Join(g.gitdir, "HEAD"))
	if err != nil {
		return Place{}, false
	}
	p := Place{Worktree: physical(filepath.Dir(g.gp)), Main: physical(filepath.Dir(g.common)), Linked: !g.isDir}
	head := strings.TrimSpace(string(hb))
	if ref, isRef := strings.CutPrefix(head, "ref: "); isRef {
		b, isBranch := strings.CutPrefix(ref, "refs/heads/")
		if !isBranch {
			return Place{}, false
		}
		p.Branch = b
	}
	return p, true
}

// ReadDefaultBranch is gitbranch.DefaultBranch for the main checkout at
// main, read from files: what origin/HEAD points to, else a local main or
// master. ok false: ask git.
func ReadDefaultBranch(main string) (string, bool) {
	g, ok := readGitDirs(main)
	if !ok || filepath.Base(g.common) != ".git" {
		return "", false
	}
	if _, err := os.Stat(filepath.Join(g.common, "reftable")); err == nil {
		return "", false
	}
	if b, err := os.ReadFile(filepath.Join(g.common, "refs", "remotes", "origin", "HEAD")); err == nil {
		ref, isRef := strings.CutPrefix(strings.TrimSpace(string(b)), "ref: refs/remotes/origin/")
		if !isRef {
			return "", false
		}
		return ref, true
	}
	for _, b := range []string{"main", "master"} {
		if refCommit(g.common, "refs/heads/"+b) != "" {
			return b, true
		}
	}
	return "", true
}
