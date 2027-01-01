// Package gitbranch stores independent data on a parameterized orphan branch.
// It shells out to Git >= 2.42. With no remote it operates locally: Sync and
// Update still commit, but cannot provide cross-clone exclusion. A Repository
// must not be used concurrently. Separate clones coordinate through push.
package gitbranch

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/veridit/hug/internal/shellquote"

	"github.com/veridit/hug/internal/gitbin"
)

// Identity overrides Git's configured author and committer for this handle.
type Identity struct{ Name, Email string }
type Option func(*Repository)

func WithIdentity(name, email string) Option {
	return func(r *Repository) { r.Identity = Identity{name, email} }
}

// WithLayout sets how the board layout is read from hug.toml, so sync
// refuses to rebase across a layout move (w40cmk check 9).
func WithLayout(layout func(text string) (int, error)) Option {
	return func(r *Repository) { r.Layout = layout }
}

// LocalOnly makes Upgrade rename the branch and move its checkout here only:
// no push, and no upstream set, so the remote's refs stay as they were and a
// plain git push from the checkout publishes nothing (34r1ft: a repository
// that keeps its project memories local).
func LocalOnly(local bool) Option {
	return func(r *Repository) { r.localOnly = local }
}

// Repository is a branch worktree. Dir is absolute. Remote is empty in local-only mode.
// Root is the checkout Open was called from. In a linked worktree (git
// worktree add) Dir is the branch's one checkout, in the main worktree.
type Repository struct {
	Root, Dir, Branch, Remote string
	Common                    string // absolute common git dir, set by Open
	Identity                  Identity
	// Trailers end every commit message this handle makes, e.g.
	// "Model: claude-opus-5-5" (t709he).
	Trailers []string
	// Layout reads the board layout from hug.toml's text ("" when the
	// ref has none). When set, a rebase of local commits onto a remote
	// whose layout differs is refused (w40cmk check 9): the two sides
	// name task files differently and git would merge them wrong.
	Layout func(text string) (int, error)
	// Resolver is the board's same per-file resolver used by layout
	// catch-up. Nil keeps Git's original behavior for other data branches.
	Resolver *Translator
	// OnResolved reports retained competing values only after the whole
	// private replay has been installed successfully.
	OnResolved func(Replayed)
	// OnRepaired reports, in one line, an interrupted rebase hug itself
	// started that a later write ended (fcf4fg).
	OnRepaired func(string)
	// localOnly: Upgrade changes nothing on the remote (LocalOnly).
	localOnly bool
	// noMaintenance: every git this handle runs starts no auto
	// maintenance (9w3vzy). Set on a copy while hug owns a private
	// worktree (a replay), never on the caller's handle.
	noMaintenance bool
	// asked keeps what git said about a fact that cannot change while the
	// command that opened this handle runs (bzyt7r); nil asks every time.
	asked *askedFacts
}

// LayoutError is a sync stopped because this clone's unpushed commits and
// the remote are on different board layouts. Nothing was rebased or lost.
type LayoutError struct {
	Local, Remote, Unpushed int
	// Base is the layout where the two sides parted, when both moved
	// from it on their own (two clones each ran hug upgrade); else 0.
	Base int
	Fix  string
}

func (e *LayoutError) Error() string {
	if e.Base != 0 {
		return fmt.Sprintf("sync stopped: this clone and the remote each moved the board from layout %d to %d on their own, and this clone's %d unpushed commits include its own move; nothing was rebased, local commits are kept\nfix: %s", e.Base, e.Local, e.Unpushed, e.Fix)
	}
	return fmt.Sprintf("sync stopped: the remote board is layout %d, this clone's %d unpushed commits are layout %d; nothing was rebased, local commits are kept\nfix: %s", e.Remote, e.Unpushed, e.Local, e.Fix)
}

// layoutAt is the board layout at ref, from its hug.toml.
func (r *Repository) layoutAt(ref string) (int, error) {
	text, e := r.git("cat-file", "-p", ref+":hug.toml")
	if e != nil {
		// No hug.toml at ref: the base layout, as on disk.
		// An object read failure is not proof that the file is missing.
		if entries, ve := r.git("ls-tree", ref, "--", "hug.toml"); ve == nil && entries == "" {
			text, e = "", nil
		}
	}
	if e != nil {
		return 0, e
	}
	return r.Layout(text)
}

// sameLayout refuses to rebase this clone's unpushed commits onto a remote
// on another layout (w40cmk check 9). A clone with nothing unpushed is
// fast-forwarded as always: that is how every reader gets the move. The
// check costs a merge-base and two cat-files, only when commits would be
// rebased.
func (r *Repository) sameLayout() error {
	if r.Layout == nil {
		return nil
	}
	// HEAD already in the remote (fast-forward), or the remote already in
	// HEAD (nothing to rebase onto): no history from the other side mixes.
	if _, e := r.git("merge-base", "--is-ancestor", "HEAD", r.remoteRef()); e == nil {
		return nil
	}
	if _, e := r.git("merge-base", "--is-ancestor", r.remoteRef(), "HEAD"); e == nil {
		return nil
	}
	local, e := r.layoutAt("HEAD")
	if e != nil {
		return e
	}
	remote, e := r.layoutAt(r.remoteRef())
	if e != nil {
		return e
	}
	then := 0
	if local == remote {
		// Both moved, each on its own (two clones ran hug upgrade): the
		// local commits from before the move still rename files the
		// remote moved, so the rebase would replay them wrong too.
		base, e := r.git("merge-base", "HEAD", r.remoteRef())
		if e != nil {
			return e
		}
		if then, e = r.layoutAt(base); e != nil || then == local {
			return e
		}
	}
	return &LayoutError{Local: local, Remote: remote, Base: then, Unpushed: r.Unpushed(), Fix: "hug upgrade"}
}

// Error includes a copyable repair command and the original Git diagnostic.
type Error struct {
	Op, Detail, Fix string
	Cause           error
}

func (e *Error) Error() string { return e.Op + ": " + e.Detail + "\nfix: " + e.Fix }
func (e *Error) Unwrap() error { return e.Cause }

// ConflictError reports files that conflicted. The rebase has been aborted.
type ConflictError struct {
	Files []string
	Fix   string
}

func (e *ConflictError) Error() string {
	return "sync conflicts: " + strings.Join(e.Files, ", ") + " (rebase aborted)\nfix: " + e.Fix
}

// ErrRaced means another clone won the push. Dir has been reset to RemoteHead,
// so the caller can read the winner's files before reporting its assignee.
type ErrRaced struct{ RemoteHead, Dir, Fix string }

func (e *ErrRaced) Error() string {
	return "update lost push race; remote state restored at " + e.RemoteHead + "\nfix: " + e.Fix
}
func quote(s string) string { return shellquote.Quote(shellquote.Current(), s) }

// join is the fix line that runs each command only when the one before it
// succeeded, in the shell it is pasted into (ycsy7f).
func join(cmds ...string) string             { return shellquote.Join(shellquote.Current(), cmds...) }
func (r *Repository) fix(args string) string { return "git -C " + quote(r.Dir) + " " + args }
func (r *Repository) runAt(dir string, args ...string) (string, error) {
	// The data branch is not code: the host project's hooks (core.hooksPath is
	// shared by every worktree) check files that do not exist here and refused
	// huginn's commits in seid-lang, 2026-11-09. Never run them on this branch.
	if dir == r.Dir && len(args) > 0 && (args[0] == "commit" || args[0] == "rebase" || args[0] == "merge") {
		args = append([]string{"-c", "core.hooksPath=" + os.DevNull}, args...)
	}
	// A commit or fetch starts `git maintenance run --auto --detach`, a
	// daemon that outlives this call. During a replay it would start in
	// the private worktree hug removes on return and run `git worktree
	// prune` while hug adds or removes that worktree (9w3vzy).
	if r.noMaintenance {
		args = append([]string{"-c", "maintenance.auto=false"}, args...)
	}
	net := isNet(args)
	full := args
	if net {
		full = netArgs(args)
	}
	ctx, cancel := context.WithCancel(context.Background())
	if net {
		ctx, cancel = context.WithTimeout(ctx, NetTimeout)
	}
	defer cancel()
	c := exec.CommandContext(ctx, gitbin.Path(), append([]string{"-C", dir}, full...)...)
	// After a deadline kill, stop waiting on git after 2 s (its output goes
	// to files, so nothing else holds this call open: see output).
	c.WaitDelay = 2 * time.Second
	c.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_EDITOR=true", "GIT_MERGE_AUTOEDIT=no")
	if net {
		c.Env = r.netEnv(dir, c.Env)
	}
	if r.Identity.Name != "" {
		c.Env = append(c.Env, "GIT_AUTHOR_NAME="+r.Identity.Name, "GIT_COMMITTER_NAME="+r.Identity.Name)
	}
	if r.Identity.Email != "" {
		c.Env = append(c.Env, "GIT_AUTHOR_EMAIL="+r.Identity.Email, "GIT_COMMITTER_EMAIL="+r.Identity.Email)
	}
	b, stderr, err := output(c)
	if err != nil {
		quoted := make([]string, len(args))
		for i, a := range args {
			quoted[i] = quote(a)
		}
		detail := strings.TrimSpace(string(b) + string(stderr) + " " + err.Error())
		fix := "git -C " + quote(dir) + " " + strings.Join(quoted, " ")
		if net && errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return string(b), &Error{Op: strings.Join(args, " "), Detail: netTimeout(args), Fix: fix, Cause: ErrNetTimeout}
		}
		// A git process killed by a signal or an exception answered nothing:
		// its output says nothing about the board, so say it died and retry
		// it (3z65k1). On 2026-11-17 these were go1.26.4 -race test binaries
		// whose forked child died before it exec'd git (golang/go#79804,
		// fixed in go1.26.5); an out-of-memory kill or a git crash looks the
		// same. A git that dies while writing the index leaves index.lock, and
		// every later write fails on it: name the lock and remove it in the fix.
		if Crashed(err) {
			detail = "the git process died before it finished (" + detail + "): this is no answer about the board; run it again"
			if gd, _, x := gitDir(dir); x == nil {
				lock := filepath.Join(gd, "index.lock")
				if _, x = os.Stat(lock); x == nil {
					detail += "; it left " + lock + ", which blocks every later write: remove it once no other git is running in " + dir
					fix = join(shellquote.Remove(shellquote.Current(), quote(lock), false), fix)
				}
			}
			return string(b), &Error{Op: strings.Join(args, " "), Detail: detail, Fix: fix, Cause: err}
		}
		// An unreachable remote (offline, DNS, a moved path) is not a key
		// problem, though ssh ends both with "Could not read from remote
		// repository": say which (0hkaa5).
		unreachable := false
		for _, s := range []string{"Could not resolve hostname", "Could not resolve host", "connect to host", "Connection refused", "Network is unreachable", "Operation timed out", "Connection timed out", "does not appear to be a git repository", "Failed to connect to"} {
			unreachable = unreachable || strings.Contains(detail, s)
		}
		if net && unreachable {
			return string(b), &Error{Op: strings.Join(args, " "), Detail: "the remote is unreachable: " + detail, Fix: fix, Cause: err}
		}
		// A remote that refuses the key is not fixed by re-running the same
		// command. Apps (Claude, ChatGPT) start MCP servers without the
		// user's SSH agent, so say so (2026-11-16, Claude app report).
		if strings.Contains(detail, "Permission denied (publickey)") || strings.Contains(detail, "Could not read from remote repository") || strings.Contains(detail, "Host key verification failed") {
			detail = "the remote refused this process's SSH credentials (no SSH agent or key here; apps such as Claude Desktop start MCP servers without your agent): " + detail
			fix = "run this command in a terminal where 'ssh -T git@github.com' works, or give the app SSH_AUTH_SOCK / GIT_SSH_COMMAND; reading tasks (ls, show, next) works without the remote"
		}
		// A fresh machine or container without a git identity: re-running
		// the commit cannot help; setting the identity does (2026-11-16,
		// found running the linux release in a clean container).
		if strings.Contains(detail, "Author identity unknown") || strings.Contains(detail, "unable to auto-detect email address") {
			detail = "git has no author identity here, so task changes cannot be committed"
			fix = join(`git config --global user.name "Your Name"`, `git config --global user.email "you@example.com"`)
		}
		return string(b), &Error{Op: strings.Join(args, " "), Detail: detail, Fix: fix, Cause: err}
	}
	return strings.TrimSuffix(string(b), "\n"), nil
}
func (r *Repository) git(args ...string) (string, error) { return r.runAt(r.Dir, args...) }

// worktree is one entry of git worktree list --porcelain.
type worktree struct {
	Path, Branch   string // Branch is a full ref, empty when detached
	Bare, Prunable bool
}

func (r *Repository) worktrees(at string) ([]worktree, error) {
	out, err := r.runAt(at, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return nil, err
	}
	var list []worktree
	for _, field := range strings.Split(out, "\x00") {
		key, value, _ := strings.Cut(field, " ")
		switch {
		case key == "worktree":
			list = append(list, worktree{Path: filepath.Clean(value)})
		case len(list) == 0:
		case key == "branch":
			list[len(list)-1].Branch = value
		case key == "bare":
			list[len(list)-1].Bare = true
		case key == "prunable":
			list[len(list)-1].Prunable = true
		}
	}
	return list, nil
}

// checkout returns the worktree that has branch checked out, if any.
func checkout(list []worktree, branch string) (worktree, bool) {
	for _, w := range list {
		if w.Branch == "refs/heads/"+branch {
			return w, true
		}
	}
	return worktree{}, false
}

// mainRoot is the main worktree (git lists it first). A bare repository has
// none, so the checkout itself is used.
func mainRoot(list []worktree, root string) string {
	if len(list) > 0 && !list[0].Bare && list[0].Path != "" {
		return list[0].Path
	}
	return root
}

// MainRoot returns the root of the main worktree of the repository that
// contains dir. From a linked worktree (git worktree add) that is the
// original checkout, not the linked one: branch checkouts made by Open live
// there, so every worktree shares them.
func MainRoot(dir string) (string, error) {
	l, err := Locate(dir)
	if err != nil {
		return "", err
	}
	return l.Main, nil
}

// Open opens or initializes the worktree. repoRoot may be any directory inside
// the host checkout, including a linked checkout. dir is relative to the main
// worktree's root: a branch has one checkout, shared by every linked worktree
// (065wwn), and a branch already checked out somewhere is used where it is.
// Callers do their file I/O under Repository.Dir.
func Open(repoRoot, branch, dir string, options ...Option) (*Repository, error) {
	return Init(repoRoot, branch, dir, options...)
}
func Init(repoRoot, branch, dir string, options ...Option) (*Repository, error) {
	loc, err := Locate(repoRoot)
	if err != nil {
		return nil, err
	}
	return loc.Open(branch, dir, options...)
}

// Location is what Open needs to know about the repository around a
// directory, found with two git processes (44w1ev: Open spawned eight, at
// ~15 ms each, before a command read a task). A caller that opens a branch
// and also asks about the repository (the main worktree, the common git
// dir) locates once and reuses it.
type Location struct {
	Root   string // top level of the worktree the directory is in
	Common string // absolute common git dir, shared by every worktree
	Main   string // top level of the main worktree (Root in a bare repo)
	list   []worktree
}

// Locate finds the Location of dir. Outside a git repository it fails.
func Locate(dir string) (*Location, error) { return LocateContext(context.Background(), dir) }

// paths keeps, for one command, where git says each folder's checkout and
// common git dir are: they cannot change while a command runs (bzyt7r). The
// worktree list can (a command adds the board's checkout), so it is read again.
type commandPaths struct {
	mu sync.Mutex
	m  map[string]string
}

type pathsKey struct{}

// WithPaths marks ctx as one command's: LocateContext under it asks git for
// a folder's top level and common dir once. Never put it on a context that
// outlives a command.
func WithPaths(ctx context.Context) context.Context {
	if ctx.Value(pathsKey{}) != nil {
		return ctx
	}
	return context.WithValue(ctx, pathsKey{}, &commandPaths{m: map[string]string{}})
}

// LocateContext is Locate, asking git for the top level and common dir once
// for each folder under a context from WithPaths.
func LocateContext(ctx context.Context, dir string) (*Location, error) {
	r := &Repository{Dir: dir}
	var out string
	var err error
	if p, ok := ctx.Value(pathsKey{}).(*commandPaths); ok {
		p.mu.Lock()
		defer p.mu.Unlock()
		if v, hit := p.m[dir]; hit {
			out = v
		} else if out, err = r.runAt(dir, "rev-parse", "--path-format=absolute", "--show-toplevel", "--git-common-dir"); err == nil {
			p.m[dir] = out
		}
	} else {
		out, err = r.runAt(dir, "rev-parse", "--path-format=absolute", "--show-toplevel", "--git-common-dir")
	}
	if err != nil {
		// --path-format needs Git 2.31; say what to upgrade rather than
		// echoing an unknown-option error.
		if e := r.checkVersion(dir); e != nil {
			return nil, e
		}
		return nil, err
	}
	root, common, ok := strings.Cut(out, "\n")
	if !ok {
		return nil, &Error{Op: "rev-parse", Detail: "unexpected output " + strconv.Quote(out), Fix: "git -C " + quote(dir) + " rev-parse --path-format=absolute --show-toplevel --git-common-dir"}
	}
	l := &Location{Root: root, Common: strings.TrimSpace(common)}
	if list, ok := fastWorktrees(l.Common); ok {
		l.list = list
	} else if l.list, err = r.worktrees(root); err != nil {
		return nil, err
	}
	l.Main = mainRoot(l.list, filepath.Clean(root))
	return l, nil
}

// Open opens or initializes branch's worktree at dir (relative to the main
// worktree) in the located repository; see the package-level Open.
func (l *Location) Open(branch, dir string, options ...Option) (*Repository, error) {
	r := &Repository{Dir: l.Root, asked: &askedFacts{}}
	for _, o := range options {
		o(r)
	}
	root, common, list, host := l.Root, l.Common, l.list, l.Main
	r.Root, r.Common = root, common
	var err error
	clean := filepath.Clean(dir)
	if filepath.IsAbs(clean) || clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return nil, &Error{Op: "init", Detail: "worktree directory must be inside checkout", Fix: "Choose a relative directory such as .notes"}
	}
	for _, part := range strings.Split(filepath.ToSlash(clean), "/") {
		if strings.EqualFold(part, ".git") || strings.ContainsAny(part, "\r\n") {
			return nil, &Error{Op: "init", Detail: "unsafe worktree directory", Fix: "git -C " + quote(root) + " worktree list"}
		}
	}
	// Reject symlink components rather than creating a worktree outside the host.
	ancestor := host
	for _, part := range strings.Split(filepath.ToSlash(clean), "/") {
		ancestor = filepath.Join(ancestor, part)
		info, e := os.Lstat(ancestor)
		if e != nil && !os.IsNotExist(e) {
			return nil, r.ioerr(e)
		}
		if e == nil && info.Mode()&os.ModeSymlink != 0 {
			return nil, &Error{Op: "init", Detail: "worktree directory traverses symlink: " + ancestor, Fix: "git -C " + quote(host) + " worktree list"}
		}
	}
	if _, ok := checkout(list, branch); !ok {
		// The branch is checked out somewhere only if git accepted its name.
		if _, err = r.runAt(root, "check-ref-format", "--branch", branch); err != nil {
			return nil, err
		}
	}
	r.Branch = branch
	r.Dir = filepath.Join(host, clean)
	if r.Remote, err = remoteOf(common); err != nil {
		if remotes, e := r.runAt(root, "remote"); e == nil {
			r.Remote = pickRemote(strings.Fields(remotes))
		} else {
			return nil, e
		}
	}
	exclude := filepath.Join(common, "info", "exclude")
	if err = os.MkdirAll(filepath.Dir(exclude), 0755); err != nil {
		return nil, r.ioerr(err)
	}
	b, err := os.ReadFile(exclude)
	if err != nil && !os.IsNotExist(err) {
		return nil, r.ioerr(err)
	}
	// The tasks folder and the drafts beside it (ayvw9p) stay out of the
	// user's commits; a clone an older hug set up gets the drafts entry here.
	escaper := strings.NewReplacer("\\", "\\\\", "*", "\\*", "?", "\\?", "[", "\\[", " ", "\\ ")
	rels := []string{filepath.ToSlash(clean)}
	if dir := path.Dir(filepath.ToSlash(clean)); dir == ".hug" {
		rels = append(rels, dir+"/drafts")
	}
	for _, rel := range rels {
		entry := "/" + escaper.Replace(rel) + "/"
		found := false
		for _, line := range strings.Split(string(b), "\n") {
			if strings.TrimSuffix(line, "\r") == entry {
				found = true
			}
		}
		if found {
			continue
		}
		f, e := os.OpenFile(exclude, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if e != nil {
			return nil, r.ioerr(e)
		}
		prefix := ""
		if len(b) > 0 && b[len(b)-1] != '\n' {
			prefix = "\n"
		}
		_, e = f.WriteString(prefix + entry + "\n")
		ce := f.Close()
		if e != nil {
			return nil, r.ioerr(e)
		}
		if ce != nil {
			return nil, r.ioerr(ce)
		}
		b = append(b, []byte(prefix+entry+"\n")...)
	}
	// One checkout per branch: a linked worktree uses the one that exists,
	// wherever it is (2026-11-16, 065wwn: a second worktree add failed with
	// "already used by worktree" and its fix repeated the same command).
	if w, ok := checkout(list, branch); ok {
		return r.reuse(w, host)
	}
	if _, e := os.Stat(filepath.Join(r.Dir, ".git")); e == nil {
		actual, e := r.git("symbolic-ref", "--short", "HEAD")
		if e != nil && !r.rebasing(branch) {
			// A hug rebase (a background pass) may have ended between
			// symbolic-ref and that check: git puts HEAD back before it
			// removes rebase-merge (8d9nne, CI 47851686041). Wait for hug's
			// rebase lock to be free, then look at HEAD again.
			r.afterHugRebase()
			actual, e = r.git("symbolic-ref", "--short", "HEAD")
		}
		if e != nil && r.rebasing(branch) {
			// A rebase (a background pass integrating) detaches HEAD for its
			// length, so git lists no branch here: the checkout is still
			// the branch's (ybbfsa, CI 44316906824: a pass opening the
			// board mid-rebase was told to move it away).
			return r, nil
		}
		if e != nil {
			// Git does not list this folder as a worktree (it was pruned or
			// copied): repeating the command cannot help. Keep the folder,
			// with any edits, and check the branch out afresh.
			stale := r.Dir + ".stale"
			return nil, &Error{Op: "open", Detail: r.Dir + " is not a working checkout of " + branch + " (git no longer knows it as a worktree)",
				Fix: join(shellquote.Move(shellquote.Current(), quote(r.Dir), quote(stale)), "git -C "+quote(host)+" worktree prune", "git -C "+quote(host)+" worktree add "+quote(r.Dir)+" "+quote(branch)), Cause: e}
		}
		if actual != branch {
			return nil, &Error{Op: "open", Detail: "existing worktree uses branch " + actual, Fix: r.fix("switch " + quote(branch))}
		}
		return r, nil
	}
	if e := r.checkVersion(root); e != nil {
		return nil, e
	}
	exists := false
	if _, e := r.runAt(root, "show-ref", "--verify", "--quiet", "refs/heads/"+branch); e == nil {
		exists = true
	}
	remoteExists := false
	if r.Remote != "" {
		out, e := r.runAt(root, "ls-remote", "--heads", r.Remote, "refs/heads/"+branch)
		if e != nil {
			return nil, e
		}
		remoteExists = out != ""
		if remoteExists {
			if _, e = r.runAt(root, "fetch", r.Remote, "+refs/heads/"+branch+":refs/remotes/"+r.Remote+"/"+branch); e != nil {
				return nil, e
			}
		}
	}
	if exists {
		_, err = r.runAt(root, "worktree", "add", r.Dir, branch)
	} else if remoteExists {
		_, err = r.runAt(root, "worktree", "add", "-b", branch, r.Dir, "refs/remotes/"+r.Remote+"/"+branch)
	} else {
		_, err = r.runAt(root, "worktree", "add", "--orphan", "-b", branch, r.Dir)
	}
	if err != nil {
		// Another process may have checked the branch out meanwhile.
		if again, e := r.worktrees(root); e == nil {
			if w, ok := checkout(again, branch); ok {
				return r.reuse(w, host)
			}
		}
		return nil, err
	}
	return r, nil
}

// checkVersion fails unless git is at least 2.42 (worktree add --orphan).
func (r *Repository) checkVersion(dir string) error {
	version, err := r.runAt(dir, "--version")
	if err != nil {
		return err
	}
	var major, minor int
	fmt.Sscanf(version, "git version %d.%d", &major, &minor)
	if major < 2 || major == 2 && minor < 42 {
		fix := "sudo apt-get update && sudo apt-get install git && git --version"
		if runtime.GOOS == "darwin" {
			fix = "brew install git && git --version"
		}
		if runtime.GOOS == "windows" {
			fix = "winget upgrade --id Git.Git --exact"
		}
		return &Error{Op: "init", Detail: "Git >= 2.42 required for worktree add --orphan; found " + version, Fix: fix}
	}
	return nil
}

// pickRemote is origin when there is one, else the first remote, as
// git remote lists them.
func pickRemote(names []string) string {
	out := ""
	for _, v := range names {
		if out == "" || v == "origin" {
			out = v
		}
		if v == "origin" {
			break
		}
	}
	return out
}

// remoteOf answers git remote's choice from the repository's config file
// without spawning git: origin, when the file defines it, wins whatever else
// the global or system config adds. Anything else (no origin, an include,
// per-worktree config, no file) fails, and the caller asks git.
func remoteOf(common string) (string, error) {
	b, err := os.ReadFile(filepath.Join(common, "config"))
	if err != nil {
		return "", err
	}
	origin := false
	for _, line := range strings.Split(string(b), "\n") {
		low := strings.ToLower(strings.TrimSpace(line))
		if strings.HasPrefix(low, "[include") || strings.HasPrefix(low, "worktreeconfig") {
			return "", fmt.Errorf("config reads other files")
		}
		if strings.TrimSpace(line) == `[remote "origin"]` {
			origin = true
		}
	}
	if !origin {
		return "", fmt.Errorf("no origin in %s", filepath.Join(common, "config"))
	}
	return "origin", nil
}

// rebasing reports a rebase in progress in r.Dir of branch: git keeps the
// branch it rebases in rebase-merge/head-name (or rebase-apply/head-name).
func (r *Repository) rebasing(branch string) bool {
	gitdir, _, e := gitDir(r.Dir)
	if e != nil {
		return false
	}
	for _, d := range []string{"rebase-merge", "rebase-apply"} {
		if b, e := os.ReadFile(filepath.Join(gitdir, d, "head-name")); e == nil && strings.TrimSpace(string(b)) == "refs/heads/"+branch {
			return true
		}
	}
	return false
}

// reuse points r at the branch's existing checkout w; r.Dir is where this
// repository keeps it.
func (r *Repository) reuse(w worktree, host string) (*Repository, error) {
	want := r.Dir
	if w.Prunable {
		return nil, &Error{Op: "open", Detail: "branch " + r.Branch + " is registered as checked out at " + w.Path + " but that folder is gone",
			Fix: "git -C " + quote(host) + " worktree prune"}
	}
	r.Dir = w.Path
	if e := r.owned(want); e != nil {
		return nil, e
	}
	return r, nil
}

// owned refuses a board checkout that belongs to another repository
// (ygay9c): a copied or moved repo keeps .git/worktrees/NAME/gitdir naming
// the original's checkout, so hug in the copy would read and commit the
// original's board (wyvern 2026-11-18: 37 notes landed there). The
// checkout's .git file must name a gitdir inside this repository's common
// dir. One file read, no git process. A .git that is no gitdir file is left
// to git. want is where this repository keeps the board; git worktree
// repair there points both links back at this repository.
func (r *Repository) owned(want string) error {
	b, e := os.ReadFile(filepath.Join(r.Dir, ".git"))
	if e != nil {
		return nil
	}
	gitdir, ok := strings.CutPrefix(strings.TrimSpace(string(b)), "gitdir:")
	if !ok {
		return nil
	}
	gitdir = strings.TrimSpace(gitdir)
	if !filepath.IsAbs(gitdir) {
		gitdir = filepath.Join(r.Dir, gitdir)
	}
	if within(gitdir, r.Common) {
		return nil
	}
	return &Error{Op: "open", Detail: "the board checkout " + r.Dir + " belongs to another repository: its .git names " + gitdir + ", outside this repository's " + r.Common + " (a copied or moved repo keeps the original's link); hug writes nothing to it",
		Fix: "git -C " + quote(r.Root) + " worktree repair " + quote(want)}
}

// within says whether p is dir or inside it, symlinks resolved (macOS
// /var is /private/var).
func within(p, dir string) bool {
	real := func(s string) string {
		if x, e := filepath.EvalSymlinks(s); e == nil {
			return x
		}
		return filepath.Clean(s)
	}
	rel, e := filepath.Rel(real(dir), real(p))
	return e == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}
func (r *Repository) ioerr(e error) error {
	return &Error{Op: "filesystem", Detail: e.Error(), Fix: r.fix("status"), Cause: e}
}

// Head returns an empty string for an unborn branch. It reads the files
// when it can (refs.go): one git process less per command (0sbvnq).
func (r *Repository) Head() (string, error) {
	if h, ok := fastHead(r.Dir); ok {
		return h, nil
	}
	h, e := r.git("rev-parse", "--verify", "HEAD")
	if e != nil {
		// Unborn (HEAD names a branch that has no commit yet) is an empty
		// head. A check that crashed is reported as itself (xv39b9): its
		// rev-parse error, "Needed a single revision", would hide it.
		_, x := r.git("symbolic-ref", "HEAD")
		if x == nil {
			_, x = r.git("show-ref", "--verify", "--quiet", "refs/heads/"+r.Branch)
			if exitCode(x) == 1 {
				return "", nil
			}
		}
		if Crashed(x) {
			return "", x
		}
	}
	return h, e
}

// Change uses Git status letters (A/M/D/R...), including rename similarity.
type Change struct{ Status, OldPath, Path string }

func (r *Repository) DiffNameStatus(old, new string) ([]Change, error) {
	if old == "" && new == "" {
		return nil, nil
	}
	// A commit stands for its tree in ls-tree and diff: no rev-parse first
	// (two git processes per command after a commit, ~45 ms each on
	// Windows: 0sbvnq). "--end-of-options" keeps an id from reading as an
	// option, as rev-parse --verify did.
	newTree := new + "^{tree}"
	if old == "" {
		out, e := r.git("ls-tree", "-r", "--name-only", "-z", "--end-of-options", newTree)
		if e != nil {
			return nil, e
		}
		var changes []Change
		for _, path := range strings.Split(strings.TrimSuffix(out, "\x00"), "\x00") {
			if path != "" {
				changes = append(changes, Change{Status: "A", Path: path})
			}
		}
		return changes, nil
	}
	args := []string{"diff", "--name-status", "-z", "--find-renames", "--end-of-options", old + "^{tree}", newTree, "--"}
	out, e := r.git(args...)
	if e != nil {
		return nil, e
	}
	parts := strings.Split(strings.TrimSuffix(out, "\x00"), "\x00")
	var result []Change
	for i := 0; i+1 < len(parts); {
		c := Change{Status: parts[i], Path: parts[i+1]}
		i += 2
		if strings.HasPrefix(c.Status, "R") || strings.HasPrefix(c.Status, "C") {
			if i >= len(parts) {
				return nil, &Error{Op: "diff", Detail: "invalid rename output", Fix: r.fix("status")}
			}
			c.OldPath = c.Path
			c.Path = parts[i]
			i++
		}
		result = append(result, c)
	}
	return result, nil
}

// Commit stages only paths in this worktree. Empty paths means all changes.
// Existing staged changes are refused so an explicit paths list cannot leak them.
func (r *Repository) Commit(paths []string, message string) error {
	if e := r.checkIdle(); e != nil {
		return e
	}
	// Changes staged before this commit are refused when paths names what
	// to commit, so the list cannot leak them. Without paths everything is
	// committed anyway, staged or not: no diff --cached first (0sbvnq, one
	// git process less per hug write, ~30 ms on Windows).
	explicit := len(paths) > 0
	if explicit {
		staged, e := r.git("diff", "--cached", "--name-only")
		if e != nil {
			return e
		}
		if staged != "" {
			return &Error{Op: "commit", Detail: "index already contains staged changes", Fix: r.fix("restore --staged .")}
		}
	}
	for _, p := range paths {
		c := filepath.Clean(p)
		if filepath.IsAbs(p) || c == ".." || strings.HasPrefix(c, ".."+string(filepath.Separator)) {
			return &Error{Op: "commit", Detail: "path escapes worktree: " + p, Fix: r.fix("status")}
		}
	}
	if len(paths) == 0 {
		paths = []string{"."}
	}
	// --verbose names each path the add staged. With paths the index
	// matched HEAD before it (refused above), so no output is nothing to
	// commit. Without paths a change staged earlier (a command stopped
	// between add and commit) prints nothing here: only then is the index
	// asked, so the common write is add and commit, two processes.
	args := append([]string{"--literal-pathspecs", "add", "--verbose", "--all", "--"}, paths...)
	added, e := r.git(args...)
	if e != nil {
		return e
	}
	if strings.TrimSpace(added) == "" {
		if explicit {
			return nil
		}
		if staged, e := r.git("diff", "--cached", "--name-only"); e != nil || staged == "" {
			return e
		}
	}
	_, e = r.git("commit", "-m", r.withTrailers(message))
	return e
}

// withTrailers ends message with r.Trailers as git trailers.
func (r *Repository) withTrailers(message string) string {
	if len(r.Trailers) == 0 {
		return message
	}
	return strings.TrimRight(message, "\n") + "\n\n" + strings.Join(r.Trailers, "\n")
}
func (r *Repository) remoteRef() string { return "refs/remotes/" + r.Remote + "/" + r.Branch }
func (r *Repository) fetch() (bool, error) {
	out, e := r.git("ls-remote", "--heads", r.Remote, "refs/heads/"+r.Branch)
	if e != nil {
		return false, e
	}
	if out == "" {
		return false, nil
	}
	_, e = r.git("fetch", r.Remote, "+refs/heads/"+r.Branch+":"+r.remoteRef())
	return true, e
}
func (r *Repository) pull() error {
	exists, e := r.fetch()
	if e != nil || !exists {
		return e
	}
	return r.integrate()
}

// integrate integrates local commits onto the fetched remote branch, without
// the network. Task boards use their semantic resolver for divergence. Other
// branches keep Git's rebase, aborting conflicts with local commits intact.
func (r *Repository) integrate() error {
	head, e := r.Head()
	if e != nil {
		return e
	}
	if head == "" {
		_, e = r.git("reset", "--hard", r.remoteRef())
		return e
	}
	if e = r.sameLayout(); e != nil {
		return e
	}
	if handled, err := r.resolveDiverged(); handled {
		return err
	}
	// Marked as hug's, so a write after this process dies mid-rebase ends
	// it instead of stopping every write (fcf4fg).
	end, e := r.startRebase(head)
	if e != nil {
		return e
	}
	if BeforeRebase != nil {
		BeforeRebase(r.Dir)
	}
	if _, e = r.git("rebase", r.remoteRef()); e != nil {
		out, _ := r.git("diff", "--name-only", "--diff-filter=U", "-z")
		files := strings.Split(strings.TrimSuffix(out, "\x00"), "\x00")
		if _, abort := r.git("rebase", "--abort"); abort != nil {
			// Left for the next write, which ends it (fcf4fg).
			end(true)
			return abort
		}
		end(false)
		if out != "" {
			return &ConflictError{Files: files, Fix: r.fix("rebase " + r.remoteRef())}
		}
		return e
	}
	end(false)
	return nil
}
func (r *Repository) push() error {
	h, e := r.Head()
	if e != nil || h == "" {
		return e
	}
	_, e = r.git("push", r.Remote, "HEAD:refs/heads/"+r.Branch)
	return e
}

// Sync commits local edits then rebases and pushes only this branch.
func (r *Repository) Sync() error {
	if e := r.Commit(nil, "Sync "+r.Branch); e != nil {
		return e
	}
	if r.Remote == "" {
		return nil
	}
	if e := r.pull(); e != nil {
		return e
	}
	return r.push()
}

// Update implements push-as-lock. It requires a clean worktree so race recovery
// never discards unrelated edits. fn may read/write Dir but must not run Git.
// On callback failure its edits are preserved, without committing or pushing.
func (r *Repository) Update(fn func(*Repository) error) error {
	return r.UpdateMessage("Update "+r.Branch, fn)
}

// UpdateMessage is Update with the commit message to use.
func (r *Repository) UpdateMessage(message string, fn func(*Repository) error) error {
	if e := r.checkIdle(); e != nil {
		return e
	}
	status, e := r.git("status", "--porcelain")
	if e != nil {
		return e
	}
	if status != "" {
		return &Error{Op: "update", Detail: "worktree has uncommitted changes", Fix: join(r.fix("add --all"), r.fix("commit -m "+quote("Save local changes")))}
	}
	if r.Remote != "" {
		if e = r.pull(); e != nil {
			return e
		}
	}
	if e = fn(r); e != nil {
		return e
	}
	if e = r.Commit(nil, message); e != nil {
		return e
	}
	if r.Remote == "" {
		return nil
	}
	if e = r.push(); e == nil {
		return nil
	}
	pushErr := e
	exists, e := r.fetch()
	if e != nil {
		return e
	}
	if !exists {
		return pushErr
	}
	// Distinguish a real non-fast-forward from authentication/hooks/network errors.
	if _, e = r.git("merge-base", "--is-ancestor", r.remoteRef(), "HEAD"); exitCode(e) != 1 {
		return pushErr
	}
	if _, e = r.git("reset", "--hard", r.remoteRef()); e != nil {
		return e
	}
	h, e := r.Head()
	if e != nil {
		return e
	}
	return &ErrRaced{RemoteHead: h, Dir: r.Dir, Fix: r.fix("show HEAD")}
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	var e *exec.ExitError
	if errors.As(err, &e) {
		return e.ExitCode()
	}
	return -1
}

// Never adopt or abort an operation started by a human or another process.
func (r *Repository) checkIdle() error {
	// The git directory from the .git file, as Background reads it: one git
	// process less per write (0sbvnq). git answers when the file is unusual.
	dir, _, e := gitDir(r.Dir)
	if e != nil {
		if dir, e = r.git("rev-parse", "--absolute-git-dir"); e != nil {
			return e
		}
	}
	for _, item := range []struct{ path, abort string }{{"rebase-merge", "rebase --abort"}, {"rebase-apply", "rebase --abort"}, {"MERGE_HEAD", "merge --abort"}, {"CHERRY_PICK_HEAD", "cherry-pick --abort"}, {"REVERT_HEAD", "revert --abort"}} {
		if _, e := os.Stat(filepath.Join(dir, item.path)); e == nil {
			return &Error{Op: "worktree busy", Detail: "existing Git operation: " + item.path, Fix: r.fix(item.abort)}
		} else if !os.IsNotExist(e) {
			return r.ioerr(e)
		}
	}
	return nil
}

// Moved reports how Upgrade changed a checkout.
type Moved struct {
	FromBranch, ToBranch, FromDir, ToDir string
	LocalBranch, Worktree, RemoteBranch  bool // what was renamed or moved
	// RemoteKept: the remote has the old branch and LocalOnly left it there.
	RemoteKept bool
}

// Upgrade moves a tool's branch and worktree to a new name and directory
// without changing history: git branch -m, then git worktree move. When a
// remote has the old branch and not the new one, the new name is pushed and
// the old remote branch is deleted (other checkouts upgrade themselves; their
// old local branch is found from the old remote-tracking ref). Running it
// again does nothing. It refuses while either worktree has uncommitted edits.
func Upgrade(repoRoot, fromBranch, fromDir, toBranch, toDir string, options ...Option) (m Moved, err error) {
	m = Moved{FromBranch: fromBranch, ToBranch: toBranch, FromDir: fromDir, ToDir: toDir}
	r := &Repository{Dir: repoRoot}
	for _, o := range options {
		o(r)
	}
	root, err := r.runAt(repoRoot, "rev-parse", "--show-toplevel")
	if err != nil {
		return m, err
	}
	// The checkouts belong to the main worktree, also when run from a linked one.
	list, err := r.worktrees(root)
	if err != nil {
		return m, err
	}
	root = mainRoot(list, filepath.Clean(root))
	r.Root, r.Dir = root, root
	r.Common, err = r.runAt(root, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return m, err
	}
	has := func(ref string) bool { _, e := r.runAt(root, "show-ref", "--verify", "--quiet", ref); return e == nil }
	oldPath, newPath := filepath.Join(root, fromDir), filepath.Join(root, toDir)
	oldBranch, newBranch := has("refs/heads/"+fromBranch), has("refs/heads/"+toBranch)
	if oldBranch && newBranch {
		return m, &Error{Op: "upgrade", Detail: "both branches " + fromBranch + " and " + toBranch + " exist", Fix: "git -C " + quote(root) + " log --oneline -3 " + fromBranch + " " + toBranch}
	}
	// An unborn fromBranch (no commit, so no ref for branch -m) is renamed
	// in its checkout's HEAD instead, at fromDir or where an older hug moved
	// it (yffd5b). Unborn refuses what an empty checkout must not become.
	unbornAt, _, err := Unborn(root, fromBranch, fromDir, toBranch, toDir)
	if err != nil {
		return m, err
	}
	_, oldGitErr := os.Lstat(filepath.Join(oldPath, ".git"))
	oldCheckout := oldGitErr == nil
	if oldGitErr != nil && !os.IsNotExist(oldGitErr) {
		return m, r.ioerr(oldGitErr)
	}
	if oldCheckout {
		if _, e := os.Lstat(newPath); e == nil {
			return m, &Error{Op: "upgrade", Detail: toDir + " already exists", Fix: "ls -la " + quote(newPath)}
		} else if !os.IsNotExist(e) {
			return m, r.ioerr(e)
		}
		r.Dir = oldPath
		ownership := r.owned(oldPath)
		r.Dir = root
		if ownership != nil {
			return m, ownership
		}
		common, e := r.runAt(oldPath, "rev-parse", "--path-format=absolute", "--git-common-dir")
		if e != nil {
			return m, e
		}
		if !within(common, r.Common) || !within(r.Common, common) {
			return m, &Error{Op: "upgrade", Detail: fromDir + " belongs to another repository; nothing changed", Fix: "git -C " + quote(root) + " worktree repair " + quote(oldPath)}
		}
		branch, e := r.runAt(oldPath, "symbolic-ref", "--short", "HEAD")
		if e != nil {
			return m, e
		}
		if branch != fromBranch && !(branch == toBranch && !oldBranch && newBranch) {
			return m, &Error{Op: "upgrade", Detail: fromDir + " has branch " + branch + ", not " + fromBranch, Fix: "git -C " + quote(root) + " worktree list"}
		}
		if st, e := r.runAt(oldPath, "status", "--porcelain"); e != nil {
			return m, e
		} else if st != "" {
			return m, &Error{Op: "upgrade", Detail: fromDir + " has uncommitted changes", Fix: join("git -C "+quote(oldPath)+" add --all", "git -C "+quote(oldPath)+" commit -m "+quote("Save before upgrade"))}
		}
	}
	// Checked out at toDir already, with nothing at fromDir: an older hug
	// moved it and left its name (yffd5b). Only the name changes: branch -m
	// rewrites the checkout's HEAD, or symbolic-ref for an unborn one.
	if w, ok := checkout(list, fromBranch); ok && !(!oldCheckout && within(w.Path, newPath) && within(newPath, w.Path)) && (!oldCheckout || !within(w.Path, oldPath) || !within(oldPath, w.Path)) {
		return m, &Error{Op: "upgrade", Detail: fromBranch + " is checked out at " + w.Path + ", not " + oldPath, Fix: "git -C " + quote(root) + " worktree list"}
	}
	// Probe before touching local refs, config or paths. A network failure
	// is not permission to leave this checkout half migrated.
	remotes, err := r.runAt(root, "remote")
	if err != nil {
		return m, err
	}
	remote, remoteOld, remoteNew := "", "", ""
	for _, rem := range strings.Fields(remotes) {
		if rem != "origin" && len(strings.Fields(remotes)) > 1 {
			continue
		}
		if !oldBranch && !oldCheckout && !has("refs/remotes/"+rem+"/"+fromBranch) {
			continue
		}
		heads, e := r.runAt(root, "ls-remote", "--heads", rem, "refs/heads/"+fromBranch, "refs/heads/"+toBranch)
		if e != nil {
			return m, e
		}
		remote = rem
		for _, line := range strings.Split(heads, "\n") {
			fields := strings.Fields(line)
			if len(fields) == 2 && fields[1] == "refs/heads/"+fromBranch {
				remoteOld = fields[0]
			}
			if len(fields) == 2 && fields[1] == "refs/heads/"+toBranch {
				remoteNew = fields[0]
			}
		}
		if unbornAt != "" && (remoteOld != "" || remoteNew != "") {
			return m, &Error{Op: "upgrade", Detail: "the remote " + rem + " has commits on " + fromBranch + " or " + toBranch + ", which the empty checkout " + unbornAt + " would show as deleted; nothing changed", Fix: join("git -C "+quote(root)+" fetch "+quote(rem), "hug upgrade")}
		}
		if remoteOld != "" && remoteNew != "" {
			return m, &Error{Op: "upgrade", Detail: "both remote branches " + fromBranch + " and " + toBranch + " exist; neither was changed", Fix: "git -C " + quote(root) + " ls-remote --heads " + quote(remote) + " " + quote(fromBranch) + " " + quote(toBranch)}
		}
		if remoteOld != "" && (oldBranch || newBranch) {
			local := toBranch
			if oldBranch {
				local = fromBranch
			}
			if _, e := r.runAt(root, "merge-base", "--is-ancestor", remoteOld, "refs/heads/"+local); e != nil {
				return m, &Error{Op: "upgrade", Detail: "the remote " + fromBranch + " has commits not proved present locally; nothing changed", Fix: join("git -C "+quote(root)+" fetch "+quote(remote), "hug upgrade"), Cause: e}
			}
		}
		if remoteOld == "" && remoteNew != "" && oldBranch {
			local, e := r.runAt(root, "rev-parse", "refs/heads/"+fromBranch)
			if e != nil {
				return m, e
			}
			if _, e := r.runAt(root, "merge-base", "--is-ancestor", remoteNew, local); e != nil {
				return m, &Error{Op: "upgrade", Detail: "remote refs/heads/" + toBranch + " is " + remoteNew + ", not the expected local " + local + " or an ancestor; refs/heads/" + fromBranch + " is absent; nothing changed or rewound", Fix: join("git -C "+quote(root)+" ls-remote --heads "+quote(remote)+" "+quote(fromBranch)+" "+quote(toBranch), "hug upgrade"), Cause: e}
			}
		}
		break
	}
	config := filepath.Join(r.Common, "config")
	configInfo, err := os.Stat(config)
	if err != nil {
		return m, r.ioerr(err)
	}
	configBefore, err := os.ReadFile(config)
	if err != nil {
		return m, r.ioerr(err)
	}
	refsBefore, err := r.runAt(root, "for-each-ref", "--format=%(refname) %(objectname)")
	if err != nil {
		return m, err
	}
	started := false
	unknownRemote, unknownExpected := false, ""
	defer func() {
		if err == nil || !started {
			return
		}
		var failed []string
		// A failed git command can itself have changed a ref. Inspect the
		// effect, rather than using only its exit status as evidence.
		if _, e := os.Stat(filepath.Join(oldPath, ".git")); os.IsNotExist(e) && oldCheckout {
			if _, e := r.runAt(root, "worktree", "move", newPath, oldPath); e != nil {
				failed = append(failed, e.Error())
			}
		}
		if oldBranch && !has("refs/heads/"+fromBranch) && has("refs/heads/"+toBranch) {
			if _, e := r.runAt(root, "branch", "-m", toBranch, fromBranch); e != nil {
				failed = append(failed, e.Error())
			}
		}
		if e := os.WriteFile(config, configBefore, configInfo.Mode().Perm()); e != nil {
			failed = append(failed, e.Error())
		}
		m.LocalBranch, m.Worktree, m.RemoteBranch = false, false, false
		if unknownRemote && len(failed) == 0 {
			refsAfter, re := r.runAt(root, "for-each-ref", "--format=%(refname) %(objectname)")
			localOK := re == nil && refsAfter == refsBefore
			if oldCheckout {
				branch, e := r.runAt(oldPath, "symbolic-ref", "--short", "HEAD")
				status, se := r.runAt(oldPath, "status", "--porcelain")
				localOK = localOK && e == nil && se == nil && status == "" && (branch == fromBranch || (!oldBranch && branch == toBranch))
			}
			restored, e := os.ReadFile(config)
			localOK = localOK && e == nil && bytes.Equal(restored, configBefore)
			if localOK {
				err = &Error{Op: "upgrade", Detail: "local original layout restoration VERIFIED; all original commits kept; remote outcome UNKNOWN for refs/heads/" + fromBranch + " (expected " + remoteOld + ") and refs/heads/" + toBranch + " (expected " + unknownExpected + "); neither remote success nor unchanged refs is proved", Fix: join("git -C "+quote(root)+" ls-remote --heads "+quote(remote)+" "+quote(fromBranch)+" "+quote(toBranch), "hug upgrade"), Cause: err}
			} else {
				failed = append(failed, "local restoration could not be verified; remote outcome UNKNOWN")
			}
		}
		if len(failed) != 0 {
			err = &Error{Op: "upgrade rollback", Detail: err.Error() + "; rollback could not finish: " + strings.Join(failed, "; "), Fix: "git -C " + quote(root) + " worktree list", Cause: err}
		}
	}()
	started = true
	if oldBranch {
		if _, err = r.runAt(root, "branch", "-m", fromBranch, toBranch); err != nil {
			return m, err
		}
		m.LocalBranch = true
	}
	if oldCheckout {
		if err = os.MkdirAll(filepath.Dir(newPath), 0o755); err != nil {
			return m, r.ioerr(err)
		}
		if _, err = r.runAt(root, "worktree", "move", oldPath, newPath); err != nil {
			return m, err
		}
		m.Worktree = true
	}
	if unbornAt != "" {
		// The checkout is at newPath now. With no ref there is nothing for
		// branch -m, upstream or push: its HEAD is the whole branch.
		if _, err = r.runAt(newPath, "symbolic-ref", "HEAD", "refs/heads/"+toBranch); err != nil {
			return m, err
		}
		m.LocalBranch = true
	}
	if r.localOnly {
		// Nothing on the remote changes, and no upstream is set: the old
		// remote branch is kept for the clones that still read it (34r1ft).
		// branch -m carried the old upstream over; drop it so a plain git
		// push from the checkout has nowhere to go.
		m.RemoteKept = remoteOld != ""
		remote = ""
		if has("refs/heads/" + toBranch) {
			if _, e := r.runAt(root, "config", "--get", "branch."+toBranch+".remote"); e == nil {
				if _, err = r.runAt(root, "branch", "--unset-upstream", toBranch); err != nil {
					return m, err
				}
			}
		}
	}
	if remote != "" && has("refs/heads/"+toBranch) {
		if _, err = r.runAt(root, "config", "branch."+toBranch+".remote", remote); err != nil {
			return m, err
		}
		if _, err = r.runAt(root, "config", "branch."+toBranch+".merge", "refs/heads/"+toBranch); err != nil {
			return m, err
		}
		if remoteOld != "" && remoteNew == "" {
			wanted, e := r.runAt(root, "rev-parse", "refs/heads/"+toBranch)
			if e != nil {
				return m, e
			}
			// The two remote ref changes must succeed together, with leases
			// on both names. Never publish a new ref then fail deleting old.
			if _, err = r.runAt(root, "push", "--atomic", "--force-with-lease=refs/heads/"+fromBranch+":"+remoteOld, "--force-with-lease=refs/heads/"+toBranch+":", remote, "refs/heads/"+toBranch+":refs/heads/"+toBranch, ":refs/heads/"+fromBranch); err != nil {
				// A timeout can lose only the acknowledgement: the remote may
				// already have committed both refs. Its observed state, not
				// the client's exit code, decides whether local rollback fits.
				heads, verifyErr := r.runAt(root, "ls-remote", "--heads", remote, "refs/heads/"+fromBranch, "refs/heads/"+toBranch)
				committed := false
				oldStillThere := false
				for _, line := range strings.Split(heads, "\n") {
					fields := strings.Fields(line)
					if len(fields) == 2 {
						oldStillThere = oldStillThere || fields[1] == "refs/heads/"+fromBranch
						committed = committed || (fields[0] == wanted && fields[1] == "refs/heads/"+toBranch)
					}
				}
				if verifyErr != nil {
					unknownRemote, unknownExpected = true, wanted
					return m, errors.Join(err, verifyErr)
				}
				if !committed || oldStillThere {
					return m, err
				}
				err = nil
			}
			m.RemoteBranch = true
		}
	}
	// The exclude entry for the old directory is harmless; add the new one.
	common, err := r.runAt(root, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err == nil {
		exclude := filepath.Join(common, "info", "exclude")
		b, _ := os.ReadFile(exclude)
		entry := "/" + filepath.ToSlash(filepath.Clean(strings.SplitN(filepath.ToSlash(toDir), "/", 2)[0])) + "/"
		if !strings.Contains("\n"+string(b), "\n"+entry+"\n") {
			if f, e := os.OpenFile(exclude, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); e == nil {
				prefix := ""
				if len(b) > 0 && b[len(b)-1] != '\n' {
					prefix = "\n"
				}
				f.WriteString(prefix + entry + "\n")
				f.Close()
			}
		}
	}
	return m, nil
}

// EnsureFirstCommit makes an empty first commit on a branch with no commits
// yet, so the branch exists (and can be pushed) right after init.
func (r *Repository) EnsureFirstCommit(message string) error {
	h, e := r.Head()
	if e != nil || h != "" {
		return e
	}
	_, e = r.git("-c", "core.hooksPath="+os.DevNull, "commit", "--allow-empty", "-m", r.withTrailers(message))
	return e
}
