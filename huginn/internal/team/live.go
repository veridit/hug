package team

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/veridit/hug/huginn/internal/harness"
	"github.com/veridit/hug/internal/flock"
	"github.com/veridit/hug/internal/fresh"
	"github.com/veridit/hug/internal/names"
)

// NameWindow is how long a name stays with the board after its last use
// (2z2kdh): a task it holds, or a note it wrote, in the last 30 days.
const NameWindow = 30 * 24 * time.Hour

// Live is one running `hug team run`, the file DATA/team/live/NAME.json
// (2z2kdh): pid is the run's; a dead pid is a stale file and counts for
// nothing.
type Live struct {
	Name    string `json:"name,omitempty"`
	file    string // the file it was read from
	Pid     int    `json:"pid"`
	Role    string `json:"role"`
	Board   string `json:"board"`
	Started string `json:"started"`
	Pane    string `json:"pane,omitempty"`   // the tmux pane the run lives in (bzw0e0), for hug team stop
	Socket  string `json:"socket,omitempty"` // that pane's tmux server socket
	// Restart says what this run can do (ak2mas): 1 reads the resume marker of
	// hug team restart. A run older than that has none, and is not restarted.
	Restart int `json:"restart,omitempty"`
}

// boardKey tells repositories apart in a file name (a4zj2d): eight hex digits
// of the canonical path of the board (the git common dir), so two checkouts
// that share a basename do not share a file. "" for a run with no board.
func (c Config) boardKey() string {
	if c.Board == "" {
		return ""
	}
	h := sha256.Sum256([]byte(canonicalPath(c.Board)))
	return hex.EncodeToString(h[:4])
}

// keyed is NAME.json, or NAME.KEY.json once the run has a board.
func (c Config) keyed(name string) string {
	if k := c.boardKey(); k != "" {
		name += "." + k
	}
	return name + ".json"
}

// livePath is this member's live file. Runs of v2612.0.46 and before wrote
// NAME.json; readers take both forms, the name from the file's own JSON.
func (c Config) livePath(name string) string { return filepath.Join(c.liveDir(), c.keyed(name)) }

// here says whether a run of board is one of this repository's. A Config with
// no board (outside a repository) sees every board: ls lists them with their
// project, stop refuses (8ppt3y).
func (c Config) here(board string) bool {
	return c.Board == "" || canonicalPath(board) == canonicalPath(c.Board)
}

// liveFiles reads every live file, of any board, with no judgment of the pid.
func (c Config) liveFiles() []Live {
	ents, _ := os.ReadDir(c.liveDir())
	var out []Live
	for _, e := range ents {
		n, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok {
			continue
		}
		file := filepath.Join(c.liveDir(), e.Name())
		b, err := os.ReadFile(file)
		var l Live
		if err != nil || json.Unmarshal(b, &l) != nil {
			continue
		}
		if l.Name == "" {
			l.Name, _, _ = strings.Cut(n, ".")
		}
		l.file = file
		out = append(out, l)
	}
	return out
}

// liveOf is the run of member name in this repository, and failing that a
// living run of another repository's (a4zj2d). A pid is judged as Stop
// judges it: a living run is preferred over a dead file of this repository,
// and a dead file elsewhere is no run at all.
func (c Config) liveOf(name string) (mine, other *Live) {
	for _, l := range c.liveFiles() {
		l := l
		if l.Name != name {
			continue
		}
		alive := pidAlive(l.Pid)
		if c.here(l.Board) {
			if mine == nil || (alive && !pidAlive(mine.Pid)) {
				mine = &l
			}
		} else if alive && other == nil {
			other = &l
		}
	}
	return
}

func (c Config) liveDir() string { return filepath.Join(c.DataDir, "team", "live") }

func (c Config) freshDir() string { return filepath.Join(c.DataDir, "team", "fresh") }

func (c Config) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

// liveMembers are the runs whose pid is still that member's hug team run,
// by name (k2kvm6). A pid alone proves nothing: it is reused, and a gone run's
// pid can belong to any process now. So the process list is read once, and a
// member is live only when its pid is a hug team run that is not another
// member's (memberIn, the check hug team stop makes). A live file that fails
// it is stale and is removed. Where the process list cannot be read (Windows
// has no ps) the rule is the old one: the pid exists, and it started no later
// than the file says.
func (c Config) liveMembers() []Live {
	// Every file first, then the process list, then the judgment: a run that
	// starts after its file was read has a pid the list may not show.
	type rec struct {
		l    Live
		file string
		raw  []byte
	}
	var recs []rec
	for _, l := range c.liveFiles() {
		b, err := os.ReadFile(l.file)
		if err != nil {
			continue
		}
		recs = append(recs, rec{l, l.file, b})
	}
	procs, perr := c.procs()
	var out []Live
	for _, r := range recs {
		if perr == nil {
			if run, other, _ := memberIn(procs, r.l.Name, r.l.Pid); !run || other {
				// Remove it only if it is still what was judged: a new run
				// under this name may have written it since.
				if now, err := os.ReadFile(r.file); err == nil && bytes.Equal(now, r.raw) {
					os.Remove(r.file)
				}
				continue
			}
		} else if !c.sameProcess(r.l) {
			continue
		}
		out = append(out, r.l)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// sameProcess is the rule without a process list: l's pid exists and started
// no later than l.Started.
func (c Config) sameProcess(l Live) bool {
	at, _ := time.Parse(time.RFC3339, l.Started)
	return harness.Same(l.Pid, at, pidAlive, harness.ProcStart)
}

// Ls says, for every role, how many members of it are running and who.
func (c Config) Ls() error {
	by := map[string][]string{}
	for _, l := range c.liveMembers() {
		if !c.here(l.Board) {
			continue
		}
		by[l.Role] = append(by[l.Role], l.Name)
	}
	// The coordinator runs in its own harness (crab in jcode has no live
	// file): the foreman row counts it, unless a member of that name runs.
	co, coLive := c.coordinatorLive()
	for _, r := range c.roleNames() {
		who := by[r]
		n := len(who)
		if r == Foreman && len(coLive) > 0 && !slices.Contains(who, co) {
			who = append(append([]string{}, who...), co+" ("+strings.Join(coLive, "; ")+")")
			n = len(who)
		}
		fmt.Fprintf(c.Out, "%s  %d live", r, n)
		if n > 0 {
			fmt.Fprintf(c.Out, ": %s", strings.Join(who, ", "))
		}
		fmt.Fprintln(c.Out)
	}
	// Outside every repository ls lists all: which project each is in follows
	// (its own lines, so the roles above stay what LiveNames reads, 8ppt3y).
	if c.Board == "" {
		var rows []string
		for _, l := range c.liveMembers() {
			repo := l.Board
			if filepath.Base(repo) == ".git" {
				repo = filepath.Dir(repo)
			}
			rows = append(rows, l.Name+"  "+repo)
		}
		if len(rows) > 0 {
			sort.Strings(rows)
			fmt.Fprintln(c.Out, "running, by project (this folder is in none):")
			for _, r := range rows {
				fmt.Fprintln(c.Out, r)
			}
		}
	}
	// The project's own members (a4zj2d), and which run here.
	if ms, err := c.members(); err == nil && len(ms) > 0 {
		here := map[string]bool{}
		for _, n := range by {
			for _, m := range n {
				here[m] = true
			}
		}
		var ns []string
		for n := range ms {
			ns = append(ns, n)
		}
		sort.Strings(ns)
		fmt.Fprintln(c.Out, "members in .hug/team/members.json:")
		for _, n := range ns {
			m := ms[n]
			fmt.Fprintf(c.Out, "%s  %s", n, m.Role)
			switch {
			case m.Harness != "" && !strings.EqualFold(m.Harness, "pig"):
				fmt.Fprintf(c.Out, "  runs in %s", m.Harness)
			case here[n]:
				fmt.Fprint(c.Out, "  live")
			}
			fmt.Fprintln(c.Out)
		}
	}
	return nil
}

// heldNames are the names no pick may give: a live member's, a live msg
// session's (WhoNames), an unfinished task's assignee, and the board's own
// (coordinator, people), with also; last is each name's newest day of use.
func (c Config) heldNames(also []string) (held map[string]bool, last map[string]time.Time) {
	held = map[string]bool{}
	for _, l := range c.liveMembers() {
		held[l.Name] = true
	}
	if c.WhoNames != nil {
		for _, n := range c.WhoNames() {
			held[n] = true
		}
	}
	for _, n := range also {
		held[n] = true
	}
	last, work := boardUse(repoRoot(c.Cwd))
	for n := range work {
		held[n] = true
	}
	return held, last
}

// PickForSession is the name hug gives a plain Antigravity or PiG session
// with none (je6dqa): the pick of register, with its held names, from the
// shared list, but the random choice is seeded by the session's id (the same
// session gets the same name) and a name that sounds like a held one is set
// aside. The caller holds the lock that keeps two sessions from one name.
func (c Config) PickForSession(id string, also []string) (string, error) {
	held, last := c.heldNames(also)
	h := fnv.New64a()
	h.Write([]byte(id))
	return names.PickNear(held, last, c.now().Add(-NameWindow).UTC().Truncate(24*time.Hour), rand.New(rand.NewSource(int64(h.Sum64()))))
}

// register gives the run its name, picking a free one when it has none, and
// leaves its live file; the returned func removes the file. The lock makes two
// runs started together pick two names.
func (c Config) register(role string) (Config, func(), error) {
	if err := os.MkdirAll(c.liveDir(), 0o755); err != nil {
		return c, nil, refuse("cannot make "+c.liveDir()+": "+err.Error(), "mkdir -p "+c.liveDir())
	}
	unlock, err := flock.Acquire(c.liveDir() + ".lock")
	if err != nil {
		return c, nil, refuse("cannot lock the member names: "+err.Error(), "chmod u+w "+filepath.Dir(c.liveDir()))
	}
	defer unlock()
	// Under the lock: a run that started between Main's check and here is a twin too.
	if l := c.twinOf(c.Name); l != nil {
		return c, nil, twinError(l, isTerminal(), c.descends(l.Pid))
	}
	picked := false
	if c.Name == "" {
		held, last := c.heldNames(nil)
		rnd := c.Rand
		if rnd == nil {
			rnd = rand.New(rand.NewSource(c.now().UnixNano()))
		}
		picked = true
		if c.Name, err = names.Pick(held, last, c.now().Add(-NameWindow).UTC().Truncate(24*time.Hour), rnd); err != nil {
			return c, nil, err
		}
	}
	// A name hug picked belongs to a new member: hug msg leaves out what was
	// sent to it before now (az7zxy). A name given keeps taking over.
	repo := canonicalPath(repoRoot(c.Cwd))
	if picked {
		if err := fresh.Mark(c.freshDir(), c.Name, repo, c.now()); err != nil {
			return c, nil, refuse("cannot write "+c.freshDir()+": "+err.Error(), "chmod u+w "+filepath.Dir(c.freshDir()))
		}
	} else {
		fresh.Clear(c.freshDir(), c.Name, repo)
	}
	b, _ := json.Marshal(Live{Name: c.Name, Pid: os.Getpid(), Role: role, Board: c.Board, Pane: c.Pane, Socket: c.Socket, Restart: restartAbility, Started: c.now().UTC().Format(time.RFC3339)})
	// A run that replaced itself with the installed hug (b5xz4c) keeps its
	// pid, and the hug before wrote NAME.json: that file is this run's own,
	// so it goes, and the member is listed once.
	old := filepath.Join(c.liveDir(), c.Name+".json")
	if ob, err := os.ReadFile(old); err == nil && c.boardKey() != "" {
		var ol Live
		if json.Unmarshal(ob, &ol) == nil && ol.Pid == os.Getpid() && c.here(ol.Board) {
			os.Remove(old)
		}
	}
	p := c.livePath(c.Name)
	if err := os.WriteFile(p, append(b, '\n'), 0o644); err != nil {
		return c, nil, refuse("cannot write "+p+": "+err.Error(), "chmod u+w "+c.liveDir())
	}
	return c, func() { os.Remove(p) }, nil
}

var (
	dateRe   = regexp.MustCompile(`\d{4}-\d{2}-\d{2}`)
	assignRe = regexp.MustCompile(`(?m)^(?:assignee|held_by): *\[(.*)\]`)
	nameRe   = regexp.MustCompile(`^[a-z]+$`)
	stateRe  = regexp.MustCompile(`(?m)^state: *"?([a-z]+)`)
	// reservedRe matches hug.toml's [people.NAME] tables and the coordinator.
	reservedRe = regexp.MustCompile(`(?m)^\[people\.([a-z]+)\]|^coordinator *= *"([a-z]+)"`)
)

// boardUse reads the board: last is, per name, the newest day it was used
// (assignee or holder of a task dated that day, author of a note paragraph
// dated that day; a task file's dates are every YYYY-MM-DD in it, because
// `updated:` is not moved by a note), and held are the names never to give:
// the assignee of a task that is todo or doing (a task in review is doing),
// the board's coordinator and its people (hug.toml). root is the repository's
// main checkout; "" has no board and no names.
func boardUse(root string) (last map[string]time.Time, held map[string]bool) {
	last, held = map[string]time.Time{}, map[string]bool{}
	if root == "" {
		return
	}
	use := func(n, day string) {
		if !nameRe.MatchString(n) {
			return
		}
		if d, err := time.Parse("2006-01-02", day); err == nil && d.After(last[n]) {
			last[n] = d
		}
	}
	dir := boardDir(root)
	if b, err := os.ReadFile(filepath.Join(dir, "hug.toml")); err == nil {
		for _, m := range reservedRe.FindAllStringSubmatch(string(b), -1) {
			addName(held, m[1]+m[2])
		}
	}
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".md") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		text := string(b)
		newest := ""
		for _, m := range dateRe.FindAllString(text, -1) {
			if m > newest {
				newest = m
			}
		}
		unfinished := false
		if m := stateRe.FindStringSubmatch(text); m != nil {
			unfinished = m[1] == "todo" || m[1] == "doing"
		}
		for _, m := range assignRe.FindAllStringSubmatch(text, -1) {
			for _, n := range strings.Split(m[1], ",") {
				n = strings.Trim(strings.TrimSpace(n), `"`)
				use(n, newest)
				if unfinished && strings.HasPrefix(m[0], "assignee") {
					addName(held, n)
				}
			}
		}
		_, after, ok := strings.Cut(text, "\n## Notes")
		if !ok {
			return nil
		}
		notes, _, _ := strings.Cut(after, "\n## ")
		for _, para := range strings.Split(notes, "\n\n") {
			para = strings.TrimSpace(para)
			if para == "" {
				continue
			}
			day := newest
			if m := dateRe.FindString(para); m != "" {
				day = m
			}
			first := strings.FieldsFunc(para, func(r rune) bool { return r == ' ' || r == ':' || r == ',' || r == '\n' })
			if len(first) > 0 {
				use(first[0], day)
			}
		}
		return nil
	})
	return
}

func addName(m map[string]bool, n string) {
	if nameRe.MatchString(n) {
		m[n] = true
	}
}

// canonicalPath is p as hug msg names a repository: cleaned, symlinks
// resolved ("" stays "").
func canonicalPath(p string) string {
	if p == "" {
		return ""
	}
	p = filepath.Clean(p)
	if r, err := filepath.EvalSymlinks(p); err == nil {
		p = r
	}
	return p
}
