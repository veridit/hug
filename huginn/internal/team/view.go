package team

import (
	"io"
	"os"
	"os/exec"
	"runtime"
	"time"

	"github.com/veridit/hug/huginn/piginbox"
	"github.com/veridit/hug/internal/datadir"
	"github.com/veridit/hug/internal/shellquote"
)

// Row is one live member as the TEAM page of hug tui shows it (evkbvm).
type Row struct {
	Name, Role, Icon string
	Task, Title      string
	State            string // "working", "waiting" or "idle"
	Reason           string // what a waiting member waits for
	Since            time.Time
	Openable         bool
	WhyNot           string // Enter's answer for a member that cannot be opened, with its fix: line
	Peekable         bool
}

// SessionLogOf is the session log of member name, for its last word; hug sets
// it (huginn/run). nil or "": none is known.
var SessionLogOf func(name string) string

// tmuxBin is the tmux binary, "" when there is none.
func (c Config) tmuxBin() string {
	if c.Tmux != "" {
		return c.Tmux
	}
	p, _ := exec.LookPath("tmux")
	return p
}

// Rows is this project's live members, and the coordinator when it runs in
// another harness. State is hug team run's own judgment (liveness.go): a
// wait on the board is waiting; the idle marker the extension leaves when a
// turn ends is idle, since its time; a member that holds no task has nothing
// to work on, and is idle; every other is working.
func (c Config) Rows() ([]Row, error) {
	var out []Row
	listed := map[string]bool{}
	tmux := c.tmuxBin()
	for _, l := range c.liveMembers() {
		if !c.here(l.Board) {
			continue
		}
		listed[l.Name] = true
		r := Row{Name: l.Name, Role: l.Role, Icon: piginbox.Icon(l.Name), State: "idle"}
		if DoingRows != nil {
			if b, err := DoingRows(l.Name, c.Cwd); err == nil {
				if row, ok := piginbox.BoardRows(b, time.Local)[l.Name]; ok {
					r.Task, r.Title = row.Task, row.Title
					if row.Wait != "" {
						r.State, r.Reason, r.Since = "waiting", row.Wait, row.Since
					} else {
						r.State = "working"
						if SessionLogOf != nil {
							// Quiet since its last word: the newest entry of its session log.
							r.Since = lastActivity(SessionLogOf(l.Name))
						}
					}
				}
			}
		}
		if r.State != "waiting" && r.Task != "" {
			mc := c
			mc.Name = l.Name
			if m, ok := piginbox.ReadIdle(mc.IdleMarkerPath()); ok {
				r.State, r.Since = "idle", m.At
			}
		}
		r.Peekable = l.Socket != "" && l.Pane != "" && tmux != ""
		switch {
		case tmux != "" && runtime.GOOS != "windows" && l.Socket != "" && socketIsHugs(l.Socket, c.hostLabel()):
			r.Openable = true
		default:
			r.WhyNot = c.whyNot(l, tmux, r.Task != "")
		}
		out = append(out, r)
	}
	if co, live := c.coordinatorLive(); len(live) > 0 && !listed[co] {
		in := "another harness"
		if h := harnessOf(live[0]); h != "" {
			in = h
		}
		out = append(out, Row{Name: co, Role: Foreman, Icon: piginbox.Icon(co), State: "working",
			WhyNot: co + " can't be opened: it runs in " + in + ", and hug has no screen of it.\nfix: go to the window " + co + " was started in"})
	}
	return out, nil
}

// whyNot is the line and the fix: line for a member that cannot be opened.
func (c Config) whyNot(l Live, tmux string, works bool) string {
	stop := "hug team stop " + l.Name + ", then hug team run " + l.Name
	if works {
		// A member at work is not told to stop without a word.
		stop = "when it has finished its task: " + stop
	}
	switch {
	case l.Socket == "":
		return l.Name + " can't be opened: it runs in a terminal window of its own, not in hug's server.\nfix: " + stop
	case tmux == "" || runtime.GOOS == "windows":
		return l.Name + " can't be opened from here: tmux is not installed (hug opens members through it).\nfix: install tmux (brew install tmux, or apt install tmux), or go to the window " + l.Name + " runs in"
	}
	sh := shellquote.Current()
	attach := "tmux -S " + shellquote.Word(sh, l.Socket) + " attach -t " + shellquote.Word(sh, l.Pane)
	return l.Name + " can't be opened: it runs in another tmux server, not in hug's.\nfix: " + attach + "  (or " + stop + ")"
}

func (c Config) memberLive(name string) (Live, bool) {
	for _, l := range c.liveMembers() {
		if l.Name == name && c.here(l.Board) {
			return l, true
		}
	}
	return Live{}, false
}

// Peek is the last screen of the member's tmux pane, read once: capture-pane
// on the pane its run recorded, on that pane's own server, read only.
func (c Config) Peek(name string) (string, error) {
	l, ok := c.memberLive(name)
	if !ok {
		return "", refuse(name+" does not run in this project", "hug team ls")
	}
	if l.Socket == "" || l.Pane == "" || c.tmuxBin() == "" {
		return "", refuse("no screen to show: "+name+" is not in a tmux pane", "hug team run "+name+" (when it has finished its task)")
	}
	bin := c.tmuxBin()
	out, err := exec.Command(bin, "-S", l.Socket, "capture-pane", "-p", "-t", l.Pane).Output()
	if err != nil {
		return "", refuse("no screen to show: tmux could not read "+name+"'s pane ("+err.Error()+")", "hug team ls")
	}
	return string(out), nil
}

// OpenCmd is the command that opens member name on the terminal: hug team
// run NAME, in the project's folder. It does the attaching (zrym8c).
func (c Config) OpenCmd(name string) (*exec.Cmd, error) {
	if !nameRe.MatchString(name) {
		return nil, refuse("cannot open "+name+": a member's name is letters only", "hug team ls")
	}
	exe := c.Exe
	if exe == "" {
		exe, _ = os.Executable()
	}
	if exe == "" {
		exe = "hug"
	}
	cmd := exec.Command(exe, "team", "run", name)
	cmd.Dir = c.Cwd
	cmd.Env = os.Environ()
	return cmd, nil
}

// BackWords is the detach key as a person types it.
func (c Config) BackWords() string { return keyWords(c.detachKey()) }

// ForDir is hug team as the TEAM page needs it: the members of the project
// that folder is in, with the settings hug team run reads from the environment.
func ForDir(cwd string) Config {
	return Config{DataDir: datadir.Dir(nil), Cwd: cwd, Board: boardOf(cwd), Out: io.Discard,
		HostLabel: os.Getenv("HUG_TEAM_HOST_LABEL"), DetachKey: os.Getenv("HUG_TEAM_DETACH_KEY")}
}
