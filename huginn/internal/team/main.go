package team

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/veridit/hug/huginn/gitbranch"
	"github.com/veridit/hug/internal/datadir"
)

const help = `hug team run ROLE [same flags]: like fork, but keeps the member working in this
terminal: when it runs hug task done, hug's PiG extension ends that pig and
this command forks a fresh one from the base, which takes the next task. It
stops when pig ends without a finished task (you quit). Load the extension
(pig -e or pig install, hug apps) for the restart to happen.

hug team run with no ROLE, in a terminal, opens a picker: who runs on this board now (icon, name, role,
task with title, what it waits on; the coordinator too when it runs in another harness), then the roles
to start in, each with a brief and, for an engineer or mechanic, the task it would take. j/k or arrows
and Enter start the role exactly as hug team run ROLE does, with the same flags; Esc starts nothing.
While a foreman runs its line says who and cannot be chosen. Without a terminal it refuses as before.

hug team run ROLE with no --name picks a free name itself (never HUG_USER, which is the
starter's): a name from hug's list of creatures that no task on the board has as
assignee or note author in the last 30 days and no running hug team run holds;
never a digit suffix. While it runs, DATA/team/live/NAME.KEY.json (KEY: this repository)
holds its pid, role, board and start; a file whose pid is dead counts for nothing.

In a terminal with tmux installed, hug team run starts the member inside hug's own tmux
server (tmux -L hug, config DATA/team/tmux.conf, never your ~/.tmux.conf) and attaches this
window to it: closing the window or quitting the terminal stops no member. hug team run NAME
of a member that runs there opens it again; Ctrl+Q (HUG_TEAM_DETACH_KEY, a tmux key name)
leaves the window and the member runs on. In its own window as before: no tmux on PATH,
Windows, no terminal, a run already in a tmux pane, or a member started by an earlier hug.

hug team stop NAME ends that one member of this repository: the run whose pid its live file
holds (checked to be a hug team run with a pig --name NAME), its pig and its tmux
pane (the pane the run records from TMUX_PANE), never the tmux server or another
pane, never found by a name pattern. It prints "ended NAME (pid N, session S)".
With no NAME it lists who is running and refuses. A pig resumed by hand has no
live file and is refused.

hug team restart NAME

Restarts a running member on the installed hug, in the same conversation: it
waits for the end of the member's turn (no turn is cut off), ends its pig there,
and starts it again on its own session log with the same model and thinking,
in hug's own tmux server. The foreman may ask for itself, a member for itself:
the asker only leaves a marker; its hug team run does the rest. A run in a plain
window or another tmux server goes on in hug's own window, and this window is
attached to it when it has a terminal. A run of an older hug cannot do this: it
is told so, with the way by hand. hug team run NAME of a member that does not
run resumes its last session (the foreman always; a member while its task is
still its own and open), --new starts fresh, --session FILE resumes that pig
session log of this project (refused while a live run holds it).

hug team ls prints each role with how many of this repository's members are running and their
names, then the project's members from .hug/team/members.json, those running marked live.

hug team fork ROLE [--name NAME] [--task ID] [--cwd DIR] [--model M] [--thinking L] [--pig PATH]

Starts a team member as a pig session forked from its role's base session
(ROLE: architect, engineer, mechanic or foreman), so it starts at the base's few
thousand tokens of context, not a long session's hundreds of thousands.
The base is built once by pig -p from hug's role texts and rebuilt when the
texts, hug's version, --model or --thinking change (use the same flags every
time). A file DATA/team/common.md or DATA/team/ROLE.md overrides a built-in
text; DATA is hug's data folder. NAME defaults to HUG_USER; --cwd (default:
here) is the member's worktree; the fork runs as HUG_USER=NAME.

A project brings its own team (a4zj2d): a folder .hug/team in the repository
(found walking up from --cwd) holds common.md, ROLE.md (optional front matter
model: and thinking:) and members.json {NAME: {role, model, thinking, harness,
note}}. Per file the repository's beats DATA/team, which beats the built-in.
Then hug team fork NAME is enough: role, model and thinking come from the
member (a flag wins, then the member, then the role's front matter). A member
whose harness is not pig is refused: start it in its own harness. With a
project common.md the member's first message points at its Start of every
session instead of hug tasks.
The foreman (3cxk52): hug team run foreman is the whole command. It starts a pig that
runs the board, with no task, under the coordinator's name (hug.toml [board]
coordinator). Its text is hug's foreman text alone (no common.md), then the project's
.hug/team/foreman.md after it when there is one (it adds to the built-in text; unlike
the other roles it does not replace it). hug does not restart it on hug task done,
pokes it only after 10 minutes of silence while a review, a question or a request to
it waits (once per state, naming the oldest and the command), and still wakes it by
messages, CI ends and timed wakes. It is refused only when a live session in this
repository already has the coordinator's name: end that session, or start under another
name. hug team run foreman --name OTHER is a trial: it starts, says that OTHER is not the
coordinator (reviews and requests still go to the coordinator), and hug task coordinator
OTHER moves the role.
Before pig starts, a stale PiG extension (an older hug's) is replaced by this
hug's, as hug apps install does, and one line says so; a current one says nothing.
`

// Tell sends text to the board's coordinator as member name, from the
// member's folder dir (9dks0z). hug sets it to the msg package's in-process
// send, so the message's sender is the member, not the OS user; nil (tests
// that do not set it) tells nobody.
var Tell func(name, dir, text string) error

// AssignTask records member name on task in folder dir and returns the task's
// title (t9133j); hug sets it to run its own task commands as the member.
var AssignTask func(name, dir, task string) (string, error)

// TaskProgress reads what task has gained for member name in folder dir
// (tm86js): a string that changes with a new ticked check or a new commit on
// the task's branch; hug sets it. nil: no progress is ever seen.
var TaskProgress func(name, dir, task string) (string, error)

// WhoNames lists the names of every live session hug msg who knows (sqmry3);
// hug sets it. nil: only the board's and the team's names are avoided.
var WhoNames func() []string

// InstallPigExt installs hug's PiG extension when the installed one is stale
// and says whether it acted (z5v6fs); hug sets it. nil: no check.
var InstallPigExt func() (bool, error)

// selfExec replaces this process with the installed hug (b5xz4c). The tests
// of this package set it to nil: a Main in a test must never start the hug
// on the developer's PATH.
var selfExec = execSelf

// boardOf is the repository around cwd (its git common dir, the same from a
// linked worktree), "" outside every repository (8ppt3y). ls, stop and run
// all take their project from it.
func boardOf(cwd string) string {
	if loc, err := gitbranch.Locate(cwd); err == nil {
		return loc.Common
	}
	return ""
}

// Main is hug team's entry: args are those after "team".
func Main(args []string, version string, out, errOut io.Writer) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		fmt.Fprint(out, help)
		return 0
	}
	if args[0] == "stop" {
		cwd, _ := os.Getwd()
		c := Config{DataDir: datadir.Dir(nil), Cwd: cwd, Out: out, Board: boardOf(cwd)}
		if len(args) > 2 || (len(args) == 2 && strings.HasPrefix(args[1], "-")) {
			fmt.Fprintf(errOut, "hug team stop: unexpected %q\nfix: hug team stop NAME\n", args[len(args)-1])
			return 2
		}
		name := ""
		if len(args) == 2 {
			name = args[1]
		}
		if err := c.Stop(name); err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
		return 0
	}
	if args[0] == "restart" {
		cwd, _ := os.Getwd()
		c := Config{DataDir: datadir.Dir(nil), Cwd: cwd, Out: out, Board: boardOf(cwd)}
		if len(args) != 2 || strings.HasPrefix(args[1], "-") {
			fmt.Fprintf(errOut, "hug team restart: needs the NAME of one member\nfix: hug team restart NAME\n")
			return 2
		}
		if c.Board == "" {
			fmt.Fprintf(errOut, "hug team restart: %s is in no repository, and hug team restart restarts a member of the repository it is run in\nfix: hug team ls\n", cwd)
			return 1
		}
		if err := c.RestartMember(args[1]); err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
		return 0
	}
	if args[0] == "ls" {
		cwd, _ := os.Getwd()
		c := Config{DataDir: datadir.Dir(nil), Cwd: cwd, Out: out, Board: boardOf(cwd)}
		if len(args) > 1 {
			fmt.Fprintf(errOut, "hug team ls: unexpected %q\nfix: hug team ls\n", args[1])
			return 2
		}
		c.Ls()
		return 0
	}
	if args[0] != "fork" && args[0] != "run" {
		fmt.Fprintf(errOut, "hug team: unknown command %q\nfix: hug team help\n", args[0])
		return 2
	}
	if args[0] == "run" {
		var err error
		if args, err = applyEnvFile(args); err != nil { // zrym8c: the hosted run's own environment
			fmt.Fprintf(errOut, "hug team run: cannot read the environment file of the hosted start: %v\nfix: hug team run ROLE\n", err)
			return 1
		}
	}
	cwd, _ := os.Getwd()
	cont := TakeContinue() // before Env is read: the pig never sees it
	c := Config{DataDir: datadir.Dir(nil), Cwd: cwd, Version: version, Name: os.Getenv("HUG_USER"), Env: os.Environ(), Out: out, Exec: execPig}
	c.Pig, _ = exec.LookPath("pig")
	if args[0] == "run" {
		c.Exec = childExec
		c.Reexec = selfExec
		c.carried = cont
		c.Pane = os.Getenv("TMUX_PANE")
		c.Socket, _, _ = strings.Cut(os.Getenv("TMUX"), ",")
		c.HostLabel, c.DetachKey = os.Getenv("HUG_TEAM_HOST_LABEL"), os.Getenv("HUG_TEAM_DETACH_KEY")
		c.Name = "" // the starter's HUG_USER is not the member's name: --name or a free pick (2z2kdh)
	}
	var role string
	rest := args[1:]
	for i := 0; i < len(rest); i++ {
		a := rest[i]
		val := func() (string, bool) {
			if k, v, ok := strings.Cut(a, "="); ok && strings.HasPrefix(k, "--") {
				return v, true
			}
			if i+1 < len(rest) {
				i++
				return rest[i], true
			}
			return "", false
		}
		flag := strings.SplitN(a, "=", 2)[0]
		switch flag {
		case "--new":
			if args[0] != "run" {
				fmt.Fprintf(errOut, "hug team: unexpected %q\nfix: hug team help\n", a)
				return 2
			}
			c.New = true
		case "--name", "--task", "--cwd", "--model", "--thinking", "--pig", "--session":
			v, ok := val()
			if !ok || v == "" {
				fmt.Fprintf(errOut, "hug team: %s needs a value\nfix: hug team help\n", flag)
				return 2
			}
			switch flag {
			case "--name":
				c.Name = v
			case "--task":
				c.Task = v
			case "--cwd":
				c.Cwd = v
			case "--model":
				c.Model = v
			case "--thinking":
				c.Thinking = v
			case "--pig":
				c.Pig = v
			case "--session":
				c.Session = v
			}
		default:
			if strings.HasPrefix(a, "-") || role != "" {
				fmt.Fprintf(errOut, "hug team: unexpected %q\nfix: hug team help\n", a)
				return 2
			}
			role = a
		}
	}
	if args[0] == "run" {
		// The board this run serves: a done on any other board leaves no
		// restart marker (finch, snn616 re-review M1).
		c.Board = boardOf(c.Cwd)
		c.TellAs = Tell
		c.WhoNames = WhoNames
	}
	if role == "" && args[0] == "run" && c.Board != "" && isTerminal() {
		// ygjs8g: no role on a terminal opens the picker; its choice is hug team run ROLE.
		arg, ok, err := c.Pick(os.Stdin, out)
		if err != nil {
			fmt.Fprintf(errOut, "hug team run: the picker failed: %v\nfix: hug team run %s\n", err, strings.Join(Roles, "|"))
			return 1
		}
		if !ok {
			fmt.Fprintln(out, "hug team run: nothing started")
			return 0
		}
		role = arg
	}
	if role == "" {
		fmt.Fprintf(errOut, "hug team: %s needs a ROLE or a member NAME\nfix: hug team %s %s --name NAME (or: hug team %s NAME, for a member in .hug/team/members.json)\n", args[0], args[0], strings.Join(Roles, "|"), args[0])
		return 2
	}
	if args[0] == "run" && c.Board != "" {
		if code, done := c.hostRun(role, errOut); done { // zrym8c
			return code
		}
	}
	c.AssignTask = AssignTask
	c.Progress = TaskProgress
	c.InstallPigExt = InstallPigExt
	do := c.Fork
	if args[0] == "run" {
		do = c.Run
	}
	if err := do(role); err != nil {
		var ex *movedExit
		if errors.As(err, &ex) {
			return ex.code
		}
		fmt.Fprintln(errOut, err)
		return 1
	}
	return 0
}
