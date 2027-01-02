// Package team starts a team member's pig session as a fork of its role's
// base session (2sc95z, epic ezjqqz): a fork starts at the base's few thousand
// tokens of role text instead of a long-lived session's hundreds of thousands,
// and every call of a session re-reads all of its context.
//
// The base is one pig session per role, built once by `pig -p` from the common
// text and the role's text. It carries nothing task-specific and no AGENTS.md:
// pig reads AGENTS.md of the fork's folder fresh for every fork (measured
// 2026-12-10: a base built beside AGENTS.md "KIWI", forked beside AGENTS.md
// "PLUM", answered PLUM), and only the base's conversation is inherited. The
// base's id carries a fingerprint of what the conversation holds (the two
// texts, the hug version, the model and thinking level), so a changed input is
// a new base and a stale one is never forked.
package team

import (
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"github.com/veridit/hug/huginn/internal/harness"
	hugtask "github.com/veridit/hug/huginn/internal/task"
	"github.com/veridit/hug/huginn/piginbox"
	envpkg "github.com/veridit/hug/internal/env"
	"github.com/veridit/hug/internal/flock"
	"github.com/veridit/hug/internal/shellquote"
	"io"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

//go:embed texts/common.md
var defaultCommon string

//go:embed texts/architect.md
var defaultArchitect string

//go:embed texts/engineer.md
var defaultEngineer string

//go:embed texts/mechanic.md
var defaultMechanic string

//go:embed texts/foreman.md
var defaultForeman string

// Roles are the roles a member can be started in, with their built-in texts.
var Roles = []string{"architect", "engineer", "mechanic", "foreman"}

// Foreman is the role that runs the board (3cxk52): no single task, no common.md.
const Foreman = "foreman"

func defaultText(role string) string {
	switch role {
	case "architect":
		return defaultArchitect
	case "engineer":
		return defaultEngineer
	case "mechanic":
		return defaultMechanic
	case Foreman:
		return defaultForeman
	}
	return ""
}

// Config is what fork needs from the machine; tests give their own.
type Config struct {
	handoverTask string // the task of the handover this foreman start names (9er4ew)
	DataDir      string // hug's data folder: team/ROLE.md overrides, team/bases/ROLE.json
	Cwd          string // where pig runs (the member's worktree)
	Pig          string // the pig binary
	Version      string // this hug's version
	Name         string // the member's name
	// Procs lists the running processes (k2kvm6): hug team ls and the name
	// picker keep a member only while its pid is its hug team run. nil: ps.
	Procs func() ([]Proc, error)
	// Tree reads the processes below the member's pig, root, with the CPU time
	// each has used (8hbzkf): what tells a tool call that works from one that
	// waits. ok false: no reading, and a silent tool call is judged by the log
	// alone. nil: harness.ProcTree.
	Tree   func(root int) ([]harness.TreeProc, bool)
	Tmux   string // hug team stop: the tmux binary; "" is tmux on PATH
	Pane   string // hug team run: the tmux pane the run lives in (TMUX_PANE), recorded in its live file
	Socket string // hug team run: that pane's tmux server socket (first field of TMUX), recorded likewise
	Task   string // a task to start on, optional
	// HostLabel and DetachKey: hug's own tmux server and the key that leaves a
	// hosted member running (zrym8c); "" are HostLabel and DetachKey.
	HostLabel, DetachKey string
	// AssignTask records the member on Task (hug task set ID --assignee NAME,
	// so hug task next --mine lists it) and returns its title (t9133j). nil:
	// nothing is recorded and the brief has no title.
	AssignTask func(name, dir, task string) (title string, err error)
	// Progress reads what a task has gained, as one opaque string that changes
	// with a new ticked check or a new commit on its branch (tm86js): hug team
	// run restarts a member on the same task after a handover at most twice
	// while it does not change. nil: no progress is ever seen.
	Progress  func(name, dir, task string) (string, error)
	Handover  bool   // a restart after a handover: the member continues Task
	Resume    string // ez1c9h: start pig on this session log (--session) instead of forking the base
	ResumeMsg string // the message the resumed member starts with
	hostExe   string // the hug a hosted start runs (ak2mas): "" is this binary
	Session   string // hug team run --session FILE: resume this pig session log (ak2mas)
	New       bool   // hug team run --new: start fresh, whatever the last session was
	// Move starts the run of a member that asked to restart, in hug's own
	// window, when this run is not in hug's server (ak2mas); nil: hug's own.
	Move     func(c Config, role, session string) error
	rs       *restartBox          // hug team run: what the watcher asks of Run
	foreman  bool                 // the run is a foreman (3cxk52): no task, pokes only for what waits on it
	Next     bool                 // a restart under hug team run: the member takes the next task queued for it
	Restart  string               // hug team run: the marker file the extension writes when a task ends (HUG_TEAM_RESTART)
	IdleTick <-chan chan struct{} // tests: each receive is one watcher step, acknowledged by closing the channel; nil: a one-second ticker
	GH       string               // hug team run: the gh binary that reads CI runs; "" is gh on PATH
	Board    string               // hug team run: the board the run serves, the repo's git common dir (HUG_TEAM_BOARD)
	Model    string               // pig --model, same for base and fork
	Thinking string               // pig --thinking, same for base and fork
	Env      []string             // the environment pig runs in
	Out      io.Writer            // what hug says
	Now      func() time.Time
	Rand     *rand.Rand // picks a member name; nil: seeded from the clock
	// WhoNames lists the names of every live session hug msg who knows, in
	// any repository or client (sqmry3): a picked name is never one of them.
	WhoNames func() []string
	// Exec runs the fork: it replaces this process, or in tests records and
	// returns. A real fork is interactive.
	Exec func(pig string, args []string, dir string, env []string) error
	// InstallPigExt installs hug's PiG extension when the installed one is
	// stale and says whether it did (z5v6fs); Fork calls it before pig
	// starts. nil: nothing is checked.
	InstallPigExt func() (acted bool, err error)
	// HugPath is the installed hug a running hug team run takes over at a
	// session boundary (b5xz4c); "" is hug on PATH. Probe runs it and returns
	// its version (nil: run PATH version); Reexec replaces this process with
	// it (nil: no takeover).
	HugPath    string
	ProbeLimit time.Duration // how long hug version may take (0: 10 s)
	carried    *carry        // hug team run: the state the previous hug handed over (b5xz4c)
	Probe      func(path string) (string, error)
	Reexec     func(path string, args, env []string) error
	// Notify tells the board's coordinator (hug msg send board@coordinator)
	// that a hug team run could not start. nil: nobody is told.
	Notify func(text string) error
	// TellAs builds Notify once the run has its name (hug sets it to Tell).
	TellAs func(name, dir, text string) error
}

// Error is a refusal: what is wrong and a fix: line that works.
type Error struct{ Problem, Fix string }

func (e *Error) Error() string { return "hug team: " + e.Problem + "\nfix: " + e.Fix }

func refuse(problem, fix string) error { return &Error{problem, fix} }

// rawTexts is the common text and the role's text as the files hold them (the
// role's front matter still in), from the project's .hug/team, else DATA/team,
// else hug's built-in text.
func (c Config) rawTexts(role string) (common, roleText string, project bool, err error) {
	if role == Foreman {
		roleText, err = c.foremanText()
		return "", roleText, false, err
	}
	read := func(name, def string) (string, error) {
		for _, d := range c.teamDirs() {
			b, e := os.ReadFile(filepath.Join(d, name))
			if e == nil {
				return string(b), nil
			}
			if !os.IsNotExist(e) {
				return "", refuse("cannot read "+filepath.Join(d, name)+": "+e.Error(), "chmod u+r "+filepath.Join(d, name))
			}
		}
		return def, nil
	}
	if common, err = read("common.md", c.builtIn(defaultCommon)); err != nil {
		return
	}
	roleText, err = read(role+".md", c.builtIn(defaultText(role)))
	return common, roleText, c.projectCommon(), err
}

// coordinator is the board's coordinator (hug.toml [board] coordinator), "" when
// there is none or the folder has no board.
func (c Config) coordinator() string {
	dir := boardDir(repoRoot(c.Cwd))
	if dir == "" {
		return ""
	}
	n, _ := hugtask.Coordinator(dir)
	return n
}

// boardDir is the folder of the board of the repository at root, the task
// branch's checkout, where hug.toml is (49ckmt); "" for no repository.
func boardDir(root string) string {
	if root == "" {
		return ""
	}
	return filepath.Join(root, ".hug", "tasks")
}

// builtIn fills hug's own texts in for this board (a4zj2d): they name its
// coordinator, never the one of hug's own repository. With none set they say
// "the coordinator", and promise nobody's message.
func (c Config) builtIn(text string) string {
	text = strings.ReplaceAll(text, "{owner}", c.owner())
	if n := c.coordinator(); n != "" {
		return strings.NewReplacer("{Co}", n, "{co}", n).Replace(text)
	}
	return strings.NewReplacer("@{co}", "@NAME", "{Co}", "The coordinator", "{co}", "the coordinator").Replace(text)
}

// owner is the phrase after "talks to": the people of the board's hug.toml
// [people] (long name, else the short one) and "who own(s) the board":
// "Mia Holt, who owns the board", "Mia Holt and Sam Roe, who own the board".
// With none it is "the owner of the board" (fy8hh9). No person is built in.
func (c Config) owner() string {
	const none = "the owner of the board"
	dir := boardDir(repoRoot(c.Cwd))
	if dir == "" {
		return none
	}
	people, _ := hugtask.People(dir)
	var ns []string
	for _, p := range people {
		if p.Name != "" {
			ns = append(ns, p.Name)
		} else {
			ns = append(ns, p.Short)
		}
	}
	switch len(ns) {
	case 0:
		return none
	case 1:
		return ns[0] + ", who owns the board"
	}
	return strings.Join(ns[:len(ns)-1], ", ") + " and " + ns[len(ns)-1] + ", who own the board"
}

// texts are what the base holds: the common text and the role's text without
// its front matter.
func (c Config) texts(role string) (common, roleText string, err error) {
	common, roleText, _, err = c.rawTexts(role)
	_, _, roleText = frontMatter(roleText)
	return
}

// RoleText is the brief of role: the role's text without its front matter,
// from the project's .hug/team, else DATA/team, else hug's own (q5fc65).
func (c Config) RoleText(role string) string {
	_, t, err := c.texts(role)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(t)
}

// Fingerprint is what a base's conversation holds: the two texts, the hug
// version, the model and the thinking level. AGENTS.md is not in it: every
// fork reads its own folder's.
func (c Config) Fingerprint(role string) (string, error) {
	common, roleText, err := c.texts(role)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	for _, part := range []string{role, common, roleText, c.Version, c.Model, c.Thinking} {
		fmt.Fprintf(h, "%d:%s\n", len(part), part)
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

// Base is the record of a built base.
type Base struct {
	Role        string    `json:"role"`
	Session     string    `json:"session"`
	Fingerprint string    `json:"fingerprint"`
	HugVersion  string    `json:"hug_version"`
	Model       string    `json:"model,omitempty"`
	Thinking    string    `json:"thinking,omitempty"`
	Built       time.Time `json:"built"`
}

// BuildDir is the one folder every base is built in, so a session id never
// meets another folder's session and the build reads no member's AGENTS.md.
// A fork finds a base built in any folder.
func (c Config) BuildDir() string { return filepath.Join(c.DataDir, "team", "bases") }

// One record per fingerprint: the same inputs are never built twice, and a
// member on another model or an edited-then-reverted text finds its base.
func (c Config) recordPath(role, fp string) string {
	return filepath.Join(c.BuildDir(), role+"-"+fp[:8]+".json")
}

func (c Config) loadBase(role, fp string) (Base, bool) {
	b, err := os.ReadFile(c.recordPath(role, fp))
	if err != nil {
		return Base{}, false
	}
	var r Base
	if json.Unmarshal(b, &r) != nil {
		return Base{}, false
	}
	return r, true
}

// buildPrompt is the one message that makes a base: the texts, nothing of
// today's board. The fork's first message starts the work.
func buildPrompt(common, roleText string) string {
	if strings.TrimSpace(common) == "" {
		return strings.TrimSpace(roleText) +
			"\n\nThis is the base session every member of your role starts from: nothing is asked of you yet. Reply with the single word: ready."
	}
	return strings.TrimSpace(common) + "\n\n" + strings.TrimSpace(roleText) +
		"\n\nThis is the base session every member of your role starts from: nothing is asked of you yet. Reply with the single word: ready."
}

// coordinatorWrites ends the "nothing queued" line: who will message the
// member, or nothing when the board has no coordinator.
func coordinatorWrites(coordinator string) string {
	if coordinator == "" {
		return ""
	}
	return "; " + coordinator + " will message you"
}

// startMessage is the fork's first message: what every session does first
// (it runs now, in the fork, never frozen into the base), then the task.
func startMessage(name, role, task, title, model, repo, coordinator string, next, project bool) string {
	if project {
		// The project's common.md says what a session does first; hug does not
		// assume the project tracks its work in hug tasks.
		s := "You are " + name + ", the " + role + ". Do what common.md says under Start of every session, then continue."
		if task != "" {
			s += " Your task: " + task + "."
		}
		if next && task == "" {
			s += " The task you finished is over: its handover is where common.md says it goes; start again from Start of every session."
		}
		return s
	}
	s := "You are " + name + ", the " + role + " on the hug team."
	if task != "" {
		// t9133j: the spawn says which task; the member takes it without asking.
		if model == "" {
			model = "MODEL"
		}
		s += " Your task is " + task
		if title != "" {
			s += " (" + title + ")"
		}
		s += ". Take it now: hug task take " + task + " --model " + model + " --as " + name + "."
	}
	if repo != "" {
		s += " The project folder is " + repo + "; hug task and hug msg run from there. " + worktreeCommand(repo, name, role, task) + "."
	}
	s += " Start: read AGENTS.md in your worktree; run hug task next --mine and hug msg inbox (HUG_USER=" + name + "); then hug task show ID and read ALL of it."
	if next && task == "" {
		s += " The task you finished is over and its handover is in its notes. If you already hold a doing task (hug task next --mine lists it first), read its notes and go on with it; else take the next one queued for you (hug task next --mine). Nothing queued: say so in one line and stop" + coordinatorWrites(coordinator) + "."
	}
	return s
}

// handoverMessage is the fork's first message after a handover (tm86js): the
// same task, already taken, its worktree and branch already made. The member
// reads the last handover note and goes on.
func handoverMessage(name, role, task, title, repo string, project bool) string {
	if project {
		return "You are " + name + ", the " + role + ". Do what common.md says under Start of every session, then continue. Your task is " + task + "; this continues it after a handover you wrote in the session before this one: read the last handover note first (the note that begins \"handover:\"), and your worktree and branch already exist."
	}
	s := "You are " + name + ", the " + role + " on the hug team. Your task is " + task
	if title != "" {
		s += " (" + title + ")"
	}
	s += ". This continues it after a handover you wrote in the session before this one. The task is already yours and doing; do not take it again."
	if repo != "" {
		s += " The project folder is " + repo + "; hug task and hug msg run from there."
		s += " Your worktree " + filepath.Join(repo, ".hug", "wt", name+"-"+task) + " and branch " + task + " already exist: do not add the worktree again."
	} else {
		s += " Your worktree and branch already exist: do not add the worktree again."
	}
	s += " Start: read AGENTS.md in your worktree; run hug task next --mine and hug msg inbox (HUG_USER=" + name + "); then hug task show " + task + ", read ALL of it, and read the last handover note first (the note that begins \"handover:\"). Then go on from its next step."
	return s
}

// ModelFlags are the pig flags that must match between base and fork.
func (c Config) modelFlags() []string {
	var f []string
	if c.Model != "" {
		f = append(f, "--model", c.Model)
	}
	if c.Thinking != "" {
		f = append(f, "--thinking", c.Thinking)
	}
	return f
}

// Fork makes sure the role's base is current, then starts pig as a fork of it.
func (c Config) Fork(arg string) error {
	c, role, err := c.resolve(arg)
	if err != nil {
		return err
	}
	if c.Name == "" {
		return refuse("no member name", "hug team fork "+role+" --name NAME (or set HUG_USER)")
	}
	if l := c.twinOf(c.Name); l != nil { // skc0rw: before the base is built
		return twinError(l, isTerminal(), c.descends(l.Pid))
	}
	if c.Pig == "" {
		return refuse("pig is not on PATH", "install pig, or give its path: hug team fork "+role+" --pig /path/to/pig")
	}
	if fi, err := os.Stat(c.Cwd); err != nil || !fi.IsDir() {
		return refuse(c.Cwd+" is not a folder", "hug team fork "+role+" --cwd an-existing-worktree (the member's worktree)")
	}
	var args []string
	if c.Resume != "" {
		// ez1c9h: the member's own session log, its context kept.
		args = append([]string{"--session", c.Resume, "--name", c.Name}, c.modelFlags()...)
		args = append(args, "--", c.ResumeMsg)
	} else {
		if role == Foreman {
			c.handoverTask = c.unreadHandover()
		}
		if args, err = c.forkArgs(role); err != nil {
			return err
		}
	}
	env := []string{}
	for _, e := range c.Env { // a member is only itself (qdxpch): the caller's HUG_USER and HUG_TEAM_* never leak in
		if !strings.HasPrefix(e, "HUG_TEAM_") && !strings.HasPrefix(e, "HUG_USER=") && !strings.HasPrefix(e, envpkg.Model+"=") && !strings.HasPrefix(e, envpkg.Effort+"=") {
			env = append(env, e)
		}
	}
	env = append(env, "HUG_USER="+c.Name, "HUG_TEAM_ROLE="+role)
	// The harness knows the model; the member's belief about itself is not
	// evidence (33320s): take and the commit-msg gate hold it to these.
	if m := c.Model; m != "" {
		env = append(env, envpkg.Model+"="+m[strings.LastIndex(m, "/")+1:])
	}
	if c.Thinking != "" {
		env = append(env, envpkg.Effort+"="+c.Thinking)
	}
	if p := projectName(ProjectDir(c.Cwd)); p != "" {
		env = append(env, "HUG_TEAM_PROJECT="+p)
	}
	if c.Restart != "" {
		if role != Foreman { // a foreman's done ends nothing: no marker to leave (3cxk52)
			env = append(env, "HUG_TEAM_RESTART="+c.Restart)
		}
		env = append(env, "HUG_TEAM_BOARD="+c.Board, piginbox.IdleEnv+"="+c.IdleMarkerPath(), piginbox.ResumeEnv+"="+c.ResumePath())
	}
	if c.InstallPigExt != nil {
		if acted, err := c.InstallPigExt(); err != nil {
			fmt.Fprintf(c.Out, "hug team: could not install the PiG extension of %s: %v; the member starts with the one pig has\nfix: hug apps install\n", c.Version, err)
		} else if acted {
			fmt.Fprintf(c.Out, "hug team: installed the PiG extension of %s\n", c.Version)
		}
	}
	if c.handoverTask != "" && MarkHandoverRead != nil {
		// 9er4ew: the start message is made and pig is next: the handover counts as shown.
		if err := MarkHandoverRead(c.Name, c.Cwd, c.handoverTask); err != nil {
			fmt.Fprintf(c.Out, "hug team: could not write the read line of the handover on %s: %v; the next foreman is shown it again\nfix: hug task note %s --read-handover\n", c.handoverTask, err, c.handoverTask)
		}
	}
	return c.Exec(c.Pig, args, c.Cwd, env)
}

// forkArgs makes sure the role's base is current and returns the pig
// arguments that fork it.
func (c Config) forkArgs(role string) ([]string, error) {
	fp, err := c.Fingerprint(role)
	if err != nil {
		return nil, err
	}
	session := "hug-base-" + role + "-" + fp[:8]
	// Two runs started together share one base: the first builds it under
	// the lock, the second waits for the lock and finds the record (1fgspk).
	release, err := flock.Acquire(c.BuildDir() + ".lock")
	if err != nil {
		return nil, refuse("cannot lock the base build: "+err.Error(), "chmod u+w "+filepath.Dir(c.BuildDir()))
	}
	rec, have := c.loadBase(role, fp)
	switch {
	case have && rec.Fingerprint == fp && c.baseSessionGone(rec.Session):
		// s2fzxz: the record matches but pig's session is gone: build it again.
		fmt.Fprintf(c.Out, "base session %s is gone from pig's sessions: building it again\n", rec.Session)
		if err := c.build(role, session, fp); err != nil {
			release()
			return nil, err
		}
		rec = Base{Session: session}
	case have && rec.Fingerprint == fp:
		fmt.Fprintf(c.Out, "base current: %s (built %s)\n", rec.Session, rec.Built.Format("2006-01-02 15:04"))
	default:
		fmt.Fprintf(c.Out, "building base %s (no base yet for these inputs)\n", session)
		if err := c.build(role, session, fp); err != nil {
			release()
			return nil, err
		}
		rec = Base{Session: session}
	}
	release()
	args := append([]string{"--fork", rec.Session, "--name", c.Name}, c.modelFlags()...)
	var title string
	if c.Task != "" && c.AssignTask != nil && !c.projectCommon() {
		if title, err = c.AssignTask(c.Name, c.Cwd, c.Task); err != nil {
			return nil, refuse(err.Error(), "hug task show "+c.Task)
		}
	}
	if c.Handover && c.Task != "" {
		args = append(args, "--", handoverMessage(c.Name, role, c.Task, title, repoRoot(c.Cwd), c.projectCommon()))
		return args, nil
	}
	if role == Foreman {
		args = append(args, "--", foremanStartFor(c.handoverTask))
		return args, nil
	}
	args = append(args, "--", startMessage(c.Name, role, c.Task, title, c.Model[strings.LastIndex(c.Model, "/")+1:], repoRoot(c.Cwd), c.coordinator(), c.Next, c.projectCommon()))
	return args, nil
}

func (c Config) build(role, session, fp string) error {
	common, roleText, err := c.texts(role)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(c.BuildDir(), 0o755); err != nil {
		return refuse("cannot make "+c.BuildDir()+": "+err.Error(), "mkdir -p "+c.BuildDir())
	}
	args := []string{"-p", "--no-extensions", "--no-mcp", "--session-id", session, "--name", "hug-base-" + role}
	args = append(args, c.modelFlags()...)
	args = append(args, "--", buildPrompt(common, roleText))
	cmd := exec.Command(c.Pig, args...)
	cmd.Dir = c.BuildDir()
	cmd.Env = c.Env
	out, err := cmd.CombinedOutput()
	if err != nil {
		tail := strings.TrimSpace(string(out))
		if len(tail) > 300 {
			tail = tail[len(tail)-300:]
		}
		return refuse("building the "+role+" base failed ("+err.Error()+"): "+tail,
			"run it yourself to see why: "+shellquote.Join(shellquote.Current(), "cd "+c.BuildDir(), c.Pig+" -p --no-extensions --no-mcp --session-id "+session+" \"ready?\""))
	}
	now := time.Now
	if c.Now != nil {
		now = c.Now
	}
	rec := Base{Role: role, Session: session, Fingerprint: fp, HugVersion: c.Version, Model: c.Model, Thinking: c.Thinking, Built: now().UTC()}
	b, _ := json.MarshalIndent(rec, "", "  ")
	if err := os.WriteFile(c.recordPath(role, fp), append(b, '\n'), 0o644); err != nil {
		return refuse("cannot write the base record: "+err.Error(), "chmod u+w "+c.BuildDir())
	}
	return nil
}

// worktreeCommand is the sentence that gives the member its own worktree:
// the command, and that work happens only there. A reviewer (the architect
// role) gets a detached one: the engineer has the task branch checked out in
// its own worktree, and git refuses a second checkout of it (tykdwy).
func worktreeCommand(repo, name, role, task string) string {
	if role == "architect" {
		return "Your worktree, detached at the task's branch tip, because the engineer has the branch checked out and git allows one checkout of it (commit nothing on the branch): " +
			reviewWorktreeShell(repo, name, task) + "; work only there, never in a worktree you did not add"
	}
	return "Your worktree: " + worktreeShell(repo, name, task) + "; work and commit only there, never in a worktree you did not add"
}

// reviewWorktreeShell puts the reviewer's detached worktree REPO/.hug/wt/NAME-ID
// at origin/ID (what the engineer pushed) when it exists, else at the local
// branch ID, else at origin/main, and then says so in one line: no branch ID
// does not mean no work (it may be on another task's branch). A second round
// finds the folder there at the old tip: it moves to the new tip (checkout
// --detach), or is refused with a fix when it has uncommitted changes.
func reviewWorktreeShell(repo, name, task string) string {
	id := task
	if id == "" {
		id = "ID"
	}
	wt := filepath.Join(repo, ".hug", "wt", name+"-"+id)
	g := "git -C " + repo
	return g + " fetch origin && if " + g + " rev-parse -q --verify refs/remotes/origin/" + id + " >/dev/null; then T=origin/" + id +
		"; elif " + g + " rev-parse -q --verify refs/heads/" + id + " >/dev/null; then T=" + id +
		"; else T=origin/main; echo 'hug: no branch " + id + " exists, so this worktree is at origin/main; look for the task'\\''s branch in its notes: hug task show " + id + "'; fi" +
		"; if [ -e " + wt + " ]; then if [ -n \"$(git -C " + wt + " status --porcelain)\" ]; then " +
		"echo 'hug: " + wt + " has uncommitted changes, so it was not moved to the new tip' >&2; " +
		"echo 'fix: git -C " + wt + " stash, or remove it: " + g + " worktree remove --force " + wt + ", then run this command again' >&2; false; " +
		"else git -C " + wt + " checkout -q --detach $T; fi; else " + g + " worktree add --detach " + wt + " $T; fi"
}

// worktreeShell adds the member's worktree at REPO/.hug/wt/NAME-ID (.hug is
// git-ignored and Go skips dot folders), from origin/main on a new branch ID;
// when ID already exists, locally or on origin (an amend round), it checks that
// branch out instead, never resetting it (no -B). ID stands until there is a task.
func worktreeShell(repo, name, task string) string {
	id := task
	if id == "" {
		id = "ID"
	}
	wt := filepath.Join(repo, ".hug", "wt", name+"-"+id)
	g := "git -C " + repo
	return g + " fetch origin && if " + g + " rev-parse -q --verify refs/heads/" + id + " >/dev/null || " + g + " rev-parse -q --verify refs/remotes/origin/" + id +
		" >/dev/null; then " + g + " worktree add " + wt + " " + id + "; else " + g + " worktree add " + wt + " -b " + id + " origin/main; fi"
}

// repoRoot is the main checkout of the repository dir is in: its own root,
// or, from a linked worktree, the root its .git file points back to. "" when
// dir is in no repository.
func repoRoot(dir string) string {
	d, err := filepath.Abs(dir)
	if err != nil {
		return ""
	}
	for {
		g := filepath.Join(d, ".git")
		if fi, err := os.Stat(g); err == nil {
			if fi.IsDir() {
				return d
			}
			b, _ := os.ReadFile(g)
			if gd, ok := strings.CutPrefix(strings.TrimSpace(string(b)), "gitdir: "); ok {
				if i := strings.LastIndex(filepath.ToSlash(gd), "/.git/worktrees/"); i >= 0 {
					return filepath.FromSlash(filepath.ToSlash(gd)[:i])
				}
			}
			return d
		}
		up := filepath.Dir(d)
		if up == d {
			return ""
		}
		d = up
	}
}

func envValue(env []string, key string) string {
	v := ""
	for _, e := range env {
		if x, ok := strings.CutPrefix(e, key+"="); ok {
			v = x
		}
	}
	return v
}

// sessionRoot is the folder pig keeps sessions in, in pig's own order: the
// session dir variable, then the agent dir's sessions folder. ok false: hug
// cannot tell (the shared-mode PI_ variables, a sessionDir setting, or no such
// folder), and a base is then never called gone.
func sessionRoot(env []string) (string, bool) {
	if envValue(env, "PI_CODING_AGENT_DIR") != "" || envValue(env, "PI_CODING_AGENT_SESSION_DIR") != "" {
		return "", false
	}
	if d := envValue(env, "PIG_CODING_AGENT_SESSION_DIR"); d != "" {
		return d, true
	}
	agent := envValue(env, "PIG_CODING_AGENT_DIR")
	if agent == "" {
		home := envValue(env, "HOME")
		if home == "" {
			var err error
			if home, err = os.UserHomeDir(); err != nil {
				return "", false
			}
		}
		agent = filepath.Join(home, ".pig", "agent")
	}
	if b, err := os.ReadFile(filepath.Join(agent, "settings.json")); err == nil {
		var st struct {
			SessionDir string `json:"sessionDir"`
		}
		if json.Unmarshal(b, &st) != nil || st.SessionDir != "" {
			return "", false
		}
	}
	return filepath.Join(agent, "sessions"), true
}

// baseSessionGone: pig's session file of the base is not in any folder of the
// session root. pig names it TIMESTAMP_ID.jsonl in a folder per project path,
// and --fork finds it in any, so every folder is looked in.
func (c Config) baseSessionGone(session string) bool {
	root, ok := sessionRoot(c.Env)
	if !ok {
		return false
	}
	if fi, err := os.Stat(root); err != nil || !fi.IsDir() {
		return false
	}
	// Under the default root pig keeps a folder per project path; with a
	// session dir set (variable or flag) it keeps the files straight in it.
	// Measured with pig, which finds a base in either place: look in both.
	for _, pat := range []string{filepath.Join(root, "*", "*_"+session+".jsonl"), filepath.Join(root, "*_"+session+".jsonl")} {
		if m, err := filepath.Glob(pat); err != nil || len(m) > 0 {
			return false
		}
	}
	return true
}

// foremanText is the foreman's whole text (3cxk52): hug's own, with the
// board's owner in it, then the project's .hug/team/foreman.md after it (a
// project adds its release command and habits; unlike the other roles it does
// not replace the built-in text). common.md is not part of it: it speaks to a
// member about its foreman. The project file's front matter (model, thinking)
// stays the text's front matter.
func (c Config) foremanText() (string, error) {
	text := c.builtIn(defaultForeman)
	for _, d := range c.teamDirs() {
		b, e := os.ReadFile(filepath.Join(d, Foreman+".md"))
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return "", refuse("cannot read "+filepath.Join(d, Foreman+".md")+": "+e.Error(), "chmod u+r "+filepath.Join(d, Foreman+".md"))
		}
		model, thinking, body := frontMatter(string(b))
		head := ""
		if model != "" {
			head += "model: " + model + "\n"
		}
		if thinking != "" {
			head += "thinking: " + thinking + "\n"
		}
		if head != "" {
			head = "---\n" + head + "---\n"
		}
		return head + strings.TrimSpace(text) + "\n\n" + strings.TrimSpace(body) + "\n", nil
	}
	return text, nil
}

// foremanStart is the foreman's first message (3cxk52): no task, no worktree;
// the board says what waits.
const foremanStart = "hug task requests; hug msg inbox; hug task plan; then drive the first thing that waits on you."

// foremanStartFor is foremanStart, led by one line that names the task with
// the last foreman's handover when there is one (9er4ew).
func foremanStartFor(task string) string {
	if task == "" {
		return foremanStart
	}
	return "The last foreman left a handover on task " + task + ": hug task show " + task + ", and read its newest handover note first, and the notes after it. Then: " + foremanStart
}

// unreadHandover is the task of the coordinator's newest handover that no
// foreman has been shown, "" when there is none or the board cannot be read.
func (c Config) unreadHandover() string {
	co := c.coordinator()
	dir := boardDir(repoRoot(c.Cwd))
	if co == "" || dir == "" {
		return ""
	}
	id, ok, err := hugtask.UnreadHandover(dir, co)
	if err != nil || !ok {
		return ""
	}
	return id
}
