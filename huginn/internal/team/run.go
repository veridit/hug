package team

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/veridit/hug/huginn/piginbox"
)

// MarkerPath is where the extension of member name's pig session leaves the
// restart marker (HUG_TEAM_RESTART).
func (c Config) MarkerPath() string {
	return filepath.Join(c.DataDir, "team", "restart", c.Name+".json")
}

// Run keeps a member working task after task in one terminal (snn616). It
// forks the role's base as a child of this process; when that pig ends and
// the extension has left the restart marker (the member ran hug task done),
// it forks again, fresh at the base's size, and the member takes the next
// task. A pig that ends without the marker is the person quitting: Run stops.
// The handover between two tasks is the first task's notes in hug.
func (c Config) Run(arg string) error {
	c, role, err := c.resolve(arg)
	if err != nil {
		return err
	}
	if c.Board == "" {
		return &Error{Problem: "hug team run serves one task board and " + c.Cwd + " is not in a git checkout", Fix: "hug team run " + role + c.nameFlag() + " --cwd /path/to/your/git/repo"}
	}
	// With no name hug picks a free one (2z2kdh); a name given wins.
	c, unregister, err := c.register(role)
	if err != nil {
		return err
	}
	defer unregister()
	if c.Notify == nil && c.TellAs != nil {
		name, dir, tell := c.Name, c.Cwd, c.TellAs
		c.Notify = func(text string) error { return tell(name, dir, text) }
	}
	fmt.Fprintf(c.Out, "hug team run: %s starts as %s\n", role, c.Name)
	c.rs = &restartBox{}
	c.Restart = c.MarkerPath()
	os.Remove(c.Restart) // a marker from an earlier run is not this run's
	os.Remove(c.IdleMarkerPath())
	stop := c.watch()
	defer stop()
	for {
		os.Remove(c.IdleMarkerPath()) // the next pig's idleness is its own
		c.rs.started(c.now())
		err := c.Fork(role)
		c.Resume, c.ResumeMsg = "", ""
		if err != nil {
			c.tellCoordinator(err)
			return err
		}
		if req := c.rs.take(); req != nil {
			// ez1c9h: the watcher stopped this pig; start it again on its log.
			fmt.Fprintf(c.Out, "hug team run: %s's model stream died; starting its pig again on its session log\n", c.Name)
			c.Resume, c.ResumeMsg = req.session, req.msg
			continue
		}
		r, ok := piginbox.TakeRestart(c.Restart)
		if !ok {
			c.tellEnded()
			return nil
		}
		fmt.Fprintf(c.Out, "hug team run: %s finished task %s; starting a fresh %s session from the base\n", c.Name, r.Task, role)
		c.Task, c.Next = "", true
	}
}

// restartBox is what the watcher asks of Run (ez1c9h): to start the member's
// pig again on its own log once the watcher has stopped it, and when this pig
// started (blind is not reported in its first BlindGrace).
type restartBox struct {
	mu       sync.Mutex
	req      *restartReq
	pigStart time.Time
}

type restartReq struct{ session, msg string }

func (b *restartBox) started(at time.Time) {
	b.mu.Lock()
	b.pigStart = at
	b.mu.Unlock()
}

func (b *restartBox) startedAt() time.Time {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.pigStart
}

func (b *restartBox) set(r *restartReq) {
	b.mu.Lock()
	b.req = r
	b.mu.Unlock()
}

func (b *restartBox) pending() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.req != nil
}

func (b *restartBox) take() *restartReq {
	b.mu.Lock()
	defer b.mu.Unlock()
	r := b.req
	b.req = nil
	return r
}

// stopPig kills the member's pig; childExec then returns and Run goes on. Its
// session log is append-only, so a kill loses nothing the log has.
func stopPig() error {
	pid := PigPID()
	if pid == 0 {
		return errors.New("no pig of this run is running")
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return p.Kill()
}

// pigPID is the pid of the pig child of this run, 0 between pigs; hug finds
// the member's own PiG session by it (1qy8cq).
var pigPID atomic.Int64

// PigPID is the pid of the member's pig, 0 when none runs.
func PigPID() int { return int(pigPID.Load()) }

// childExec runs pig as a child with this terminal and waits, for Run. An
// interrupt that the terminal sends to the whole foreground group reaches pig
// (which handles it); hug waits for pig's own end. pig's exit status is not
// hug's error: whether to start again is the marker's to say.
func childExec(pig string, args []string, dir string, env []string) error {
	cmd := exec.Command(pig, args...)
	cmd.Dir, cmd.Env = dir, env
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	defer signal.Stop(sig)
	err := cmd.Start()
	if err == nil {
		pigPID.Store(int64(cmd.Process.Pid))
		err = cmd.Wait()
		pigPID.Store(0)
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return nil
	}
	return err
}

// tellCoordinator says to the board's coordinator that this run could not
// start: the pane is read by nobody for hours (1fgspk). Its own failure is
// said in the pane and changes nothing else.
func (c Config) tellCoordinator(cause error) {
	if c.Notify == nil {
		return
	}
	text := "hug team run: " + c.Name + " could not start and is waiting for you.\n" + cause.Error()
	if err := c.Notify(text); err != nil {
		fmt.Fprintf(c.Out, "hug team run: could not tell the coordinator: %v\n", err)
	}
}

// tellEnded says to the board's coordinator that the member's pig ended
// without hug task done (it quit, crashed or was killed) and this run has
// stopped (g3j22b): the coordinator hears it from hug, not from watching
// the pane. The task is c.Task on the first pig; after a restart the member
// took its next task itself, so the fix lists the doing tasks.
func (c Config) tellEnded() {
	if c.Notify == nil {
		return
	}
	on, fix := "its task", "hug task ls --state doing"
	if c.Task != "" {
		on, fix = c.Task, "hug task show "+c.Task
	}
	text := "hug team run: " + c.Name + "'s session ended without hug task done on " + on + "; the run has stopped.\nfix: " + fix
	if err := c.Notify(text); err != nil {
		fmt.Fprintf(c.Out, "hug team run: could not tell the coordinator: %v\n", err)
	}
}

// nameFlag is " --name NAME" when the run has a name, else nothing.
func (c Config) nameFlag() string {
	if c.Name == "" {
		return ""
	}
	return " --name " + c.Name
}
