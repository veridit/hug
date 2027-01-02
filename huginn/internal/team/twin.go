package team

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"

	"github.com/veridit/hug/internal/shellquote"
)

// twinOf is the living run of this repository under one of names that is not
// this process (skc0rw): one live run per name and project. The judgment is
// liveMembers', pid and name, never the file alone; a stale file is no twin.
func (c Config) twinOf(names ...string) *Live {
	// Not this process's own file (a run that replaced itself with the
	// installed hug keeps its pid, b5xz4c), not another repository's, and
	// under one of names.
	couldBe := func(l Live) bool {
		return c.here(l.Board) && l.Pid != os.Getpid() && slices.Contains(names, l.Name)
	}
	// Only a file that could be a twin's starts the judgment, which also
	// removes the stale files it finds: a start under a free name sweeps nothing.
	cand := false
	for _, l := range c.liveFiles() {
		cand = cand || couldBe(l)
	}
	if !cand {
		return nil
	}
	for _, l := range c.liveMembers() {
		if couldBe(l) {
			l := l
			return &l
		}
	}
	return nil
}

// twinError says where the member runs and how to move it. Nothing running is
// ended by hug team run.
func twinError(l *Live) error {
	where := "in a plain window (pid " + strconv.Itoa(l.Pid)
	if tty := ttyOf(l.Pid); tty != "" {
		where += ", terminal " + tty
	}
	where += ")"
	if l.Pane != "" && l.Socket != "" {
		where = "in another window (tmux pane " + l.Pane + "): tmux -S " + l.Socket + " attach -t " + l.Pane
	}
	n := l.Name
	return refuse(n+" runs already, "+where+"; hug team run started nothing (a second run under the name would be two agents on one task). The fix line ends it: use it once "+n+" has finished its task",
		shellquote.Join(shellquote.Current(), "hug team stop "+n, "hug team run "+n))
}

func ttyOf(pid int) string {
	out, err := exec.Command("ps", "-o", "tty=", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		return ""
	}
	t := strings.TrimSpace(string(out))
	if t == "?" || t == "??" {
		return ""
	}
	return t
}

// refuseTwin is hug team run's answer when the member it names lives: the
// name given (--name, or the roster's), else the argument itself, which may
// be the name of a member hug picked.
func (c Config) refuseTwin(role string, errOut io.Writer) (code int, refused bool) {
	names := []string{c.Name, role}
	if rc, _, err := c.resolve(role); err == nil && rc.Name != "" {
		names[0] = rc.Name
	}
	if l := c.twinOf(names...); l != nil {
		fmt.Fprintln(errOut, twinError(l))
		return 1, true
	}
	return 0, false
}
