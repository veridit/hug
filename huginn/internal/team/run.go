package team

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime/pprof"
	"sync"
	"sync/atomic"
	"time"

	"github.com/veridit/hug/huginn/piginbox"
	envpkg "github.com/veridit/hug/internal/env"
)

// MarkerPath is where the extension of member name's pig session leaves the
// restart marker (HUG_TEAM_RESTART).
func (c Config) MarkerPath() string {
	return filepath.Join(c.DataDir, "team", "restart", c.keyed(c.Name))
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
	trial := ""
	if role == Foreman {
		var name string
		if name, trial, err = c.foremanName(); err != nil {
			return err
		}
		c.Name, c.foreman = name, true
	}
	given := c.Name != "" // a name given resumes its last session (ak2mas); a name hug picks is new
	// With no name hug picks a free one (2z2kdh); a name given wins.
	c, unregister, err := c.register(role)
	if err != nil {
		return err
	}
	defer func() { unregister() }() // unregister may be replaced by a no-op once called: a moved run must not remove its successor's file
	defer startProfile()()
	if c.Notify == nil && c.TellAs != nil {
		name, dir, tell := c.Name, c.Cwd, c.TellAs
		c.Notify = func(text string) error { return tell(name, dir, text) }
	}
	fmt.Fprintf(c.Out, "hug team run: %s starts as %s\n", role, c.Name)
	if trial != "" {
		fmt.Fprintln(c.Out, "hug team run: "+trial)
	}
	if err := c.startSession(role, given); err != nil {
		return err
	}
	c.rs = &restartBox{}
	c.Restart = c.MarkerPath()
	os.Remove(c.Restart) // a marker from an earlier run is not this run's
	os.Remove(c.IdleMarkerPath())
	os.Remove(c.ResumePath()) // nor a resume marker
	stop := c.watch()
	defer stop()
	var hc handoverCount
	if c.carried != nil {
		hc = c.carried.apply(&c)
	}
	told := map[string]bool{}
	for first := true; ; first = false {
		if !first && c.takeOver(role, &hc, told) {
			return nil // this process is now the installed hug (b5xz4c)
		}
		os.Remove(c.IdleMarkerPath()) // the next pig's idleness is its own
		c.rs.started(c.now())
		resumed := c.Resume
		err := c.Fork(role)
		c.Resume, c.ResumeMsg = "", ""
		c.Handover = false
		if err != nil {
			if resumed != "" { // ak2mas: the session is named, and how to open it
				err = refuse(fmt.Sprintf("%s's pig did not start on its session %s (%v); the log is untouched", c.Name, resumed, err), "hug team run "+c.Name+" --session "+resumed)
			}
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
		res, resume := piginbox.TakeRestart(c.ResumePath()) // taken either way: a done's marker wins
		if ok && c.foreman {
			ok = false // a foreman's done or handover restarts nothing: the board is its state (3cxk52)
		}
		if resume && res.Resume && r.Task == "" { // a done's or handover's marker (Task set) wins, even for a foreman
			session := c.rs.sessionLog()
			if session == "" {
				if rec, known := c.readSessionRecord(c.Name); known {
					session = rec.Path
				}
			}
			if session == "" {
				return refuse(c.Name+" asked to restart and its pig ended, but hug never saw its session log", "hug team run "+c.Name+" --new")
			}
			if socketIsHugs(c.Socket, c.hostLabel()) {
				fmt.Fprintf(c.Out, "hug team run: %s restarts on its session log\n", c.Name)
				c.Resume, c.ResumeMsg = session, fmt.Sprintf("hug team run: you were restarted on hug %s; continue where you were.", c.Version)
				continue
			}
			unregister() // the old live file is gone before the new run registers: never two of a name
			unregister = func() {}
			move := c.Move
			if move == nil {
				move = Config.moveHosted
			}
			if err := move(c, role, session); err != nil {
				var ex *movedExit
				if errors.As(err, &ex) {
					return err
				}
				return refuse(fmt.Sprintf("could not move %s into hug's window (%v); its session is %s", c.Name, err, session), "hug team run "+c.Name+" --session "+session)
			}
			return nil
		}
		if !ok {
			c.tellEnded()
			return nil
		}
		if r.Handover {
			// tm86js: the member wrote hug task note ID --handover and
			// stopped with the task still doing.
			if !hc.allow(c, r.Task) {
				c.tellHandoverCap(role, r.Task)
				return nil
			}
			fmt.Fprintf(c.Out, "hug team run: %s wrote a handover on task %s; starting a fresh %s session from the base on the same task\n", c.Name, r.Task, role)
			c.Task, c.Next, c.Handover = r.Task, false, true
			continue
		}
		hc = handoverCount{}
		fmt.Fprintf(c.Out, "hug team run: %s finished task %s; starting a fresh %s session from the base\n", c.Name, r.Task, role)
		c.Task, c.Next = "", true
	}
}

// HandoverCap is how many times a task's member is restarted after a handover
// while the task gained no ticked check and no commit since the restart before
// (tm86js). It is not RestartCap, which is for dead model streams.
const HandoverCap = 2

// handoverCount is Run's count of handover restarts (no state file): the task
// they are about, what the task had gained at the last one, and how many
// restarts since it last gained something.
type handoverCount struct {
	task     string
	progress string
	n        int
}

// allow says whether a handover of task may restart the member, and counts
// it. A task that gained a tick or a commit since the last handover starts
// the count again; so does another task.
func (h *handoverCount) allow(c Config, task string) bool {
	p := ""
	if c.Progress != nil {
		var err error
		if p, err = c.Progress(c.Name, c.Cwd, task); err != nil {
			// A reading that fails saw nothing gained: keep the last one.
			p = h.progress
		}
	}
	if task != h.task || p != h.progress {
		*h = handoverCount{task: task, progress: p}
	}
	if h.n >= HandoverCap {
		return false
	}
	h.n++
	return true
}

// tellHandoverCap says to the board's coordinator, once, that the member
// handed task over HandoverCap times in a row with nothing gained and that the
// run has stopped: a fresh session each time is a loop, not progress.
func (c Config) tellHandoverCap(role, task string) {
	msg := fmt.Sprintf("hug team run: %s wrote a handover on task %s again after %d restarts with no new ticked check and no new commit on its branch; the run has stopped and does not restart it a third time.\nfix: hug team run %s%s --task %s", c.Name, task, HandoverCap, role, c.nameFlag(), task)
	fmt.Fprintln(c.Out, msg)
	if c.Notify == nil {
		return
	}
	if err := c.Notify(msg); err != nil {
		fmt.Fprintf(c.Out, "hug team run: could not tell the coordinator: %v\n", err)
	}
}

// restartBox is what the watcher asks of Run (ez1c9h): to start the member's
// pig again on its own log once the watcher has stopped it, and when this pig
// started (blind is not reported in its first BlindGrace).
type restartBox struct {
	mu       sync.Mutex
	req      *restartReq
	pigStart time.Time
	session  string // the pig's session log, as the watcher last saw it (ak2mas)
}

func (b *restartBox) setSession(p string) {
	b.mu.Lock()
	b.session = p
	b.mu.Unlock()
}

func (b *restartBox) sessionLog() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.session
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

// startProfile writes a CPU profile of hug team run itself to the file named
// by HUG_TEAM_PROFILE (srnb1s), and returns what ends it. Unset: nothing is
// done. A file that cannot be made is said on stderr and the run goes on.
func startProfile() func() {
	path := envpkg.Get("HUG_TEAM_PROFILE")
	if path == "" {
		return func() {}
	}
	f, err := os.Create(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "hug team run: cannot write the profile %s: %v\nfix: unset HUG_TEAM_PROFILE\n", path, err)
		return func() {}
	}
	if err := pprof.StartCPUProfile(f); err != nil {
		f.Close()
		fmt.Fprintf(os.Stderr, "hug team run: cannot start the profile: %v\nfix: unset HUG_TEAM_PROFILE\n", err)
		return func() {}
	}
	return func() { pprof.StopCPUProfile(); f.Close() }
}
