package team

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
)

// twinOf is the living run of this repository under one of names that is not
// this process (skc0rw): one live run per name and project. The judgment is
// liveMembers', pid and name, never the file alone; a stale file is no twin.
func (c Config) twinOf(names ...string) *Live {
	// Not this process's own file (a run that replaced itself with the
	// installed hug keeps its pid, b5xz4c), not another repository's, and
	// under one of names.
	var self map[int]bool
	couldBe := func(l Live) bool {
		if !c.here(l.Board) || !slices.Contains(names, l.Name) {
			return false
		}
		if self == nil {
			self = c.ownRuns()
		}
		return !self[l.Pid]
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

// ownRuns are this process's pid and its ancestors': the run that forks the
// next session of a member is that member (hug's own fork, and a fork typed by
// the member's pig, a child of the run).
func (c Config) ownRuns() map[int]bool {
	self := map[int]bool{os.Getpid(): true}
	ppid := map[int]int{}
	if ps, err := c.procs(); err == nil {
		for _, p := range ps {
			ppid[p.Pid] = p.Ppid
		}
	}
	for p := os.Getpid(); len(self) < 64; {
		pp, ok := ppid[p]
		if !ok || pp <= 1 || self[pp] {
			break
		}
		self[pp], p = true, pp
	}
	return self
}

// twinError says where the member runs. Nothing running is ended by hug team
// run, and the fix: line is one an agent may run unread: it opens the member
// (a person at a terminal) or writes to it, never ends it. How to move it is
// in the sentence, in a person's words.
func twinError(l *Live, terminal, itself bool) error {
	n := l.Name
	where := "in a plain window (pid " + strconv.Itoa(l.Pid)
	if tty := ttyOf(l.Pid); tty != "" {
		where += ", terminal " + tty
	}
	where += ")"
	fix := "hug msg send " + n + ` "your text"`
	if l.Pane != "" && l.Socket != "" {
		where = "in another window (tmux pane " + l.Pane + ")"
		if terminal {
			fix = "tmux -S " + l.Socket + " attach -t " + l.Pane
		}
	}
	return refuse(n+" runs already, "+where+". Nothing was started. To move it into hug's own window when it has finished its task: hug team stop "+n+", then hug team run "+n, fix)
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
		fmt.Fprintln(errOut, twinError(l, isTerminal(), false))
		return 1, true
	}
	return 0, false
}
