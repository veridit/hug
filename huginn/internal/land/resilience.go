package land

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/veridit/hug/huginn/internal/ghrun"
)

// 6rb08b: a land survives a sleep or a network drop. A transient error of git
// or gh is waited out for netBudget, one line per retry; the steps of a land
// are recorded on the task, so a land run again re-reads the recorded CI run;
// on macOS it holds a no-idle-sleep assertion.

// outage is one call's run of transient errors.
type outage struct {
	first time.Time
	n     int
}

// outageError is a transient error that outlasted netBudget.
type outageError struct {
	What string
	N    int
	Err  error
}

func (o *outageError) Error() string {
	return fmt.Sprintf("%s kept failing on network errors for %dm (%d retries): %v", o.What, int(netBudget/time.Minute), o.N, o.Err)
}

func (o *outageError) Unwrap() error { return o.Err }

// stall counts one more transient error of what, says the retry line and
// waits; false when netBudget is used up, counted from the first error.
func (e Env) stall(o *outage, what string, err error) bool {
	now := e.now()
	if o.n == 0 {
		o.first = now
	}
	if now.Sub(o.first) >= netBudget {
		return false
	}
	o.n++
	e.say("network error, retry %d (%s): %s", o.n, what, oneLine(err.Error()))
	e.wait()
	return true
}

// retry runs op until it succeeds, fails with an error that is not
// transient (returned as it is), or a transient one outlasts netBudget (an
// *outageError).
func (e Env) retry(what string, op func() error) error {
	var o outage
	for {
		err := op()
		if err == nil || !networkErr.MatchString(err.Error()) {
			return err
		}
		if !e.stall(&o, what, err) {
			return &outageError{What: what, N: o.n, Err: err}
		}
	}
}

// netFail is the Failure of err: an outage names outageFix, anything else
// fix and the message format says.
func (e Env) netFail(err error, outageFix, fix, format string, a ...any) *Failure {
	var og *outageError
	if errors.As(err, &og) {
		return fail(outageFix, "%v", og)
	}
	return fail(fix, format, a...)
}

// gh runs gh in dir, waiting out transient errors like retry.
func (e Env) gh(ctx context.Context, dir, what string, args ...string) ([]byte, error) {
	var out []byte
	err := e.retry(what, func() error {
		var err error
		out, err = ghrun.Output(ctx, e.GH, dir, args...)
		return err
	})
	return out, err
}

// fetch brings origin's main and branches into dir's remote-tracking refs,
// and nothing else: a fetch of every ref raced the board's fetch of
// hug/tasks ('cannot lock ref').
func (e Env) fetch(ctx context.Context, dir string, r Request, branches ...string) error {
	args := append([]string{"fetch", "--quiet", Remote, "main"}, branches...)
	err := e.retry("git fetch "+Remote, func() error {
		_, err := e.git(ctx, dir, args...)
		return err
	})
	if err == nil {
		return nil
	}
	if len(branches) > 0 && strings.Contains(err.Error(), "couldn't find remote ref") {
		return fail(fmt.Sprintf("git push %s %s   (from the worker's worktree), then hug land %s", Remote, branches[0], r.ID), "no branch %s on %s", branches[0], Remote)
	}
	return e.netFail(err, "hug land "+r.ID+"   (when the network is back)", "git fetch "+Remote+"   (read its error; network or ssh key)", "%v", err)
}

// record writes one step on the task.
func (e Env) record(format string, a ...any) {
	if e.Record != nil {
		e.Record(fmt.Sprintf(format, a...))
	}
}

var (
	sha40      = `[0-9a-f]{40}`
	stepReplay = regexp.MustCompile(`step: replayed (` + sha40 + `) as (` + sha40 + `) onto ` + Remote + `/main (` + sha40 + `) \(pretest ok\)`)
	stepPushed = regexp.MustCompile(`step: pushed (` + sha40 + `) to ci/`)
	stepCIRun  = regexp.MustCompile(`step: CI run (\d+) on (` + sha40 + `)`)
)

// resumeInfo is what an earlier land of the task recorded and this one can
// go on from.
type resumeInfo struct{ SHA, Run string }

// resumable reads the recorded steps in r.Notes: the newest CI run whose
// replay was of this tip, on this main, pushed, and tested. ok only when
// origin's ci/ID-land still is that replay and it is a child of base: then
// nothing but the CI run is left to read.
func (e Env) resumable(ctx context.Context, r Request, tip, base string) (resumeInfo, bool) {
	runs := stepCIRun.FindAllStringSubmatch(r.Notes, -1)
	for i := len(runs) - 1; i >= 0; i-- {
		run, sha := runs[i][1], runs[i][2]
		replayed := false
		for _, m := range stepReplay.FindAllStringSubmatch(r.Notes, -1) {
			if m[1] == tip && m[2] == sha && m[3] == base {
				replayed = true
			}
		}
		pushed := false
		for _, m := range stepPushed.FindAllStringSubmatch(r.Notes, -1) {
			if m[1] == sha {
				pushed = true
			}
		}
		if !replayed || !pushed {
			continue
		}
		ref := "ci/" + r.ID + "-land"
		if err := e.retry("git fetch "+Remote+" "+ref, func() error {
			_, err := e.git(ctx, e.Dir, "fetch", "--quiet", Remote, ref)
			return err
		}); err != nil {
			return resumeInfo{}, false
		}
		if got, _ := e.git(ctx, e.Dir, "rev-parse", "--verify", "-q", Remote+"/"+ref+"^{commit}"); got != sha {
			return resumeInfo{}, false
		}
		if parent, _ := e.git(ctx, e.Dir, "rev-parse", "--verify", "-q", sha+"^1"); parent != base {
			return resumeInfo{}, false
		}
		return resumeInfo{SHA: sha, Run: run}, true
	}
	return resumeInfo{}, false
}

// resume goes on from the recorded CI run: no replay, no pretest, no push.
func (e Env) resume(ctx context.Context, common, wt string, r Request, res resumeInfo, base string) (Done, bool, error) {
	if _, err := e.git(ctx, common, "worktree", "add", "--quiet", "--detach", wt, res.SHA); err != nil {
		return Done{}, false, fail("git worktree prune; hug land "+r.ID, "%v", err)
	}
	defer e.removeWorktree(ctx, common, wt)
	return e.finish(ctx, wt, r, res.SHA, base, "ci/"+r.ID+"-land", res.Run)
}

// awakeCommand is the process that keeps the machine from idle sleep for as
// long as pid lives; nil where there is none.
var awakeCommand = func(goos string, pid int) *exec.Cmd {
	if goos != "darwin" {
		return nil
	}
	return exec.Command("caffeinate", "-i", "-w", strconv.Itoa(pid))
}

// holdAwake holds the no-idle-sleep assertion (macOS) until the returned
// function runs: the Mac slept 48 min under queued lands (ez1c9h).
func (e Env) holdAwake() func() {
	goos := e.OS
	if goos == "" {
		goos = runtime.GOOS
	}
	pid := e.Pid
	if pid == 0 {
		pid = os.Getpid()
	}
	cmd := awakeCommand(goos, pid)
	if cmd == nil {
		return func() {}
	}
	if err := cmd.Start(); err != nil {
		e.say("could not run %s (%v): the machine may sleep during this land", strings.Join(cmd.Args, " "), err)
		return func() {}
	}
	e.say("holding the machine awake for this land: %s", strings.Join(cmd.Args, " "))
	return func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}
}
