package cli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/veridit/hug/huginn/internal/land"
)

// cleanEnv is the land environment the cleanup of a task's leftovers runs in
// (qv0wy1): the project folder, and who works in a worktree.
func (a *App) cleanEnv() land.Env {
	busy := a.LandBusy
	if busy == nil {
		busy = procBusy
	}
	return land.Env{Dir: a.Cwd, GH: a.GH, Busy: busy}
}

// cleanCtx bounds a cleanup that talks to origin.
func (a *App) cleanCtx(ctx context.Context) (context.Context, context.CancelFunc) {
	d := a.CleanTimeout
	if d == 0 {
		d = 10 * time.Second
	}
	return context.WithTimeout(ctx, d)
}

// taskClean is what task id leaves behind: its branch (the one recorded at
// take, else the id) and its newest approved tip.
func (a *App) taskClean(s *session, id string) (land.Clean, bool) {
	d, err := s.s.Get(id)
	if err != nil {
		return land.Clean{}, false
	}
	c := land.Clean{ID: d.Task.ID, Branch: d.Task.Branch}
	// The branch recorded at take can be the main checkout's own (main): never
	// that one. Asking git for the default branch costs processes, so only a
	// branch with a name of its own is checked.
	switch c.Branch {
	case "", "main", "master":
		c.Branch = c.ID
	case c.ID:
	default:
		if c.Branch == mainBranchName(a.Cwd) {
			c.Branch = c.ID
		}
	}
	if ans := d.LastAnswer(); ans != nil && ans.Stage == "review" {
		c.Approved, _ = land.ApprovedSHA(ans.Text)
	}
	return c, true
}

// procBusy names a process whose working folder is dir or under it: a live
// member's pig, a shell. When it cannot tell, it says so, and the worktree is
// kept.
func procBusy(dir string) string {
	dir = filepath.Clean(dir)
	under := func(p string) bool { return p == dir || strings.HasPrefix(p, dir+string(filepath.Separator)) }
	if resolved, err := filepath.EvalSymlinks(dir); err == nil {
		old := under
		under = func(p string) bool {
			return old(p) || p == resolved || strings.HasPrefix(p, resolved+string(filepath.Separator))
		}
	}
	self := os.Getpid()
	if runtime.GOOS == "linux" {
		ents, err := filepath.Glob("/proc/[0-9]*/cwd")
		if err != nil {
			return "an unknown process (cannot read /proc)"
		}
		for _, e := range ents {
			pid, _ := strconv.Atoi(strings.Split(e, "/")[2])
			if cwd, err := os.Readlink(e); err == nil && pid != self && under(cwd) {
				return "process " + strconv.Itoa(pid)
			}
		}
		return ""
	}
	out, err := exec.Command("lsof", "-a", "-d", "cwd", "-Fpcn").Output()
	if err != nil && len(out) == 0 {
		return "an unknown process (lsof failed)"
	}
	pid, cmd := 0, ""
	for _, l := range strings.Split(string(out), "\n") {
		if l == "" {
			continue
		}
		switch l[0] {
		case 'p':
			pid, _ = strconv.Atoi(l[1:])
		case 'c':
			cmd = l[1:]
		case 'n':
			if pid != self && under(l[1:]) {
				return cmd + " (pid " + strconv.Itoa(pid) + ")"
			}
		}
	}
	return ""
}
