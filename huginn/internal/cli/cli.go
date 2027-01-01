// Package cli is the shared non-interactive command surface for CLI and MCP.
package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/veridit/hug/internal/env"
	"github.com/veridit/hug/internal/gitbin"
	"github.com/veridit/hug/internal/sharefile"

	"github.com/veridit/hug/huginn/gitbranch"
	"github.com/veridit/hug/huginn/internal/cache"
	"github.com/veridit/hug/huginn/internal/editor"
	"github.com/veridit/hug/huginn/internal/harness"
	"github.com/veridit/hug/huginn/internal/task"
	"github.com/veridit/hug/huginn/internal/textin"
	"github.com/veridit/hug/huginn/piginbox"
	"github.com/veridit/hug/huginn/piglog"
	"github.com/veridit/hug/internal/cond"
)

const Help = `hug task: tasks on a Git branch, for humans and agents.
New here, or switching a repo from another tracker? Run: hug task setup
Use --json with any command. IDs, unique prefixes, slugs and aliases work.
  hug task next --type bug --priority high --label auth
  hug task take k7m2qx --model claude-opus-5-5
  hug task show k7m2qx
  hug task check k7m2qx 1
  hug task note k7m2qx "Test evidence"
  hug task attach k7m2qx screen.png --note "what this shows"
  hug task done k7m2qx --reflect "the line 'X' in AGENTS.md made me Y"
  hug task new "Fix retry" --type bug --goal "Retries work" --accept "Test passes"
  hug task ls --state todo --label api --mine
  hug task wait k7m2qx "CI run 123"
  hug task ask k7m2qx --to jhf --check 9 "does it read clearly?"
  hug task request k7m2qx "split check 3 in two"
  hug task move k7m2qx --before p3rt9a
Every command:
  work:   next take show check strike note attach detach file done reflections
  people: wait ask resume review design answer request requests resolve coordinator memory
  shape:  new edit set dep promote move drop rebalance plan
  find:   ls search board types states people tags models defects lint deduce
  repo:   setup init sync land import upgrade tui mcp install uninstall version help
New flags: --dep ID (repeatable), --label LABEL (a tag), --tag NAME (repeatable), --top, --after ID.
Details: hug task help COMMAND (for every flag and examples).
Who takes: --model MODEL (required; or HUG_MODEL; a person: --model human),
--as NAME (optional; or HUG_USER, or the agent session). Never git user.name.
Exit: 0 success, 1 error, 2 usage, 3 blocked, 4 no next task, 5 upgrade has changes pending
(hug upgrade previews; hug upgrade --apply does them).
next: hug task next
`

var Commands = []string{
	"setup",
	"init",
	"new",
	"ls",
	"search",
	"show",
	"edit",
	"move",
	"take",
	"done",
	"check",
	"strike",
	"promote",
	"note",
	"dep",
	"set",
	"drop",
	"wait",
	"ask",
	"resume",
	"review",
	"design",
	"answer",
	"request",
	"resolve",
	"requests",
	"coordinator",
	"memory",
	"plan",
	"next",
	"rebalance",
	"types",
	"states",
	"people",
	"tags",
	"models",
	"defects",
	"lint",
	"sync",
	"deduce",
	"land",
	"import",
	"board",
	"tui",
	"mcp",
	"install",
	"uninstall",
	"upgrade",
	"attach",
	"detach",
	"file",
	"reflections",
	"help",
}

type UsageError struct {
	Problem, Fix string
	// Under are lines printed under the problem, one each, as they are
	// (88zt0k: an example to paste); the problem itself is one line.
	Under []string
}
type OperationError struct{ Problem, Fix string }

func (e *OperationError) Error() string { return e.Problem }

func (e *UsageError) Error() string   { return e.Problem }
func usage(problem, fix string) error { return &UsageError{Problem: problem, Fix: fix} }

// MinEvidence is the fewest characters hug task check ID N "evidence"
// takes (y8we58): 'x' or 'ok' says nothing about what shows a check holds.
const MinEvidence = 8

// BoardCwd is the folder whose repository's board the App works on (the MCP
// server says once that it has hug upgrade work, 19z3db).
func (a *App) BoardCwd() string {
	if a.Cwd == "" {
		return "."
	}
	return a.Cwd
}

type App struct {
	// agentName is the name of the verified agent running this command, set
	// by agentCheck (je6dqa R8).
	agentName string
	Cwd       string
	In        io.Reader
	Out, Err  io.Writer
	// Interactive says whether a person is at a terminal: plain hug task
	// edit then opens the editor on the draft and saves when it closes
	// (ayvw9p). Nil asks whether In and Out are terminals; tests set it.
	Interactive func() bool
	// Version is what hug version prints; hug tui shows it in the key bar.
	Version string
	// Env overrides the process environment for this App's commands (who
	// takes, the model trailer, the editor, COLUMNS): a key present here wins,
	// "" included. Nil reads the process environment. Tests set it instead of
	// os.Setenv, so they can run in parallel (0sbvnq).
	Env map[string]string
	// Sync overrides background sync for this App: nil uses Spawn and
	// FetchAfter. Tests set it instead of the package variables, so the
	// background-sync tests run in parallel (0sbvnq).
	Sync *SyncSettings
	// Layout is the newest board layout this hug reads and writes; 0 means
	// task.Layout. Tests set it lower to play an older hug (dx9vw2).
	Layout int
	// MemUpgrade runs hug mem upgrade (args: "--apply" or none) for hug
	// upgrade's memory part and returns its exit code and output (5sc5rw).
	// Nil: the part names the command instead.
	MemUpgrade func(args []string) (int, string)
	// PigExtension is hug apps' status of hug's PiG extension (6stht9):
	// "absent" when pig is not on PATH, else ok, missing, stale or error,
	// with hug apps' detail. hug setup shows it as a row where pig is on
	// PATH. Nil: no row (cmd/hug sets it; the extension lives there).
	PigExtension func() (status, detail string)
	// AgyHooks is hug apps' status of hug's hook in Antigravity's
	// hooks.json (sqrsna): "absent" without ~/.gemini/config, else ok,
	// missing, stale or error. hug setup shows it as a row where
	// Antigravity is set up. Nil: no row.
	AgyHooks func() (status, detail string)
	// JcodeHomes are the jcode homes whose sessions a request or answer is
	// delivered in (gmzd87); nil: every jcode instance on this machine (none
	// in a test binary).
	JcodeHomes []string
	// PigAgentDirs are the PiG agent folders whose live pig runs (hug's
	// PiG extension, 1n8qd7) a request or answer is delivered in when no
	// jcode session takes it; nil: every one on this machine (none in a
	// test binary).
	PigAgentDirs []string
	// Agents finds an Antigravity or PiG agent running a command and names
	// it (grw097): hug task take from one with no name is refused. Nil:
	// none is found.
	Agents Agents
	// AgyDir is hug's Antigravity state folder (sqrsna: the conversations
	// bound to names, their inboxes); "": <hug data dir>/antigravity (none
	// in a test binary).
	AgyDir string
	// GH is the gh binary hug land reads CI runs with; "": gh on PATH
	// (tcarja). Tests set a fake.
	GH string
	// LandWait pauses between hug land's looks at CI, at a lock another land
	// holds and at a run that has not appeared; nil: 30 seconds. Tests set a
	// hook that moves what the land waits for (no sleeps, tcarja).
	LandWait func()
	// LandNow is the clock of hug land's 'still waiting' lines; nil: time.Now.
	LandNow func() time.Time
	// LandOS is the operating system hug land believes it runs on (macOS
	// holds a no-idle-sleep assertion); "": runtime.GOOS.
	LandOS string
	// LandMacCommand and LandShardsCommand replace the scripts hug land runs
	// on a Mac for the macOS tests and test-shards' checks (tests); "": scripts.
	LandMacCommand, LandShardsCommand string
	// LandCache is the folder hug land makes its replay folder under, one
	// folder per repository (8jrwgc); "": os.UserCacheDir()/hug.
	LandCache string
	// LandIdle reads the idle CPU share in percent before hug land starts the
	// local checks on a Mac (sjcxpj); nil: internal/cpuidle.Read.
	LandIdle func() (float64, error)
	// LandBusy says who has dir as the folder they work in (a process;
	// a live member's pig is one): "" none. The cleanup keeps such a worktree.
	// A clean worktree whose HEAD is on main loses nothing, so no member
	// list is read (qv0wy1). nil: the processes whose working folder is under dir.
	LandBusy func(dir string) string
	// CleanTimeout bounds the cleanup of hug task done and drop, which
	// talks to origin; 0: 10 seconds (qv0wy1).
	CleanTimeout time.Duration
	// Msg sends a message to a session name about a task (hug msg send TO
	// TEXT --task ID); hug land tells its caller the outcome with it. Nil:
	// nothing is sent (cmd/hug sets it).
	Msg func(to, taskID, text string) error
}

// boardNewer is the error a hug older than its board gives on a write
// (dx9vw2): it would write the task files it can read, and lose or
// misread the rest, so it writes nothing.
func boardNewer(board, known int) *OperationError {
	return &OperationError{Problem: boardNewerText(board, known) + "; it writes nothing to it", Fix: upgradeHug}
}

// upgradeHug is the fix for a hug older than its board.
const upgradeHug = "brew upgrade veridit/tap/hug"

func boardNewerText(board, known int) string {
	return fmt.Sprintf("this board is newer than this hug: the board has layout %d (hug.toml on branch %s), this hug knows layout %d (a build from source: %s)", board, TaskBranch, known, joinFix("git pull", "go install ./cmd/hug"))
}

// newerBoard reports the board's layout when it is newer than this hug's.
func (a *App) newerBoard(dir string) (board, known int, newer bool) {
	known = a.Layout
	if known == 0 {
		known = task.Layout
	}
	board, e := task.BoardLayout(dir)
	if e != nil {
		// An unreadable layout is no older than any hug: treat it as newer.
		return known + 1, known, true
	}
	return board, known, board > known
}

// SyncSettings is how an App starts background passes: Spawn is the
// command (nil: none), FetchAfter how old the last pass may be before a
// read starts one, Env added to the pass's environment.
type SyncSettings struct {
	Spawn      []string
	FetchAfter time.Duration
	Env        []string
}

// syncSettings is a.Sync, else the package defaults.
func (a *App) syncSettings() SyncSettings {
	if a.Sync != nil {
		return *a.Sync
	}
	return SyncSettings{Spawn: Spawn, FetchAfter: FetchAfter}
}

// environ is the process environment with a.Env applied, for a child
// process that stands in for the user (the editor); nil when a.Env is
// empty, which exec reads as the process environment.
func (a *App) environ() []string {
	if len(a.Env) == 0 {
		return nil
	}
	out := make([]string, 0, len(os.Environ())+len(a.Env))
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); !hasKey(a.Env, k) {
			out = append(out, kv)
		}
	}
	for k, v := range a.Env {
		out = append(out, k+"="+v)
	}
	return out
}

// hasKey reports whether m holds k; on Windows variable names ignore case.
func hasKey(m map[string]string, k string) bool {
	if _, ok := m[k]; ok {
		return true
	}
	if runtime.GOOS == "windows" {
		for mk := range m {
			if strings.EqualFold(mk, k) {
				return true
			}
		}
	}
	return false
}

// getenv is name from a.Env, else from the process environment.
func (a *App) getenv(name string) string {
	if v, ok := a.Env[name]; ok {
		return v
	}
	return env.Get(name)
}

type Reply map[string]any

type gitCache struct{ r *gitbranch.Repository }

func (g gitCache) Head(context.Context) (string, error) { return g.r.Head() }
func (g gitCache) Diff(_ context.Context, a, b string) ([]cache.Change, error) {
	cs, e := g.r.DiffNameStatus(a, b)
	out := make([]cache.Change, 0, len(cs))
	for _, c := range cs {
		out = append(out, cache.Change{Status: c.Status, OldPath: c.OldPath, Path: c.Path})
	}
	return out, e
}

type session struct {
	r *gitbranch.Repository
	c *cache.Cache
	s *task.Store
	// nudged: this command started (or found) a background pass (0hkaa5).
	nudged bool
	// sync is how this command starts background passes.
	sync SyncSettings
	// openedHead is the last commit's file of each task an editor opened, at
	// the time it opened (m31gkd): path -> openedFile.
	openedHead sync.Map
	// takeFix is a fix the take itself gives on success: hug task ls of the
	// taker's doing tasks when the stale check was skipped (fxd9xd).
	takeFix string
}

// Task branch layout (2026-11-15): hug keeps each kind of data on its own
// branch under .hug/. The old huginn layout is moved by "hug upgrade".
const (
	TaskBranch    = "hug/tasks"
	TaskDir       = ".hug/tasks"
	OldTaskBranch = "huginn"
	OldTaskDir    = ".huginn"
)

// oldLayout reports whether root still uses the pre-hug task layout.
// common is root's shared git dir, or "" when the caller has not located it.
func oldLayout(ctx context.Context, root, common string) bool {
	if _, e := os.Stat(filepath.Join(root, OldTaskDir, ".git")); e == nil {
		return true
	}
	// The ref files first: no git process on every command (0sbvnq).
	if common != "" {
		_, foundLocal, okLocal := gitbranch.RefAt(common, "refs/heads/"+OldTaskBranch)
		_, foundRemote, okRemote := gitbranch.RefAt(common, "refs/remotes/origin/"+OldTaskBranch)
		if okLocal && okRemote {
			return foundLocal || foundRemote
		}
	}
	// One git process for both refs (44w1ev). A for-each-ref pattern also
	// matches refs below it (refs/heads/huginn/x), so compare exactly.
	out, e := exec.CommandContext(ctx, gitbin.Path(), "-C", root, "for-each-ref", "--format=%(refname)",
		"refs/heads/"+OldTaskBranch, "refs/remotes/origin/"+OldTaskBranch).Output()
	if e != nil {
		return false
	}
	for _, ref := range strings.Split(string(out), "\n") {
		if ref == "refs/heads/"+OldTaskBranch || ref == "refs/remotes/origin/"+OldTaskBranch {
			return true
		}
	}
	return false
}

func (a *App) open(ctx context.Context) (*session, error) { return a.openBoard(ctx, false) }

// openBoard opens the board; lazy leaves the first read to the command
// (a write reads under the board turn, so a read before it is wasted: 44w1ev
// step 8, one walk of every task file).
func (a *App) openBoard(ctx context.Context, lazy bool) (*session, error) {
	cwd := a.Cwd
	if cwd == "" {
		cwd = "."
	}
	// One look at the repository serves the checks below and the board's
	// checkout (44w1ev: open spawned 13 git processes, ~15 ms each).
	loc, e := gitbranch.LocateContext(ctx, cwd)
	if e != nil {
		var ge *gitbranch.Error
		if errors.As(e, &ge) && strings.Contains(ge.Detail, "Git >= 2.42") {
			return nil, e
		}
		return nil, &OperationError{Problem: "hug task needs a Git checkout as its working directory", Fix: joinFix("cd /path/to/your/git/repo", "hug task init")}
	}
	if oldLayout(ctx, loc.Main, loc.Common) {
		return nil, &OperationError{Problem: "tasks are still on the old layout (branch huginn at .huginn/); hug now keeps them on branch hug/tasks at .hug/tasks/",
			Fix: "hug upgrade"}
	}
	// One board per repository: a linked worktree (git worktree add) uses the
	// main worktree's hug/tasks checkout, never a second one (065wwn).
	r, e := loc.Open(TaskBranch, TaskDir, gitbranch.WithLayout(task.LayoutOf))
	if e != nil {
		return nil, e
	}
	a.semanticSync(r)
	a.reportRepairs(r)
	// Waits (16dxsr) are checked against this checkout: its branches and
	// tags, and this machine's load. Git is asked only when a wait asks.
	world := cond.Local(cwd, func() string { return gitbranch.DefaultBranch(cwd) })
	task.SetWorld(func() cond.State { return world })
	gd := r.Common
	c, e := cache.Open(r.Dir, cache.File(gd), gitCache{r})
	if e != nil {
		return nil, e
	}
	// One command reads the board once (44w1ev): List syncs, and the Store
	// keeps the result until it writes a task file itself.
	s := &task.Store{Root: r.Dir, Snapshot: true}
	s.Refresh = func() ([]task.Task, error) { return c.List(ctx) }
	// A write rereads only the files it wrote (44w1ev step 8).
	s.RefreshWritten = func(paths []string) ([]task.Task, error) { return c.ListAfterWrite(ctx, paths) }
	if !lazy {
		if _, e = s.Tasks(); e != nil {
			c.Close()
			return nil, e
		}
	}
	return &session{r: r, c: c, s: s, sync: a.syncSettings()}, nil
}
func (a *App) refreshExisting(ctx context.Context) error {
	cwd := a.Cwd
	if cwd == "" {
		cwd = "."
	}
	// The board lives in the main worktree, also seen from a linked one (065wwn).
	root, e := gitbranch.MainRoot(cwd)
	if e != nil {
		return nil
	}
	if _, e = os.Lstat(filepath.Join(root, TaskDir)); os.IsNotExist(e) {
		return nil
	} else if e != nil {
		return e
	}
	s, e := a.open(ctx)
	if e != nil {
		return e
	}
	return s.c.Close()
}

// Who takes a task (et85h1, decided by Jørgen 2026-11-16). The model is
// required: --model, otherwise HUG_MODEL; a person gives --model human. The
// name is optional: --as, otherwise HUG_USER, otherwise the harness session
// (jcode: the name in JCODE_SESSION_ID, session_<name>_...). Without a name
// the assignee is the model. git config user.name is never used: it names
// the person at the keyboard, not the agent doing the work.
type taker struct {
	Name, Model string
	// With is the active task this one is taken with (byj479), "" for none.
	With string
	// At is where the take happens (x1t1t1): detected from the working
	// directory, or --branch/--worktree.
	At task.Place
}

// harnessName is the session name the agent harness gives this process.
func harnessName(sessionID string) string {
	if id := strings.TrimSpace(sessionID); strings.HasPrefix(id, "session_") {
		if name, _, ok := strings.Cut(strings.TrimPrefix(id, "session_"), "_"); ok && name != "" {
			return name
		}
	}
	return ""
}

func (a *App) whoTakes(f flags) taker {
	t := taker{Name: strings.TrimSpace(f.get("as")), Model: a.takerModel(f)}
	if t.Name == "" {
		t.Name = a.envName()
	}
	return t
}

// doneFromTodoFix: done on a todo task is refused (done comes only from
// doing) and the fix is the take THIS taker can make now: with the task they
// are on when there is one (the tick's own line, 9psaxv), then done when
// every check is settled.
func (a *App) doneFromTodoFix(s *session, f flags, e error) error {
	var te *task.Error
	if !errors.As(e, &te) || te.Kind != "not-allowed" || te.ID == "" {
		return e
	}
	d, err := s.s.Get(te.ID)
	if err != nil || d.Task.State != "todo" {
		return e
	}
	who := a.whoTakes(f)
	ts, _ := s.s.Tasks()
	if fix := s.s.TakeHint(d.Task, task.Taker{Name: who.assignee(), Model: who.Model}, ts); fix != "" {
		te.Fix = fix
		// The close follows only when it would be accepted: with a check still
		// open done refuses at once, so the take alone is the fix.
		if task.AllSettled(d.Task) {
			te.Fix = joinFix(te.Fix, "hug task done "+d.Task.ID)
		}
	}
	return e
}

// takePlace is where a take happens: the working directory's branch and
// worktree, or --branch/--worktree.
func (a *App) takePlace(ctx context.Context, f flags) task.Place {
	at := placeOf(ctx, a.Cwd)
	if b := strings.TrimSpace(f.get("branch")); b != "" {
		at.Branch = b
	}
	if w := strings.TrimSpace(f.get("worktree")); w != "" {
		at.Worktree = w
	}
	return at
}

// envName is the name without --as: HUG_USER, else the harness session.
func (a *App) envName() string {
	if a.agentName != "" {
		return a.agentName
	}
	if n := strings.TrimSpace(a.getenv(env.User)); n != "" {
		return n
	}
	return harnessName(a.getenv("JCODE_SESSION_ID"))
}

// filterTag is the tag filter of ls, search, next and board: --tag, the one
// name (set and new say tag), or --label, which keeps working (nbgd6x).
func filterTag(f flags) string {
	if v := f.get("tag"); v != "" {
		return v
	}
	return f.get("label")
}

// readsStdin are the commands whose free text may be "-", read from stdin by
// textArg (a.textArg). Any other command given a "-" as an argument or a flag
// value refuses it in refuseDash: it would save a bare dash (k9xkvp).
var readsStdin = []string{
	"answer",
	"ask",
	"check",
	"design",
	"note",
	"request",
	"resolve",
	"wait",
}

// refuseDash is the one place a "-" meant as stdin is refused for a command
// that does not read it, whatever its text argument or flag is called.
func refuseDash(cmd string, f flags) error {
	if cmd == "help" {
		return nil
	}
	// A command that reads stdin reads it for its text argument only, and for
	// note's --handover: a "-" in any other flag is refused like elsewhere.
	reads := slices.Contains(readsStdin, cmd)
	dash := !reads && slices.Contains(f.args, "-")
	for k, vs := range f.values {
		if reads && cmd == "note" && k == "handover" {
			continue
		}
		dash = dash || slices.Contains(vs, "-")
	}
	if !dash {
		return nil
	}
	return usage("hug task "+cmd+" does not read - from stdin: it would save a bare dash, so nothing was done and nothing was saved",
		"hug task "+cmd+" --help (write the text as the argument; hug task note ID - < FILE keeps a long text on the task)")
}

// textArg is a text argument as given, or, when it is "-", the text read
// from stdin (41hhgn: an answer or a question spanning lines, pasted or
// piped, kept verbatim).
func (a *App) textArg(arg string) (string, error) {
	if arg != "-" {
		return arg, nil
	}
	text, err := textin.Stdin(a.In, `printf '%s' "the text" | hug task answer ID -`)
	var p *textin.Problem
	if errors.As(err, &p) {
		return "", usage(p.Problem, p.Fix)
	}
	return text, err
}

// actor is the name a command writes as, as take records it, without
// asking git where (whoTakes does): --as, HUG_USER, the session, else the
// model.
// newTaskPerson is who made the task hug task new makes, when it is a
// person (zgvvbz): the name hug.toml [people] knows, or any name run as
// --model human (HUG_MODEL too). "" for an agent: its task is nobody's
// request.
func (a *App) newTaskPerson(root string, f flags) string {
	who := a.actor(f)
	if who == "" {
		return ""
	}
	people, _ := task.People(root)
	if _, ok := task.PersonByName(people, who); ok || strings.EqualFold(a.takerModel(f), "human") {
		return who
	}
	return ""
}

func (a *App) actor(f flags) string {
	if n := strings.TrimSpace(f.get("as")); n != "" {
		return n
	}
	if n := a.envName(); n != "" {
		return n
	}
	return a.takerModel(f)
}

// takerModel is the model a command runs as: --model, else HUG_MODEL. When
// the harness set HUG_MODEL and --model names another model, HUG_MODEL wins
// (with HUG_EFFORT as its effort): the model's belief about itself is not
// evidence (33320s). modelDisagrees says so.
func (a *App) takerModel(f flags) string {
	m := strings.TrimSpace(f.get("model"))
	if h, hm := a.harnessModel(); hm && m != "" {
		if base, _, _ := strings.Cut(m, "/"); base != h {
			return a.harnessModelEffort(h)
		}
	}
	if m != "" {
		return m
	}
	return strings.TrimSpace(a.getenv(env.Model))
}

// harnessModel is HUG_MODEL (without an effort) when the harness set one:
// only a session hug team run started (HUG_TEAM_ROLE set) is the harness's;
// a person or another agent may export HUG_MODEL and keeps their --model.
func (a *App) harnessModel() (string, bool) {
	if strings.TrimSpace(a.getenv(env.TeamRole)) == "" {
		return "", false
	}
	h := strings.TrimSpace(a.getenv(env.Model))
	h, _, _ = strings.Cut(h, "/")
	return h, h != "" && h != "human"
}

func (a *App) harnessModelEffort(h string) string {
	if e := strings.TrimSpace(a.getenv(env.Effort)); e != "" {
		return h + "/" + e
	}
	return h
}

// modelDisagrees is the one line a command says when --model gave another
// model than HUG_MODEL: both are named, and the recorded one.
func (a *App) modelDisagrees(f flags) string {
	m := strings.TrimSpace(f.get("model"))
	if m == "" {
		return ""
	}
	if h, ok := a.harnessModel(); ok {
		if base, _, _ := strings.Cut(m, "/"); base != h {
			return "hug: --model " + m + " disagrees with HUG_MODEL=" + h + "; recording " + a.harnessModelEffort(h) + "\n"
		}
	}
	return ""
}

// assignee is the name the board records for t: the name, else the model.
func (t taker) assignee() string {
	if t.Name != "" {
		return t.Name
	}
	return t.Model
}

// identity is who --mine means: the same name take records.
func (a *App) identity(f flags) (string, error) {
	if who := a.whoTakes(f).assignee(); who != "" {
		return who, nil
	}
	return "", usage("--mine needs to know who you are: no --as, HUG_USER, agent session or model given", "hug task next --mine --as NAME (or set HUG_USER or HUG_MODEL)")
}

type flags struct {
	values map[string][]string
	args   []string
	// cmd is the command the flags are for: a wrong count names its usage
	// line and its help (pw0t19).
	cmd string
}

// allowedFlags are each command's flags beyond --json and --help, the
// list parse accepts and completion offers (5mmqjk).
var allowedFlags = map[string]string{
	"install":     "all-instances jcode-home dry-run",
	"uninstall":   "all-instances jcode-home dry-run",
	"new":         "type priority goal purpose principle details accept dep label tag top after as model",
	"ls":          "state type priority label tag mine jsonl epic release releases as model asked to cost",
	"search":      "state type priority label tag mine epic as model limit",
	"board":       "type priority label tag mine all epic wide as model",
	"next":        "type priority label tag mine epic as model",
	"take":        "as model branch worktree with estimate budget from reason",
	"strike":      "reason undo as model",
	"design":      "clear as model for show",
	"wait":        "as model on show until ci",
	"ask":         "as model to check show after top withdraw reason",
	"note":        "as model handover read-handover",
	"check":       "as model",
	"review":      "as model by show siblings why",
	"answer":      "as model",
	"request":     "as model task",
	"resolve":     "as model",
	"requests":    "all as model",
	"coordinator": "clear",
	"memory":      "",
	"done":        "reflect as model",
	"reflections": "all by-instruction",
	"tui":         "as model",
	"move":        "before after top",
	"plan":        "add drop after",
	"dep":         "add remove",
	"set":         "budget priority type label tag state title assignee parent goal purpose principle details accept move-check to expect",
	"import":      "dry-run cite cleanup model",
	"show":        "file",
	"lint":        "code summary",
	"sync":        "background-pass",
	"deduce":      "since",
	"land":        "as model allow-skip",
	"attach":      "name note replace safe-reason content",
	"people":      "name",
	"tags":        "",
	"models":      "",
	"defects":     "check",
	"upgrade":     "apply machine tags min",
	"file":        "",
}

// boolFlags take no value.
var boolFlags = []string{
	"json",
	"jsonl",
	"wide",
	"help",
	"mine",
	"asked",
	"releases",
	"cost",
	"top",
	"dry-run",
	"apply",
	"machine",
	"tags",
	"cleanup",
	"all-instances",
	"all",
	"replace",
	"summary",
	"undo",
	"read-handover",
	"clear",
	"by-instruction",
	"allow-skip",
	strings.TrimPrefix(SyncChildArg, "--"),
}

func parse(args []string, allowed string, optionalValue ...string) (flags, error) {
	f := flags{values: map[string][]string{}}
	valid := strings.Fields(allowed + " json help")
	for i := 0; i < len(args); i++ {
		v := args[i]
		if v == "--" {
			f.args = append(f.args, args[i+1:]...)
			break
		}
		if !strings.HasPrefix(v, "--") {
			f.args = append(f.args, v)
			continue
		}
		key, val, eq := strings.Cut(strings.TrimPrefix(v, "--"), "=")
		if !slices.Contains(valid, key) {
			e := task.Invalid("flag", key, valid)
			return f, usage("unknown flag --"+key+"; valid: --"+strings.Join(valid, ", --")+"; closest: --"+e.Closest, "hug task help")
		}
		if slices.Contains(boolFlags, key) {
			if eq && val != "true" {
				return f, usage("--"+key+" is a boolean flag", "hug task help")
			}
			f.values[key] = []string{"true"}
			continue
		}
		if !eq {
			i++
			if i >= len(args) || strings.HasPrefix(args[i], "--") {
				if slices.Contains(optionalValue, key) {
					// --code alone asks which codes there are (6neax1).
					i--
					f.values[key] = append(f.values[key], "")
					continue
				}
				return f, usage("missing value for --"+key, "hug task help")
			}
			val = args[i]
		}
		f.values[key] = append(f.values[key], val)
	}
	return f, nil
}
func (f flags) get(k string) string {
	v := f.values[k]
	if len(v) > 0 {
		return v[len(v)-1]
	}
	return ""
}
func (f flags) has(k string) bool { _, ok := f.values[k]; return ok }

// refCommands take a task ref as their first argument; refFlags take one
// as their value. Both accept task:ID, the form running text uses, and are
// turned into the bare id here so every reply and printed command shows
// the bare id and runs when pasted into a shell (xxvm6t).
var refCommands = []string{
	"show",
	"edit",
	"move",
	"take",
	"done",
	"drop",
	"wait",
	"ask",
	"resume",
	"review",
	"design",
	"answer",
	"request",
	"resolve",
	"check",
	"strike",
	"promote",
	"note",
	"dep",
	"set",
	"attach",
	"detach",
}
var refFlags = []string{"before", "after", "dep", "add", "remove", "parent", "epic"}

func bareRefs(cmd string, f *flags) {
	if cmd == "rebalance" {
		for i := range f.args {
			f.args[i] = task.BareRef(f.args[i])
		}
	} else if slices.Contains(refCommands, cmd) && len(f.args) > 0 {
		f.args[0] = task.BareRef(f.args[0])
	}
	for _, k := range refFlags {
		for i, v := range f.values[k] {
			f.values[k][i] = task.BareRef(v)
		}
	}
}
func (f flags) count(n int) error {
	if len(f.args) != n {
		return f.wrongCount(fmt.Sprintf("expected %d positional arguments, got %d", n, len(f.args)))
	}
	return nil
}

// wrongCount refuses a wrong number of positional arguments with the
// command's own usage line and its help as the fix (pw0t19: four sessions
// got 'fix: hug task help', which names no command).
func (f flags) wrongCount(problem string) error {
	if f.cmd == "" {
		return usage(problem, "hug task help")
	}
	line, _, _ := strings.Cut(commandHelp(f.cmd), "\n")
	return usage(problem+"; usage: "+line, "hug task "+f.cmd+" --help")
}

func taskJSON(t task.Task, root string, ts []task.Task) Reply {
	// A link to a request for several tasks reads as the request: its text
	// comes from the home (ec6z6j), so show and MCP need no second read.
	t.Requests = withHomes(ts, t.Requests)
	b, _ := json.Marshal(t)
	out := Reply{}
	_ = json.Unmarshal(b, &out)
	out["model"] = t.Model
	stageObjects(out, t)
	// Taken with another task (byj479): its id, and its title for show.
	if w := task.TakenWith(t); w != "" {
		out["doing_with"] = w
		if o, err := task.Resolve(ts, w); err == nil {
			out["doing_with_title"] = o.Title
		}
	}
	if t.Effort != "" {
		out["effort"] = t.Effort
	}
	out["goal"] = strings.TrimSpace(t.Goal)
	acceptance := []any{}
	for _, item := range t.Acceptance {
		// Three states (sfa8w4): open, ticked, struck (with the reason).
		a := map[string]any{"text": item.Text, "checked": item.Checked, "state": item.State()}
		if item.Struck {
			a["struck"], a["reason"] = true, item.Reason
			if item.StruckBy != "" {
				a["struck_by"] = item.StruckBy
			}
			if item.StruckOn != "" {
				a["struck_on"] = item.StruckOn
			}
		}
		acceptance = append(acceptance, a)
	}
	out["acceptance"] = acceptance
	// A finished task no separate review counted (33yvtg): hug says it, and
	// refuses nothing.
	if task.NotReviewed(t) {
		out["not_reviewed"] = true
	}
	// ticked/total, struck checks not counted (apqx10): ls, show and MCP say it.
	if done, total := t.Progress(); total > 0 {
		out["progress"] = fmt.Sprintf("%d/%d", done, total)
	}
	deps := []string{}
	for _, d := range t.Dependencies {
		v, e := task.ResolveDependency(ts, d.Ref)
		if e == nil {
			deps = append(deps, v.ID)
		} else {
			deps = append(deps, d.Ref)
		}
	}
	out["dependencies"] = deps
	out["dependency_details"] = task.DependencyDetails(t, ts)
	// Conditions (16dxsr), checked now: met or not, and what hug saw.
	if ws := task.Waits(t, ts); len(ws) > 0 {
		out["waits"] = ws
	} else {
		delete(out, "waits")
	}
	children := []Reply{}
	for _, c := range childIndexFor(ts)[strings.ToLower(t.ID)] {
		children = append(children, Reply{"id": c.ID, "title": c.Title, "state": c.State})
	}
	out["children"] = children
	out["notes"] = ""
	// Notes and Purpose, Principle and Details (jnaspy) come from
	// the parse that made t: ls fills them from the cache in one query
	// (FillTexts), as ls at 10,000 tasks read and parsed every file again
	// for them (44w1ev). A Task without them (one command about one task,
	// or a file changed since the cache saw it) reads its file.
	texts := t.Texts
	if texts == nil || !texts.Bodies {
		if b, e := sharefile.ReadFile(filepath.Join(root, filepath.FromSlash(t.Path))); e == nil {
			texts = task.Parse(t.Path, b).Task.Texts
		}
	}
	if texts != nil {
		for _, sec := range task.DescriptionSections {
			out[descriptionKey(sec)] = texts.Description[sec]
		}
		out["notes"] = texts.Notes
	}
	for _, k := range []string{"assignee", "labels", "aliases", "acceptance", "dependency_details"} {
		if out[k] == nil {
			out[k] = []any{}
		}
	}
	return out
}

// stageObjects puts each stage's own fields in an object named after the
// stage, beside "stage" (41hhgn, crab 00:44, from Statbus's agent: "show
// --json doesn't return waiting_for"; agents read the top level):
// "asked": {"what", "for", "check", "since", "by", "show"}, and the same
// for waiting, design, review and deferred, keyed without the stage
// prefix. The flat fields map keeps only the rest (doing_since, done_at
// ...). A stage's object is there when the file has its fields, also for
// a stage another outranks (a design question behind a dependency).
func stageObjects(out Reply, t task.Task) {
	fields, _ := out["fields"].(map[string]any)
	if len(fields) == 0 {
		return
	}
	for _, stage := range []string{"asked", "waiting", "design", "review", "deferred"} {
		obj := Reply{}
		for k, v := range fields {
			key, ok := strings.CutPrefix(k, stage+"_")
			if !ok {
				continue
			}
			if n, e := strconv.Atoi(fmt.Sprint(v)); e == nil && k == "asked_check" {
				obj[key] = n
			} else {
				obj[key] = v
			}
			delete(fields, k)
		}
		if len(obj) > 0 {
			out[stage] = obj
		}
	}
	if len(fields) == 0 {
		delete(out, "fields")
	}
}

func resultJSON(r task.Result, s *session) (Reply, error) {
	if r.Task.ID == "" {
		out := Reply{"changed": r.Changed, "next": r.Next, "renamed": r.Renamed}
		if r.Said != "" {
			out["message"] = r.Said
		}
		return out, nil
	}
	ts, e := s.s.Tasks()
	if e != nil {
		return nil, e
	}
	out := Reply{"task": taskJSON(r.Task, s.r.Dir, ts), "changed": r.Changed, "next": r.Next}
	if len(r.Warnings) > 0 {
		out["warnings"] = r.Warnings
	}
	// What the command says once (resume: what it waited on, 4tycwd).
	if r.Said != "" {
		out["message"] = r.Said
	}
	// Age lifted this pick (yh3hpt): said where next is seen.
	if r.Lifted != "" {
		out["lifted"] = r.Lifted
		if r.Said != "" {
			out["message"] = r.Lifted + "\n" + r.Said
		} else {
			out["message"] = r.Lifted
		}
	}
	if len(r.Renamed) > 0 {
		out["renamed"] = r.Renamed
		out["renames"] = r.Renames
	}
	return out, nil
}

// Execute performs exactly the same operation for shell and MCP callers.
func (a *App) Execute(ctx context.Context, args []string) (reply Reply, err error) {
	reply, err = a.execute(ctx, args)
	if err == nil {
		a.recordTouch(args, reply)
	}
	return reply, err
}

func (a *App) execute(ctx context.Context, args []string) (reply Reply, err error) {
	ctx = gitbranch.WithPaths(ctx) // one command: where git says the checkout is, asked once (bzyt7r)
	cmd := "help"
	if len(args) > 0 {
		cmd = args[0]
		args = args[1:]
		if cmd == "--help" || cmd == "--json" {
			args = append([]string{cmd}, args...)
			cmd = "help"
		}
	}
	// hug task mv moved a task to a group; groups are tags now (0r39a5),
	// so it is no command, and says what does its job.
	if cmd == "mv" {
		return nil, groupRefused(cmd, args)
	}
	if !slices.Contains(Commands, cmd) {
		e := task.Invalid("command", cmd, Commands)
		return nil, usage("unknown command "+cmd+"; valid: "+strings.Join(Commands, ", ")+"; closest: "+e.Closest, "hug task "+e.Closest+" --help")
	}
	var optional []string
	if cmd == "lint" {
		optional = []string{"code"}
	}
	if cmd == "defects" {
		optional = []string{"check"} // --check alone: a switch here (ask --check takes a value)
	}
	// Groups are tags now (0r39a5, Jørgen 2026-12-02): --group answers
	// with the tag flag that does the job.
	if e := groupRefused(cmd, args); e != nil {
		return nil, e
	}
	f, e := parse(args, allowedFlags[cmd], optional...)
	f.cmd = cmd
	if e != nil {
		// A flag mistake is fixed by that command's help, not the index.
		var u *UsageError
		if errors.As(e, &u) && u.Fix == "hug task help" && cmd != "help" {
			u.Fix = "hug task " + cmd + " --help"
		}
		return nil, e
	}
	// "hug task lint help", before or after flags, asks for lint's help,
	// like --help (6neax1: it said "expected 0 positional arguments").
	// Only for commands without positional arguments: "new help" is a title.
	noArgs := []string{"lint", "ls", "next", "sync", "types", "states", "init", "board", "setup", "tui", "upgrade"}
	if slices.Contains(noArgs, cmd) && len(f.args) == 1 && f.args[0] == "help" {
		f.args = nil
		f.values["help"] = []string{"true"}
	}
	if e = refuseDash(cmd, f); e != nil {
		return nil, e
	}
	bareRefs(cmd, &f)
	// In an agy shell, any command binds its conversation to its server
	// under the name it runs as (sqrsna), so requests reach it live.
	a.bindAgy(f)
	if f.has("help") || cmd == "help" {
		if e = a.refreshExisting(ctx); e != nil {
			return nil, e
		}
		target := cmd
		if cmd == "help" {
			if len(f.args) > 1 {
				return nil, f.wrongCount("help expects at most one command")
			}
			if len(f.args) == 0 {
				return Reply{"help": Help, "next": "hug task next"}, nil
			}
			target = f.args[0]
		}
		if !slices.Contains(Commands, target) {
			e := task.Invalid("command", target, Commands)
			return nil, usage("unknown command "+target+"; valid: "+strings.Join(Commands, ", ")+"; closest: "+e.Closest, "hug task help "+e.Closest)
		}
		return Reply{"help": commandHelp(target), "next": "hug task next"}, nil
	}
	if cmd == "states" {
		// The state and stage tree (6ephqk), from the one table in
		// task/states.go; reads no board.
		if e = f.count(0); e != nil {
			return nil, e
		}
		return Reply{"states": task.States, "transitions": task.Transitions, "states_text": task.StatesText(), "next": "hug task next"}, nil
	}
	if cmd == "types" {
		if e = a.refreshExisting(ctx); e != nil {
			return nil, e
		}
		if e = f.count(0); e != nil {
			return nil, e
		}
		return Reply{"types": task.TypeDescriptions, "next": "hug task next"}, nil
	}
	if cmd == "setup" {
		return a.runSetup(ctx, f)
	}
	if cmd == "land" {
		return a.runLand(ctx, f)
	}
	if cmd == "upgrade" && f.has("tags") {
		return a.runUpgradeTags(ctx, f)
	}
	if cmd == "upgrade" {
		return a.runUpgrade(ctx, f)
	}
	if cmd == "install" || cmd == "uninstall" {
		return a.runInstall(cmd, f)
	}
	if cmd == "sync" && f.has(strings.TrimPrefix(SyncChildArg, "--")) {
		return a.backgroundPass(ctx)
	}
	// Writes hold the board turn from reading to committing; take and sync
	// order their locks themselves (run, then turn), as a background pass does.
	writer := !readOnly[cmd] && cmd != "take" && cmd != "sync" && cmd != "tui" && cmd != "edit"
	// The TUI draws the cache's last board at once and syncs behind it
	// (vnyz8z): it opens lazily, as a write does.
	s, e := a.openBoard(ctx, writer || cmd == "tui")
	if e != nil {
		return nil, e
	}
	defer s.c.Close()
	// A hug older than its board (dx9vw2) writes nothing to it: every
	// command but a read stops here, before the board turn and any write
	// (take, tui, edit and sync write too). A read says it once and goes on.
	board, known, newer := a.newerBoard(s.r.Dir)
	// A board older than layout 3 (w40cmk) is written by nobody until hug
	// upgrade moves it: a write now would put a C/ID.md file beside
	// rank.id.slug.md ones. Reads go on; old boards read as before. sync
	// goes on too, so a clone can fetch a board another clone upgraded.
	// Only a board below layout 3 is looked at, and only its old-named
	// files count: a new board without hug.toml has none.
	if !newer && board < 3 && known >= 3 && !readOnly[cmd] && cmd != "sync" && cmd != "init" {
		ts, e := s.s.Tasks()
		if e != nil {
			return nil, e
		}
		old := 0
		for _, t := range ts {
			if task.OldName(t.Path) {
				old++
			}
		}
		if old > 0 {
			// crab 04:18: say in one line what the upgrade does, and send the
			// agent to the preview, so it reads before it applies.
			return nil, &OperationError{Problem: fmt.Sprintf("this board has layout %d (hug.toml on branch %s) and this hug writes layout %d: %d task files get fixed names (C/ID.md, rank in the file, a group folder a tag), one commit; it writes nothing until then", board, TaskBranch, known, old), Fix: "hug upgrade"}
		}
	}
	if newer {
		if !readOnly[cmd] {
			return nil, boardNewer(board, known)
		}
		msg := boardNewerText(board, known) + "; what it shows may be incomplete"
		if isJSON(args) || a.Out == a.Err {
			// --json and MCP (whose Out is stderr) carry it in the reply.
			defer func() {
				if reply != nil {
					reply["board_newer"] = Reply{"message": msg, "board": board, "hug": known, "fix": upgradeHug}
				}
			}()
		} else {
			fmt.Fprintln(a.Err, "warning: "+msg)
			fmt.Fprintln(a.Err, "fix: "+upgradeHug)
		}
	}
	// Every commit hug makes on the board names the model that made it, the
	// same one take records (t709he).
	// Only the model: whoTakes also asks git where the take happens (three
	// git processes), which no other command needs (44w1ev budget, CI run
	// 44059170996: ls 4.84 s over 4.8 s under -race).
	if m := a.takerModel(f); m != "" {
		s.r.Trailers = []string{"Model: " + m}
	}
	if line := a.modelDisagrees(f); line != "" && a.Err != nil {
		io.WriteString(a.Err, line)
	}
	// Who writes: the asker's own write marks an answer read (3jtfw9).
	s.s.Actor = a.actor(f)
	s.s.SessionOf = a.runSession(ctx, s, f)
	s.s.AncestorsOf = a.pigAncestors(s)
	s.s.NoSession = !slices.Contains([]string{"take", "check", "done", "review"}, cmd)
	s.s.Model = a.takerModel(f)
	if cmd == "take" || cmd == "set" {
		if err := parseAmounts(f); err != nil {
			return nil, err
		}
	}
	// What it writes, as the command reads: the outcome of an answer it
	// acts on (41hhgn check 11). Text arguments are cut, "-" (stdin) named.
	s.s.Action = actionLine(cmd, f.args)
	if writer {
		defer s.turn()()
		// A sync killed mid-rebase is ended before the first read, under
		// the turn (fcf4fg): it stopped every write until someone ran git.
		if e = s.r.Recover(); e != nil {
			return nil, e
		}
		// The first read happens under the turn: a background rebase
		// cannot move task files between this command reading and
		// committing them.
		s.s.Invalidate()
	}
	// A timed wait whose date has come ends on this read (z2vmte), before
	// the command sees the board. Not on a board newer than this hug.
	if _, _, newer := a.newerBoard(s.r.Dir); !newer && cmd != "tui" {
		if ts, e := s.s.Tasks(); e == nil {
			s.wakeDue(ts, writer)
			if err := a.budgetGate(ctx, s, ts, cmd, f); err != nil {
				return nil, err
			}
		}
	} else if !newer {
		s.wakeDue(s.c.Listed(), false)
	}
	// Reads bring in other clones' changes: a background pass when the last
	// is stale (a lock try and a stat; it never waits on git or the network).
	defer s.nudgeIfStale()
	defer func() {
		if reply != nil && err == nil {
			s.syncStatus(reply)
		}
		// Every next reply, the empty queue and the stale one too, names
		// a fresh upgrade (8dmgp2).
		if cmd == "next" {
			if l := s.upgradedLine(time.Now()); l != "" {
				var te *task.Error
				if reply != nil && err == nil {
					reply["upgraded"] = l
				} else if errors.As(err, &te) {
					te.Upgraded = l
				}
			}
		}
	}()
	if cmd == "people" {
		return a.runPeople(ctx, s, f)
	}
	if cmd == "tags" {
		return a.runTags(s, f)
	}
	if cmd == "coordinator" {
		return a.runCoordinator(s, f)
	}
	if cmd == "memory" {
		return a.runMemory(s, f)
	}
	if cmd == "plan" {
		return a.runPlan(s, f)
	}
	if cmd == "requests" {
		return a.runRequests(s, f)
	}
	if cmd == "models" {
		return a.runModels(ctx, s, f)
	}
	if cmd == "defects" {
		return a.runDefects(ctx, s, f)
	}
	empty := func() (Reply, error) {
		ts, e := s.s.Tasks()
		if e != nil {
			return nil, e
		}
		next := "hug task new \"title\" --goal \"outcome\" --accept \"observable check\""
		if r, e := task.Next(ts, task.Filter{}); e == nil {
			next = r.Next
		}
		return Reply{"next": next}, nil
	}
	filter := task.Filter{Type: f.get("type"), Priority: f.get("priority"), Label: filterTag(f), State: f.get("state"), Release: f.get("release")}
	if ep := f.get("epic"); ep != "" {
		ts, e := s.s.Tasks()
		if e != nil {
			return nil, e
		}
		t, e := task.Resolve(ts, ep)
		if e != nil {
			return nil, e
		}
		filter.Epic = t.ID
	}
	if f.has("mine") {
		filter.Mine, e = a.identity(f)
		if e != nil {
			return nil, e
		}
	}
	// A filter value may start with ! (7zg9mf): every task but those. Only
	// the commands that filter take it; new and set write the value.
	negatable := slices.Contains([]string{"ls", "search", "next", "board"}, cmd)
	bare := func(v string) (string, string) {
		if base, not := task.Not(v); not && negatable {
			return base, "!"
		}
		return v, ""
	}
	if typ, not := bare(filter.Type); filter.Type != "" && !slices.Contains(task.Types, typ) {
		e := task.Invalid("type", filter.Type, task.Types)
		e.Fix = "hug task " + cmd + " --type " + e.Closest
		if not != "" {
			// Quoted: an interactive shell expands a bare !.
			e.Fix = "hug task " + cmd + " --type '!" + e.Closest + "'"
		}
		if cmd == "set" && len(f.args) == 1 {
			if d, err := s.s.Get(f.args[0]); err == nil {
				e.ID = d.Task.ID
				e.Fix = "hug task set " + d.Task.ID + " --type " + e.Closest
			}
		}
		if cmd == "new" {
			e.Fix = `hug task new "title" --goal "outcome" --accept "observable check" --type ` + e.Closest
		}
		return nil, e
	}
	if state, not := bare(filter.State); filter.State != "" && !slices.Contains(task.StateList, state) {
		e := task.Invalid("state", filter.State, task.StateList)
		e.Fix = "hug task ls --state " + e.Closest
		if not != "" {
			e.Fix = "hug task ls --state '!" + e.Closest + "'"
		}
		if cmd == "set" && len(f.args) == 1 {
			if d, err := s.s.Get(f.args[0]); err == nil {
				e.ID = d.Task.ID
				e.Fix = "hug task set " + d.Task.ID + " --state " + e.Closest
			}
		}
		return nil, e
	}
	var r task.Result
	var doneNow bool     // hug task done changed this task to done just now
	var handoverNow bool // hug task note --handover wrote its note (tm86js)
	var verdict bool     // hug task answer just answered a review (mmmpk9)
	var noteText string  // what a note wrote
	var wroteText string // the text a note, ask, answer, request or resolve stored (7df33r)
	var wroteN int       // the question an answer answered, read before the write (7df33r)
	// requested is the selection a request named (ec6z6j), for its commit.
	var requested string
	// setBefore is the task before a set, so the reply says what it wrote
	// (zdgw60).
	var setBefore *setSnapshot
	var fileOld, fileNew string // file rename: the names for its commit line
	// setWarn: what set says besides what it wrote (cahk58).
	var setWarn []string
	var tagSays []string // what set --tag did, when it was the only field (hthb2n)
	tagOnly := false
	newWithTag := false // hug task new was given a tag or label (np32aj)
	// reviewStarted: a check's tick handed the task to review (5yh7hr).
	var reviewStarted bool
	// siblingsGiven: hug task review was given its siblings word (d4tcja);
	// the reviewer gets the line even when the task was already in review.
	var siblingsGiven bool
	switch cmd {
	case "init":
		if e = f.count(0); e != nil {
			return nil, e
		}
		// A new board is this hug's layout (dx9vw2); a board with tasks
		// keeps its own, which hug upgrade moves.
		if board, known, _ := a.newerBoard(s.r.Dir); board < known {
			ts, e := s.s.Tasks()
			if e != nil {
				return nil, e
			}
			if len(ts) == 0 {
				path := filepath.Join(s.r.Dir, task.ConfigName)
				b, e := os.ReadFile(path)
				if e != nil && !os.IsNotExist(e) {
					return nil, e
				}
				if e = os.WriteFile(path, []byte(task.WithFormat(task.WithLayout(string(b), known), task.Format)), 0o644); e != nil {
					return nil, e
				}
			}
		}
		e = s.commit("hug task init")
		if e == nil {
			e = s.r.EnsureFirstCommit("hug task init")
		}
		if e != nil {
			return nil, e
		}
		// Say what exists now: branch, worktree and its first commit.
		reply, e := empty()
		head, _ := s.r.Head()
		remote := s.r.Remote
		if remote == "" {
			remote = "(none: tasks stay local until a remote exists)"
		}
		reply["message"] = fmt.Sprintf("tasks on branch %s, worktree %s, head %s, remote %s", s.r.Branch, s.r.Dir, shortHash(head), remote)
		reply["branch"], reply["worktree"], reply["head"] = s.r.Branch, s.r.Dir, head
		reply["next"] = "hug task new \"title\" --goal \"...\" --accept \"observable check\""
		return reply, e
	case "ls":
		if e = f.count(0); e != nil {
			return nil, e
		}
		ts, e := s.s.Tasks()
		if e != nil {
			return nil, e
		}
		if e = s.c.FillTexts(ctx, ts); e != nil {
			return nil, e
		}
		if f.has("releases") {
			return releasesReply(ts), nil
		}
		// --asked (fthher): the open questions asked of the caller, or of
		// --to NAME, one row per question, on the tasks the filters keep.
		if f.has("asked") {
			return a.lsAsked(ctx, s, f, filter, ts)
		}
		if to := f.get("to"); to != "" {
			return nil, usage("--to names whose questions ls --asked lists; it needs --asked", "hug task ls --asked --to "+to)
		}
		// --cost (fg2ngt): each task's PiG spend, and the unattributed.
		var spends []piglog.Spend
		if f.has("cost") {
			spends = a.spends(s)
			// A filtered-out task still owns its calls. Only unknown IDs
			// join the unattributed bucket.
			known := make(map[string]bool, len(ts))
			for _, t := range ts {
				known[t.ID] = true
			}
			for i, row := range spends {
				if !known[row.Task] {
					spends[i].Task = ""
				}
			}
			spends = piglog.Merge(spends)
		}
		out := []Reply{}
		var people []task.Person
		if f.has("jsonl") {
			people, _ = task.People(s.r.Dir)
		}
		for _, t := range ts {
			if !matchesFilter(t, filter, ts) {
				continue
			}
			tj := taskJSON(t, s.r.Dir, ts)
			// What the reviews cover costs git; only the machine reading
			// (hug team run's poke) asks for it.
			if f.has("jsonl") {
				coverFields(tj, s.r.Dir, t, people)
			}
			if f.has("cost") {
				tj["cost"] = costReply(piglog.Of(spends, t.ID))
			}
			out = append(out, tj)
		}
		// The plan (pyb4x1) comes first, numbered by its place in the
		// whole plan; the rest keep their order.
		if plan := task.PlanIDsOf(ts); len(plan) > 0 {
			out = planFirst(out, plan)
		}
		reply, e := empty()
		if f.has("cost") {
			reply["unattributed"] = costReply(piglog.Of(spends, ""))
			reply["members"] = costReply(byMember(spends))
		}
		if len(out) > 0 {
			reply["next"] = "hug task show " + out[0]["id"].(string)
		}
		reply["tasks"] = out
		return reply, e
	case "search":
		return a.search(ctx, s, f, filter)
	case "show":
		if e = f.count(1); e != nil {
			return nil, e
		}
		if name := f.get("file"); name != "" {
			b, e := s.s.ReadFile(f.args[0], name)
			if e != nil {
				return nil, e
			}
			return Reply{"file": name, "content": string(b), "next": "hug task show " + f.args[0]}, nil
		}
		d, e := s.s.Get(f.args[0])
		if e != nil {
			return nil, e
		}
		ts, e := s.s.Tasks()
		if e != nil {
			return nil, e
		}
		_, files, e := s.s.Files(d.Task.ID)
		if e != nil {
			return nil, e
		}
		if files == nil {
			files = []task.File{}
		}
		tj := taskJSON(d.Task, s.r.Dir, ts)
		// Only show: ls builds taskJSON for every task, and the dependents
		// of each would grow with the board squared (bench: ls at 10,000).
		tj["dependent_details"] = task.Dependents(d.Task, ts)
		spend := piglog.Of(a.spends(s), d.Task.ID)
		people, _ := task.People(s.r.Dir)
		if report := budgetReport(d.Task, spend, people); report != nil {
			tj["spending"] = report
		}
		if rows := costReply(spend); len(rows) > 0 {
			tj["cost"] = rows
		}
		return Reply{"task": tj, "files": files, "next": task.NextOf(d, s.r.Dir, s.s.Actor)}.withLint(s, d.Task), nil
	case "attach":
		if len(f.args) < 2 && !(len(f.args) == 1 && f.has("content")) {
			return nil, usage("attach needs a task and at least one file", `hug task attach ID FILE... [--name NAME] [--note "what this shows"] [--replace]`)
		}
		if f.has("name") && !f.has("content") && len(f.args) != 2 {
			return nil, usage("--name renames one file; attach one file at a time with --name", "hug task attach "+f.args[0]+" FILE --name NAME")
		}
		// Read and check every file first, so a refusal writes nothing.
		var ins []attachIn
		if f.has("content") {
			if f.get("name") == "" || len(f.args) != 1 {
				return nil, usage("--content needs --name and no file arguments", "hug task attach ID --content TEXT --name NAME")
			}
			b := []byte(f.get("content"))
			if e := task.CheckText(f.get("name"), b); e != nil {
				return nil, e
			}
			if hint := secretHint(b); hint != "" && f.get("safe-reason") == "" {
				return nil, &OperationError{Problem: f.get("name") + " looks like it may contain a secret (" + hint + ")", Fix: "remove it, or attach again with safe_reason"}
			}
			ins = append(ins, attachIn{f.get("name"), b})
		}
		for _, path := range f.args[1:] {
			ins2, e := readAttach(path, f.get("name"))
			if e != nil {
				return nil, e
			}
			for _, x := range ins2 {
				if e := task.CheckText(x.name, x.b); e != nil {
					return nil, e
				}
				if hint := secretHint(x.b); hint != "" && f.get("safe-reason") == "" {
					return nil, &OperationError{Problem: x.name + " looks like it may contain a secret (" + hint + ")",
						Fix: "remove it, or attach again with --safe-reason \"why this is safe\""}
				}
				ins = append(ins, x)
			}
		}
		var results []task.AttachResult
		for _, x := range ins {
			res, ar, e := s.s.Attach(f.args[0], x.name, x.b, f.get("note"), f.has("replace"))
			if e != nil {
				return nil, e
			}
			r = res
			results = append(results, ar)
		}
		if e = s.commit("hug task attach " + r.Task.ID); e != nil {
			return nil, e
		}
		reply, e := resultJSON(r, s)
		if e != nil {
			return nil, e
		}
		reply["attached"] = results
		reply["next"] = "hug task show " + r.Task.ID
		reply.withLint(s, r.Task)
		briefWrite(reply, "attach", f, r, "", 0)
		return reply, nil
	case "detach":
		if e = f.count(2); e != nil {
			return nil, e
		}
		r, e = s.s.Detach(f.args[0], f.args[1])
	case "file":
		if len(f.args) == 0 || f.args[0] != "rename" {
			return nil, f.wrongCount("file needs a subcommand: rename")
		}
		if len(f.args) != 4 {
			return nil, f.wrongCount("file rename needs a task, the file's name and its new name")
		}
		fileOld, fileNew = f.args[2], f.args[3]
		r, e = s.s.RenameFile(task.BareRef(f.args[1]), fileOld, fileNew)
	case "next":
		if e = f.count(0); e != nil {
			return nil, e
		}
		filter.Me = a.actor(f)
		filter.Coordinator, _ = task.Coordinator(s.r.Dir)
		// My stale tasks come first, each with its step (fxd9xd check 3);
		// with none, next --mine reads as before.
		if filter.Mine != "" {
			st, _, e := s.staleOf(ctx, a.Cwd, filter.Mine)
			if e != nil {
				return nil, e
			}
			if len(st) > 0 {
				return staleReply(filter.Mine, st), nil
			}
			// The coordinator's next names the tasks of owners who are gone
			// (stale-owner left lint, fxd9xd): hug task sync hands them over.
			if filter.Coordinator != "" && strings.EqualFold(filter.Coordinator, filter.Mine) {
				if r := s.goneOwners(a, filter.Coordinator); r != nil {
					return r, nil
				}
			}
		}
		if ts, te := s.s.Tasks(); te == nil {
			if listed := a.defectTasks(ctx, s, ts); len(listed) > 0 {
				set := map[string]bool{}
				for id := range listed {
					set[strings.ToLower(id)] = true
				}
				filter.Defects = &set
			}
		}
		r, e = s.s.Next(filter)
	case "lint":
		if len(f.args) > 1 {
			return nil, f.wrongCount("lint takes at most one task")
		}
		mode, code, e := lintFlags(f)
		if e != nil {
			return nil, e
		}
		fs, e := s.boardFindings(ctx, a.Cwd)
		if e != nil {
			return nil, e
		}
		// hug task lint ID: every finding of that task in detail, with the
		// one combined fix (fkpyg3). A closed task is history (t01kqm).
		if len(f.args) == 1 {
			d, e := s.s.Get(f.args[0])
			if e != nil {
				return nil, e
			}
			if st := d.Task.State; st == "done" || st == "dropped" {
				return Reply{"message": d.Task.ID + " is " + d.Task.State + ": lint judges open tasks only", "next": "hug task show " + d.Task.ID}, nil
			}
			mine := forTask(fs, d.Task)
			if code != "" {
				mine = withCode(mine, code)
			}
			reply, e := empty()
			if e != nil {
				return nil, e
			}
			reply = lintReply(reply, mine, "detail", code)
			reply["next"] = task.NextAt(d.Task, s.r.Dir, s.s.Actor)
			if len(mine) > 0 {
				reply["next"] = task.CombinedFix(d.Task.ID, mine)
			}
			return reply, nil
		}
		// Lint judges open tasks only (t01kqm): done and dropped tasks are
		// history, neither shown nor counted.
		ts, e := s.s.Tasks()
		if e != nil {
			return nil, e
		}
		fs = task.Judged(fs, ts)
		if code != "" {
			fs = withCode(fs, code)
		}
		reply, e := empty()
		if e != nil {
			return nil, e
		}
		reply = lintReply(reply, fs, mode, code)
		return reply, nil
	case "deduce":
		if e = f.count(0); e != nil {
			return nil, e
		}
		ds, e := s.deduce(ctx, s.r.Root, f.get("since"))
		if e != nil {
			return nil, e
		}
		return deduceReply(ds), nil
	case "sync":
		if e = f.count(0); e != nil {
			return nil, e
		}
		if e = s.syncNow(); e != nil {
			return nil, e
		}
		s.s.Invalidate() // the pull may have changed task files
		// What the main line and tags say, on the pulled board (g9dg32).
		release := s.turn()
		ds, e := s.deduce(ctx, s.r.Root, "")
		// Tasks of workers whose sessions ended go to the coordinator
		// (yf39ya check 4); the coordinator's next --mine names this command.
		var hs []task.Handover
		if e == nil {
			hs, e = s.handover(a)
		}
		release()
		if e != nil {
			return nil, e
		}
		if len(ds) == 0 && len(hs) == 0 {
			return empty()
		}
		if e = s.syncNow(); e != nil {
			return nil, e
		}
		reply := deduceReply(ds)
		if len(hs) > 0 {
			lines := make([]string, len(hs))
			for i, h := range hs {
				lines[i] = h.ID + ": " + h.Line()
			}
			reply["handovers"] = lines
			msg, _ := reply["message"].(string)
			if len(ds) == 0 {
				msg = ""
			}
			reply["message"] = strings.TrimPrefix(msg+"\n"+strings.Join(lines, "\n"), "\n")
		}
		return reply, nil
	case "new":
		if e = f.count(1); e != nil {
			return nil, e
		}
		by := a.newTaskPerson(s.r.Dir, f)
		// --tag at birth (np32aj): the checks set --tag makes, then a label.
		labels := append([]string(nil), f.values["label"]...)
		for _, tag := range f.values["tag"] {
			name := strings.TrimSpace(tag)
			if e = task.CheckTagWord("", name, "hug task new "+shellQuote(f.args[0])+" --tag "); e != nil {
				return nil, e
			}
			if name == "" {
				return nil, usage("--tag needs a tag: NAME", "hug task new "+shellQuote(f.args[0])+" --tag NAME")
			}
			if !slices.Contains(labels, name) {
				labels = append(labels, name)
			}
		}
		newWithTag = len(labels) > 0
		r, e = s.s.New(task.NewOptions{By: by, Title: f.args[0], Goal: f.get("goal"), Purpose: f.get("purpose"), Principle: f.get("principle"), Details: f.get("details"), Type: f.get("type"), Priority: f.get("priority"), Acceptance: f.values["accept"], Deps: f.values["dep"], Labels: labels, Top: f.has("top"), After: f.get("after"), Pattern: true})
	case "take":
		if e = f.count(1); e != nil {
			return nil, e
		}
		who := a.whoTakes(f)
		// An Antigravity or PiG agent takes as the name it chose (grw097,
		// crab ruling a): never the model every conversation of it shares.
		if who, e = a.agentTaker(ctx, f, who, f.args[0]); e != nil {
			return nil, e
		}
		// Where the take happens (x1t1t1): asked of git for take only, not
		// for every command that needs a name (three git processes: 0sbvnq).
		who.At = a.takePlace(ctx, f)
		who.With = f.get("with")
		if f.has("from") {
			who.At.From, who.At.Reason = strings.TrimSpace(f.get("from")), strings.TrimSpace(f.get("reason"))
			if who.At.From == "" || who.At.Reason == "" {
				fix := "hug task take " + f.args[0] + " --from OWNER --reason \"why\""
				if who.At.From != "" {
					fix = "hug task take " + f.args[0] + " --from " + who.At.From + " --reason \"why\""
				}
				if who.Name != "" {
					fix += " --as " + who.Name
				}
				if who.Model != "" {
					fix += " --model " + who.Model
				}
				return nil, usage("--from hands a task over and needs --from OWNER and --reason: who holds it now, and why it moves", fix)
			}
		} else if f.has("reason") {
			return nil, usage("--reason goes with --from: take ID --from OWNER --reason \"why\" hands a doing task over", "hug task take "+f.args[0]+" --from OWNER --reason \"why\"")
		}
		who.At.Estimate, who.At.Budget = f.get("estimate"), f.get("budget")
		r, e = a.take(ctx, s, f.args[0], who)
	case "dep":
		if e = f.count(1); e != nil {
			return nil, e
		}
		if !f.has("add") && !f.has("remove") {
			return nil, usage("dep needs --add REF or --remove REF", "hug task dep "+f.args[0]+" --help")
		}
		r, e = changeDependencies(s.s, f.args[0], f.values["add"], f.values["remove"])
	case "done", "drop":
		if cmd == "drop" {
			// A reason is required (6ephqk): it becomes dropped_reason.
			if len(f.args) == 1 {
				return nil, usage("drop needs a reason: why this task will never be done", "hug task drop "+f.args[0]+` "duplicate of OTHER"`)
			}
			if e = f.count(2); e != nil {
				return nil, e
			}
		} else if e = f.count(1); e != nil {
			return nil, e
		}
		if cmd == "done" {
			if e = a.refuseDoneWhileRowsStand(ctx, s, f.args[0]); e != nil {
				return nil, e
			}
			r, e = s.s.Done(f.args[0])
			e = a.doneFromTodoFix(s, f, e)
			doneNow = e == nil && r.Changed
			// The reflection is stored only once done succeeded (tb0dra):
			// a blocked done keeps the answer for the next try. No answer is
			// recorded too (2k68eg), so the answer rate shows.
			if e == nil {
				who := a.whoTakes(f).assignee()
				if who == "" {
					who = strings.Join(r.Task.Assignee, ", ")
				}
				var rr task.Result
				if rr, e = s.s.SetReflection(r.Task.ID, f.get("reflect"), who, task.Now()); e == nil && rr.Changed {
					r = rr
				}
			}
		} else {
			r, e = s.s.Drop(f.args[0], f.args[1])
		}
	case "wait":
		// A question to a person is its own stage (41hhgn, Jørgen 23:48):
		// --on NAME is refused, with the command that asks.
		if who := strings.TrimSpace(f.get("on")); who != "" || f.has("show") {
			if who == "" {
				who = "NAME"
			}
			q := "the question"
			if len(f.args) > 1 {
				q = f.args[1]
			}
			ref := "ID"
			if len(f.args) > 0 {
				ref = f.args[0]
			}
			return nil, usage("wait is for things with no person to answer (CI, a release); a question to a person is hug task ask", "hug task ask "+ref+" --to "+who+" "+shellQuote(q))
		}
		// --ci RUN (h31csj): the wait names a CI run; hug team run checks it
		// with gh and wakes the member's session when the run has finished.
		if run := strings.TrimSpace(f.get("ci")); run != "" {
			if len(f.args) == 0 {
				return nil, usage("wait needs a task", "hug task wait ID --ci "+run)
			}
			if _, err := strconv.ParseUint(run, 10, 64); err != nil {
				return nil, usage("--ci takes a CI run id (digits), not "+strconv.Quote(run), "hug task wait "+f.args[0]+" --ci 50608783763")
			}
			if len(f.args) > 1 {
				if e = f.count(2); e != nil {
					return nil, e
				}
			}
			text := "CI run " + run
			if len(f.args) > 1 && strings.TrimSpace(f.args[1]) != "" {
				text = f.args[1]
			}
			if r, e = s.s.WaitUntil(f.args[0], text, strings.TrimSpace(f.get("until")), a.whoTakes(f).assignee()); e == nil {
				r, e = s.s.AddDependencies(f.args[0], []string{"when ci run " + run + " finished"})
			}
			break
		}
		if len(f.args) == 1 {
			return nil, usage("wait needs what it waits on", "hug task wait "+f.args[0]+` "CI run 123"`)
		}
		if e = f.count(2); e != nil {
			return nil, e
		}
		var waitOn string
		if waitOn, e = a.textArg(f.args[1]); e != nil {
			return nil, e
		}
		r, e = s.s.WaitUntil(f.args[0], waitOn, strings.TrimSpace(f.get("until")), a.whoTakes(f).assignee())
	case "ask":
		if len(f.args) > 0 && f.args[0] == "order" {
			// hug task ask order --to NAME [--top] ID[#N] ...: the order the
			// questions to NAME are shown in (s789h7). Not an ask: nothing is
			// delivered and no question is written.
			var refs []task.QuestionRef
			for _, v := range f.args[1:] {
				id, num, hasN := strings.Cut(strings.TrimPrefix(v, "task:"), "#")
				ref := task.QuestionRef{ID: id}
				if hasN {
					n, err := strconv.Atoi(num)
					if err != nil || n < 1 {
						return nil, usage("ask order takes ID#N, N a question number: "+strconv.Quote(v), "hug task ls --asked --to "+f.get("to"))
					}
					ref.N = n
				}
				refs = append(refs, ref)
			}
			if strings.TrimSpace(f.get("to")) == "" || len(refs) == 0 {
				return nil, usage("ask order needs whose questions and which, in the order wanted", "hug task ask order --to NAME ID#N ID#N")
			}
			r, e = s.s.OrderQuestions(f.get("to"), refs, f.has("top"))
			cmd = "ask order"
			break
		}
		if f.has("withdraw") {
			// hug task ask ID --withdraw K [--reason "..."] (fk62dv): the
			// asker, or the coordinator, withdraws open question K. Not an
			// ask: nothing is delivered.
			if e = f.count(1); e != nil {
				return nil, e
			}
			n, err := strconv.Atoi(strings.TrimSpace(f.get("withdraw")))
			if err != nil || n < 1 {
				return nil, usage("--withdraw takes a question number (1, 2, ...), not "+strconv.Quote(f.get("withdraw")), "hug task show "+f.args[0])
			}
			if e = a.agentCheck(ctx, "ask", f.args[0]); e != nil {
				return nil, e
			}
			r, e = s.s.Withdraw(f.args[0], n, a.whoTakes(f).assignee(), f.get("reason"))
			cmd = "ask withdraw"
			break
		}
		if len(f.args) == 1 {
			return nil, usage("ask needs the question", "hug task ask "+f.args[0]+` --to NAME - <<'Q'`)
		}
		if e = f.count(2); e != nil {
			return nil, e
		}
		if e = a.agentCheck(ctx, "ask", f.args[0]); e != nil {
			return nil, e
		}
		q := task.Question{What: f.args[1], For: f.get("to"), Show: f.get("show"), Top: f.has("top")}
		if v := strings.TrimSpace(f.get("check")); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 {
				return nil, usage("--check takes a check number (1, 2, ...), not "+strconv.Quote(v), "hug task show "+f.args[0])
			}
			q.Check = n
		}
		text, err := a.textArg(q.What)
		if err != nil {
			return nil, err
		}
		q.What = text
		wroteText = text
		if e = s.denseQuestion("ask", f.args[0], "--to", q.For, text, keptFlags(f, "check", "show", "after", "top")); e != nil {
			return nil, e
		}
		if e = s.readyToHand("ask", f.args[0], q.For, false); e != nil {
			return nil, e
		}
		r, e = s.s.AskAfter(f.args[0], q, strings.TrimSpace(f.get("after")), a.whoTakes(f).assignee())
	case "resume":
		if e = f.count(1); e != nil {
			return nil, e
		}
		r, e = s.s.Resume(f.args[0])
	case "review":
		// Asking for a review (6w0gve): the owner keeps the task,
		// doing/review with review_by, and answer brings it back.
		if e = f.count(1); e != nil {
			return nil, e
		}
		if strings.TrimSpace(f.get("by")) == "" {
			return nil, usage("review needs who reviews: --by NAME", "hug task review "+f.args[0]+" --by NAME")
		}
		if e = s.readyToHand("review", f.args[0], f.get("by"), false); e != nil {
			return nil, e
		}
		if siblingsGiven, e = a.reviewSiblings(ctx, s, f); e != nil {
			return nil, e
		}
		r, e = s.s.Review(f.args[0], f.get("by"), f.get("show"))
	case "answer":
		if len(f.args) == 1 {
			return nil, usage("answer needs the answer", "hug task answer "+f.args[0]+` "the answer"`)
		}
		// answer ID N TEXT answers question N (q2adr8); answer ID TEXT the
		// only open one.
		qn, at := 0, 1
		if len(f.args) == 3 {
			n, err := strconv.Atoi(f.args[1])
			if err != nil || n < 1 {
				return nil, usage("answer takes ID, the question's number and the answer: "+strconv.Quote(f.args[1])+" is not a question number", "hug task show "+f.args[0])
			}
			qn, at = n, 2
		} else if e = f.count(2); e != nil {
			return nil, e
		}
		if e = a.agentCheck(ctx, "answer", f.args[0]); e != nil {
			return nil, e
		}
		text, err := a.textArg(f.args[at])
		if err != nil {
			return nil, err
		}
		// A review verdict (mmmpk9): the task is in review when the answer
		// comes, so hug leaves the restart marker as done does.
		if d, ge := s.s.Get(f.args[0]); ge == nil {
			verdict = d.Task.Stage == "review"
			// An engineer who answers a review while its own task is active
			// keeps its session: the marker would cut that work off.
			if member, ok := piginbox.TeamMember(a.getenv); verdict && ok {
				if ts, te := s.s.Tasks(); te == nil {
					if _, busy := s.s.Active(member, d.Task.ID, ts); busy {
						verdict = false
					}
				}
			}
		}
		wroteText = text
		// The number comes from what was answered, never from comparing texts:
		// two answers may read alike ("yes").
		if wroteN = qn; wroteN == 0 {
			if d, ge := s.s.Get(f.args[0]); ge == nil {
				if open := task.OpenQuestions(d.Task); len(open) == 1 {
					wroteN = open[0].N
				}
			}
		}
		r, e = s.s.AnswerQuestion(f.args[0], qn, text, a.actor(f))
		verdict = verdict && e == nil
	case "design":
		if f.has("clear") {
			if e = f.count(1); e != nil {
				return nil, e
			}
			r, e = s.s.Design(f.args[0], "", "", "")
		} else {
			if len(f.args) == 1 {
				return nil, usage("design needs the question, or --clear when it is answered", "hug task design "+f.args[0]+` "the question" --for NAME`)
			}
			if e = f.count(2); e != nil {
				return nil, e
			}
			text, err := a.textArg(f.args[1])
			if err != nil {
				return nil, err
			}
			if strings.TrimSpace(text) == "" {
				return nil, usage("design needs the question, and the text read is empty", "hug task design "+f.args[0]+" --for NAME - <<'Q'")
			}
			f.args[1] = text
			if who := strings.TrimSpace(f.get("for")); who != "" {
				if e = s.denseQuestion("design", f.args[0], "--for", who, text, keptFlags(f, "show")); e != nil {
					return nil, e
				}
				if e = s.readyToHand("design", f.args[0], who, true); e != nil {
					return nil, e
				}
			}
			r, e = s.s.DesignShowing(f.args[0], f.args[1], a.whoTakes(f).assignee(), f.get("for"), f.get("show"))
		}
	case "request":
		// hbgybn: a person's request on a task, verbatim; "-" reads stdin.
		// ec6z6j: one request for several tasks: ID1,ID2 and/or --task ID
		// (repeatable), written once on the first, a link on each other.
		refs := f.values["task"]
		args := f.args
		if len(refs) == 0 || len(args) == 2 {
			if len(args) == 0 {
				return nil, usage("request needs a task and the request", `hug task request ID "what you want changed"`)
			}
			refs = append(strings.Split(args[0], ","), refs...)
			args = args[1:]
		}
		list := strings.Join(refs, ",")
		if len(args) == 0 {
			return nil, usage("request needs the request", "hug task request "+list+` "what you want changed"`)
		}
		if len(args) > 1 {
			return nil, f.wrongCount(fmt.Sprintf("expected IDS and the request, got %d positional arguments", len(f.args)))
		}
		text, err := a.textArg(args[0])
		if err != nil {
			return nil, err
		}
		wroteText = text
		r, e = s.s.RequestFor(refs, text, a.actor(f))
		requested = list
	case "resolve":
		if len(f.args) < 3 {
			return nil, usage("resolve needs ID N and what you changed", "hug task resolve "+f.args[0]+` 1 "what changed"`)
		}
		if e = f.count(3); e != nil {
			return nil, e
		}
		n, err := strconv.Atoi(f.args[1])
		if err != nil || n < 1 {
			return nil, usage("resolve takes a request number (1, 2, ...), not "+strconv.Quote(f.args[1]), "hug task requests "+f.args[0])
		}
		text, err := a.textArg(f.args[2])
		if err != nil {
			return nil, err
		}
		wroteText = text
		r, e = s.s.Resolve(f.args[0], n, text, a.actor(f))
	case "reflections":
		return a.runReflections(s, f)
	case "check":
		// check ID N "evidence" (pw0t19): the instructions' "check ID N with
		// evidence", one write: the tick and a note "check N: evidence".
		if len(f.args) != 3 {
			if e = f.count(2); e != nil {
				return nil, f.wrongCount(fmt.Sprintf("expected 2 or 3 positional arguments (ID N [\"evidence\"]), got %d", len(f.args)))
			}
		}
		n, err := strconv.Atoi(f.args[1])
		if err != nil || n < 1 {
			return nil, usage("acceptance index must be a positive integer", "hug task show "+f.args[0])
		}
		evidence := ""
		if len(f.args) == 3 {
			if evidence, e = a.textArg(f.args[2]); e != nil {
				return nil, e
			}
			// y8we58 (tb0dra r1): evidence 'x' ticked a check. Evidence says
			// what shows the check holds; under MinEvidence characters it
			// cannot, so it is refused and nothing is written.
			if ev := strings.TrimSpace(evidence); ev == "" {
				return nil, usage("the evidence is empty", "hug task check "+f.args[0]+" "+f.args[1]+` "what shows it holds"`)
			} else if n := utf8.RuneCountInString(ev); n < MinEvidence {
				return nil, usage(fmt.Sprintf("the evidence %q is %d characters: evidence is at least %d characters and says what shows the check holds (a test name, a CI run, an output line)", ev, n, MinEvidence), "hug task check "+f.args[0]+" "+f.args[1]+` "what shows it holds"`)
			}
		}
		r, e = s.s.CheckWith(f.args[0], n, evidence)
		// The reply names the check it ticked by its text, so a number
		// taken from before a move is seen at once (sz4vk6).
		ticked := ""
		if e == nil && n >= 1 && n <= len(r.Task.Acceptance) {
			ticked = fmt.Sprintf("ticked check %d: %s", n, task.OneLineShort(r.Task.Acceptance[n-1].Text, 80))
			r.Said = ticked
		}
		// A shipped task's answer by tick, or the owner's tick of the check
		// the release handed on, asks the next person check or closes it
		// (yf39ya checks 3 and 8): one helper for CLI, MCP and the TUI.
		if e == nil && r.Changed {
			if did, x := s.s.AfterTick(r.Task.ID, n, a.actor(f), r.Answered); x == nil && did != "" {
				if d, x := s.s.Get(r.Task.ID); x == nil {
					r.Task = d.Task
				}
				r.Warnings = append(r.Warnings, "after the release: "+did)
			}
			// The doer's last own tick hands the task to review by the
			// coordinator (5yh7hr), told below, after the commit.
			if by, x := s.s.StartReview(r.Task.ID, a.actor(f)); x != nil {
				return nil, x
			} else if by != "" {
				if d, x := s.s.Get(r.Task.ID); x == nil {
					r.Task = d.Task
				}
				r.Next = task.NextAt(r.Task, s.r.Dir, s.s.Actor)
				r.Said = ticked + "; every own check holds: " + r.Task.ID + " is in review by " + by + " (doing/review); " + by + " answers it"
				if hint := siblingsHint(s, r.Task.ID, by); hint != "" {
					r.Said += "; " + hint
				}
				reviewStarted = true
			}
		}
	case "strike":
		if e = f.count(2); e != nil {
			return nil, e
		}
		n, err := strconv.Atoi(f.args[1])
		if err != nil || n < 1 {
			return nil, usage("acceptance index must be a positive integer", "hug task show "+f.args[0])
		}
		if !f.has("undo") && strings.TrimSpace(f.get("reason")) == "" {
			return nil, usage("striking a check out needs a reason: why it no longer applies", "hug task strike "+f.args[0]+" "+f.args[1]+" --reason \"why it no longer applies\"")
		}
		r, e = s.s.Strike(f.args[0], n, f.get("reason"), a.whoTakes(f).assignee(), f.has("undo"))
	case "promote":
		if e = f.count(2); e != nil {
			return nil, e
		}
		n, err := strconv.Atoi(f.args[1])
		if err != nil || n < 1 {
			return nil, usage("acceptance index must be a positive integer", "hug task show "+f.args[0])
		}
		r, e = s.s.Promote(f.args[0], n)
		if e == nil {
			if e = s.commit("hug task promote " + f.args[0] + " " + f.args[1]); e != nil {
				return nil, e
			}
			reply, e := resultJSON(r, s)
			if e == nil {
				withGuide(reply, "promote", r.Task, s)
				reply.withLint(s, r.Task)
				briefWrite(reply, "promote", f, r, "", 0)
			}
			return reply, e
		}
	case "note":
		text := ""
		readHandover := f.has("read-handover") // 9er4ew: History only, no note
		if readHandover {
			if e = f.count(1); e != nil {
				return nil, e
			}
			if f.has("handover") {
				return nil, usage("note takes --handover or --read-handover, not both", "hug task note "+f.args[0]+" --read-handover")
			}
		} else if f.has("handover") {
			// tm86js: the note that ends this session and starts a fresh one.
			if e = f.count(1); e != nil {
				return nil, e
			}
			handover := f.get("handover")
			if handover == "-" {
				// A handover is a long text: stdin, refused empty before the
				// session ends (k9xkvp).
				if handover, e = a.textArg("-"); e != nil {
					return nil, e
				}
				if strings.TrimSpace(handover) == "" {
					return nil, usage("note --handover - read nothing from stdin, so there is no handover to write and the session goes on", "printf '%s' \"state: ...; next: ...; files: ...\" | hug task note "+f.args[0]+" --handover -")
				}
			}
			if strings.TrimSpace(handover) == "" {
				return nil, usage("a handover note needs its text: the state, the next step, where your files are", "hug task note "+f.args[0]+` --handover "state: ...; next: ...; files: ..."`)
			}
			text, handoverNow = handoverPrefix+strings.TrimSpace(handover), true
		} else {
			if e = f.count(2); e != nil {
				return nil, e
			}
			if text, e = a.textArg(f.args[1]); e != nil {
				return nil, e
			}
			if f.args[1] == "-" && strings.TrimSpace(text) == "" {
				return nil, usage("note - read nothing from stdin, so there is no note to write", "hug task note "+f.args[0]+" - < FILE")
			}
		}
		if e = a.agentCheck(ctx, "note", f.args[0]); e != nil {
			return nil, e
		}
		switch {
		case readHandover:
			r, e = s.s.MarkHandoverRead(f.args[0], a.actor(f))
		case handoverNow:
			r, e = s.s.NoteHandover(f.args[0], text, a.actor(f))
		default:
			r, e = s.s.Note(f.args[0], text)
		}
		noteText, wroteText = text, text
	case "set":
		if len(f.args) > 1 && f.has("tag") {
			// The many-task form takes --tag only (hthb2n); several ids
			// without it are a wrong count, as before.
			return a.setTagMany(s, f)
		}
		if e = f.count(1); e != nil {
			return nil, e
		}
		fields := []string{"state", "type", "priority", "label", "title", "assignee", "parent", "budget"}
		count := 0
		for _, field := range append(append([]string{}, fields...), "goal", "purpose", "principle", "details", "accept", "tag", "move-check") {
			if f.has(field) {
				count++
			}
		}
		tagOnly = count == 1 && f.has("tag")
		if count == 0 {
			return nil, usage("set needs a field: --budget, --priority, --type, --label, --tag, --state, --title, --assignee, --parent, --goal, --purpose, --principle, --details, --accept, --move-check", "hug task show "+f.args[0])
		}
		var moveN, moveTo int
		if !f.has("move-check") && (f.has("to") || f.has("expect")) {
			return nil, usage("--to and --expect belong to --move-check: without it they change nothing", "hug task set "+f.args[0]+" --move-check N --to M --expect "+shellQuote("the start of check N"))
		}
		if f.has("move-check") {
			// sz4vk6: --move-check N --to M --expect TEXT, one move in one write.
			var e1, e2 error
			moveN, e1 = strconv.Atoi(strings.TrimSpace(f.get("move-check")))
			moveTo, e2 = strconv.Atoi(strings.TrimSpace(f.get("to")))
			if e1 != nil || e2 != nil || strings.TrimSpace(f.get("expect")) == "" {
				return nil, usage("--move-check N needs --to M (both numbers) and --expect TEXT, the start of check N as you saw it", "hug task show "+f.args[0])
			}
			if count > 1 {
				return nil, usage("--move-check is a write of its own: give no other field with it", "hug task set "+f.args[0]+" --move-check "+strconv.Itoa(moveN)+" --to "+strconv.Itoa(moveTo)+" --expect "+shellQuote(f.get("expect")))
			}
		}
		if f.has("title") && strings.TrimSpace(f.get("title")) == "" {
			return nil, usage("title must not be empty", "hug task show "+f.args[0])
		}
		if v := f.get("state"); v != "" && !slices.Contains(task.StateList, v) {
			return nil, task.Invalid("state", v, task.StateList)
		}
		if f.has("budget") {
			ts, e := s.s.Tasks()
			if e != nil {
				return nil, e
			}
			if e = a.budgetSetGuard(ctx, s, ts, f.args[0]); e != nil {
				return nil, e
			}
		}
		// What the set wrote is said before lint advice (zdgw60).
		if d, err := s.s.Get(f.args[0]); err == nil {
			before := snapshotForSet(d)
			setBefore = &before
		}
		// set --assignee changes one field (cahk58): on a doing task the
		// model, branch and worktree stay the old holder's. Said on stderr;
		// take --from is the one-write handover.
		if f.has("assignee") && setBefore != nil && setBefore.state == "doing" && setBefore.assignee != "" && setBefore.assignee != strings.TrimSpace(f.get("assignee")) {
			msg := "set --assignee changes only the assignee: the model and branch stay " + setBefore.assignee + "'s on " + f.args[0]
			fix := "hug task take " + f.args[0] + " --from " + setBefore.assignee + ` --reason "why" --as ` + strings.TrimSpace(f.get("assignee")) + " --model MODEL"
			if isJSON(args) || a.Out == a.Err {
				setWarn = append(setWarn, msg+"; fix: "+fix)
			} else {
				fmt.Fprintln(a.Err, "warning: "+msg)
				fmt.Fprintln(a.Err, "fix: "+fix)
			}
		}
		for _, field := range fields {
			if f.has(field) {
				r, e = s.s.Set(f.args[0], field, f.get(field))
				if e != nil {
					break
				}
			}
		}
		// Description sections and acceptance in one write (fkpyg3): every
		// combined fix: line runs without an editor.
		if e == nil {
			sections := map[string]string{}
			for flag, name := range task.SectionFlags {
				if f.has(flag) {
					sections[name] = f.get(flag)
				}
			}
			if len(sections) > 0 || len(f.values["accept"]) > 0 {
				r, e = s.s.SetText(f.args[0], sections, f.values["accept"])
			}
		}
		if e == nil && f.has("move-check") {
			r, e = s.s.MoveCheck(f.args[0], moveN, moveTo, f.get("expect"))
			if e == nil && r.Changed {
				r.Said = fmt.Sprintf("moved check %d to %d: %s", moveN, moveTo, task.OneLineShort(r.Task.Acceptance[moveTo-1].Text, 60))
			}
		}
		// --tag NAME adds one tag, OLD=NEW replaces one, OLD= removes one
		// (txjkrm check 2, crab 14:52); repeatable.
		for _, spec := range f.values["tag"] {
			if e != nil {
				break
			}
			r, e = s.s.Tag(f.args[0], spec)
			if e == nil {
				n := 0
				if r.Changed {
					n = 1
				}
				tagSays = append(tagSays, tagSaid(spec, n, 1))
			}
		}
	case "move":
		if e = f.count(1); e != nil {
			return nil, e
		}
		if !f.has("before") && !f.has("after") && !f.has("top") {
			return nil, usage("move needs --before ID, --after ID or --top", "hug task move "+f.args[0]+" --help")
		}
		r, e = s.s.Move(f.args[0], task.MoveOptions{Before: f.get("before"), After: f.get("after"), Top: f.has("top")})
	case "rebalance":
		r, e = s.s.Rebalance(f.args)
	case "edit":
		if e = f.count(1); e != nil {
			return nil, e
		}
		d, err := s.s.Get(f.args[0])
		if err != nil {
			return nil, err
		}
		ed := editor.CommandFrom(a.getenv)
		c := exec.CommandContext(ctx, ed[0], append(ed[1:], filepath.Join(s.r.Dir, d.Task.Path))...)
		c.Env = a.environ()
		c.Stdin = a.In
		c.Stdout = a.Out
		if f.has("json") {
			c.Stdout = a.Err
		}
		c.Stderr = a.Err
		original, err := os.ReadFile(filepath.Join(s.r.Dir, d.Task.Path))
		if err != nil {
			return nil, err
		}
		a.beforeEdit(s, d.Task)
		runErr := c.Run()
		// A file the editor wrote before it failed is taken as a good exit
		// takes it (vj1wrm): re-checked and committed, and the failure said.
		changed := false
		if runErr != nil {
			now, rerr := os.ReadFile(filepath.Join(s.r.Dir, d.Task.Path))
			if rerr != nil || bytes.Equal(now, original) {
				return nil, a.editorFailed(d.Task.ID, ed, false, runErr)
			}
			changed = true
		}
		// The turn covers what follows the editor, not the editor: the merge
		// with what others committed meanwhile, the guard and the commit. A
		// background rebase meanwhile refuses to start over the edited file
		// (uncommitted).
		var kept *editKept
		e = func() error {
			release := s.turn()
			defer release()
			if e := a.afterEdit(ctx, s, d.Task, original); e != nil && !errors.As(e, &kept) {
				return e
			}
			return s.commit("hug task edit " + d.Task.ID)
		}()
		if e != nil {
			return nil, e
		}
		if changed {
			return nil, a.editorFailed(d.Task.ID, ed, true, runErr)
		}
		fs, err := s.c.Lint(ctx)
		if err != nil {
			return nil, err
		}
		reply, err := empty()
		if err != nil {
			return nil, err
		}
		reply = lintReply(reply, fs, "", "")
		reply["next"] = "hug task show " + d.Task.ID
		// The edited task's own first finding comes first: that is what the
		// edit broke (rx74bp).
		for _, x := range fs {
			if x.Path == d.Task.Path {
				reply["next"] = x.FixLine()
				break
			}
		}
		if kept != nil {
			// What the edit could not put back is named in the reply and
			// before it, and its fix comes first (m31gkd).
			reply["edit_kept"] = Reply{"file": kept.File, "message": kept.Problem, "fix": kept.Fix}
			reply["next"] = kept.Fix
			fmt.Fprintln(a.Err, "warning: "+kept.Problem)
			fmt.Fprintln(a.Err, "fix: "+kept.Fix)
		}
		return reply, err
	case "import":
		return a.runImport(ctx, s, f)
	case "board":
		return a.runBoard(ctx, s, f, filter)
	case "tui":
		return a.runTUI(ctx, s, f)
	default:
		return nil, usage("command requires its dedicated transport", "hug task help")
	}
	if e != nil {
		var detail *task.Error
		if errors.As(e, &detail) && strings.Contains(detail.Fix, "<id>") {
			if cmd == "new" {
				detail.Fix = "hug task help new"
			} else if len(f.args) > 0 {
				if d, err := s.s.Get(f.args[0]); err == nil {
					detail.ID = d.Task.ID
					detail.Fix = strings.ReplaceAll(detail.Fix, "<id>", d.Task.ID)
				}
			}
		}
		return nil, e
	}
	if cmd == "rebalance" {
		// Rebalance touches filenames only: say so in one line instead of
		// printing the first task and every renamed id (2026-11-15: 2,172 ids
		// on seid-lang looked like damage). JSON keeps the full lists.
		msg := fmt.Sprintf("rebalanced: %d filenames rekeyed, task order and contents unchanged", len(r.Renamed))
		if len(r.Renamed) == 0 {
			msg = "rebalance: nothing to rekey"
		} else if e = s.commit(fmt.Sprintf("hug task rebalance (%d files)", len(r.Renamed))); e != nil {
			return nil, e
		}
		return Reply{"changed": r.Changed, "next": r.Next, "renamed": r.Renamed, "renames": r.Renames, "message": msg}, nil
	}
	if cmd != "next" && cmd != "take" {
		msg := "hug task " + cmd + " " + r.Task.ID
		if cmd == "file" {
			msg = "hug task file rename " + r.Task.ID + " " + fileOld + " " + fileNew
		}
		if cmd == "resolve" {
			msg += " " + f.args[1]
		}
		if cmd == "request" && strings.Contains(requested, ",") {
			msg = "hug task request " + requestedIDs(r.Task)
		}
		if e = s.commit(msg); e != nil {
			return nil, e
		}
	}
	reply, e = resultJSON(r, s)
	// A new task without a tag, on a board that lists tags, is asked for
	// one (np32aj): the next: line names the board's tags.
	if e == nil && cmd == "new" && r.Changed && !newWithTag {
		if list, err := task.Tags(s.r.Dir); err == nil {
			ts, _ := s.s.Tasks()
			if ask := task.TagAsk(list, ts, r.Task.ID); ask != "" {
				reply["next"] = ask
			}
		}
	}
	if e == nil && cmd == "take" && s.takeFix != "" {
		reply["fix"] = s.takeFix
	}
	if e == nil && cmd == "set" && setBefore != nil {
		if d, err := s.s.Get(r.Task.ID); err == nil {
			reply["wrote"] = setWrote(*setBefore, snapshotForSet(d), d.Task.Acceptance)
		}
		if len(setWarn) > 0 {
			reply["warnings"] = append(setWarn, r.Warnings...)
		}
		// A tag change says what it did, as the many-task form does (hthb2n).
		if tagOnly && len(tagSays) > 0 {
			reply["message"] = strings.Join(tagSays, " · ")
		}
	}
	// A person's request or answer goes to the board's coordinator now
	// (gmzd87), after its commit, by the one function the TUI uses too.
	// A tick by the person asked on the check the question is about is
	// their answer (qsqhpe) and goes the same way.
	// A question to an agent goes to that agent the same way (zkkkmf).
	var receipt string
	if kind := cmd; e == nil && r.Changed && (cmd == "request" || cmd == "answer" || r.Answered || cmd == "ask" || cmd == "new" && r.Task.NewTask != nil) {
		switch {
		case cmd == "new":
			kind = "new task"
		case r.Answered:
			kind = "answer"
		case cmd == "ask":
			kind = "question"
		}
		receipt, e = a.Deliver(s.s, s.r.Dir, s.r.Root, r.Task.ID, kind, a.actor(f), s.commit)
		if e == nil && receipt != "" {
			reply["receipt"] = receipt
			// Filed for a next session only: what the writer can read
			// meanwhile (crab 13:13Z).
			if strings.HasPrefix(receipt, "filed, not delivered: ") {
				reply["fix"] = "hug task show " + r.Task.ID
			}
		}
	}
	// A tick that handed the task to review tells its reviewer, once
	// (5yh7hr): earlier ticks send nothing.
	if e == nil && reviewStarted {
		var rv string
		if rv, e = a.Deliver(s.s, s.r.Dir, s.r.Root, r.Task.ID, "review", a.actor(f), s.commit); e == nil && rv != "" {
			reply["review_receipt"] = rv
		}
	}
	// A review asked by command reaches its reviewer as a tick's does, by the
	// same Deliver and receipt (33yvtg); Deliver sends nothing to the typer.
	if e == nil && cmd == "review" && (r.Changed || siblingsGiven) {
		var rv string
		if rv, e = a.Deliver(s.s, s.r.Dir, s.r.Root, r.Task.ID, "review", a.actor(f), s.commit); e == nil && rv != "" {
			reply["review_receipt"] = rv
		}
	}
	// The asker's first write after an answer is its outcome (41hhgn check
	// 11): it goes to the coordinator the same way, once.
	if e == nil && r.Changed && r.Outcome {
		var out string
		if out, e = a.Deliver(s.s, s.r.Dir, s.r.Root, r.Task.ID, "outcome", a.actor(f), s.commit); e == nil && out != "" {
			reply["outcome_receipt"] = out
		}
	}
	if e == nil && r.Changed {
		withGuide(reply, cmd, r.Task, s)
	}
	// A tick on a todo task the writer has not taken (byj479 check 3,
	// sql_saga bqtzce: 2/2 ticked while todo, in NEXT UP): it is work in
	// hand, so the reply says to take it, with the active one when they
	// ship together.
	if e == nil && cmd == "check" && r.Task.State == "todo" {
		who := a.whoTakes(f)
		ts, _ := s.s.Tasks()
		if fix := s.s.TakeHint(r.Task, task.Taker{Name: who.assignee(), Model: who.Model}, ts); fix != "" {
			msg, _ := reply["message"].(string) // what the tick said stays (sz4vk6)
			reply["message"] = strings.TrimPrefix(msg+"\n"+r.Task.ID+" is not taken (the tick is written, nothing was refused): a check ticked on it is work in hand, so take it (with the task you are on when they ship together)", "\n")
			reply["fix"] = fix
		}
	}
	// The task's own findings, every one, with one fix (fkpyg3): what was
	// just written or taken is checked by the same list lint uses. Every
	// write gets it (wdkqzx, Jørgen 23:51: the lint goes to the agent that
	// writes the task, not to the person it later asks); done and drop do
	// not: done refuses open checks itself and drop takes a reason.
	if e == nil && r.Task.ID != "" && writesTask[cmd] {
		reply.withLint(s, r.Task)
	}
	// A task that is done has its work on main: remove its worktree and
	// branches, or say what is kept (qv0wy1).
	if e == nil && cmd == "done" && r.Task.ID != "" {
		if c, ok := a.taskClean(s, r.Task.ID); ok {
			cctx, stop := a.cleanCtx(ctx)
			defer stop()
			if cl := a.cleanEnv().Cleanup(cctx, c); len(cl) > 0 {
				g, _ := reply["guide"].([]string)
				reply["guide"] = append(g, cl...)
			}
		}
	}
	// What the task cost (fg2ngt), said at done.
	if e == nil && cmd == "done" && r.Task.ID != "" {
		if rows := costReply(piglog.Of(a.spends(s), r.Task.ID)); len(rows) > 0 {
			reply["cost"] = rows
		}
	}
	// drop keeps everything and says what exists and the command that removes it (qv0wy1).
	if e == nil && cmd == "drop" && r.Task.ID != "" {
		if c, ok := a.taskClean(s, r.Task.ID); ok {
			cctx, stop := a.cleanCtx(ctx)
			defer stop()
			if lines, rm := a.cleanEnv().Leftovers(cctx, c); len(lines) > 0 {
				g, _ := reply["guide"].([]string)
				reply["guide"] = append(g, "kept, nothing removed: "+strings.Join(lines, ", "), "remove: "+rm)
			}
		}
	}
	// Under hug team run, the member's pig is ended when its task is done
	// (snn616): hug says so by leaving the marker, once hug has done it.
	if e == nil && doneNow {
		if _, merr := piginbox.LeaveRestart(a.getenv, s.r.Common, r.Task.ID, time.Now()); merr != nil {
			g, _ := reply["guide"].([]string)
			reply["guide"] = append(g, "hug team run: cannot leave the restart marker ("+merr.Error()+"): this session is not restarted; start the next one with hug team run")
		}
	}
	if e == nil && verdict {
		if _, merr := piginbox.LeaveRestart(a.getenv, s.r.Common, r.Task.ID, time.Now()); merr != nil {
			g, _ := reply["guide"].([]string)
			reply["guide"] = append(g, "hug team run: cannot leave the restart marker ("+merr.Error()+"): this session is not restarted; start the next one with hug team run")
		}
	}
	if e == nil && cmd == "note" {
		if line, merr := a.handoverReply(s.r.Common, r.Task, noteText, handoverNow); line != "" || merr != nil {
			g, _ := reply["guide"].([]string)
			if merr != nil {
				line = "hug team run: cannot leave the restart marker (" + merr.Error() + "): this session is not restarted; start the next one with hug team run"
			}
			reply["guide"] = append(g, line)
		}
	}
	// One question at done, never a form (tb0dra): asked when no answer
	// came with it, also on a repeated done.
	if e == nil && cmd == "done" && strings.TrimSpace(f.get("reflect")) == "" {
		g, _ := reply["guide"].([]string)
		reply["guide"] = append(g, "reflect: "+task.ReflectQuestion+". Answer: hug task done "+r.Task.ID+" --reflect \"...\"")
	}
	if e == nil {
		briefWrite(reply, cmd, f, r, wroteText, wroteN)
	}
	return reply, e
}

// withGuide adds what to do now for this state change (task.Guide).
func withGuide(reply Reply, cmd string, t task.Task, s *session) {
	action := cmd
	if cmd == "set" {
		switch t.State {
		case "done":
			action = "done"
		case "dropped":
			action = "drop"
		case "doing":
			action = "take"
		}
	}
	ts, _ := s.s.Tasks()
	if g := task.Guide(action, t, ts); len(g) > 0 {
		reply["guide"] = g
	}
}

// ErrorFixes are the alternative fix: lines of err beyond ErrorDetails'
// one (n2hq8p: a refused take offers done, wait or back to todo); nil when
// there is only one way out.
func ErrorFixes(err error) []string {
	var t *task.Error
	if errors.As(err, &t) && len(t.Fixes) > 1 {
		return t.Fixes
	}
	return nil
}

// ErrorUpgraded is the fresh-upgrade line a next with nothing to offer
// carries (8dmgp2), else "".
func ErrorUpgraded(err error) string {
	var t *task.Error
	if errors.As(err, &t) {
		return t.Upgraded
	}
	return ""
}

// ErrorWaiting are the lines an error lists under its problem, one each:
// next --mine with nothing to work on, my waits (4tycwd); nil otherwise.
func ErrorWaiting(err error) []string {
	var u *UsageError
	if errors.As(err, &u) && len(u.Under) > 0 {
		return u.Under
	}
	var t *task.Error
	if errors.As(err, &t) && len(t.Waiting)+len(t.Went) > 0 {
		// And where requests on my tasks went (anrxa8).
		return append(append([]string(nil), t.Waiting...), t.Went...)
	}
	return nil
}

func ErrorDetails(err error) (int, string, string) {
	code, problem, fix := 1, strings.ReplaceAll(err.Error(), "\n", "; "), "hug task help"
	var op *OperationError
	if errors.As(err, &op) {
		return 1, op.Problem, op.Fix
	}
	var u *UsageError
	if errors.As(err, &u) {
		return 2, u.Problem, u.Fix
	}
	var t *task.Error
	if errors.As(err, &t) {
		code = t.ExitCode()
		if t.Kind == "taken" && t.Field == "from" {
			// take --from named someone who does not hold the task (cahk58).
			return 1, "held by " + t.Value + ", not " + t.Closest + " (" + t.ID + ")", t.Fix
		}
		if t.Kind == "taken" {
			return 1, "taken by " + t.Value + " (" + t.ID + ")", t.Fix
		}
		if t.Kind == "busy" {
			return code, "not taking " + t.ID + ": " + t.Value, t.Fix
		}
		// fxd9xd: held stale tasks; each is a waiting line, each step a fix:.
		if t.Kind == "stale" {
			return code, "not taking " + t.ID + ": " + t.Value, t.Fix
		}
		fix = t.Fix
		problem = t.Kind
		if t.ID != "" {
			problem += " " + t.ID
		}
		if t.Field != "" {
			problem += " " + t.Field
		}
		if t.Value != "" {
			problem += ": " + t.Value
		}
		if len(t.Valid) > 0 {
			problem += "; valid: " + strings.Join(t.Valid, ", ") + "; closest: " + t.Closest
		}
		for _, m := range t.Matches {
			problem += "; " + m.Slug + " " + m.ID
		}
		fixes := []string{}
		// A take or done held back by open dependencies (r5r8c1) says
		// "ID is blocked by DEP title (state)" for each; the fixes (set
		// where the error is made) are the ways out, one fix: line each.
		if t.Kind == "blocked" && t.Field == "" && len(t.Dependencies) > 0 {
			by := []string{}
			for _, d := range t.Dependencies {
				by = append(by, d.ID+" "+d.Title+" ("+d.State+")")
			}
			return code, t.ID + " is blocked by " + strings.Join(by, "; "), t.Fix
		}
		for _, d := range t.Dependencies {
			problem += "; " + d.ID + " " + d.Title
			fixes = append(fixes, "hug task show "+d.ID)
		}
		for _, v := range t.Unchecked {
			problem += fmt.Sprintf("; %d. %s", v.Index, v.Text)
			fixes = append(fixes, v.Fix)
		}
		if len(fixes) > 0 && len(t.Cycle) == 0 {
			fix = joinFix(fixes...)
		}
	}
	var g *gitbranch.Error
	if errors.As(err, &g) {
		fix = g.Fix
	}
	var c *gitbranch.ConflictError
	if errors.As(err, &c) {
		fix = c.Fix
	}
	var lay *gitbranch.LayoutError
	if errors.As(err, &lay) {
		fix = lay.Fix
	}
	var cu *gitbranch.CatchUpError
	if errors.As(err, &cu) {
		fix = cu.Fix
	}
	if fix == "" {
		fix = "hug task help"
	}
	problem = strings.ReplaceAll(strings.SplitN(problem, "; fix:", 2)[0], "\r", " ")
	return code, strings.ReplaceAll(problem, "\n", "; "), fix
}

// Text replies print as follows; JSON replies are encoded unchanged.
// takenBy is "poodle · claude-opus-5-5 · feat/x" for a task taken with --as
// and --model on branch feat/x, the model alone when the name is the model,
// the assignee alone for tasks taken before models were recorded, and empty
// when untaken. The branch is added when one was recorded (x1t1t1), except
// when it is hide (ls rows hide the main branch; show always names it).
func takenBy(t Reply, hide string) string {
	names := []string{}
	if as, ok := t["assignee"].([]any); ok {
		for _, v := range as {
			names = append(names, fmt.Sprint(v))
		}
	}
	model, _ := t["model"].(string)
	effort, _ := t["effort"].(string)
	branch, _ := t["branch"].(string)
	who := strings.Join(names, ", ")
	label := model
	if model != "" && effort != "" {
		label = model + "/" + effort // jr55s8
	}
	switch {
	case who == "":
		return ""
	case model != "" && who == model:
		who = label
	case model != "":
		who += " · " + label
	}
	if branch != "" && branch != hide {
		who += " · " + branch
	}
	return who
}

func (a *App) Run(ctx context.Context, args []string) int {
	reply, e := a.Execute(ctx, args)
	jsonMode := isJSON(args)
	if e != nil {
		code, p, fix := ErrorDetails(e)
		p = strings.NewReplacer("\r", " ", "\n", "; ").Replace(p)
		fixes := ErrorFixes(e)
		waiting := ErrorWaiting(e)
		if jsonMode {
			r := Reply{"error": p, "fix": fix, "next": fix, "exit_code": code}
			if fixes != nil {
				r["fixes"] = fixes
			}
			if waiting != nil {
				r["waiting"] = waiting
			}
			if u := ErrorUpgraded(e); u != "" {
				r["upgraded"] = u
			}
			_ = json.NewEncoder(a.Out).Encode(r)
		} else {
			fmt.Fprintln(a.Err, p)
			for _, w := range waiting {
				fmt.Fprintln(a.Err, w)
			}
			if u := ErrorUpgraded(e); u != "" {
				fmt.Fprintln(a.Err, u)
			}
			if fixes == nil {
				fixes = []string{fix}
			}
			for _, f := range fixes {
				fmt.Fprintln(a.Err, "fix: "+f)
			}
		}
		return code
	}
	if jsonMode {
		_ = json.NewEncoder(a.Out).Encode(reply)
		if code, ok := reply["exit_code"].(int); ok {
			return code
		}
		return 0
	}
	if isJSONL(args) {
		// One question per line for ls --asked (fthher).
		if rs, ok := reply["asked"].([]AskedRow); ok {
			enc := json.NewEncoder(a.Out)
			for _, r := range rs {
				_ = enc.Encode(r)
			}
			return 0
		}
		// One task per line, for grep, head and jq -c pipelines.
		if ts, ok := reply["tasks"].([]Reply); ok {
			enc := json.NewEncoder(a.Out)
			for _, t := range ts {
				_ = enc.Encode(t)
			}
		}
		return 0
	}
	if rs, ok := reply["installations"].([]harness.InstallResult); ok {
		for _, r := range rs {
			fmt.Fprintf(a.Out, "%s changed=%t backup=%s dry-run=%v\n", r.File, r.Changed, r.Backup, reply["dry_run"])
		}
	}
	if c, ok := reply["content"].(string); ok {
		// show --file: the file itself, then the next hint (2026-11-16:
		// text mode printed only the hint, so agents could not read files).
		fmt.Fprint(a.Out, c)
		if c != "" && !strings.HasSuffix(c, "\n") {
			fmt.Fprintln(a.Out)
		}
	}
	if h, ok := reply["help"].(string); ok {
		fmt.Fprint(a.Out, h)
		return 0
	}
	if steps, ok := reply["setup"].([]SetupStep); ok {
		fmt.Fprint(a.Out, reply["intro"])
		fmt.Fprintf(a.Out, "Checklist for this repository (%d open):\n", reply["open"])
		for _, s := range steps {
			mark := "[x]"
			if !s.Done {
				mark = "[ ]"
			}
			fmt.Fprintf(a.Out, "%s %s: %s\n", mark, s.Step, s.Detail)
			if s.Do != "" {
				fmt.Fprintf(a.Out, "    do: %s\n", strings.ReplaceAll(s.Do, "\n", "\n        "))
			}
		}
	}
	if cols, ok := reply["board"].([]BoardColumn); ok {
		if slices.Contains(args, "--wide") {
			writeBoardWide(a.Out, cols)
		} else {
			writeBoard(a.Out, cols, boardWidth(a.getenv("COLUMNS")))
		}
	}
	if rs, ok := reply["results"].([]Reply); ok {
		writeSearch(a.Out, fmt.Sprint(reply["query"]), rs)
	}
	if rs, ok := reply["releases"].([]Reply); ok {
		for _, r := range rs {
			fmt.Fprintf(a.Out, "%s  %d tickets  %d asked\n", r["tag"], r["tickets"], r["asked"])
		}
	}
	if rs, ok := reply["asked"].([]AskedRow); ok {
		writeAsked(a.Out, rs, boardWidth(a.getenv("COLUMNS")))
	}
	if ts, ok := reply["tasks"].([]Reply); ok {
		// Fixed-width columns first, the free-text title last, so the
		// id is always field 1 (2026-11-15, user: "id type slug desc").
		w := 0
		for _, t := range ts {
			w = min(40, max(w, len(fmt.Sprint(t["slug"]))))
		}
		main := gitbranch.DefaultBranch(a.Cwd)
		section := ""
		for _, t := range ts {
			// The plan is a section on top (pyb4x1), each row numbered.
			n, planned := t["plan"].(int)
			if planned && section == "" {
				section = "plan"
				fmt.Fprintln(a.Out, "plan:")
			} else if !planned && section == "plan" {
				section = "rest"
				fmt.Fprintln(a.Out, "rest, by priority:")
			}
			if planned {
				fmt.Fprintf(a.Out, "%2d. ", n)
			}
			// Who is working: only doing rows name the taker, so done history
			// does not crowd the list (show always names it), and the branch
			// only when it is not the main one.
			by := ""
			if who := takenBy(t, main); who != "" && t["state"] == "doing" {
				by = "  [" + who + "]"
			}
			if t["not_reviewed"] == true {
				by += "  (not reviewed)"
			}
			// Acceptance progress, ticked/total (d8yx7y); "-" without checks.
			// After type, so the id stays field 1.
			checks := "-"
			if p, ok := t["progress"].(string); ok {
				checks = p
			}
			if _, ok := t["cost"]; ok {
				// ls --cost (fg2ngt): the cost after the checks.
				checks = fmt.Sprintf("%-5s  %8s", checks, costCell(t))
			}
			row := fmt.Sprintf("%-6s  %-7s  %-7s  %-5s  %-*s  %s%s", t["id"], t["state"], t["type"], checks, w, t["slug"], t["title"], by)
			// The tags follow the title, as #tag; dropped first when the
			// terminal is narrower than the line (nbgd6x).
			if tags := tagsOf(t); len(tags) > 0 {
				mark := "  #" + strings.Join(tags, " #")
				if cols := a.getenv("COLUMNS"); cols == "" || utf8.RuneCountInString(row+mark) <= boardWidth(cols) {
					row += mark
				}
			}
			fmt.Fprintln(a.Out, row)
		}
		if un, ok := reply["unattributed"].([]Reply); ok {
			var listed []piglog.Spend
			for _, t := range ts {
				rows, _ := t["cost"].([]Reply)
				listed = append(listed, spendsOf(rows)...)
			}
			lsCost(a.Out, listed, spendsOf(un))
			if ms, _ := reply["members"].([]Reply); len(ms) > 0 {
				fmt.Fprintln(a.Out, "by member (every call in this project's sessions):")
				writeMembers(a.Out, spendsOf(ms))
			}
		}
	}
	if t, ok := reply["task"].(Reply); ok && isBrief(t) {
		// A write's reply (7df33r): who the task is; what changed follows.
		fmt.Fprintf(a.Out, "%s  %s  %s  %s\n", t["slug"], t["title"], t["id"], t["state"])
	} else if t, ok := reply["task"].(Reply); ok {
		fmt.Fprintf(a.Out, "%s  %s  %s  %s\n", t["slug"], t["title"], t["id"], t["state"])
		// The stage, worded as the TUI row's second line, so a wait or a
		// review is seen in show too (456vyt: a wait printed nothing).
		if line := stageLine(t); line != "" {
			fmt.Fprintf(a.Out, "stage: %s\n", line)
		}
		if who := takenBy(t, ""); who != "" {
			if w, _ := t["doing_with"].(string); w != "" {
				// byj479: held with the task it ships with.
				title, _ := t["doing_with_title"].(string)
				who += " · with " + w + " (" + title + ")"
			}
			fmt.Fprintf(a.Out, "taken by: %s\n", who)
		}
		if tags := tagsOf(t); len(tags) > 0 {
			fmt.Fprintf(a.Out, "tags: %s\n", strings.Join(tags, ", "))
		}
		if summary, ok := t["spending"].(Reply); ok {
			fmt.Fprintln(a.Out, summary["summary"])
		}
		// What it cost (fg2ngt), per member and model.
		if rows, ok := t["cost"].([]Reply); ok {
			writeCost(a.Out, rows)
		}
		// An answer the asker has not seen comes first (3jtfw9).
		if ans, ok := t["answer"].(map[string]any); ok {
			fmt.Fprintf(a.Out, "%s\n", answerLine(t["id"], ans))
		}
		// Requests (hbgybn): open ones with the command that closes them,
		// resolved ones with their account, every line verbatim.
		if rs, ok := t["requests"].([]any); ok {
			for _, x := range rs {
				b, _ := json.Marshal(x)
				var r task.Request
				if json.Unmarshal(b, &r) != nil {
					continue
				}
				head := fmt.Sprintf("request %d by %s, %s", r.N, r.By, strings.Replace(r.At, "T", " ", 1))
				if r.Open() {
					head += " (open)"
				}
				fmt.Fprint(a.Out, head+linkSuffix(r)+":\n")
				// Who got it (anrxa8 check 3): the one session that owns it.
				if r.Home == nil {
					fmt.Fprint(a.Out, "  receipt: "+r.Receipt.Label()+"\n")
				}
				fmt.Fprint(a.Out, requestBody(r))
				if r.Open() {
					fmt.Fprintf(a.Out, "  fix: hug task resolve %s %d \"what changed\"\n", t["id"], r.N)
				}
			}
		}
		// Questions (q2adr8): each on its own, its answer under it. An open
		// one carries no fix line: the person asked answers it, an agent
		// reading show must not.
		if qs, ok := t["questions"].([]any); ok {
			for _, x := range qs {
				b, _ := json.Marshal(x)
				var q task.AskedQuestion
				if json.Unmarshal(b, &q) != nil {
					continue
				}
				fmt.Fprint(a.Out, questionText(q))
			}
		}
		fmt.Fprintf(a.Out, "goal: %s\n", t["goal"])
		for _, sec := range task.DescriptionSections {
			if v, _ := t[descriptionKey(sec)].(string); v != "" {
				fmt.Fprintf(a.Out, "%s: %s\n", strings.ToLower(sec), v)
			}
		}
		for i, v := range t["acceptance"].([]any) {
			m := v.(map[string]any)
			mark, text := " ", fmt.Sprint(m["text"])
			if m["checked"] == true {
				mark = "x"
			}
			if m["struck"] == true {
				// Plain text has no strikethrough: [-] and the decision.
				mark = "-"
				text = "~~" + text + "~~ (not relevant: " + fmt.Sprint(m["reason"])
				for _, k := range []string{"struck_by", "struck_on"} {
					if v, ok := m[k].(string); ok && v != "" {
						text += ", " + v
					}
				}
				text += ")"
			}
			fmt.Fprintf(a.Out, "%d. [%s] %s\n", i+1, mark, text)
		}
		if t["notes"] != "" {
			fmt.Fprintf(a.Out, "notes: %s\n", t["notes"])
		}
		if ds, ok := t["dependency_details"].([]task.DependencyDetail); ok {
			for _, d := range ds {
				fmt.Fprintf(a.Out, "dependency: %s  %s  [%s]  %s\n", d.ID, d.Title, task.DependencyStatus(d), d.Path)
			}
		}
		if ds, ok := t["dependent_details"].([]task.DependencyDetail); ok {
			for _, d := range ds {
				fmt.Fprintf(a.Out, "dependent: %s  %s  [%s]  %s\n", d.ID, d.Title, d.State, d.Path)
			}
		}
		if ws, ok := t["waits"].([]task.WaitDetail); ok {
			for _, w := range ws {
				state := "waiting"
				if w.Met {
					state = "met"
				}
				line := fmt.Sprintf("waits: when %s  [%s: %s]", w.Text, state, w.Seen)
				if w.Wakes != "" {
					line += "  wakes " + w.Wakes
				}
				fmt.Fprintln(a.Out, line)
			}
		}
		if p, ok := t["parent"].(string); ok && p != "" {
			fmt.Fprintf(a.Out, "epic: %s\n", p)
		}
		if cs, ok := t["children"].([]Reply); ok {
			for _, c := range cs {
				fmt.Fprintf(a.Out, "child: %s  %s  [%s]\n", c["id"], c["title"], c["state"])
			}
		}
	}
	if rows, ok := reply["requests"].([]RequestRow); ok {
		fmt.Fprint(a.Out, requestsText(rows))
	}
	if rows, ok := reply["plan"].([]PlanRow); ok {
		writePlan(a.Out, rows)
	}
	if rs, ok := reply["reflections"].([]task.Reflection); ok {
		if len(rs) == 0 {
			fmt.Fprintln(a.Out, "no open reflections")
		}
		for _, r := range rs {
			writeReflection(a.Out, r, "")
		}
	}
	if gs, ok := reply["groups"].([]task.ReflectionGroup); ok {
		if len(gs) == 0 {
			fmt.Fprintln(a.Out, "no open reflections")
		}
		for _, g := range gs {
			fmt.Fprintln(a.Out, reflectionGroupHead(g))
			for _, r := range g.Reflections {
				writeReflection(a.Out, r, "  ")
			}
		}
	}
	if u, ok := reply["unanswered"].([]string); ok && len(u) > 0 {
		fmt.Fprintf(a.Out, "unanswered: %d done without an answer: %s\n", len(u), clip(strings.Join(u, " "), 200))
	}
	if fs, ok := reply["findings"].([]task.Finding); ok {
		sum, _ := reply["summary"].(LintSummary)
		writeFindings(a.Out, fs, sum)
	}
	if text, ok := reply["states_text"].(string); ok {
		fmt.Fprint(a.Out, text)
	}
	if text, ok := reply["defects_text"].(string); ok {
		fmt.Fprint(a.Out, text)
	}
	if ts, ok := reply["tags"].([]string); ok {
		if len(ts) == 0 {
			fmt.Fprintln(a.Out, "no tags in hug.toml: lint judges no task's tags")
		}
		for _, t := range ts {
			fmt.Fprintln(a.Out, t)
		}
	}
	if ps, ok := reply["people"].([]task.Person); ok {
		if len(ps) == 0 {
			fmt.Fprintln(a.Out, "no people in hug.toml [people]")
		}
		for _, p := range ps {
			fmt.Fprintf(a.Out, "%s  %s  %s\n", p.Short, p.Name, strings.Join(p.Email, ", "))
		}
		if fixes, _ := reply["fixes"].([]string); len(fixes) > 0 {
			fmt.Fprintln(a.Out, "commit authors without an entry (check each short name):")
			for _, f := range fixes {
				fmt.Fprintln(a.Out, "  "+f)
			}
		}
	}
	if ms, ok := reply["models"].([]task.Model); ok {
		if len(ms) == 0 {
			fmt.Fprintln(a.Out, "no models in hug.toml [models]: a commit may name any of "+strings.Join(task.EffortWords, ", ")+" as its effort")
		}
		for _, m := range ms {
			fmt.Fprintf(a.Out, "%s  %s\n", m.ID, strings.Join(m.Levels, " "))
		}
	}
	// What a set wrote (zdgw60), before its lint advice.
	if ws, ok := reply["wrote"].([]string); ok {
		for _, w := range ws {
			fmt.Fprintln(a.Out, w)
		}
	}
	if l, ok := reply["lint"].(*TaskLint); ok {
		writeTaskLint(a.Out, l)
	}
	if ts, ok := reply["types"].([]task.TypeInfo); ok {
		for _, v := range ts {
			fmt.Fprintf(a.Out, "%s  %s\n", v.Value, v.Description)
		}
	}
	// done says what the task cost (fg2ngt), its total.
	if rows, ok := reply["cost"].([]Reply); ok && len(rows) > 0 {
		id := "ID"
		if t, ok := reply["task"].(Reply); ok {
			id = fmt.Sprint(t["id"])
		}
		fmt.Fprintf(a.Out, "cost: %s (PiG logs; hug task show %s has it per member and model)\n", costTotal(spendsOf(rows)), id)
	}
	if gs, ok := reply["guide"].([]string); ok {
		for _, g := range gs {
			fmt.Fprintln(a.Out, "now: "+g)
		}
	}
	if cs, ok := reply["cleanup"].([]string); ok {
		for _, c := range cs {
			fmt.Fprintln(a.Out, c)
		}
		if d, ok := reply["diff"].(string); ok {
			fmt.Fprint(a.Out, d)
		}
		// What hug does not edit itself, addressed to the agent (ggydj2).
		if as, ok := reply["agent"].([]string); ok {
			for _, l := range as {
				fmt.Fprintln(a.Out, "agent: "+l)
			}
		}
	}
	if us, ok := reply["upgrade"].([]string); ok {
		// Two headings (f5vx4x): what changes in this board, and what
		// changes on this machine, which only --apply --machine does.
		board, okb := reply["board"].([]string)
		machine, okm := reply["machine"].([]string)
		if okb && okm {
			dir, _ := reply["board_dir"].(string)
			if dir == "" {
				dir = "no board here"
			}
			fmt.Fprintf(a.Out, "this board (%s):\n", dir)
			for _, u := range board {
				fmt.Fprintln(a.Out, "  "+u)
			}
			fmt.Fprintln(a.Out, "this machine (hook and MCP configs in ~/.jcode, ~/.claude, ~/.codex; the memory store):")
			for _, u := range machine {
				fmt.Fprintln(a.Out, "  "+u)
			}
			us = nil
		}
		for _, u := range us {
			fmt.Fprintln(a.Out, u)
		}
		if d, ok := reply["diff"].(string); ok {
			fmt.Fprint(a.Out, d)
		}
	}
	if u, ok := reply["upgraded"].(string); ok {
		fmt.Fprintln(a.Out, u)
	}
	if ws, ok := reply["warnings"].([]string); ok {
		for _, v := range ws {
			fmt.Fprintln(a.Out, "warning: "+v)
		}
	}
	// The last background sync failed (0hkaa5): say so with its fix, after
	// the command's own output and before next.
	if sy, ok := reply["sync"].(Reply); ok {
		fmt.Fprintln(a.Out, "sync: "+sy["message"].(string))
		fmt.Fprintln(a.Out, "fix: "+sy["fix"].(string))
	}
	// Where a request, answer or question went (zkkkmf: a writer who is
	// not told guesses "it went live").
	for _, k := range []string{"receipt", "review_receipt", "outcome_receipt"} {
		if rc, ok := reply[k].(string); ok && rc != "" {
			fmt.Fprintln(a.Out, strings.ReplaceAll(k, "_", " ")+": "+rc)
		}
	}
	if msg, ok := reply["message"].(string); ok {
		fmt.Fprintln(a.Out, msg)
	} else if ids, ok := reply["renamed"].([]string); ok && len(ids) > 0 {
		if len(ids) > 10 {
			fmt.Fprintf(a.Out, "renamed: %s and %d more (files only, see --json)\n", strings.Join(ids[:10], ", "), len(ids)-10)
		} else {
			fmt.Fprintln(a.Out, "renamed: "+strings.Join(ids, ", "))
		}
	}
	// A fix the write itself suggests (byj479: take the task you ticked);
	// a reply with an exit code prints its fix after next.
	if fix, ok := reply["fix"].(string); ok {
		if _, coded := reply["exit_code"]; !coded {
			fmt.Fprintln(a.Out, "fix: "+fix)
		}
	}
	fmt.Fprintln(a.Out, "next: "+reply["next"].(string))
	// hug upgrade with both parts pending (f5vx4x): the step after next.
	if then, ok := reply["then"].(string); ok {
		fmt.Fprintln(a.Out, "then: "+then+"  (this machine, once you have read it)")
	}
	// A preview with changes pending (hug upgrade, asr4t2) ends with the
	// command that applies them and its own exit code.
	if code, ok := reply["exit_code"].(int); ok {
		if fix, ok := reply["fix"].(string); ok {
			fmt.Fprintln(a.Out, "fix: "+fix)
		}
		return code
	}
	return 0
}

func shortHash(h string) string {
	if len(h) > 8 {
		return h[:8]
	}
	if h == "" {
		return "(no commit yet)"
	}
	return h
}

// childIndexFor memoises task.ChildIndex for the slice being rendered, so
// listing N tasks resolves parents once, not N times. Locked: an MCP server
// or parallel tests run commands from several goroutines.
var childMemo struct {
	sync.Mutex
	first *task.Task
	n     int
	idx   map[string][]task.Task
}

func childIndexFor(ts []task.Task) map[string][]task.Task {
	if len(ts) == 0 {
		return nil
	}
	childMemo.Lock()
	defer childMemo.Unlock()
	if childMemo.first != &ts[0] || childMemo.n != len(ts) {
		childMemo.first, childMemo.n, childMemo.idx = &ts[0], len(ts), task.ChildIndex(ts)
	}
	return childMemo.idx
}

// descriptionKey is the JSON key of a description section: purpose,
// principle, details (jnaspy; "details" as in hug task new --details).
func descriptionKey(section string) string {
	return strings.ToLower(section)
}

// answerLine is how show prints an answer its asker has not seen (3jtfw9):
// "answer for nautilus: jhf answered on txjkrm: drop it (design: type
// stays?)". Until the asker writes on the task.
func answerLine(id any, ans map[string]any) string {
	text, q := fmt.Sprint(ans["text"]), fmt.Sprint(ans["question"])
	stage := fmt.Sprint(ans["stage"])
	if n, ok := ans["check"].(float64); ok && n > 0 {
		stage += fmt.Sprintf(", check %d", int(n))
	} else if n, ok := ans["check"].(int); ok && n > 0 {
		stage += fmt.Sprintf(", check %d", n)
	}
	if !strings.Contains(text, "\n") && !strings.Contains(q, "\n") {
		return fmt.Sprintf("answer for %s: %s answered on %v: %s (%s: %s)", ans["for"], ans["by"], id, text, stage, q)
	}
	// Several lines (41hhgn check 8): every line, verbatim, under the head.
	var b strings.Builder
	fmt.Fprintf(&b, "answer for %s: %s answered on %v (%s):", ans["for"], ans["by"], id, stage)
	for _, l := range strings.Split(q, "\n") {
		b.WriteString("\n  > " + l)
	}
	for _, l := range strings.Split(text, "\n") {
		b.WriteString("\n  " + l)
	}
	return b.String()
}

// stageLine is show's stage line (456vyt), worded as the TUI row's second
// line (tui/waitrow.go note): "waiting on jhf: approve the diff since
// 2026-11-17 17:47", "in review by crab since ...", "question for jhf: ...",
// "deferred: reason · until DATE"; a stage that waits on nothing is the
// word alone ("active"). It reads the stage and fields the file holds.
func stageLine(t Reply) string {
	stage, _ := t["stage"].(string)
	if stage == "" {
		return ""
	}
	fields := map[string]string{}
	if m, ok := t["fields"].(map[string]any); ok {
		for k, v := range m {
			fields[k] = strings.Join(strings.Fields(fmt.Sprint(v)), " ")
		}
	}
	// The stage's own fields are in its object (stageObjects).
	for _, g := range []string{"asked", "waiting", "design", "review", "deferred"} {
		if m, ok := t[g].(Reply); ok {
			for k, v := range m {
				fields[g+"_"+k] = strings.Join(strings.Fields(fmt.Sprint(v)), " ")
			}
		}
	}
	since := func(k string) string {
		if v := fields[k]; v != "" {
			return " since " + strings.Replace(v, "T", " ", 1)
		}
		return ""
	}
	by := func(k string) string {
		if v := strings.TrimPrefix(fields[k], "@"); v != "" {
			return " by " + v
		}
		return ""
	}
	switch stage {
	case "waiting":
		// A wait for a date leads with it (atex3d): "waiting until
		// 2026-11-24 · then ask jhf · since 2026-11-18 05:08".
		if until, rest, ok := task.DatedWait(fields); ok {
			line := task.DatedWaitLine(until, rest)
			if s := since("waiting_since"); s != "" {
				line += " ·" + s
			}
			return line
		}
		return strings.TrimSpace("waiting on "+fields["waiting_on"]) + since("waiting_since")
	case "asked":
		head := "asked " + fields["asked_for"]
		if n := fields["asked_check"]; n != "" {
			head += " · check " + n
		}
		return head + ": " + fields["asked_what"] + since("asked_since")
	case "review":
		head := "waiting for review"
		if t["state"] == "doing" {
			head = "in review"
		}
		return head + by("review_by") + since("review_since")
	case "design":
		head := "question"
		if who := fields["design_for"]; who != "" {
			head += " for " + who
		}
		return head + ": " + fields["design_question"] + since("design_since")
	case "deferred":
		line := "deferred: " + fields["deferred_reason"]
		if u := fields["deferred_until"]; u != "" {
			line += " · until " + u
		}
		return line
	}
	return stage
}

// tagsOf is a task row's tags (its labels) as text, without the plan's own
// marker: the plan section already says it.
func tagsOf(t Reply) []string {
	var out []string
	add := func(s string) {
		if s != task.PlanTag {
			out = append(out, s)
		}
	}
	switch v := t["labels"].(type) {
	case []string:
		for _, s := range v {
			add(s)
		}
	case []any:
		for _, x := range v {
			if s, ok := x.(string); ok {
				add(s)
			}
		}
	}
	return out
}
