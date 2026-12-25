// Package project gives a working directory a stable identity that survives
// renames, moves and fresh clones, and syncs a project's memories with a
// JSONL file committed in the repository.
package project

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/veridit/hug/internal/gitbin"

	"github.com/veridit/hug/huginn/gitbranch"
	"github.com/veridit/hug/internal/layout"
)

// Project is a repository (or plain folder) muninn keeps memories for.
type Project struct {
	Client string // nearest client-root boundary, if any
	ID     string // stable: git root commit, or the id in .muninn/project
	Label  string // human name (the folder name)
	Root   string // top-level directory
	// Notes is the folder of the hug/memory checkout. In git it is the main
	// worktree's .hug/memory, also from a linked worktree (git worktree
	// add): memories follow the same one-checkout rule as tasks (065wwn).
	Notes string
}

// Scope is the recall scope of the project's own memories.
func (p Project) Scope() string {
	if p.Client != "" {
		return "client:" + p.Client + ":" + p.ID
	}
	return "project:" + p.ID
}

// File is the shared memory file inside the repository.
const NotesBranch = layout.MemoryBranch
const NotesDir = layout.MemoryDir

// File is the shared memory file: memories.jsonl in the notes checkout.
func (p Project) File() string {
	if p.Notes != "" {
		return filepath.Join(p.Notes, "memories.jsonl")
	}
	return filepath.Join(p.Root, NotesDir, "memories.jsonl")
}
func (p Project) LegacyFile() string { return filepath.Join(p.Root, ".muninn", "memories.jsonl") }

var errMemoryLayout = errors.New("project memories need an explicit layout upgrade")

// Inspect local metadata only. Placement is a hot read path, so a normal
// main checkout needs no extra git process and never contacts a remote.
func memoryLayoutGuard(root string) error {
	refuse := func() error {
		return fmt.Errorf("%w: %s or branch %s still exists; nothing was migrated\nfix: hug upgrade", errMemoryLayout, layout.OldMemoryDir, layout.OldMemoryBranch)
	}
	if _, err := os.Lstat(filepath.Join(root, layout.OldMemoryDir)); err == nil {
		return refuse()
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("%w: inspect old checkout: %v\nfix: hug upgrade", errMemoryLayout, err)
	}
	common := filepath.Join(root, ".git")
	if info, err := os.Stat(common); err == nil && !info.IsDir() {
		var e error
		common, e = git(root, "rev-parse", "--path-format=absolute", "--git-common-dir")
		if e != nil {
			return fmt.Errorf("%w: inspect git directory: %v\nfix: hug upgrade", errMemoryLayout, e)
		}
	}
	packed, err := os.ReadFile(filepath.Join(common, "packed-refs"))
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("%w: inspect packed refs: %v\nfix: hug upgrade", errMemoryLayout, err)
	}
	has := func(ref string) bool {
		if _, err := os.Lstat(filepath.Join(common, filepath.FromSlash(ref))); err == nil {
			return true
		}
		return strings.Contains(string(packed), " "+ref+"\n")
	}
	if has("refs/heads/" + layout.OldMemoryBranch) {
		return refuse()
	}
	// A stale remote-tracking ref must not block an already-moved local
	// checkout. Without the canonical local branch it must not seed a new,
	// empty branch beside existing remote memories either.
	if has("refs/heads/" + NotesBranch) {
		return nil
	}
	for _, line := range strings.Split(string(packed), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && strings.HasPrefix(fields[1], "refs/remotes/") && strings.HasSuffix(fields[1], "/"+layout.OldMemoryBranch) {
			return refuse()
		}
	}
	err = filepath.WalkDir(filepath.Join(common, "refs", "remotes"), func(path string, entry os.DirEntry, err error) error {
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if !entry.IsDir() && entry.Name() == layout.OldMemoryBranch {
			return errMemoryLayout
		}
		return nil
	})
	if errors.Is(err, errMemoryLayout) {
		return refuse()
	}
	if err != nil {
		return fmt.Errorf("%w: inspect remote refs: %v\nfix: hug upgrade", errMemoryLayout, err)
	}
	return nil
}

// Find resolves the project containing dir. In a git repository the id is
// the first root commit (identical for every clone, unchanged by renames
// and moves; the "rc-" prefix keeps it recognisable). Outside git, or in a
// repo without commits, the id lives in <root>/.muninn/project, created on
// first use when create is true.
func Find(dir string, create bool) (Project, error) {
	client, root, err := ClientRoot(dir)
	if err != nil {
		return Project{}, err
	}
	if client == "" {
		return find(dir, create)
	}
	p, err := find(dir, false)
	if errors.Is(err, errMemoryLayout) {
		return Project{}, err
	}
	if err == nil {
		// root is physical (ClientRoot resolves symlinks); compare physical
		// paths too, or /tmp -> /private/tmp style links hide the project.
		pr := p.Root
		if phys, e := filepath.EvalSymlinks(pr); e == nil {
			pr = phys
		}
		rel, e := filepath.Rel(root, pr)
		if e != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			err = ErrNoProject
		}
	}
	if err != nil {
		p, err = withFileID(root, create)
	}
	p.Client = client
	return p, err
}

func find(dir string, create bool) (Project, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return Project{}, err
	}
	key := findKey{abs, create}
	state, valid := gitState(abs)
	// One lookup per folder and checkout state at a time: the hook's binding
	// and its nudge ask together, both missed the memo, and both started git.
	// The second waits for the first and takes its answer. The state is in
	// the flight's key, as the memo checks it: a caller that has seen a newer
	// state (a commit just made) never takes an answer begun under the old
	// one. The memo and the flights are read in one section, and the memo is
	// written before the flight is deleted, so a lookup that finishes never
	// leaves neither (bkeg94-search).
	fk := flightKey{key, state, valid}
	findMu.Lock()
	c, ok := findMemo[key]
	if ok && (valid && c.state == state || !valid && c.state == "" && findNow().Sub(c.at) < findFor) {
		findMu.Unlock()
		return c.p, nil
	}
	if other, ok := findFlights[fk]; ok {
		findMu.Unlock()
		findWaits.Add(1)
		<-other.done
		return other.p, other.err
	}
	// If the lookup panics and a caller recovers, its waiters get this.
	call := &findCall{done: make(chan struct{}), err: errors.New("hug: the project lookup did not finish\nfix: run the command again")}
	findFlights[fk] = call
	findMu.Unlock()
	defer func() {
		findMu.Lock()
		delete(findFlights, fk)
		findMu.Unlock()
		close(call.done)
	}()
	findHook()
	p, err := findUncached(abs, create)
	call.p, call.err = p, err
	if err == nil {
		f := foundAt{p: p, at: findNow()}
		if valid {
			f.state = state
		}
		findMu.Lock()
		findMemo[key] = f
		findMu.Unlock()
	}
	return p, err
}

// flightKey is a lookup in flight: a folder at one checkout state.
type flightKey struct {
	findKey
	state string
	valid bool
}

// findCall is a lookup in flight.
type findCall struct {
	done chan struct{}
	p    Project
	err  error
}

// One command asks for the same folder's project several times (4vd1mz: a
// forget resolved its binding three times, two git processes each, ~150 ms
// of ~1.6 s). In a git checkout a found project is kept while gitState, read
// without starting git, is unchanged (jpt1cq: hug mcp forked 6 git per
// remember, and a fork while its heap is large keeps that heap in the
// footprint). Anywhere else, where finding starts no git, it is kept for
// findFor. Failures are never kept.
const findFor = 2 * time.Second

// findHook runs where a find starts looking (tests hold one there).
var findHook = func() {}

// findNow is the memo's clock (tests move it).
var findNow = time.Now

type findKey struct {
	dir    string
	create bool
}

type foundAt struct {
	p     Project
	at    time.Time
	state string // gitState when it was found, "" outside a readable checkout
}

// gitState is what a git checkout's project depends on, read from files
// without starting git: the .git entry above dir (its path), what HEAD
// says and the commit it names (from the ref file or packed-refs), the
// common git dir's stat and its shallow file's, and the stat of
// .muninn/project beside .git. A new commit, a checkout of another branch,
// a repository made or replaced, a shallow clone deepened, or an id file
// written all change it, so the project is found again. ok is false when
// it cannot be read (GIT_DIR set, no .git above, an unreadable HEAD or .git
// file, a ref whose commit is in neither a ref file nor packed-refs).
func gitState(dir string) (state string, ok bool) {
	g, ok := readGitDirs(dir)
	if !ok {
		return "", false
	}
	gp, gitdir, common := g.gp, g.gitdir, g.common
	gi, err := os.Lstat(gp)
	if err != nil {
		return "", false
	}
	hb, err := os.ReadFile(filepath.Join(gitdir, "HEAD"))
	if err != nil {
		return "", false
	}
	head := strings.TrimSpace(string(hb))
	commit := head // detached: HEAD is the commit
	if ref, isRef := strings.CutPrefix(head, "ref: "); isRef {
		commit = refCommit(common, ref)
		// Not in a ref file or packed-refs (a reftable repository, a
		// branch with no commit yet): not read here, so git is asked
		// (finch's review of 40d2d948).
		if commit == "" {
			return "", false
		}
	}
	// The common git dir's stat (refs packed, a worktree added) and its
	// shallow file's (a shallow clone deepened: another root, same HEAD).
	cs, err := os.Stat(common)
	if err != nil {
		return "", false
	}
	shallow := "none"
	if fi, err := os.Stat(filepath.Join(common, "shallow")); err == nil {
		shallow = fmt.Sprint(fi.ModTime().UnixNano(), " ", fi.Size())
	}
	id := "none"
	if fi, err := os.Stat(filepath.Join(filepath.Dir(gp), ".muninn", "project")); err == nil {
		id = fmt.Sprint(fi.ModTime().UnixNano(), " ", fi.Size())
	}
	// The .git entry's own stat adds nothing: in a main checkout it is the
	// common git dir, whose stat is here; in a linked worktree it only
	// names gitdir, and what gitdir says is here (finch's C8 survived every
	// test after the common dir's stat was added).
	return fmt.Sprint(gp, " ", gi.IsDir(), "|", head, "|", commit, "|", common, " ", cs.ModTime().UnixNano(), "|", shallow, "|", id), true
}

var (
	findMu   sync.Mutex
	findMemo = map[findKey]foundAt{}
	// findFlights holds the lookups in flight, by folder.
	findFlights = map[flightKey]*findCall{}
)

// forgetFinds drops the memo (tests that change a repository in place).
func forgetFinds() {
	findMu.Lock()
	findMemo = map[findKey]foundAt{}
	findMu.Unlock()
}

func findUncached(abs string, create bool) (Project, error) {
	if top, err := gitTop(abs); err == nil && top != "" {
		top = filepath.Clean(top)
		p, err := gitProject(top)
		if errors.Is(err, errNoHistory) {
			p, err = withFileID(top, create)
		}
		if err == nil {
			// A main worktree has a .git folder and is its own main root: no
			// more git processes (ce3dmq: two each, ~45 ms on Windows, for
			// every placement lookup). A linked worktree (.git is a file)
			// asks git where its main checkout is.
			if st, e := os.Stat(filepath.Join(top, ".git")); e == nil && st.IsDir() {
				p.Notes = filepath.Join(top, NotesDir)
			} else if main, e := gitbranch.MainRoot(top); e == nil {
				p.Notes = filepath.Join(main, NotesDir)
			}
			if p.Notes != "" {
				main := filepath.Dir(filepath.Dir(p.Notes))
				if e := memoryLayoutGuard(main); e != nil {
					return Project{}, e
				}
			}
		}
		return p, err
	}
	// Not git: walk up to a folder that already has .muninn/project.
	for d := abs; ; d = filepath.Dir(d) {
		if id, err := readID(d); err == nil {
			return Project{ID: id, Label: filepath.Base(d), Root: d}, nil
		}
		if filepath.Dir(d) == d {
			break
		}
	}
	return withFileID(abs, create)
}

// ErrNoProject means dir has no identity yet and create was false.
var ErrNoProject = errors.New("not a muninn project (no git history and no .muninn/project)")

// gitTop is the checkout's top level. Outside any repository (no .git in dir
// or a parent, no GIT_DIR) it starts no git process: plain folders paid a
// failing rev-parse per lookup, ~45 ms on Windows (ce3dmq).
func gitTop(dir string) (string, error) {
	if !inGit(dir) {
		return "", ErrNoProject
	}
	return git(dir, "rev-parse", "--show-toplevel")
}

func inGit(dir string) bool {
	if os.Getenv("GIT_DIR") != "" {
		return true
	}
	for d := dir; ; d = filepath.Dir(d) {
		if _, err := os.Lstat(filepath.Join(d, ".git")); err == nil {
			return true
		}
		if filepath.Dir(d) == d {
			return false
		}
	}
}

// gitProject is the identity of the git checkout whose top level is top.
func gitProject(top string) (Project, error) {
	if id, err := readID(top); err == nil {
		return Project{ID: id, Label: filepath.Base(top), Root: top}, nil
	}
	if roots, err := git(top, "rev-list", "--max-parents=0", "HEAD"); err == nil && roots != "" {
		// Several roots (merged histories): the lexically smallest is
		// deterministic for every clone.
		ids := strings.Fields(roots)
		best := ids[0]
		for _, r := range ids[1:] {
			if r < best {
				best = r
			}
		}
		return Project{ID: "rc-" + best[:16], Label: filepath.Base(top), Root: top}, nil
	}
	return Project{}, errNoHistory
}

var errNoHistory = errors.New("git checkout without commits")

func withFileID(root string, create bool) (Project, error) {
	if !create {
		return Project{}, ErrNoProject
	}
	b := make([]byte, 8)
	rand.Read(b)
	id := "id-" + hex.EncodeToString(b)
	if err := os.MkdirAll(filepath.Join(root, ".muninn"), 0o755); err != nil {
		return Project{}, err
	}
	if err := os.WriteFile(filepath.Join(root, ".muninn", "project"), []byte(id+"\n"), 0o644); err != nil {
		return Project{}, err
	}
	return Project{ID: id, Label: filepath.Base(root), Root: root}, nil
}

// readID reads an explicit id; it wins over the git root commit so a team
// can pin an identity (e.g. after rewriting history).
func readID(root string) (string, error) {
	b, err := os.ReadFile(filepath.Join(root, ".muninn", "project"))
	if err != nil {
		return "", err
	}
	id := strings.TrimSpace(string(b))
	if id == "" {
		return "", errors.New("empty .muninn/project")
	}
	return id, nil
}

// GitRuns counts the git processes this package starts, so tests can count
// what a command forks (jpt1cq: a fork while the heap is large keeps that
// memory in the process's footprint).
var GitRuns atomic.Int64

func git(dir string, args ...string) (string, error) {
	GitRuns.Add(1)
	cmd := exec.Command(gitbin.Path(), append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

// findWaits counts finds that waited for another lookup of the same folder.
var findWaits atomic.Int64
