package team

import (
	"fmt"
	"github.com/veridit/hug/internal/shellquote"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// Stop is hug team stop NAME (bzw0e0): it ends that one member, found by the
// pid its hug team run recorded in DATA/team/live/NAME.json, never by a name
// pattern. It checks the pid is still that member's run (a pid is reused),
// ends the run and its pig, then the tmux pane the run lives in: that pane
// only, never the tmux server or another pane.
func (c Config) Stop(name string) error {
	if c.Board == "" {
		// 8ppt3y: outside every repository no member is this folder's; an empty
		// board would read as every board and end another project's member.
		for _, l := range c.liveMembers() {
			if l.Name == name {
				repo := l.Board
				if filepath.Base(repo) == ".git" {
					repo = filepath.Dir(repo)
				}
				return refuse(name+" runs in "+repo+"; this folder is in no repository, and hug team stop ends a member of the repository it is run in", shellquote.Join(shellquote.Current(), "cd "+repo, "hug team stop "+name))
			}
		}
		return refuse("hug team stop ends a member of the repository it is run in, and this folder is in none", "hug team ls")
	}
	if name == "" {
		var live []Live
		for _, l := range c.liveMembers() {
			if c.here(l.Board) {
				live = append(live, l)
			}
		}
		if len(live) == 0 {
			return refuse("hug team stop needs the NAME of one member and none is running", "hug team ls")
		}
		var names []string
		for _, l := range live {
			names = append(names, l.Name)
		}
		return refuse("hug team stop ends one member; running: "+strings.Join(names, ", "), "hug team stop "+names[0])
	}
	none := "; a pig resumed by hand (pig --session FILE --name NAME) has no live file, and hug cannot stop it: end it in its own terminal"
	if !nameRe.MatchString(name) {
		return refuse(fmt.Sprintf("%q is not a member name%s", name, none), "hug team ls")
	}
	mine, other := c.liveOf(name)
	if mine == nil && other != nil {
		repo := other.Board
		if filepath.Base(repo) == ".git" {
			repo = filepath.Dir(repo)
		}
		return refuse(name+" runs in another repository ("+repo+"), not in this one; hug team stop ends this repository's member", shellquote.Join(shellquote.Current(), "cd "+repo, "hug team stop "+name))
	}
	if mine == nil {
		return refuse("no member "+name+" is running under hug team run"+none, "hug team ls")
	}
	l := *mine
	if !pidAlive(l.Pid) {
		return refuse(name+"'s hug team run (pid "+strconv.Itoa(l.Pid)+") is not running: its live file is stale"+none, "hug team ls")
	}
	pig, err := c.memberPig(name, l.Pid)
	if err != nil {
		return err
	}
	session := "none"
	if l.Pane != "" {
		if s := c.tmux(l.Socket, "display-message", "-p", "-t", l.Pane, "#{session_name}"); s != "" {
			session = s
		}
	}
	// The run first, so it does not tell the coordinator that its pig ended.
	for _, pid := range []int{l.Pid, pig} {
		if pid == 0 {
			continue
		}
		if p, err := os.FindProcess(pid); err == nil {
			p.Signal(syscall.SIGTERM)
		}
	}
	if l.Pane != "" {
		c.tmux(l.Socket, "kill-pane", "-t", l.Pane)
	}
	os.Remove(l.file)
	note := ""
	if pig == 0 {
		note = "; its pig had already ended"
	}
	fmt.Fprintf(c.Out, "ended %s (pid %d, session %s%s)\n", name, l.Pid, session, note)
	return nil
}

// tmux runs the tmux binary against socket and returns its trimmed output.
func (c Config) tmux(socket string, args ...string) string {
	bin := c.Tmux
	if bin == "" {
		bin = "tmux"
	}
	if socket != "" {
		args = append([]string{"-S", socket}, args...)
	}
	out, _ := exec.Command(bin, args...).Output()
	return strings.TrimSpace(string(out))
}

// memberPig checks that pid is name's hug team run and returns the pid of its
// child pig, 0 when the run's pig has ended (a member at its context limit;
// the run waits in its pane). The run's command is "hug team run ..." and the
// child's is
// "pig ... --name NAME"; anything else is another process under a reused pid.
func (c Config) memberPig(name string, pid int) (int, error) {
	procs, err := c.procs()
	if err != nil {
		return 0, refuse("cannot read the process list: "+err.Error(), "hug team ls")
	}
	run, other, pig := memberIn(procs, name, pid)
	if !run || other {
		return 0, refuse(fmt.Sprintf("pid %d, recorded for %s, is not %s's hug team run: the pid was reused; nothing was ended", pid, name, name), "hug team ls")
	}
	return pig, nil
}

// Proc is one row of the process list.
type Proc struct {
	Pid, Ppid int
	Args      []string
}

// procs reads the process list, once per command: c.Procs, or ps.
func (c Config) procs() ([]Proc, error) {
	if c.Procs != nil {
		return c.Procs()
	}
	out, err := exec.Command("ps", "-ax", "-o", "pid=,ppid=,command=").Output()
	if err != nil {
		return nil, err
	}
	var ps []Proc
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Fields(line)
		if len(f) < 3 {
			continue
		}
		p, e1 := strconv.Atoi(f[0])
		pp, e2 := strconv.Atoi(f[1])
		if e1 != nil || e2 != nil {
			continue
		}
		ps = append(ps, Proc{p, pp, f[2:]})
	}
	return ps, nil
}

// memberIn reads procs for member name's run at pid: run is true when pid is
// a hug team run; other when that run, or a pig child of it, is another
// member's (its own --name is not name); pig is the pid of its child pig
// called name, 0 when that has ended.
func memberIn(procs []Proc, name string, pid int) (run, other bool, pig int) {
	for _, pr := range procs {
		args := pr.Args
		if pr.Pid == pid && isHugTeamRun(args) {
			run = true
			if n := flagValue(args, "--name"); n != "" && n != name {
				other = true
			}
		}
		if pr.Ppid == pid && isPigNamed(args, name) {
			pig = pr.Pid
		} else if pr.Ppid == pid && isPig(args) {
			other = true
		}
	}
	return
}

func isHugTeamRun(args []string) bool {
	for i := 0; i+2 < len(args); i++ {
		if filepath.Base(args[i]) == "hug" && args[i+1] == "team" && args[i+2] == "run" {
			return true
		}
	}
	return false
}

func isPigNamed(args []string, name string) bool {
	pig := false
	for i, a := range args {
		if i < 2 && filepath.Base(a) == "pig" {
			pig = true
		}
		if pig && a == "--name" && i+1 < len(args) && args[i+1] == name {
			return true
		}
	}
	return false
}

func isPig(args []string) bool {
	return len(args) > 0 && (filepath.Base(args[0]) == "pig" || len(args) > 1 && filepath.Base(args[1]) == "pig")
}

func flagValue(args []string, flag string) string {
	for i, a := range args {
		if a == flag && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}
