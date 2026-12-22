// Package land is hug land (tcarja): it takes an approved task's branch to
// main. It replays the branch onto origin/main in a worktree hug owns, runs
// the repo's pretest there, pushes ci/ID-land, waits for that exact SHA's CI
// run, and promotes the SHA to main by fast-forward. Once ci/ID-land is
// pushed it cancels the task's older runs on ci/ID (10485m). It never reruns
// a red job and never forces main; the only reruns are of a run whose job GitHub
// gave no runner, up to three. It holds one lock per repository.
package land

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/veridit/hug/huginn/internal/ghrun"
)

// Failure is why a land stopped: what happened, and a command that goes on.
type Failure struct{ Problem, Fix string }

func (f *Failure) Error() string { return f.Problem }

func fail(fix, format string, a ...any) *Failure {
	return &Failure{Problem: fmt.Sprintf(format, a...), Fix: fix}
}

// Env is where and how a land runs.
type Env struct {
	// Dir is any worktree or clone of the code repository; hug never
	// checks anything out in it.
	Dir string
	// GH is the gh binary; "": gh.
	GH string
	// Out gets one progress line per step.
	Out func(line string)
	// Wait pauses between looks at a lock, a CI run or a failed push; it
	// must not return before something could have changed.
	Wait func()
	// Now is the clock of the 'still waiting' lines; nil: time.Now.
	Now func() time.Time
	// Running says whether a process is alive (the lock's holder).
	Running func(pid int) bool
	// Pid is this process, for the lock.
	Pid int
	// Model is the Model: trailer of the land commit.
	Model string
	// Pretest replaces scripts/pretest (land.pretest on the board).
	Pretest string
	// AllowSkip goes on when the pretest skipped for load.
	AllowSkip bool
	// OS is the operating system, for the macOS no-idle-sleep assertion;
	// "": runtime.GOOS.
	OS string
	// Record writes one step of the land as a note on the task (6rb08b);
	// the next land of the task resumes from them. nil: none.
	Record func(line string)
}

// Request is one task to land.
type Request struct {
	ID, Branch string
	// Review is the text of the task's newest review answer; "" none.
	Review string
	// Notes is the task's Notes section: the steps an earlier land of the
	// task recorded (Resume reads them).
	Notes string
}

// Done is a land that reached main.
type Done struct {
	SHA  string
	Run  string
	Jobs int
}

const (
	// Remote is the remote main is promoted on.
	Remote = "origin"
	// noRunPolls is how many looks at CI for a run that has not appeared.
	noRunPolls = 20
	// netBudget is how long a network error is waited out, from its first
	// occurrence in one call, before the land stops (6rb08b).
	netBudget = 30 * time.Minute
	// stillEvery is how often a long wait on one status says it is alive.
	stillEvery = 10 * time.Minute
	// maxReruns is how often a run whose job GitHub gave no runner is rerun
	// (crab, 10485m: the macOS arm64 shortage is long-running).
	maxReruns = 3
	// ghTries is how many gh errors in a row stop the wait.
	ghTries = 3
)

func (e Env) say(format string, a ...any) {
	if e.Out != nil {
		e.Out(fmt.Sprintf(format, a...))
	}
}

func (e Env) now() time.Time {
	if e.Now != nil {
		return e.Now()
	}
	return time.Now()
}

func (e Env) wait() {
	if e.Wait != nil {
		e.Wait()
	}
}

// git runs git in dir; a failure carries what git said.
func (e Env) git(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-c", "merge.conflictStyle=merge", "-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_EDITOR=true", "GIT_TERMINAL_PROMPT=0")
	var out, errb strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	if err != nil {
		msg := strings.TrimSpace(errb.String() + "\n" + out.String())
		return strings.TrimSpace(out.String()), &gitError{Args: args, Output: msg, Err: err}
	}
	return strings.TrimSpace(out.String()), nil
}

type gitError struct {
	Args   []string
	Output string
	Err    error
}

func (g *gitError) Error() string {
	return "git " + strings.Join(g.Args, " ") + ": " + oneLine(g.Output)
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

var shaWord = regexp.MustCompile(`^[0-9a-f]{7,40}$`)

// ApprovedSHA reads a review answer: its first line must open with APPROVE
// and name a SHA (7 to 40 hex digits). ok is false when it is no approval;
// sha "" when it names none.
func ApprovedSHA(answer string) (sha string, ok bool) {
	first, _, _ := strings.Cut(strings.TrimSpace(answer), "\n")
	fields := strings.Fields(first)
	if len(fields) == 0 || !strings.HasPrefix(fields[0], "APPROVE") {
		return "", false
	}
	for _, w := range fields[1:] {
		w = strings.Trim(w, "(),.;:")
		if shaWord.MatchString(strings.ToLower(w)) {
			return strings.ToLower(w), true
		}
	}
	return "", true
}

// Land takes r to main. Every refusal or stop is a *Failure.
func Land(ctx context.Context, e Env, r Request) (Done, error) {
	review := fmt.Sprintf("hug task review %s --by NAME", r.ID)
	sha, ok := ApprovedSHA(r.Review)
	if !ok {
		what := "no review answer"
		if r.Review != "" {
			what = fmt.Sprintf("it is %q", oneLine(r.Review))
		}
		return Done{}, fail(review, "%s has no APPROVE: the newest review answer must open with APPROVE and a SHA (%s)", r.ID, what)
	}
	if sha == "" {
		return Done{}, fail(review, "the APPROVE on %s names no SHA: the answer must read APPROVE SHA", r.ID)
	}
	common, err := e.commonDir(ctx)
	if err != nil {
		return Done{}, fail("cd the project folder, then hug land "+r.ID, "%v", err)
	}
	defer e.holdAwake()()
	release, err := e.lock(common, r.ID)
	if err != nil {
		return Done{}, err
	}
	defer release()
	if err := e.fetch(ctx, e.Dir, r, r.Branch); err != nil {
		return Done{}, err
	}
	tip, err := e.git(ctx, e.Dir, "rev-parse", "--verify", "-q", Remote+"/"+r.Branch+"^{commit}")
	if err != nil {
		return Done{}, fail(fmt.Sprintf("git push %s %s   (from the worker's worktree), then hug land %s", Remote, r.Branch, r.ID), "no branch %s on %s", r.Branch, Remote)
	}
	if !strings.HasPrefix(tip, sha) {
		return Done{}, fail(review, "the APPROVE on %s names %s, but the tip of %s/%s is %s: the branch changed after the approval", r.ID, sha, Remote, r.Branch, tip)
	}
	for attempt := 1; ; attempt++ {
		d, moved, err := e.attempt(ctx, common, r, tip, attempt == 1)
		if err != nil {
			return Done{}, err
		}
		if !moved {
			return d, nil
		}
		if attempt == 2 {
			return Done{}, fail("hug land "+r.ID, "%s/main moved again while CI ran on the replay; the land was replayed once already, nothing landed", Remote)
		}
		e.say("%s/main moved while CI ran; replaying %s again on the new main", Remote, r.Branch)
	}
}

func (e Env) commonDir(ctx context.Context) (string, error) {
	out, err := e.git(ctx, e.Dir, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return "", fmt.Errorf("%s is not in a git repository: %v", e.Dir, err)
	}
	return out, nil
}

// lock is the one-land-per-repo lock: a file in the git common dir naming
// the holder's pid and task. A holder that is gone loses it.
func (e Env) lock(common, id string) (release func(), err error) {
	path := filepath.Join(common, "hug-land.lock")
	told := ""
	for {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			fmt.Fprintf(f, "%d %s\n", e.Pid, id)
			f.Close()
			return func() { _ = os.Remove(path) }, nil
		}
		if !os.IsExist(err) {
			return nil, fail("ls -l "+path, "cannot take the land lock: %v", err)
		}
		b, _ := os.ReadFile(path)
		fields := strings.Fields(string(b))
		pid := 0
		holder := "another land"
		if len(fields) >= 1 {
			pid, _ = strconv.Atoi(fields[0])
		}
		if len(fields) >= 2 {
			holder = fields[1]
		}
		if pid > 0 && e.Running != nil && !e.Running(pid) {
			_ = os.Remove(path)
			continue
		}
		if told != holder {
			told = holder
			e.say("waiting for the land of %s (pid %d) to finish: one land per repository", holder, pid)
		}
		e.wait()
	}
}

// attempt replays tip onto origin/main and tests, pushes, waits for CI and
// promotes. moved is true when main moved and nothing was promoted.
func (e Env) attempt(ctx context.Context, common string, r Request, tip string, first bool) (d Done, moved bool, err error) {
	if err := e.fetch(ctx, e.Dir, r, r.Branch); err != nil {
		return d, false, err
	}
	base, err := e.git(ctx, e.Dir, "rev-parse", "--verify", "-q", Remote+"/main^{commit}")
	if err != nil {
		return d, false, fail("git fetch "+Remote, "no %s/main", Remote)
	}
	if out, _ := e.git(ctx, e.Dir, "diff", "--name-only", base+"..."+tip, "--", "CHANGELOG.md"); out != "" {
		return d, false, fail(fmt.Sprintf("on %s: git checkout %s/main -- CHANGELOG.md; put the entry line in changelog.d/%s.md; commit, push; then hug land %s", r.Branch, Remote, r.ID, r.ID),
			"%s/%s edits CHANGELOG.md; only scripts/release writes it, an entry is the file changelog.d/%s.md; nothing pushed", Remote, r.Branch, r.ID)
	}
	wt := filepath.Join(common, "hug-land", "replay")
	e.removeWorktree(ctx, common, wt)
	if err := os.MkdirAll(filepath.Dir(wt), 0o755); err != nil {
		return d, false, fail("ls -ld "+filepath.Dir(wt), "%v", err)
	}
	if first {
		if res, ok := e.resumable(ctx, r, tip, base); ok {
			return e.resume(ctx, common, wt, r, res, base)
		}
	}
	if _, err := e.git(ctx, common, "worktree", "add", "--quiet", "--detach", wt, base); err != nil {
		return d, false, fail("git worktree prune; hug land "+r.ID, "%v", err)
	}
	defer e.removeWorktree(ctx, common, wt)
	sha, err := e.replay(ctx, wt, r, tip, base)
	if err != nil {
		return d, false, err
	}
	e.say("replayed %s onto %s/main %s: %s", r.Branch, Remote, short(base), sha)
	if err := e.pretest(ctx, wt, r); err != nil {
		return d, false, err
	}
	e.record("step: replayed %s as %s onto %s/main %s (pretest ok)", tip, sha, Remote, base)
	ref := "ci/" + r.ID + "-land"
	// The ci ref is scratch: a land after a red one, or the replay after a
	// moved main, pushes a new SHA to it. Main is never forced.
	err = e.retry("push of "+short(sha)+" to "+ref, func() error {
		_, err := e.git(ctx, wt, "push", "--quiet", "--force", Remote, sha+":refs/heads/"+ref)
		return err
	})
	if err != nil {
		return d, false, e.netFail(err, "hug land "+r.ID+"   (when the network is back)", "hug land "+r.ID, "push of %s to %s was refused: %v", short(sha), ref, err)
	}
	e.say("pushed %s to %s", short(sha), ref)
	e.record("step: pushed %s to %s", sha, ref)
	e.cancelSuperseded(ctx, wt, r)
	return e.finish(ctx, wt, r, sha, base, ref, "")
}

// finish waits for the CI run of sha (run when one is known: a resumed
// land) and promotes sha when it is green.
func (e Env) finish(ctx context.Context, wt string, r Request, sha, base, ref, known string) (d Done, moved bool, err error) {
	run, jobs, err := e.waitCI(ctx, wt, r, sha, ref, known)
	if err != nil {
		return d, false, err
	}
	e.say("CI run %s: %d/%d jobs success on %s", run, jobs, jobs, short(sha))
	return e.promote(ctx, wt, r, sha, base, run, jobs)
}

func (e Env) removeWorktree(ctx context.Context, common, wt string) {
	_, _ = e.git(ctx, common, "worktree", "remove", "--force", wt)
	_ = os.RemoveAll(wt)
	_, _ = e.git(ctx, common, "worktree", "prune")
}

func short(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}

var markers = regexp.MustCompile(`(?m)^(<<<<<<<|\|{7}|>>>>>>>)( |$)`)

// replay merges tip into the worktree at base, --no-ff --no-commit, and
// commits it. Any conflict stops, with the files.
func (e Env) replay(ctx context.Context, wt string, r Request, tip, base string) (string, error) {
	_, mergeErr := e.git(ctx, wt, "merge", "--no-ff", "--no-commit", tip)
	if _, err := e.git(ctx, wt, "rev-parse", "-q", "--verify", "MERGE_HEAD"); err != nil {
		return "", fail(fmt.Sprintf("git log %s/main..%s/%s   (empty: it is already in main, nothing to land)", Remote, Remote, r.Branch), "git merge of %s/%s made no merge: %v", Remote, r.Branch, mergeErr)
	}
	files, _ := e.git(ctx, wt, "diff", "--name-only", "--diff-filter=U")
	if files != "" {
		_, _ = e.git(ctx, wt, "merge", "--abort")
		return "", fail(fmt.Sprintf("ask %s's worker to rebase %s onto %s/main, push it, then hug land %s", r.ID, r.Branch, Remote, r.ID),
			"conflict in %s on the replay of %s/%s onto %s/main %s; nothing pushed", strings.Join(strings.Fields(files), ", "), Remote, r.Branch, Remote, short(base))
	}
	staged, _ := e.git(ctx, wt, "diff", "--cached", "--name-only")
	for _, f := range strings.Fields(staged) {
		if b, err := os.ReadFile(filepath.Join(wt, f)); err == nil && markers.Match(b) {
			_, _ = e.git(ctx, wt, "merge", "--abort")
			return "", fail(fmt.Sprintf("git grep -nE '^(<<<<<<<|=======|>>>>>>>)' %s/%s -- %s   (fix on the branch, then hug land %s)", Remote, r.Branch, f, r.ID),
				"conflict markers in %s; nothing pushed", f)
		}
	}
	if _, err := e.git(ctx, wt, "commit", "-q", "-m", fmt.Sprintf("Land %s on main (%s)", r.Branch, r.ID), "-m", "Model: "+e.Model); err != nil {
		_, _ = e.git(ctx, wt, "merge", "--abort")
		return "", fail("git config user.name; git config user.email; hug land "+r.ID, "%v", err)
	}
	return e.git(ctx, wt, "rev-parse", "HEAD")
}

// pretest runs the repo's pretest on the replay: land.pretest from the
// board, else scripts/pretest when the repo has one.
func (e Env) pretest(ctx context.Context, wt string, r Request) error {
	var cmd *exec.Cmd
	switch {
	case strings.TrimSpace(e.Pretest) != "":
		cmd = exec.CommandContext(ctx, "sh", "-c", e.Pretest)
	default:
		script := filepath.Join(wt, "scripts", "pretest")
		if _, err := os.Stat(script); err != nil {
			e.say("pretest: none (no scripts/pretest, no land.pretest)")
			return nil
		}
		args := []string{}
		if e.AllowSkip {
			args = append(args, "--allow-skip")
		}
		cmd = exec.CommandContext(ctx, script, args...)
	}
	cmd.Dir = wt
	out, err := cmd.CombinedOutput()
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if err == nil {
		e.say("pretest: ok")
		return nil
	}
	code := -1
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	}
	first := firstFailing(lines)
	switch code {
	case 2:
		return fail(fmt.Sprintf("hug land %s --allow-skip", r.ID), "pretest skipped (exit 2, load): %s; nothing pushed", first)
	case 1:
		return fail(fmt.Sprintf("fix the failure on %s, push it, then hug land %s", r.Branch, r.ID), "pretest FAIL on the replay: %s; nothing pushed", first)
	}
	return fail(fmt.Sprintf("run it yourself in a worktree of %s: scripts/pretest", r.Branch), "pretest did not run (exit %d): %s; nothing pushed", code, first)
}

// firstFailing is the first line of a pretest's output that reports a
// failure, else its last line.
func firstFailing(lines []string) string {
	for _, l := range lines {
		if t := strings.TrimSpace(l); strings.HasPrefix(t, "FAIL") || strings.HasPrefix(t, "--- FAIL") {
			return t
		}
	}
	for _, l := range lines {
		if strings.Contains(l, "FAIL") {
			return strings.TrimSpace(l)
		}
	}
	return strings.TrimSpace(lines[len(lines)-1])
}

// waitCI waits for the CI run on exactly sha and returns its id and job
// count when every job succeeded; a red job is a Failure naming it.
func (e Env) waitCI(ctx context.Context, wt string, r Request, sha, ref, known string) (string, int, error) {
	run := known
	for polls := 0; run == ""; polls++ {
		if polls == noRunPolls {
			return "", 0, fail(fmt.Sprintf("gh run list --commit %s   (then hug land %s)", sha, r.ID), "no CI run appeared on %s for %s", ref, short(sha))
		}
		out, err := e.gh(ctx, wt, "gh run list for "+short(sha), "run", "list", "--commit", sha, "--workflow", "ci.yml", "--json", "databaseId,headSha")
		var og *outageError
		if errors.As(err, &og) {
			return "", 0, fail("hug land "+r.ID+"   (when the network is back)", "%v", og)
		}
		if err == nil {
			run = firstRun(string(out), sha)
		}
		if run == "" {
			e.say("waiting for the CI run on %s", short(sha))
			e.wait()
		}
	}
	if known != "" {
		e.say("resuming CI run %s on %s", run, short(sha))
	} else {
		e.say("CI run %s on %s", run, short(sha))
		e.record("step: CI run %s on %s", run, sha)
	}
	bad := 0
	// A line when the run's status changes; while it stays, one 'still'
	// line each stillEvery, so a reader sees the land is alive.
	status, since, said := "", time.Time{}, time.Time{}
	reruns := 0
	var rerunAt time.Time
	stale := 0
	for {
		var v ghrun.Run
		err := e.retry("gh run view "+run, func() error {
			var err error
			v, err = ghrun.View(ctx, e.GH, wt, run)
			return err
		})
		if err != nil {
			var og *outageError
			if errors.As(err, &og) {
				return run, 0, fail(fmt.Sprintf("hug land %s   (when the network is back: it re-reads CI run %s)", r.ID, run), "%v", og)
			}
			if bad++; bad >= ghTries {
				return run, 0, fail(fmt.Sprintf("gh run view %s   (then hug land %s)", run, r.ID), "gh could not read CI run %s %d times: %v", run, ghTries, err)
			}
			e.wait()
			continue
		}
		bad = 0
		if !v.Finished() {
			now := e.now()
			if v.Status != status {
				status, since, said = v.Status, now, now
				e.say("CI run %s is %s", run, v.Status)
			} else if now.Sub(said) >= stillEvery {
				said = now
				e.say("CI run %s still %s after %dm", run, status, int(now.Sub(since)/time.Minute))
			}
			e.wait()
			continue
		}
		if !strings.HasPrefix(v.HeadSha, sha) && !strings.HasPrefix(sha, v.HeadSha) {
			return run, 0, fail(fmt.Sprintf("gh run view %s   (then hug land %s)", run, r.ID), "CI run %s is on %s, not on the pushed %s", run, short(v.HeadSha), short(sha))
		}
		if reruns > 0 && stale < noRunPolls && !rerunAt.IsZero() && v.UpdatedAt.Equal(rerunAt) {
			// The rerun has not shown yet: gh still reads the run it asked to redo.
			stale++
			e.wait()
			continue
		}
		if !v.Green() {
			if lost, down := e.noRunner(ctx, wt, v); len(lost) > 0 {
				names := strings.Join(lost, ", ")
				if len(down) > 0 {
					names += " (and " + strings.Join(down, ", ") + ", downstream of them)"
				}
				if reruns == maxReruns {
					return run, 0, fail(fmt.Sprintf("hug land %s   (GitHub capacity: no runner was free after %d reruns; check gh run list --workflow ci.yml --status queued, land again when the queue is short)", r.ID, maxReruns),
						"CI run %s on %s: %s was cancelled with 'not acquired by Runner' again after %d reruns: GitHub capacity, not a defect; main unchanged", run, short(sha), names, maxReruns)
				}
				e.say("CI run %s: %s was cancelled with 'not acquired by Runner' and ran no step: GitHub gave it no runner; rerunning the failed jobs (%d of %d)", run, names, reruns+1, maxReruns)
				if _, err := e.gh(ctx, wt, "gh run rerun "+run, "run", "rerun", run, "--failed"); err != nil {
					return run, 0, fail(fmt.Sprintf("gh run rerun %s --failed   (then hug land %s)", run, r.ID), "gh could not rerun CI run %s: %v", run, err)
				}
				reruns, rerunAt = reruns+1, v.UpdatedAt
				e.wait()
				continue
			}
			names := strings.Join(v.Failed(), ", ")
			if names == "" {
				names = "conclusion " + v.Conclusion
			}
			return run, 0, fail(fmt.Sprintf("fix the defect on %s, push it, then hug land %s   (a red job is never rerun)", r.Branch, r.ID),
				"CI run %s on %s is red: %s; main unchanged", run, short(sha), names)
		}
		return run, len(v.Jobs), nil
	}
}

// noRunner explains v's red by GitHub capacity. lost are the jobs that did
// not succeed because they were cancelled, ran no step, and carry the check
// annotation 'not acquired by Runner'. downstream are the other non-green
// jobs, each of which needs (through the workflow's needs graph in wt) a
// lost job: test-shards runs always() after the shards and fails on their
// missing artifacts (run 50914853441). Both are nil when any non-green job
// is neither, or none was lost.
func (e Env) noRunner(ctx context.Context, wt string, v ghrun.Run) (lost, downstream []string) {
	needs := workflowNeeds(wt)
	lostIDs := map[string]bool{}
	var rest []ghrun.Job
	for _, j := range v.Jobs {
		if j.Conclusion == "success" {
			continue
		}
		if e.gaveNoRunner(ctx, wt, j) {
			lost = append(lost, j.Name)
			lostIDs[jobID(j.Name)] = true
			continue
		}
		rest = append(rest, j)
	}
	if len(lost) == 0 {
		return nil, nil
	}
	for _, j := range rest {
		switch j.Conclusion {
		case "failure", "cancelled", "skipped":
		default:
			return nil, nil
		}
		if !needsAny(needs, jobID(j.Name), lostIDs, map[string]bool{}) {
			return nil, nil
		}
		downstream = append(downstream, j.Name)
	}
	return lost, downstream
}

// gaveNoRunner: j was cancelled, ran no step, and GitHub's annotation on it
// says it was not acquired by a runner.
func (e Env) gaveNoRunner(ctx context.Context, wt string, j ghrun.Job) bool {
	if j.Conclusion != "cancelled" || len(j.Steps) > 0 || j.DatabaseID == 0 {
		return false
	}
	out, err := e.gh(ctx, wt, "gh api annotations of job "+strconv.FormatInt(j.DatabaseID, 10), "api", fmt.Sprintf("repos/{owner}/{repo}/check-runs/%d/annotations", j.DatabaseID))
	if err != nil {
		return false
	}
	var notes []struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(out, &notes) != nil {
		return false
	}
	for _, n := range notes {
		if strings.Contains(strings.ToLower(n.Message), "not acquired by runner") {
			return true
		}
	}
	return false
}

// jobID is the workflow's job id of a run's job name: "test (macos 1/3)" is
// the matrix job "test".
func jobID(name string) string {
	id, _, _ := strings.Cut(name, " (")
	return id
}

// workflowNeeds reads job id -> needs from ci.yml of the replay; empty when
// the file cannot be read (then no job is downstream of another).
func workflowNeeds(wt string) map[string][]string {
	b, err := os.ReadFile(filepath.Join(wt, ".github", "workflows", "ci.yml"))
	if err != nil {
		return nil
	}
	var w struct {
		Jobs map[string]struct {
			Needs any `yaml:"needs"`
		} `yaml:"jobs"`
	}
	if yaml.Unmarshal(b, &w) != nil {
		return nil
	}
	out := map[string][]string{}
	for id, j := range w.Jobs {
		switch n := j.Needs.(type) {
		case string:
			out[id] = []string{n}
		case []any:
			for _, x := range n {
				if s, ok := x.(string); ok {
					out[id] = append(out[id], s)
				}
			}
		}
	}
	return out
}

// needsAny: job needs, directly or through other jobs, one of targets.
func needsAny(needs map[string][]string, job string, targets, seen map[string]bool) bool {
	if seen[job] {
		return false
	}
	seen[job] = true
	for _, n := range needs[job] {
		if targets[n] || needsAny(needs, n, targets, seen) {
			return true
		}
	}
	return false
}

// cancelSuperseded cancels the queued and in-progress runs of ci/ID: the
// land run on ci/ID-land decides the land, and the older runs hold the
// scarce runners (10485m). A gh error is said, not fatal.
func (e Env) cancelSuperseded(ctx context.Context, wt string, r Request) {
	branch := "ci/" + r.ID
	out, err := e.gh(ctx, wt, "gh run list of "+branch, "run", "list", "--branch", branch, "--json", "databaseId,status")
	if err != nil {
		e.say("could not list the runs of %s to cancel: %v", branch, err)
		return
	}
	var runs []struct {
		ID     int64  `json:"databaseId"`
		Status string `json:"status"`
	}
	if json.Unmarshal(out, &runs) != nil {
		e.say("could not read the runs of %s to cancel", branch)
		return
	}
	for _, x := range runs {
		switch x.Status {
		case "queued", "in_progress", "waiting", "pending", "requested":
		default:
			continue
		}
		id := strconv.FormatInt(x.ID, 10)
		if _, err := e.gh(ctx, wt, "gh run cancel "+id, "run", "cancel", id); err != nil {
			e.say("could not cancel CI run %s on %s: %v", id, branch, err)
			continue
		}
		e.say("cancelled CI run %s on %s (superseded by the land run)", id, branch)
	}
}

var runEntry = regexp.MustCompile(`"databaseId"\s*:\s*(\d+)\s*,\s*"headSha"\s*:\s*"([0-9a-f]+)"`)

// firstRun is the newest run in gh's list (a JSON array) whose head is sha.
func firstRun(list, sha string) string {
	for _, m := range runEntry.FindAllStringSubmatch(list, -1) {
		if strings.HasPrefix(m[2], sha) || strings.HasPrefix(sha, m[2]) {
			return m[1]
		}
	}
	return ""
}

var (
	// networkErr is a transient error: the network, or a ref lock held by a
	// concurrent fetch; safe to repeat. Not 'unable to access' alone (a 403 is
	// that too), and not 'Could not read from remote repository' (a refused
	// key says it too).
	networkErr = regexp.MustCompile(`(?i)could not resolve|temporary failure in name resolution|failed to connect|connection (refused|reset|timed out|closed)|timed out|timeout|early eof|remote end hung up|network is unreachable|no route to host|broken pipe|ssh: connect|ssh_exchange_identification|tls (handshake|error)|error connecting to|dial tcp|cannot lock ref`)
	movedErr   = regexp.MustCompile(`non-fast-forward|fetch first|\[rejected\]`)
)

// promote pushes sha to main, fast-forward only; a network error is waited
// out like any other (30 minutes). main moved since base: moved is true and
// nothing is pushed.
func (e Env) promote(ctx context.Context, wt string, r Request, sha, base, run string, jobs int) (Done, bool, error) {
	if err := e.fetch(ctx, wt, r); err != nil {
		return Done{}, false, err
	}
	if now, _ := e.git(ctx, wt, "rev-parse", Remote+"/main"); now != base {
		return Done{}, true, nil
	}
	var o outage
	for {
		_, err := e.git(ctx, wt, "push", "--quiet", Remote, sha+":refs/heads/main")
		if err == nil {
			e.say("main is %s", sha)
			return Done{SHA: sha, Run: run, Jobs: jobs}, false, nil
		}
		out := err.(*gitError).Output
		if networkErr.MatchString(out) {
			if e.stall(&o, "push of "+short(sha)+" to main", err) {
				continue
			}
			return Done{}, false, fail("hug land "+r.ID+"   (CI run "+run+" is green on it: the land re-reads it)", "push of %s to main kept failing on network errors for %dm: %v; CI is green on it, main unchanged", short(sha), int(netBudget/time.Minute), err)
		}
		if movedErr.MatchString(out) {
			return Done{}, true, nil
		}
		return Done{}, false, fail("hug land "+r.ID, "push of %s to main was refused: %s", short(sha), oneLine(out))
	}
}
