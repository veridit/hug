package land

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/veridit/hug/internal/cpuidle"
)

// sjcxpj: on a Mac the land pushes ci/ID-land first and runs its local
// checks beside GitHub's run, once each, on the land commit: the macOS run
// (every package, vet, reflow, the pure build) and the parts of the pretest it
// does not cover (scripts/pretest --extras). A red local check cancels the CI
// run. What was green on a commit is recorded by SHA; a resumed land runs only
// what has no green record.

// idleWait is how long the local checks are held back for an idle CPU.
const idleWait = 3 * time.Minute

// Red is a local check that failed: the step, the file with its output and
// the error. A land that stops on it carries it in Failure.Red.
type Red struct {
	Step string
	Log  string
	Err  error
}

// localCheck is one local check: a process beside GitHub's run.
type localCheck struct {
	// Step names it in a message; key names it in the record: macos, extras
	// or pretest.
	Step, key string
	log       string
	done      chan struct{}
	err       error
	cancel    context.CancelFunc
	recorded  bool
}

func (c *localCheck) finished() bool {
	select {
	case <-c.done:
		return true
	default:
		return false
	}
}

// red is c's failure when it has ended red; a check that was stopped is not red.
func (c *localCheck) red(e Env) *Red {
	if !c.finished() || c.err == nil || errors.Is(c.err, context.Canceled) {
		return nil
	}
	return &Red{Step: c.Step, Log: c.log, Err: c.err}
}

// localRun is the local checks of one land commit.
type localRun struct {
	e     Env
	rs    []Request
	sha   string
	logs  string
	fd    *folder
	mac   *macRun     // nil: not a Mac
	extra *localCheck // nil: no pretest part to run here
}

func (lr *localRun) checks() []*localCheck {
	var cs []*localCheck
	if lr.mac != nil {
		cs = append(cs, lr.mac.localCheck)
	}
	if lr.extra != nil {
		cs = append(cs, lr.extra)
	}
	return cs
}

// red is the first local check that has ended red, nil while none has.
func (lr *localRun) red() *Red {
	for _, c := range lr.checks() {
		if r := c.red(lr.e); r != nil {
			return r
		}
	}
	return nil
}

// allEnded says whether every local check has ended.
func (lr *localRun) allEnded() bool {
	for _, c := range lr.checks() {
		if !c.finished() {
			return false
		}
	}
	return true
}

// endMac ends the macOS run with its whole process group and waits for it:
// GitHub decided the land, so the Mac's run is not needed (sbbwt5).
func (lr *localRun) endMac() {
	if lr.mac != nil {
		lr.mac.cancel()
		<-lr.mac.done
	}
}

// await waits for the checks (all: also the macOS run; else the pretest part
// only) and returns the first red one.
func (lr *localRun) await(ctx context.Context, all bool) (*Red, error) {
	for _, c := range lr.checks() {
		if !all && c == lr.mac.localCheckOrNil() {
			continue
		}
		select {
		case <-c.done:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	for _, c := range lr.checks() {
		if !all && c == lr.mac.localCheckOrNil() {
			continue
		}
		if r := c.red(lr.e); r != nil {
			return r, nil
		}
	}
	return nil, nil
}

func (m *macRun) localCheckOrNil() *localCheck {
	if m == nil {
		return nil
	}
	return m.localCheck
}

var localGreen = regexp.MustCompile(`step: local green (` + sha40 + `) (\w+)`)

// greensOf reads which checks the notes record green on final: the 'local
// green' lines, and the older 'replayed ... (pretest ok)' line, which says the
// whole pretest passed on it.
func greensOf(notes, final string) map[string]bool {
	g := map[string]bool{}
	for _, m := range localGreen.FindAllStringSubmatch(notes, -1) {
		if m[1] == final {
			g[m[2]] = true
		}
	}
	for _, m := range stepReplay.FindAllStringSubmatch(notes, -1) {
		if m[2] == final && m[4] != "" {
			g["pretest"] = true
		}
	}
	return g
}

// recordGreens writes a 'local green' step for each check that has ended
// green and has none yet, from the land's own goroutine.
func (lr *localRun) recordGreens() {
	for _, c := range lr.checks() {
		if lr.mac != nil && c == lr.mac.localCheck {
			// 3qqbwm: each shard is recorded green as it ends, with its files.
			lr.recordMacShards()
			continue
		}
		if c.recorded || !c.finished() || c.err != nil {
			continue
		}
		c.recorded = true
		lr.e.recordAll(lr.rs, "step: local green %s %s", lr.sha, c.key)
	}
}

// stop records what ended green, ends what still goes and removes the files.
func (lr *localRun) stop() {
	lr.recordGreens()
	for _, c := range lr.checks() {
		c.cancel()
		<-c.done
	}
	if lr.mac != nil {
		_ = os.RemoveAll(lr.mac.dir)
	}
}

// savedDir holds the ran-/all- files of the macOS shards that ran green here
// on a commit, so test-shards' checks can run on a resumed land without them.
func savedDir(logs, sha string) string { return filepath.Join(logs, "macos-"+short(sha)+".files") }

// recordMacShards writes 'local green SHA macosK' and saves the files for each
// shard that ended green here since the last call.
func (lr *localRun) recordMacShards() {
	for _, k := range lr.mac.takeUnsaved() {
		dst := savedDir(lr.logs, lr.sha)
		if os.MkdirAll(dst, 0o755) == nil {
			files := []string{fmt.Sprintf("ran-macos-%d.txt", k)}
			if k == 1 {
				files = append(files, "all-macos.txt")
			}
			for _, f := range files {
				_ = copyFile(filepath.Join(lr.mac.dir, f), filepath.Join(dst, f))
			}
		}
		lr.e.recordAll(lr.rs, "step: local green %s macos%d", lr.sha, k)
	}
}

// pretestKey says which pretest part this land runs beside GitHub: "" none;
// "extras" (scripts/pretest --extras) when the macOS run covers the packages
// and the script says it can do that; else "pretest", the whole of
// land.pretest or scripts/pretest.
func (e Env) pretestKey(wt string) string {
	if strings.TrimSpace(e.Pretest) != "" {
		return "pretest"
	}
	b, err := os.ReadFile(filepath.Join(wt, "scripts", "pretest"))
	if err != nil {
		return ""
	}
	if e.macLocal() && bytes.Contains(b, []byte("--extras")) {
		return "extras"
	}
	return "pretest"
}

// startLocal starts the local checks of sha that have no green record: on a
// Mac the macOS run, and the pretest part when it was not run before the push.
// On a Mac it first waits for an idle CPU, at most idleWait.
func (e Env) startLocal(ctx context.Context, wt string, rs []Request, sha string, greens map[string]bool) *localRun {
	lr := &localRun{e: e, rs: rs, sha: sha, logs: filepath.Dir(wt)}
	fd := e.newFolder(wt, sha)
	lr.fd = fd
	key := e.pretestKey(wt)
	runPre := key != "" && !greens[key] && !(key == "extras" && greens["pretest"])
	runMac := e.macLocal()
	if runMac || runPre {
		if e.macLocal() {
			read := e.Idle
			if read == nil {
				read = cpuidle.Read
			}
			cpuidle.Wait(idleWait, read, func(time.Duration) { e.wait() }, func(f string, a ...any) { e.say(f, a...) })
		}
	}
	if runMac {
		lr.mac = e.startMac(ctx, wt, sha, fd, savedDir(lr.logs, sha), greens)
		e.say("macOS tests on this Mac (%s): %s, one shard at a time, each only if GitHub has not started it", e.host(), lr.mac.command)
	}
	if runPre {
		lr.extra = e.startPretest(ctx, wt, sha, key, lr.logs, fd)
		e.say("pretest started beside the CI run: %s", lr.extra.Step)
	}
	if key != "" && !runPre {
		e.say("pretest: green on %s already (recorded); not run again", short(sha))
	}
	return lr
}

// startPretest runs the pretest part named by key in wt, its output in a log.
func (e Env) startPretest(ctx context.Context, wt, sha, key, logs string, fd *folder) *localCheck {
	cctx, cancel := context.WithCancel(ctx)
	step := "pretest"
	if key == "extras" {
		step = "pretest --extras"
	}
	c := &localCheck{Step: step, key: key, log: filepath.Join(logs, "pretest-"+short(sha)+".log"), done: make(chan struct{}), cancel: cancel}
	go func() {
		defer close(c.done)
		c.err = fd.guardLogged(cctx, step, c.log, func() error { return e.runPretestPart(cctx, wt, key == "extras", c.log) })
	}()
	return c
}

func (e Env) runPretestPart(ctx context.Context, wt string, extras bool, log string) error {
	cmd := e.pretestCmd(ctx, wt, extras)
	if cmd == nil {
		return nil
	}
	f, err := os.Create(log)
	if err != nil {
		return err
	}
	defer f.Close()
	cmd.Dir = wt
	cmd.Stdout, cmd.Stderr = f, f
	ownGroup(cmd)
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		b, _ := os.ReadFile(log)
		lines := strings.Split(strings.TrimSpace(string(b)), "\n")
		what := "scripts/pretest"
		if strings.TrimSpace(e.Pretest) != "" {
			what = "land.pretest"
		}
		if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() == 2 {
			return fmt.Errorf("%s was skipped (exit 2, load): %s", what, firstFailing(lines))
		}
		return fmt.Errorf("%s: %v: %s", what, err, firstFailing(lines))
	}
	return nil
}

// localRed is the stop on a red local check: the CI run is cancelled (found
// first when it is not known yet), the failure names the step and its log, and
// main is unchanged.
func (e Env) localRed(ctx context.Context, wt string, rs []Request, sha, run string, r *Red) error {
	all := ids(rs, " ")
	if x := emptied(r.Err); x != nil {
		// The land's own folder, not the branch: the CI run goes on, so a
		// land again resumes it.
		f := fail(fmt.Sprintf("hug land %s   (the folder log, with who was in it: %s)", all, x.log), "%s; main unchanged", x.Error())
		f.Red = r
		return f
	}
	run = e.cancelRun(ctx, wt, sha, run)
	cancelled := ""
	if run != "" {
		cancelled = fmt.Sprintf("; CI run %s cancelled", run)
		// The cancelled run reads as red: a land run again must not resume it.
		e.recordAll(rs, "step: cancelled CI run %s on %s (a local check red)", run, sha)
	}
	var f *Failure
	if r.Step == "macOS tests" {
		f = fail(fmt.Sprintf("fix the failure on the branch of %s, push it, then hug land %s   (the macOS log: %s)", all, all, r.Log),
			"the macOS tests failed on this Mac (%s): %v%s; main unchanged", e.host(), r.Err, cancelled)
	} else {
		f = fail(fmt.Sprintf("fix the failure on the branch of %s, push it, then hug land %s   (the pretest log: %s)", all, all, r.Log),
			"%s failed on the land commit: %v%s; main unchanged", r.Step, r.Err, cancelled)
	}
	f.Red = r
	return f
}

// cancelRun cancels CI run on sha, looking it up first when run is "" (the
// run may not have appeared yet); it returns the run it cancelled, else "".
func (e Env) cancelRun(ctx context.Context, wt, sha, run string) string {
	for polls := 0; run == "" && polls < noRunPolls; polls++ {
		out, err := e.gh(ctx, wt, "gh run list for "+short(sha), "run", "list", "--commit", sha, "--workflow", "ci.yml", "--json", "databaseId,headSha")
		if err == nil {
			run = firstRun(string(out), sha)
		}
		if run == "" {
			e.wait()
		}
	}
	if run == "" {
		e.say("no CI run on %s appeared to cancel", short(sha))
		return ""
	}
	if _, err := e.gh(ctx, wt, "gh run cancel "+run, "run", "cancel", run); err != nil {
		e.say("could not cancel CI run %s: %v", run, err)
		return ""
	}
	e.say("cancelled CI run %s (a local check is red)", run)
	return run
}
