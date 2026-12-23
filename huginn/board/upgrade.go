package board

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/veridit/hug/internal/gitbin"

	"github.com/veridit/hug/huginn/gitbranch"
	"github.com/veridit/hug/huginn/internal/cache"
	"github.com/veridit/hug/huginn/internal/task"
	"github.com/veridit/hug/internal/layout"
)

// UpgradeWork is the board part of hug upgrade still to do in a repository
// (19z3db): what hug upgrade would change on the board, never this
// machine's part (hook and MCP configs, the memory store), which is
// hug upgrade --apply --machine and another decision. Nothing here reads
// a file outside the repository.
type UpgradeWork struct {
	// Repo is the repository's main worktree; "" when cwd is in none.
	Repo string
	// Files counts the task files hug upgrade rewrites: those with a
	// finding whose fix is hug upgrade (old layout, section order, backlog
	// leftovers), done ones included, as upgrade rewrites them too.
	Files int
	// Layout is the board's layout (hug.toml), Known this hug's.
	Layout, Known int
	// Branch: the tasks are still on the old huginn branch or .huginn/.
	Branch bool
	// Settings: huginn.toml is still to be renamed hug.toml.
	Settings bool
	// Memory: project memories are still on the old muninn-notes branch.
	Memory bool
}

// UpgradeFix is the fix the line names: the preview, then the change.
const UpgradeFix = "hug upgrade, then hug upgrade --apply"

// Pending reports whether hug upgrade has board work to do.
func (w UpgradeWork) Pending() bool {
	return w.Files > 0 || w.Layout < w.Known || w.Branch || w.Settings || w.Memory
}

// Line is what hug says to the agent on the board, "" when nothing is
// pending: one sentence, then its fix line.
func (w UpgradeWork) Line() string {
	if !w.Pending() {
		return ""
	}
	var what []string
	if w.Branch {
		what = append(what, "tasks on the old huginn branch")
	}
	if w.Layout < w.Known {
		what = append(what, fmt.Sprintf("board layout %d, this hug writes %d", w.Layout, w.Known))
	}
	if w.Files > 0 {
		noun := "task files"
		if w.Files == 1 {
			noun = "task file"
		}
		what = append(what, fmt.Sprintf("%d %s on an old layout", w.Files, noun))
	}
	if w.Settings {
		what = append(what, "huginn.toml to rename "+task.ConfigName)
	}
	if w.Memory {
		what = append(what, "project memories on the old muninn-notes branch")
	}
	return "hug was upgraded: the board in " + w.Repo + " has hug upgrade work pending (" + strings.Join(what, ", ") + ")\nfix: " + UpgradeFix
}

// upgradeFile caches the task-file count per board HEAD in the git common
// dir, beside the cache database: a turn on an unchanged board reads one
// ref and this file, never the task files. The key holds the cache schema
// (a new migration is a new finding, and findings live in the cache, so
// it bumps the schema) and this hug's layout.
const upgradeFile = "upgrade-work"

// Upgrade reads the board work hug upgrade would do in the repository that
// holds cwd. Read-only: it never writes the board, only hug's own cache
// under the git common dir.
func Upgrade(ctx context.Context, cwd string) (UpgradeWork, error) {
	w := UpgradeWork{Known: task.Layout, Layout: task.Layout}
	if cwd == "" {
		return w, nil
	}
	var common string
	if w.Repo, common = where(cwd); w.Repo == "" {
		return w, nil // not in git: no board
	}
	exists := func(p string) bool { _, e := os.Lstat(p); return e == nil }
	refFound := func(ref string) bool { _, found, _ := gitbranch.RefAt(common, ref); return found }
	// A checkout whose HEAD names the old branch counts though that branch
	// is unborn and has no ref: an older hug upgrade moved it and left its
	// name (yffd5b). Only this repository's own checkout: hug upgrade leaves
	// another repository's alone, by the same rule (gitbranch.Owns).
	unbornOld := func(rel, old string) bool {
		p := filepath.Join(w.Repo, filepath.FromSlash(rel))
		return gitbranch.HeadBranch(p) == old && gitbranch.Owns(common, p)
	}
	w.Branch = exists(filepath.Join(w.Repo, ".huginn", ".git")) || refFound("refs/heads/huginn") || unbornOld(dir, "huginn")
	w.Memory = oldMemory(w.Repo, common) || unbornOld(layout.MemoryDir, layout.OldMemoryBranch)
	root := filepath.Join(w.Repo, filepath.FromSlash(dir))
	if fi, err := os.Stat(root); err != nil || !fi.IsDir() {
		return w, nil // no board here
	}
	w.Settings = exists(filepath.Join(root, "huginn.toml")) && !exists(filepath.Join(root, task.ConfigName))
	if l, err := task.BoardLayout(root); err == nil {
		w.Layout = l
	} else {
		w.Layout = w.Known // unreadable: not this line's business
	}
	if w.Layout > w.Known {
		// A board newer than this hug: hug upgrade refuses there; the fix is
		// a newer hug, which hug task commands say already (dx9vw2).
		w.Layout = w.Known
		return w, nil
	}
	n, err := upgradeFiles(ctx, root, common)
	w.Files = n
	return w, err
}

// oldMemory reports whether hug upgrade would move this repository's
// project memories off the old muninn-notes branch: its .muninn-notes
// checkout or local branch, or, with neither muninn-notes nor hug/memory
// local, only a remote muninn-notes, which upgrade makes the hug/memory
// branch (cli upgradeMemoryLayout). Read from the ref files; where those
// need git (reftable), git for-each-ref.
func oldMemory(repo, common string) bool {
	if _, e := os.Lstat(filepath.Join(repo, ".muninn-notes")); e == nil {
		return true
	}
	localOld, okOld := refAt(common, "refs/heads/muninn-notes")
	localNew, okNew := refAt(common, "refs/heads/hug/memory")
	remote, okRemote := remoteRef(common, "muninn-notes")
	if !okOld || !okNew || !okRemote {
		out, err := exec.Command(gitbin.Path(), "-C", repo, "for-each-ref", "--format=%(refname)", "refs/heads/", "refs/remotes/").Output()
		if err != nil {
			return false
		}
		localOld, localNew, remote = false, false, false
		for _, r := range strings.Fields(string(out)) {
			localOld = localOld || r == "refs/heads/muninn-notes"
			localNew = localNew || r == "refs/heads/hug/memory"
			remote = remote || (strings.HasPrefix(r, "refs/remotes/") && strings.HasSuffix(r, "/muninn-notes"))
		}
	}
	return localOld || (!localNew && remote)
}

// refAt reports whether the full ref exists; ok is false when git must say.
func refAt(common, ref string) (found, ok bool) {
	_, found, ok = gitbranch.RefAt(common, ref)
	return found, ok
}

// remoteRef reports whether any remote has branch name, from the loose refs
// under refs/remotes and packed-refs; ok is false when git must say.
func remoteRef(common, name string) (found, ok bool) {
	if _, e := os.Stat(filepath.Join(common, "reftable")); e == nil {
		return false, false
	}
	remotes, e := os.ReadDir(filepath.Join(common, "refs", "remotes"))
	if e != nil && !os.IsNotExist(e) {
		return false, false
	}
	for _, r := range remotes {
		if _, e := os.Stat(filepath.Join(common, "refs", "remotes", r.Name(), name)); e == nil {
			return true, true
		}
	}
	b, e := os.ReadFile(filepath.Join(common, "packed-refs"))
	if os.IsNotExist(e) {
		return false, true
	}
	if e != nil {
		return false, false
	}
	for _, l := range strings.Split(string(b), "\n") {
		if _, ref, cut := strings.Cut(strings.TrimSpace(l), " "); cut && strings.HasPrefix(ref, "refs/remotes/") && strings.HasSuffix(ref, "/"+name) {
			return true, true
		}
	}
	return false, true
}

// Repo is the main worktree of the repository that holds cwd, "" when
// none: what a caller remembers it told (once per session per board)
// before it asks Upgrade.
func Repo(cwd string) string {
	r, _ := where(cwd)
	return r
}

// where finds the main worktree and git common dir of cwd, from the files
// where it can (fastPlace), else from git.
func where(cwd string) (repo, common string) {
	if cwd == "" {
		return "", ""
	}
	if abs, err := filepath.Abs(cwd); err == nil {
		cwd = abs
	}
	if p, c, ok := fastPlace(cwd); ok {
		return p.Main, c
	}
	gp, err := gitbranch.Where(cwd)
	if err != nil {
		return "", ""
	}
	out, err := exec.Command(gitbin.Path(), "-C", gp.Main, "rev-parse", "--path-format=absolute", "--git-common-dir").Output()
	if err != nil {
		return gp.Main, filepath.Join(gp.Main, ".git")
	}
	return gp.Main, strings.TrimSpace(string(out))
}

// upgradeFiles counts the task files with a hug upgrade fix, from the
// HEAD-keyed file when the board has not moved, else from the cache.
func upgradeFiles(ctx context.Context, root, common string) (int, error) {
	repo := &gitbranch.Repository{Dir: root, Branch: branch}
	head, ok := fastRef(common, branch)
	if !ok {
		h, err := repo.Head()
		if err != nil {
			return 0, nil // an unborn board: no task files yet
		}
		head = h
	}
	key := fmt.Sprintf("%s %d %s", cache.SchemaVersion, task.Layout, head)
	path := filepath.Join(common, "huginn", upgradeFile)
	if b, err := os.ReadFile(path); err == nil {
		if k, n, ok := strings.Cut(strings.TrimSpace(string(b)), " files "); ok && k == key {
			if v, err := strconv.Atoi(n); err == nil {
				return v, nil
			}
		}
	}
	c, err := cache.Open(root, cache.File(common), repoGit{r: repo, common: common})
	if err != nil {
		return 0, err
	}
	defer c.Close()
	fs, err := c.Lint(ctx)
	if err != nil {
		return 0, err
	}
	files := map[string]bool{}
	for _, f := range fs {
		if f.Path != "" && f.FixLine() == "hug upgrade" {
			files[f.Path] = true
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err == nil {
		tmp := fmt.Sprintf("%s.%d.tmp", path, os.Getpid())
		if os.WriteFile(tmp, []byte(fmt.Sprintf("%s files %d\n", key, len(files))), 0o644) == nil {
			if os.Rename(tmp, path) != nil {
				os.Remove(tmp)
			}
		}
	}
	return len(files), nil
}
