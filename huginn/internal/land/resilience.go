package land

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"sort"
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
func (e Env) fetch(ctx context.Context, dir string, rs []Request, branches ...string) error {
	args := append([]string{"fetch", "--quiet", Remote, "main"}, branches...)
	err := e.retry("git fetch "+Remote, func() error {
		_, err := e.git(ctx, dir, args...)
		return err
	})
	if err == nil {
		return nil
	}
	if m := missingRef.FindStringSubmatch(err.Error()); len(branches) > 0 && m != nil {
		// yyz3es: name the ref git says is missing and the task it is for,
		// not the first branch of the batch.
		name := strings.TrimPrefix(m[1], "refs/heads/")
		for _, r := range rs {
			if r.Branch == name {
				return taskFail(r.ID, fail(fmt.Sprintf("git push %s %s   (from the worker's worktree), then hug land %s", Remote, name, r.ID), "no branch %s on %s", name, Remote))
			}
		}
		return fail(fmt.Sprintf("git push %s %s   (from the worker's worktree), then hug land %s", Remote, name, ids(rs, " ")), "no branch %s on %s", name, Remote)
	}
	return e.netFail(err, "hug land "+ids(rs, " ")+"   (when the network is back)", "git fetch "+Remote+"   (read its error; network or ssh key)", "%v", err)
}

var missingRef = regexp.MustCompile(`couldn't find remote ref (\S+)`)

// resolveBranches gives each request the branch its approved commit is the
// tip of (yyz3es). The branch recorded at take is the task id when the take
// ran from the project folder, and a task that rides on another's branch has
// none of its own: when no branch of that name is on origin, the one whose
// tip is the approved commit stands in (two with the same tip are the same
// commit: the first by name).
func (e Env) resolveBranches(ctx context.Context, rs []Request, sha []string) error {
	var out string
	err := e.retry("git ls-remote "+Remote, func() error {
		var err error
		out, err = e.git(ctx, e.Dir, "ls-remote", "--heads", Remote)
		return err
	})
	if err != nil {
		return e.netFail(err, "hug land "+ids(rs, " ")+"   (when the network is back)", "git ls-remote "+Remote+"   (read its error; network or ssh key)", "%v", err)
	}
	tip := map[string]string{}
	for _, l := range strings.Split(out, "\n") {
		if f := strings.Fields(l); len(f) == 2 && strings.HasPrefix(f[1], "refs/heads/") {
			tip[strings.TrimPrefix(f[1], "refs/heads/")] = f[0]
		}
	}
	for i := range rs {
		if _, ok := tip[rs[i].Branch]; ok {
			continue
		}
		var names []string
		for n, t := range tip {
			if !strings.HasPrefix(n, "ci/") && sha[i] != "" && strings.HasPrefix(t, sha[i]) {
				names = append(names, n)
			}
		}
		if len(names) == 0 {
			return taskFail(rs[i].ID, fail(fmt.Sprintf("git push %s %s   (from the worker's worktree), then hug land %s", Remote, rs[i].Branch, rs[i].ID),
				"no branch %s on %s, and no branch has the approved commit %s as its tip", rs[i].Branch, Remote, sha[i]))
		}
		sort.Strings(names)
		rs[i].Branch = names[0]
	}
	return nil
}

// record writes one step on task id.
func (e Env) record(id, format string, a ...any) {
	if e.Record != nil {
		e.Record(id, fmt.Sprintf(format, a...))
	}
}

// recordAll writes one step on every task of the batch.
func (e Env) recordAll(rs []Request, format string, a ...any) {
	for _, r := range rs {
		e.record(r.ID, format, a...)
	}
}

var (
	sha40         = `[0-9a-f]{40}`
	stepReplay    = regexp.MustCompile(`step: replayed (` + sha40 + `) as (` + sha40 + `) onto ` + Remote + `/main (` + sha40 + `)( \(pretest ok\))?`)
	stepPushed    = regexp.MustCompile(`step: pushed (` + sha40 + `) to ci/`)
	stepCancelled = regexp.MustCompile(`step: cancelled CI run (\d+) on (` + sha40 + `)`)
	stepCIRun     = regexp.MustCompile(`step: CI run (\d+) on (` + sha40 + `)`)
)

// cancelledRun: the notes say this land cancelled run on final itself (a red
// local check): it reads as red, so it is never resumed.
func cancelledRun(notes, run, final string) bool {
	for _, m := range stepCancelled.FindAllStringSubmatch(notes, -1) {
		if m[1] == run && m[2] == final {
			return true
		}
	}
	return false
}

// resumeInfo is what an earlier land of the tasks recorded and this one can
// go on from: the land commit of each task, and the CI run of the last.
type resumeInfo struct {
	SHAs []string
	Run  string
	// Greens are the local checks the notes record green on the last commit.
	Greens map[string]bool
}

// resumable reads the recorded steps in the Notes of the tasks: the newest CI
// run of a last land commit that is the end of a chain, each link a replay of
// this tip of its task, the first on this main, all pushed and tested. ok only
// when origin's ref still is that last commit and the chain is its ancestry:
// then nothing but the CI run is left to read.
func (e Env) resumable(ctx context.Context, rs []Request, tips []string, base, ref string) (resumeInfo, bool) {
	n := len(rs)
	runs := stepCIRun.FindAllStringSubmatch(rs[n-1].Notes, -1)
	for i := len(runs) - 1; i >= 0; i-- {
		run, final := runs[i][1], runs[i][2]
		if cancelledRun(rs[n-1].Notes, run, final) {
			continue
		}
		pushed := false
		for _, m := range stepPushed.FindAllStringSubmatch(rs[n-1].Notes, -1) {
			if m[1] == final {
				pushed = true
			}
		}
		if !pushed {
			continue
		}
		// Walk the chain from the last commit back to main, each link from the
		// notes of its own task.
		shas := make([]string, n)
		cur, linked := final, true
		for k := n - 1; k >= 0 && linked; k-- {
			if indexOf(tips[:k], tips[k]) >= 0 {
				shas[k] = cur // yyz3es: the same commit as an earlier task's: no link of its own
				continue
			}
			linked = false
			for _, m := range stepReplay.FindAllStringSubmatch(rs[k].Notes, -1) {
				if m[1] == tips[k] && m[2] == cur {
					shas[k], cur, linked = cur, m[3], true
					break
				}
			}
		}
		if !linked || cur != base {
			continue
		}
		if err := e.retry("git fetch "+Remote+" "+ref, func() error {
			_, err := e.git(ctx, e.Dir, "fetch", "--quiet", Remote, ref)
			return err
		}); err != nil {
			return resumeInfo{}, false
		}
		if got, _ := e.git(ctx, e.Dir, "rev-parse", "--verify", "-q", Remote+"/"+ref+"^{commit}"); got != final {
			return resumeInfo{}, false
		}
		ok := true
		for k := n - 1; k >= 0; k-- {
			if indexOf(tips[:k], tips[k]) >= 0 {
				continue
			}
			want := base
			if k > 0 {
				want = shas[k-1]
			}
			if parent, _ := e.git(ctx, e.Dir, "rev-parse", "--verify", "-q", shas[k]+"^1"); parent != want {
				ok = false
			}
		}
		if ok {
			return resumeInfo{SHAs: shas, Run: run, Greens: greensOf(rs[n-1].Notes, final)}, true
		}
	}
	return resumeInfo{}, false
}

// resume goes on from the recorded CI run: no replay, no pretest, no push.
func (e Env) resume(ctx context.Context, common, wt string, rs []Request, res resumeInfo, base, ref string) ([]Done, bool, error) {
	if _, err := e.git(ctx, common, "worktree", "add", "--quiet", "--detach", wt, res.SHAs[len(res.SHAs)-1]); err != nil {
		return nil, false, fail("git worktree prune; hug land "+ids(rs, " "), "%v", err)
	}
	defer e.removeWorktree(ctx, common, wt)
	return e.finish(ctx, wt, rs, res.SHAs, base, ref, res.Run, res.Greens)
}

// awakeCommand is the process that keeps the machine from idle sleep for as
// long as pid lives; nil where there is none.
var awakeCommand = func(goos string, pid int) *exec.Cmd {
	if goos != "darwin" {
		return nil
	}
	return exec.Command("caffeinate", "-i", "-s", "-w", strconv.Itoa(pid))
}

// holdAwake holds the no-idle-sleep (-i) and no-system-sleep (-s) assertions
// (macOS) until the returned function runs: the Mac slept 48 min under queued
// lands (ez1c9h), and 16 min in a dark wake under -i alone (xq5eyn). -s holds
// on mains power only; on battery a closed Mac still sleeps.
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
	e.say("holding the machine awake for this land: %s (mains power only: on battery a closed Mac still sleeps)", strings.Join(cmd.Args, " "))
	return func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}
}
