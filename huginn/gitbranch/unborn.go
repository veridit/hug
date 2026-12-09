package gitbranch

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// HeadBranch is the branch the checkout at dir names in its HEAD, read from
// the files: dir/.git (a folder, or a file naming the gitdir, relative or
// absolute), then that gitdir's HEAD. It holds for an unborn branch, which
// has no ref for RefAt to find (yffd5b). It is "" when HEAD is detached (a
// hash, not ref:), when dir is no checkout, or when a file is unreadable.
func HeadBranch(dir string) string {
	gitdir, _, e := gitDir(dir)
	if e != nil {
		return ""
	}
	b, e := os.ReadFile(filepath.Join(gitdir, "HEAD"))
	if e != nil {
		return ""
	}
	ref, symbolic := strings.CutPrefix(strings.TrimSpace(string(b)), "ref: ")
	if !symbolic {
		return ""
	}
	name, ok := strings.CutPrefix(strings.TrimSpace(ref), "refs/heads/")
	if !ok {
		return ""
	}
	return name
}

// Owns says whether the checkout at dir is this repository's: its gitdir
// (dir/.git, or the gitdir its .git file names) is inside common, this
// repository's git common dir. A checkout of another repository, its own
// git init or another repository's worktree, is not, though its HEAD names
// an old hug branch: hug upgrade never renames it, and the board's upgrade
// notice never counts it (yffd5b). Files only, no git process.
func Owns(common, dir string) bool {
	gitdir, _, e := gitDir(dir)
	return e == nil && within(gitdir, common)
}

// Unborn finds the checkout of fromBranch that an upgrade renames though
// fromBranch has no commit and so no ref (yffd5b: git worktree add --orphan,
// never committed to). It is at fromDir, or at toDir when an older hug
// upgrade moved it and left its name (halfMoved). at is "" when there is
// none. err is the refusal when the rename cannot go ahead: files not yet
// committed in it (the fix saves them first), or commits under toBranch
// here or under fromBranch or toBranch on origin, which an empty checkout
// must never be pointed at: they would all show as deleted. It reads files
// and local refs only, never the network, so the preview says the same.
// root is the main worktree.
func Unborn(root, fromBranch, fromDir, toBranch, toDir string) (at string, halfMoved bool, err error) {
	rel := ""
	for i, d := range []string{fromDir, toDir} {
		if HeadBranch(filepath.Join(root, d)) == fromBranch {
			at, halfMoved, rel = filepath.Join(root, d), i == 1, d+"/"
			break
		}
	}
	if at == "" {
		return "", false, nil // the usual case: no git process
	}
	r := &Repository{Dir: root, Root: root}
	common, err := r.runAt(root, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return "", false, err
	}
	has := func(ref string) bool { _, e := r.runAt(root, "show-ref", "--verify", "--quiet", ref); return e == nil }
	if !Owns(common, at) {
		return "", false, nil // another repository's checkout: Upgrade says so
	}
	if has("refs/heads/" + fromBranch) {
		return "", false, nil // born: git branch -m renames it
	}
	if st, e := r.runAt(at, "status", "--porcelain"); e != nil {
		return at, halfMoved, e
	} else if st != "" {
		return at, halfMoved, &Error{Op: "upgrade", Detail: rel + " is an empty checkout of " + fromBranch + " with uncommitted changes; nothing changed",
			Fix: "git -C " + quote(at) + " add --all && git -C " + quote(at) + " commit -m " + strconv.Quote("Save before upgrade") + " && hug upgrade"}
	}
	var with []string
	if has("refs/heads/" + toBranch) {
		with = append(with, "branch "+toBranch)
	}
	for _, b := range []string{fromBranch, toBranch} {
		if has("refs/remotes/origin/" + b) {
			with = append(with, "origin/"+b)
		}
	}
	if len(with) != 0 {
		return at, halfMoved, &Error{Op: "upgrade", Detail: rel + " is an empty checkout of " + fromBranch + ", and " + strings.Join(with, " and ") + " has commits, which it would show as deleted on " + toBranch + "; nothing changed",
			Fix: "git -C " + quote(root) + " worktree remove " + quote(at) + " && hug upgrade"}
	}
	return at, halfMoved, nil
}
