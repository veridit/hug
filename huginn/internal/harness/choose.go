package harness

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/veridit/hug/internal/gitbin"

	"github.com/veridit/hug/huginn/internal/task"
)

// Which session a name reaches (85a5ht, crab's ruling 2026-12-09 21:26Z):
// among every jcode session of the name on this machine (no cap: a live
// session older than many dead ones of its name is still found), a live
// one in the board's repository. A dead binding never shadows a live one,
// a session in another repository is never chosen for the board, and two
// live ones in it are refused, never guessed. hug task delivery, hug msg
// send and board@coordinator all choose here.

// A Candidate is one jcode session of a name: where it works (working_dir),
// what jcode last said of it, and the daemon that owns it (OwnerPID).
type Candidate struct {
	Session
	Folder string
	Status string
	Owner  int
	// OwnerAt is when the record that names Owner was last written (k2kvm6):
	// a process that started after it is not the owner, its pid was reused.
	OwnerAt time.Time
	loaded  bool
}

// Closed: jcode ended it.
func (c Candidate) Closed() bool { return c.Status == "Closed" }

// Live: jcode has not closed it and its owning daemon runs.
func (c Candidate) Live() bool {
	return !c.Closed() && c.Owner > 0 && PIDRunningSince(c.Owner, c.OwnerAt)
}

// Unknown: not closed, and jcode recorded no owner (or hug cannot find a
// daemon's sockets on this system): only its daemon's answer tells.
func (c Candidate) Unknown() bool { return !c.Closed() && c.Owner <= 0 }

// Candidates are every jcode session called name in homes, the newest
// started first. The owner is read for each (active_pids, else the end of
// the session file); status and folder when a choice needs them (load).
func Candidates(homes []string, name string) []Candidate {
	var out []Candidate
	for _, s := range SessionsNamed(homes, name) {
		pid, at := OwnerRecord(s.Home, s.ID)
		out = append(out, Candidate{Session: s, Owner: pid, OwnerAt: at})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Start.After(out[j].Start) })
	return out
}

// load reads c's status and working folder from its files.
func (c *Candidate) load() {
	if c.loaded {
		return
	}
	c.loaded = true
	base := filepath.Join(c.Home, "sessions", c.ID)
	var files []string
	for _, f := range []string{base + ".json", base + ".journal.jsonl"} {
		if _, err := os.Stat(f); err == nil {
			files = append(files, f)
		}
	}
	c.Status, c.Folder = task.SessionStatus(files...)
	if c.Folder != "" {
		c.Folder = Canonical(c.Folder)
	}
}

// A Choice is what a name is in one repository.
type Choice struct {
	Live      []Candidate // live in the repository: one is the address, more are refused
	Unknown   []Candidate // in the repository, not closed, owner unknown: asked in turn, the most recently written first
	Ended     *Candidate  // the newest in the repository neither live nor unknown: what waits is for its name there
	Elsewhere []Candidate // live or owner unknown, in another repository or none
}

// Choose sorts cands (Candidates) for the repository whose git common dir
// is gitdir ("" for none: then no session is in it).
func Choose(cands []Candidate, gitdir string) Choice {
	var ch Choice
	dirs := map[string]string{} // folder -> its git common dir, once per choice
	in := func(c *Candidate) bool {
		if gitdir == "" || c.Folder == "" {
			return false
		}
		d, ok := dirs[c.Folder]
		if !ok {
			d = GitCommonDir(c.Folder)
			dirs[c.Folder] = d
		}
		return d == gitdir
	}
	for i := range cands {
		c := &cands[i]
		dead := c.Owner > 0 && !PIDRunningSince(c.Owner, c.OwnerAt)
		if dead && ch.Ended != nil {
			continue // dead, and a newer ended one in the repo is already known
		}
		c.load()
		switch {
		case c.Live():
			if in(c) {
				ch.Live = append(ch.Live, *c)
			} else {
				ch.Elsewhere = append(ch.Elsewhere, *c)
			}
		case c.Unknown():
			if in(c) {
				ch.Unknown = append(ch.Unknown, *c)
			} else {
				ch.Elsewhere = append(ch.Elsewhere, *c)
			}
		default:
			if ch.Ended == nil && in(c) {
				e := *c
				ch.Ended = &e
			}
		}
	}
	sort.SliceStable(ch.Unknown, func(i, j int) bool { return ch.Unknown[i].Last.After(ch.Unknown[j].Last) })
	return ch
}

// IDs are the candidates' session ids, comma-separated.
func IDs(cs []Candidate) string {
	var ids []string
	for _, c := range cs {
		ids = append(ids, c.ID)
	}
	return strings.Join(ids, ", ")
}

// commonDirs remembers the git common dir of each folder that has one
// (109bj2): asking git costs a process, and a delivery asks for every session
// folder this machine knows. Only an answer is kept, and only while the
// directory it names is still there; a folder that is not a repository yet
// is asked again.
var commonDirs sync.Map // folder -> common dir

// GitCommonDir is the git common dir of the repository folder is in (a
// linked worktree gives its main repository's), canonical; "" outside any
// repository or when folder is gone (git is not asked about a folder that
// is gone).
func GitCommonDir(folder string) string {
	if folder == "" {
		return ""
	}
	if _, err := os.Stat(folder); err != nil {
		commonDirs.Delete(folder)
		return ""
	}
	if d, ok := commonDirs.Load(folder); ok {
		if _, err := os.Stat(d.(string)); err == nil {
			return d.(string)
		}
		commonDirs.Delete(folder)
	}
	out, err := exec.Command(gitbin.Path(), "-C", folder, "rev-parse", "--path-format=absolute", "--git-common-dir").Output()
	if err != nil {
		return ""
	}
	d := Canonical(strings.TrimSpace(string(out)))
	commonDirs.Store(folder, d)
	return d
}

// Canonical is p cleaned with its symlinks resolved (macOS: /var is
// /private/var), as git names folders.
func Canonical(p string) string {
	p = filepath.Clean(p)
	if r, err := filepath.EvalSymlinks(p); err == nil {
		p = r
	}
	return p
}

// WorksIn reports whether jcode session sid in home works in repository
// repo or a worktree of it: what waits for a name on a board is only for
// that name's sessions there (85a5ht). cwd is the folder jcode's hook
// says the session works in, for a session whose file does not say yet
// (its first turn).
func WorksIn(home, sid, cwd, repo string) bool {
	c := Candidate{Session: Session{ID: sid, Home: home}}
	c.load()
	if c.Folder == "" {
		c.Folder = cwd
	}
	g := GitCommonDir(repo)
	return g != "" && c.Folder != "" && GitCommonDir(c.Folder) == g
}

// InRepo reports whether folder is in repository repo or a worktree of it
// (their git common dirs are one); a folder nobody recorded is in none.
func InRepo(folder, repo string) bool {
	if folder == "" {
		return false
	}
	g := GitCommonDir(repo)
	return g != "" && GitCommonDir(folder) == g
}
