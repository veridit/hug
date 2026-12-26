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
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/veridit/hug/internal/gitbin"

	"gopkg.in/yaml.v3"

	"github.com/veridit/hug/huginn/gitbranch"
	"github.com/veridit/hug/huginn/internal/ghrun"
)

// Failure is why a land stopped: what happened, and a command that goes on.
// Task names the task of a batch the failure is about ("": the whole batch).
// Red is the local check that failed, when one did (sjcxpj): its step and log.
type Failure struct {
	Problem, Fix, Task string
	Red                *Red
	// RedRun is the CI run whose job was red on GitHub (gckywj): the land
	// may regenerate once when its failing packages own generated files.
	RedRun string
	// RedJobs are the ids of its failed jobs, whose logs name the packages.
	RedJobs []int64
}

// redJobIDs are the ids of v's failed jobs.
func redJobIDs(v ghrun.Run) []int64 {
	var ids []int64
	for _, j := range v.Jobs {
		if j.Conclusion == "failure" && j.DatabaseID != 0 {
			ids = append(ids, j.DatabaseID)
		}
	}
	return ids
}

func (f *Failure) Error() string { return f.Problem }

func fail(fix, format string, a ...any) *Failure {
	return &Failure{Problem: fmt.Sprintf(format, a...), Fix: fix}
}

// Env is where and how a land runs.
type Env struct {
	// CacheDir is the folder the land's replay folder is made under, one
	// folder per repository (8jrwgc); "": under the git common dir, where an
	// older hug had it. A file sync reaches the common dir, not the cache.
	CacheDir string
	// common is the git common dir of the land in hand, set by LandBatch.
	common string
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
	// Generated are the path globs hug.toml [land] generated lists, and
	// Regenerate the command that rewrites them (ta6sha): a replay that
	// conflicts only in generated files runs it and goes on. Either empty:
	// every conflict stops.
	Generated  []string
	Regenerate string
	// AllowSkip goes on when the pretest skipped for load.
	AllowSkip bool
	// OS is the operating system, for the macOS no-idle-sleep assertion;
	// "": runtime.GOOS.
	OS string
	// Review reads the task's newest review answer again, ok false when the
	// board cannot be read (3qpxtb): before main is pushed the land checks
	// that each approval still stands. nil: not checked.
	Review func(id string) (answer string, ok bool)
	// Record writes one step of the land as a note on task id (6rb08b);
	// the next land of the task resumes from them. nil: none.
	Record func(id, line string)
	// MacCommand is the shell command that runs the macOS shards' tests in
	// the land worktree, given the directory for its ran-/all- files as its
	// last argument (p9eehn); "": scripts/ci-local-macos. Used on macOS only.
	MacCommand string
	// ShardsCommand is the shell command that runs test-shards' checks on
	// the land worktree over the directory of every OS's ran-/all- files;
	// "": scripts/ci-local-shards.
	ShardsCommand string
	// Idle reads the idle CPU share in percent; the local checks of a Mac
	// land start at 20% or after 3 minutes (sjcxpj). nil: internal/cpuidle.Read.
	Idle func() (float64, error)
	// Busy says who works in a folder (a process); "": nobody.
	// The cleanup after a land keeps a worktree something works in (qv0wy1).
	// nil: nobody.
	Busy func(dir string) string
	// Host names this machine in the note that says where macOS ran; "":
	// os.Hostname.
	Host string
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
	// Local says where the macOS tests ran when it was not GitHub: "on HOST";
	// "" when GitHub ran every job.
	Local string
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

// saying lets one line out at a time: the local checks speak from goroutines
// of their own while the land waits for CI (nc3z5e).
var saying sync.Mutex

func (e Env) say(format string, a ...any) {
	if e.Out != nil {
		saying.Lock()
		defer saying.Unlock()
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
	cmd := exec.CommandContext(ctx, gitbin.Path(), append([]string{"-c", "merge.conflictStyle=merge", "-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_EDITOR=true", "GIT_TERMINAL_PROMPT=0")
	cmd.WaitDelay = 2 * time.Second // after a kill, stop waiting on git
	// Through files, not pipes: git's exit is its answer, also while its
	// maintenance child or a starved Mac holds the output open (d3hy1v, ad62aa).
	out, errb, err := gitbranch.Output(cmd)
	if err != nil {
		msg := strings.TrimSpace(string(errb) + "\n" + string(out))
		return strings.TrimSpace(string(out)), &gitError{Args: args, Output: msg, Err: err}
	}
	return strings.TrimSpace(string(out)), nil
}

type gitError struct {
	Args   []string
	Output string
	Err    error
}

func (g *gitError) Error() string {
	if g.Output == "" && g.Err != nil {
		return "git " + strings.Join(g.Args, " ") + ": " + g.Err.Error() // it ended without a word
	}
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
	ds, err := LandBatch(ctx, e, []Request{r})
	if err != nil {
		return Done{}, err
	}
	return ds[0], nil
}

// LandBatch takes rs to main together (p9eehn): each approved tip is replayed
// as its own 'Land ID on main (ID)' commit, one on the other, then one
// pretest, one push to ci/, one CI run and one push to main cover them all. A
// conflict names the task; anything else names every task of the batch and
// lands nothing. The Done of each task has the SHA of its own land commit.
func LandBatch(ctx context.Context, e Env, rs []Request) ([]Done, error) {
	if len(rs) == 0 {
		return nil, fail("hug land ID [ID ...]", "nothing to land")
	}
	sha := make([]string, len(rs))
	for i, r := range rs {
		review := fmt.Sprintf("hug task review %s --by NAME", r.ID)
		s, ok := ApprovedSHA(r.Review)
		if !ok {
			what := "no review answer"
			if r.Review != "" {
				what = fmt.Sprintf("it is %q", oneLine(r.Review))
			}
			return nil, taskFail(r.ID, fail(review, "%s has no APPROVE: the newest review answer must open with APPROVE and a SHA (%s)", r.ID, what))
		}
		if s == "" {
			return nil, taskFail(r.ID, fail(review, "the APPROVE on %s names no SHA: the answer must read APPROVE SHA", r.ID))
		}
		sha[i] = s
	}
	common, err := e.commonDir(ctx)
	if err != nil {
		return nil, fail("cd the project folder, then hug land "+ids(rs, " "), "%v", err)
	}
	e.common = common
	defer e.holdAwake()()
	release, err := e.lock(common, ids(rs, "+"))
	if err != nil {
		return nil, err
	}
	defer release()
	if err := e.resolveBranches(ctx, rs, sha); err != nil {
		return nil, err
	}
	branches := make([]string, len(rs))
	for i, r := range rs {
		branches[i] = r.Branch
	}
	if err := e.fetch(ctx, e.Dir, rs, branches...); err != nil {
		return nil, err
	}
	tips := make([]string, len(rs))
	for i, r := range rs {
		tip, err := e.git(ctx, e.Dir, "rev-parse", "--verify", "-q", Remote+"/"+r.Branch+"^{commit}")
		if err != nil {
			return nil, taskFail(r.ID, fail(fmt.Sprintf("git push %s %s   (from the worker's worktree), then hug land %s", Remote, r.Branch, r.ID), "no branch %s on %s", r.Branch, Remote))
		}
		if !strings.HasPrefix(tip, sha[i]) {
			return nil, taskFail(r.ID, fail(fmt.Sprintf("hug task review %s --by NAME", r.ID), "the APPROVE on %s names %s, but the tip of %s/%s is %s: the branch changed after the approval", r.ID, sha[i], Remote, r.Branch, tip))
		}
		tips[i] = tip
	}
	for attempt := 1; ; attempt++ {
		d, moved, err := e.attempt(ctx, common, rs, tips, attempt == 1)
		if err != nil {
			var f *Failure
			if len(rs) > 1 && errors.As(err, &f) && f.Task == "" {
				f.Problem = "batch " + ids(rs, ", ") + ": " + f.Problem
			}
			return nil, err
		}
		if !moved {
			return d, nil
		}
		if attempt == 2 {
			return nil, fail("hug land "+ids(rs, " "), "%s/main moved again while CI ran on the replay; the land was replayed once already, nothing landed", Remote)
		}
		e.say("%s/main moved while CI ran; replaying %s again on the new main", Remote, strings.Join(branches, ", "))
	}
}

func indexOf(l []string, s string) int {
	for i, x := range l {
		if x == s {
			return i
		}
	}
	return -1
}

func ids(rs []Request, sep string) string {
	var out []string
	for _, r := range rs {
		out = append(out, r.ID)
	}
	return strings.Join(out, sep)
}

// taskFail marks f as about task id and returns it.
func taskFail(id string, f *Failure) *Failure {
	f.Task = id
	return f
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

// attempt replays the tips onto origin/main one after the other and tests,
// pushes, waits for CI and promotes. moved is true when main moved and
// nothing was promoted.
func (e Env) attempt(ctx context.Context, common string, rs []Request, tips []string, first bool) (d []Done, moved bool, err error) {
	branches := make([]string, len(rs))
	for i, r := range rs {
		branches[i] = r.Branch
	}
	if err := e.fetch(ctx, e.Dir, rs, branches...); err != nil {
		return nil, false, err
	}
	base, err := e.git(ctx, e.Dir, "rev-parse", "--verify", "-q", Remote+"/main^{commit}")
	if err != nil {
		return nil, false, fail("git fetch "+Remote, "no %s/main", Remote)
	}
	wt := e.replayDir(common)
	if old := filepath.Join(common, "hug-land", "replay"); old != wt {
		// 8jrwgc: an older hug had the folder here, where a file sync reaches
		// it. The land lock is held: nobody works in it.
		if _, err := os.Lstat(old); err == nil {
			e.removeWorktree(ctx, common, old)
		}
	}
	e.removeWorktree(ctx, common, wt)
	if err := os.MkdirAll(filepath.Dir(wt), 0o755); err != nil {
		return nil, false, fail("ls -ld "+filepath.Dir(wt), "%v", err)
	}
	ref := "ci/" + ids(rs, "-") + "-land"
	if first {
		if res, ok := e.resumable(ctx, rs, tips, base, ref); ok {
			return e.resume(ctx, common, wt, rs, res, base, ref)
		}
	}
	if _, err := e.git(ctx, common, "worktree", "add", "--quiet", "--detach", wt, base); err != nil {
		return nil, false, fail("git worktree prune; hug land "+ids(rs, " "), "%v", err)
	}
	defer e.removeWorktree(ctx, common, wt)
	shas := make([]string, len(rs))
	bases := make([]string, len(rs))
	prev := base
	for i, r := range rs {
		// yyz3es: two tasks approved at one commit are one replay; the second
		// is carried by the land commit the chain has reached.
		if j := indexOf(tips[:i], tips[i]); j >= 0 {
			e.say("%s is the same commit as %s: landed with it", r.ID, rs[j].ID)
			shas[i], bases[i] = prev, prev
			continue
		}
		sha, regen, err := e.replay(ctx, wt, r, tips[i], prev, ids(rs, " "))
		if err != nil {
			if f, ok := err.(*Failure); ok {
				err = taskFail(r.ID, f)
			}
			return nil, false, err
		}
		e.say("replayed %s onto %s: %s", r.Branch, short(prev), sha)
		if regen != "" {
			e.say("%s", regen)
			e.record(r.ID, "regenerate: %s", regen)
		}
		shas[i], bases[i], prev = sha, prev, sha
	}
	final := prev
	// Where the macOS tests run here, they cover every package and the pretest
	// runs beside the CI run, its extra parts only (sjcxpj); elsewhere it runs
	// whole, before the push.
	greens := map[string]bool{}
	pretestOK := " (pretest ok)"
	if e.macLocal() {
		pretestOK = ""
	} else {
		if err := e.pretest(ctx, wt, rs); err != nil {
			return nil, false, err
		}
		greens["pretest"] = true
	}
	for i, r := range rs {
		e.record(r.ID, "step: replayed %s as %s onto %s/main %s%s", tips[i], shas[i], Remote, bases[i], pretestOK)
	}
	// The ci ref is scratch: a land after a red one, or the replay after a
	// moved main, pushes a new SHA to it. Main is never forced.
	err = e.retry("push of "+short(final)+" to "+ref, func() error {
		_, err := e.git(ctx, wt, "push", "--quiet", "--force", Remote, final+":refs/heads/"+ref)
		return err
	})
	if err != nil {
		return nil, false, e.netFail(err, "hug land "+ids(rs, " ")+"   (when the network is back)", "hug land "+ids(rs, " "), "push of %s to %s was refused: %v", short(final), ref, err)
	}
	e.say("pushed %s to %s", short(final), ref)
	e.recordAll(rs, "step: pushed %s to %s", final, ref)
	for _, r := range rs {
		e.cancelSuperseded(ctx, common, r)
	}
	return e.finish(ctx, wt, rs, shas, base, ref, "", greens)
}

// finish waits for the CI run of the last land commit (run when one is
// known: a resumed land) and promotes the commits when it is green.
func (e Env) finish(ctx context.Context, wt string, rs []Request, shas []string, base, ref, known string, greens map[string]bool) (d []Done, moved bool, err error) {
	d, moved, err = e.finishOnce(ctx, wt, rs, shas, base, ref, known, greens)
	f, ok := err.(*Failure)
	if !ok || (f.Red == nil && f.RedRun == "") {
		return d, moved, err
	}
	// gckywj: a local check that ended red on stale generated files gets one
	// regenerate round: the land commit plus the regenerated files, pushed,
	// CI and the local checks once more. Never a second round.
	more, ok := e.regenAfterRed(ctx, wt, rs, shas, ref, f)
	if !ok {
		return d, moved, err
	}
	return e.finishOnce(ctx, wt, rs, more, base, ref, "", map[string]bool{})
}

// finishOnce is one round of finish: the CI run and the local checks of the
// last land commit.
func (e Env) finishOnce(ctx context.Context, wt string, rs []Request, shas []string, base, ref, known string, greens map[string]bool) (d []Done, moved bool, err error) {
	final := shas[len(shas)-1]
	lr := e.startLocal(ctx, wt, rs, final, greens)
	defer lr.stop()
	// nc3z5e: only the local checks run in the replay folder, and it may be
	// emptied or rebuilt while they do: every gh call and every read of the
	// land commit made meanwhile runs from the common folder, which stays.
	ctl := e.ctl(wt)
	v, err := e.waitCI(ctx, ctl, rs, final, ref, known, lr)
	if err != nil {
		return nil, false, err
	}
	if v.Local == "" {
		e.say("CI run %s: %d/%d jobs success on %s", v.Run, v.Jobs, v.Jobs, short(final))
	}
	d, moved, err = e.promote(ctx, ctl, rs, shas, base, v)
	if err == nil && !moved {
		_ = os.RemoveAll(savedDir(filepath.Dir(wt), final))
		e.endIdleRun(ctx, ctl, v.Run)
	}
	return d, moved, err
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
// commits it. Any conflict stops, with the files, unless every conflicting
// file is generated and a regenerate command is set (ta6sha): then main's
// version stands in, the land is committed, and regenerate's result is a
// commit of its own after it; regen says what it changed.
func (e Env) replay(ctx context.Context, wt string, r Request, tip, base, all string) (sha, regen string, err error) {
	_, mergeErr := e.git(ctx, wt, "merge", "--no-ff", "--no-commit", tip)
	if _, err := e.git(ctx, wt, "rev-parse", "-q", "--verify", "MERGE_HEAD"); err != nil {
		return "", "", fail(fmt.Sprintf("git log %s/main..%s/%s   (empty: it is already in main, nothing to land)", Remote, Remote, r.Branch), "git merge of %s/%s made no merge: %v", Remote, r.Branch, mergeErr)
	}
	files, _ := e.git(ctx, wt, "diff", "--name-only", "--diff-filter=U")
	conflicted := strings.Fields(files)
	// e0b12p: the question is whether landing changes CHANGELOG.md on main,
	// asked of the merge itself: a branch that only merged a landed branch or a
	// release (several merge bases) does not, an edit made anywhere in its
	// history and still there does, and one taken back (git checkout
	// origin/main -- CHANGELOG.md, as the fix line says) does not. HEAD is the
	// state before this task's own merge, so the second task of a batch is not
	// blamed for the first. A conflict in the file is the same refusal.
	changelog := indexOf(conflicted, "CHANGELOG.md") >= 0
	if !changelog {
		out, _ := e.git(ctx, wt, "diff", "--cached", "--name-only", "HEAD", "--", "CHANGELOG.md")
		changelog = out != ""
	}
	if changelog {
		_, _ = e.git(ctx, wt, "merge", "--abort")
		return "", "", fail(fmt.Sprintf("on %s: git checkout %s/main -- CHANGELOG.md; put the entry line in changelog.d/%s.md; commit, push; then hug land %s", r.Branch, Remote, r.ID, all),
			"%s/%s edits CHANGELOG.md; only scripts/release writes it, an entry is the file changelog.d/%s.md; nothing pushed", Remote, r.Branch, r.ID)
	}
	if len(conflicted) > 0 {
		resolved := e.Regenerate != "" && len(e.Generated) > 0
		for _, f := range conflicted {
			resolved = resolved && matchesAny(e.Generated, f)
		}
		if resolved {
			_, err := e.git(ctx, wt, append([]string{"checkout", "--ours", "--"}, conflicted...)...)
			if err == nil {
				_, err = e.git(ctx, wt, append([]string{"add", "--"}, conflicted...)...)
			}
			resolved = err == nil
		}
		if !resolved {
			_, _ = e.git(ctx, wt, "merge", "--abort")
			return "", "", fail(fmt.Sprintf("ask %s's worker to rebase %s onto %s/main, push it, then hug land %s", r.ID, r.Branch, Remote, r.ID),
				"conflict in %s on the replay of %s/%s onto %s/main %s; nothing pushed", strings.Join(conflicted, ", "), Remote, r.Branch, Remote, short(base))
		}
	}
	staged, _ := e.git(ctx, wt, "diff", "--cached", "--name-only")
	for _, f := range strings.Fields(staged) {
		if b, err := os.ReadFile(filepath.Join(wt, f)); err == nil && markers.Match(b) {
			_, _ = e.git(ctx, wt, "merge", "--abort")
			return "", "", fail(fmt.Sprintf("git grep -nE '^(<<<<<<<|=======|>>>>>>>)' %s/%s -- %s   (fix on the branch, then hug land %s)", Remote, r.Branch, f, r.ID),
				"conflict markers in %s; nothing pushed", f)
		}
	}
	if _, err := e.git(ctx, wt, "commit", "-q", "-m", fmt.Sprintf("Land %s on main (%s)", r.Branch, r.ID), "-m", "Model: "+e.Model); err != nil {
		_, _ = e.git(ctx, wt, "merge", "--abort")
		return "", "", fail("git config user.name; git config user.email; hug land "+r.ID, "%v", err)
	}
	sha, err = e.git(ctx, wt, "rev-parse", "HEAD")
	if err != nil || len(conflicted) == 0 {
		return sha, "", err
	}
	return e.regenerate(ctx, wt, r, conflicted)
}

// matchesAny: the slash path name matches one of the globs, where ** crosses
// folders and * does not.
func matchesAny(globs []string, name string) bool {
	for _, g := range globs {
		var b strings.Builder
		b.WriteString("^")
		for i := 0; i < len(g); i++ {
			switch {
			case strings.HasPrefix(g[i:], "**/"):
				b.WriteString("(.*/)?")
				i += 2
			case strings.HasPrefix(g[i:], "**"):
				b.WriteString(".*")
				i++
			case g[i] == '*':
				b.WriteString("[^/]*")
			case g[i] == '?':
				b.WriteString("[^/]")
			default:
				b.WriteString(regexp.QuoteMeta(g[i : i+1]))
			}
		}
		b.WriteString("$")
		if re, err := regexp.Compile(b.String()); err == nil && re.MatchString(name) {
			return true
		}
	}
	return false
}

// regenerate runs the regenerate command in the replay, niced and bounded as
// the pretest is, and commits what it changed as its own commit. A change to
// a file that is not generated stops the land naming it. regen names the
// files and the lines; the whole diff is in the land's log folder.
func (e Env) regenerate(ctx context.Context, wt string, r Request, conflicted []string) (sha, regen string, err error) {
	// main's version stands in the land commit; it is removed from the folder
	// so that a file regenerate does not write cannot keep it unnoticed.
	for _, f := range conflicted {
		_ = os.Remove(filepath.Join(wt, f))
	}
	cmd := exec.CommandContext(ctx, "sh", "-c", e.Regenerate)
	if nice, err := exec.LookPath("nice"); err == nil {
		cmd = exec.CommandContext(ctx, nice, "-n", "19", "sh", "-c", e.Regenerate)
	}
	cmd.Dir = wt
	cmd.Env = append(os.Environ(), "GOMAXPROCS=2", "GOFLAGS=-p=2")
	out, runErr := cmd.CombinedOutput()
	if runErr != nil {
		lines := strings.Split(strings.TrimSpace(string(out)+"\n"), "\n")
		return "", "", fail(fmt.Sprintf("run it yourself in a worktree of %s: %s", r.Branch, e.Regenerate),
			"regenerate failed on the replay of %s: %v: %s; nothing pushed", r.Branch, runErr, firstFailing(lines))
	}
	for _, f := range conflicted {
		if _, err := os.Stat(filepath.Join(wt, f)); err != nil {
			return "", "", fail(fmt.Sprintf("ask %s's worker to rebase %s onto %s/main, push it, then hug land %s", r.ID, r.Branch, Remote, r.ID),
				"conflict in %s on the replay of %s/%s: hug.toml [land] generated lists it but regenerate did not write it; nothing pushed", f, Remote, r.Branch)
		}
	}
	modified, _ := e.git(ctx, wt, "diff", "--name-only")
	untracked, _ := e.git(ctx, wt, "ls-files", "--others", "--exclude-standard")
	var changed, stray []string
	for _, f := range strings.Fields(modified + "\n" + untracked) {
		if matchesAny(e.Generated, f) {
			changed = append(changed, f)
		} else {
			stray = append(stray, f)
		}
	}
	if len(stray) > 0 {
		return "", "", fail(fmt.Sprintf("run it yourself in a worktree of %s: %s   (it must write only %s)", r.Branch, e.Regenerate, strings.Join(e.Generated, ", ")),
			"regenerate changed %s, which hug.toml [land] generated does not list; nothing pushed", strings.Join(stray, ", "))
	}
	if len(changed) == 0 {
		return e.regenHead(ctx, wt, "regenerate changed nothing: the replay keeps main's version of "+strings.Join(conflicted, ", "))
	}
	if _, err := e.git(ctx, wt, append([]string{"add", "--"}, changed...)...); err != nil {
		return "", "", fail("hug land "+r.ID, "%v", err)
	}
	if _, err := e.git(ctx, wt, "commit", "-q", "-m", fmt.Sprintf("Regenerate generated files of %s (%s)", r.Branch, r.ID), "-m", "Model: "+e.Model); err != nil {
		return "", "", fail("git config user.name; git config user.email; hug land "+r.ID, "%v", err)
	}
	stat, _ := e.git(ctx, wt, "diff", "--numstat", "HEAD~1", "HEAD")
	lines := 0
	for _, l := range strings.Split(stat, "\n") {
		f := strings.Fields(l)
		if len(f) >= 2 {
			a, _ := strconv.Atoi(f[0])
			d, _ := strconv.Atoi(f[1])
			lines += a + d
		}
	}
	full, _ := e.git(ctx, wt, "diff", "HEAD~1", "HEAD")
	sha, err = e.git(ctx, wt, "rev-parse", "HEAD")
	logPath := filepath.Join(filepath.Dir(wt), "regenerate-"+short(sha)+".diff")
	_ = os.WriteFile(logPath, []byte(full+"\n"), 0o644)
	return sha, fmt.Sprintf("regenerated %s (%d lines changed; whole diff in %s)", strings.Join(changed, ", "), lines, logPath), err
}

// regenHead is the replay's HEAD and a note.
func (e Env) regenHead(ctx context.Context, wt, note string) (string, string, error) {
	sha, err := e.git(ctx, wt, "rev-parse", "HEAD")
	return sha, note, err
}

// pretest runs the repo's pretest on the replay: land.pretest from the
// board, else scripts/pretest when the repo has one.
func (e Env) pretest(ctx context.Context, wt string, rs []Request) error {
	all := ids(rs, " ")
	branch := rs[0].Branch
	if len(rs) > 1 {
		branch = "the branches of " + ids(rs, ", ")
	}
	cmd := e.pretestCmd(ctx, wt, false)
	if cmd == nil {
		e.say("pretest: none (no scripts/pretest, no land.pretest)")
		return nil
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
		return fail(fmt.Sprintf("hug land %s --allow-skip", all), "pretest skipped (exit 2, load): %s; nothing pushed", first)
	case 1:
		return fail(fmt.Sprintf("fix the failure on %s, push it, then hug land %s", branch, all), "pretest FAIL on the replay: %s; nothing pushed", first)
	}
	return fail(fmt.Sprintf("run it yourself in a worktree of %s: scripts/pretest", rs[0].Branch), "pretest did not run (exit %d): %s; nothing pushed", code, first)
}

// pretestCmd is the command of the repo's pretest in wt: land.pretest from
// the board, else scripts/pretest when the repo has one (nil: none). extras
// asks the script for the parts the macOS run does not cover only.
func (e Env) pretestCmd(ctx context.Context, wt string, extras bool) *exec.Cmd {
	var cmd *exec.Cmd
	switch {
	case strings.TrimSpace(e.Pretest) != "":
		cmd = exec.CommandContext(ctx, "sh", "-c", e.Pretest)
	default:
		script := filepath.Join(wt, "scripts", "pretest")
		if _, err := os.Stat(script); err != nil {
			return nil
		}
		args := []string{}
		if extras {
			args = append(args, "--extras")
		}
		if e.AllowSkip {
			args = append(args, "--allow-skip")
		}
		cmd = exec.CommandContext(ctx, script, args...)
	}
	cmd.Dir = wt
	return cmd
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

// verdict is a CI run that lets the land go on: its id, how many jobs
// succeeded on GitHub, and, when macOS jobs GitHub did not run were run here,
// where ("on HOST").
type verdict struct {
	Run   string
	Jobs  int
	Local string
}

// waitCI waits for the CI run on exactly sha and returns it when every job
// succeeded (or, on a Mac, the jobs GitHub never started succeeded here); a
// red job is a Failure naming it.
func (e Env) waitCI(ctx context.Context, wt string, rs []Request, sha, ref, known string, lr *localRun) (verdict, error) {
	all := ids(rs, " ")
	branch := rs[len(rs)-1].Branch
	if len(rs) > 1 {
		branch = "the failing branch of " + ids(rs, ", ")
	}
	run := known
	for polls := 0; run == ""; polls++ {
		if r := lr.red(); r != nil {
			return verdict{}, e.localRed(ctx, wt, rs, sha, "", r)
		}
		if polls == noRunPolls {
			return verdict{}, fail(fmt.Sprintf("gh run list --commit %s   (then hug land %s)", sha, all), "no CI run appeared on %s for %s", ref, short(sha))
		}
		out, err := e.gh(ctx, wt, "gh run list for "+short(sha), "run", "list", "--commit", sha, "--workflow", "ci.yml", "--json", "databaseId,headSha")
		var og *outageError
		if errors.As(err, &og) {
			return verdict{}, fail("hug land "+all+"   (when the network is back)", "%v", og)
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
		e.recordAll(rs, "step: CI run %s on %s", run, sha)
	}
	mac := lr.mac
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
				return verdict{Run: run}, fail(fmt.Sprintf("hug land %s   (when the network is back: it re-reads CI run %s)", all, run), "%v", og)
			}
			if bad++; bad >= ghTries {
				return verdict{Run: run}, fail(fmt.Sprintf("gh run view %s   (then hug land %s)", run, all), "gh could not read CI run %s %d times: %v", run, ghTries, err)
			}
			e.wait()
			continue
		}
		bad = 0
		mac.offer(v) // 3qqbwm: the local macOS run asks this view before each shard
		lr.recordGreens()
		// GitHub ran every job green: the macOS run here is not needed.
		if r := lr.red(); r != nil && !(v.Green() && r.Step == "macOS tests") {
			return verdict{Run: run}, e.localRed(ctx, wt, rs, sha, run, r)
		}
		if mac != nil && !v.Green() {
			if v.HeadSha != "" && !strings.HasPrefix(v.HeadSha, sha) && !strings.HasPrefix(sha, v.HeadSha) {
				return verdict{Run: run}, fail(fmt.Sprintf("gh run view %s   (then hug land %s)", run, all), "CI run %s is on %s, not on the pushed %s", run, short(v.HeadSha), short(sha))
			}
			out, err := e.macDecide(ctx, wt, rs, run, v, lr)
			if err != nil {
				return verdict{Run: run}, err
			}
			if out != nil {
				return *out, nil
			}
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
			return verdict{Run: run}, fail(fmt.Sprintf("gh run view %s   (then hug land %s)", run, all), "CI run %s is on %s, not on the pushed %s", run, short(v.HeadSha), short(sha))
		}
		if reruns > 0 && stale < noRunPolls && !rerunAt.IsZero() && v.UpdatedAt.Equal(rerunAt) {
			// The rerun has not shown yet: gh still reads the run it asked to redo.
			stale++
			e.wait()
			continue
		}
		if !v.Green() {
			if lost, down := e.noRunner(ctx, wt, sha, v); len(lost) > 0 {
				names := strings.Join(lost, ", ")
				if len(down) > 0 {
					names += " (and " + strings.Join(down, ", ") + ", downstream of them)"
				}
				if reruns == maxReruns {
					return verdict{Run: run}, fail(fmt.Sprintf("hug land %s   (GitHub capacity: no runner was free after %d reruns; check gh run list --workflow ci.yml --status queued, land again when the queue is short)", all, maxReruns),
						"CI run %s on %s: %s was cancelled with 'not acquired by Runner' again after %d reruns: GitHub capacity, not a defect; main unchanged", run, short(sha), names, maxReruns)
				}
				e.say("CI run %s: %s was cancelled with 'not acquired by Runner' and ran no step: GitHub gave it no runner; rerunning the failed jobs (%d of %d)", run, names, reruns+1, maxReruns)
				if _, err := e.gh(ctx, wt, "gh run rerun "+run, "run", "rerun", run, "--failed"); err != nil {
					return verdict{Run: run}, fail(fmt.Sprintf("gh run rerun %s --failed   (then hug land %s)", run, all), "gh could not rerun CI run %s: %v", run, err)
				}
				reruns, rerunAt = reruns+1, v.UpdatedAt
				e.wait()
				continue
			}
			names := strings.Join(v.Failed(), ", ")
			if names == "" {
				names = "conclusion " + v.Conclusion
			}
			f := fail(fmt.Sprintf("fix the defect on %s, push it, then hug land %s   (a red job is never rerun)", branch, all),
				"CI run %s on %s is red: %s; main unchanged", run, short(sha), names)
			f.RedRun, f.RedJobs = run, redJobIDs(v)
			return verdict{Run: run}, f
		}
		// GitHub is green: the pretest part still has to be, here.
		r, err := lr.await(ctx, false)
		if err != nil {
			return verdict{Run: run}, fail("hug land "+all, "stopped: %v", err)
		}
		lr.recordGreens()
		if r != nil {
			return verdict{Run: run}, e.localRed(ctx, wt, rs, sha, run, r)
		}
		// sbbwt5: GitHub decided; the Mac's run and its children end before main moves.
		lr.endMac()
		return verdict{Run: run, Jobs: len(v.Jobs)}, nil
	}
}

// noRunner explains v's red by GitHub capacity. lost are the jobs that did
// not succeed because they were cancelled, ran no step, and carry the check
// annotation 'not acquired by Runner'. downstream are the other non-green
// jobs, each of which needs (through the workflow's needs graph in wt) a
// lost job: test-shards runs always() after the shards and fails on their
// missing artifacts (run 50914853441). Both are nil when any non-green job
// is neither, or none was lost.
func (e Env) noRunner(ctx context.Context, wt, sha string, v ghrun.Run) (lost, downstream []string) {
	needs := e.workflowNeeds(ctx, wt, sha)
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

// workflowNeeds reads job id -> needs from ci.yml of the land commit sha, as
// git in dir (not the replay folder, which may be gone) has it; empty when
// the file cannot be read (then no job is downstream of another).
func (e Env) workflowNeeds(ctx context.Context, dir, sha string) map[string][]string {
	text, err := e.git(ctx, dir, "show", sha+":.github/workflows/ci.yml")
	if err != nil {
		return nil
	}
	b := []byte(text)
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

// endIdleRun cancels CI run after a land whose main has moved (mgph0a; GitHub's
// run only waits on macOS jobs when the macOS tests ran here): when every job
// that has not ended is a macOS test job that ran no step (test-shards aside),
// nobody needs the run and its runners are scarce, and the run then ends. A job that ran a step, or any other job
// still going, leaves the run alone. One line says so; it never waits, never
// fails the land and writes no note (a 'step: cancelled CI run' means a red land).
func (e Env) endIdleRun(ctx context.Context, wt, run string) {
	v, err := ghrun.View(ctx, e.GH, wt, run)
	if err != nil {
		return
	}
	idle := 0
	for _, j := range v.Jobs {
		switch {
		case j.Conclusion != "" || isShardsJob(j.Name):
		case isMacJob(j.Name) && len(j.Steps) == 0:
			idle++
		default:
			return
		}
	}
	if idle == 0 {
		return
	}
	if _, err := ghrun.Output(ctx, e.GH, wt, "run", "cancel", run); err != nil {
		e.say("could not cancel CI run %s: %v", run, err)
		return
	}
	e.say("ended CI run %s: its macOS jobs never started (the macOS tests ran here)", run)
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

// recordPass writes the commit status ci.yml's "already passed" step reads
// (2x8cw1): context hug/land, state success, on exactly sha, just before the
// push of main, so main's run says "yes" instead of running every job again.
// Every green land writes it, not only one whose macOS tests ran here. One
// try: a status that cannot be written is one line and the land goes on (main
// then runs in full, which is only slower), never a 30 minute wait.
func (e Env) recordPass(ctx context.Context, wt, sha string, v verdict) {
	desc := "CI run " + v.Run
	if v.Local != "" {
		desc += "; macOS on " + e.host()
	}
	if len(desc) > 140 { // GitHub's limit
		desc = desc[:140]
	}
	_, err := ghrun.Output(ctx, e.GH, wt, "api", "repos/{owner}/{repo}/statuses/"+sha,
		"-f", "state=success", "-f", "context=hug/land", "-f", "description="+desc)
	if err != nil {
		e.say("could not record the pass on %s (%s): main will run in full; nothing else changes", short(sha), oneLine(err.Error()))
	}
}

// promote pushes the last land commit to main, fast-forward only; a network
// error is waited out like any other (30 minutes). main moved since base:
// moved is true and nothing is pushed. Each task's Done has its own commit.
func (e Env) promote(ctx context.Context, wt string, rs []Request, shas []string, base string, v verdict) ([]Done, bool, error) {
	all := ids(rs, " ")
	sha := shas[len(shas)-1]
	if err := e.fetch(ctx, wt, rs); err != nil {
		return nil, false, err
	}
	if now, _ := e.git(ctx, wt, "rev-parse", Remote+"/main"); now != base {
		return nil, true, nil
	}
	if err := e.approvalsStand(rs); err != nil {
		return nil, false, err
	}
	e.recordPass(ctx, wt, sha, v)
	var o outage
	for {
		_, err := e.git(ctx, wt, "push", "--quiet", Remote, sha+":refs/heads/main")
		if err == nil {
			e.say("main is %s", sha)
			done := make([]Done, len(rs))
			for i := range rs {
				done[i] = Done{SHA: shas[i], Run: v.Run, Jobs: v.Jobs, Local: v.Local}
			}
			return done, false, nil
		}
		out := err.(*gitError).Output
		if networkErr.MatchString(out) {
			if e.stall(&o, "push of "+short(sha)+" to main", err) {
				continue
			}
			return nil, false, fail("hug land "+all+"   (CI run "+v.Run+" is green on it: the land re-reads it)", "push of %s to main kept failing on network errors for %dm: %v; CI is green on it, main unchanged", short(sha), int(netBudget/time.Minute), err)
		}
		if movedErr.MatchString(out) {
			return nil, true, nil
		}
		return nil, false, fail("hug land "+all, "push of %s to main was refused: %s", short(sha), oneLine(out))
	}
}

// replayDir is the land's replay folder for the repository whose git common
// dir is common: CacheDir/KEY/hug-land/replay, KEY from the repository's path.
func (e Env) replayDir(common string) string {
	if e.CacheDir == "" {
		return filepath.Join(common, "hug-land", "replay")
	}
	sum := sha256.Sum256([]byte(common))
	return filepath.Join(e.CacheDir, hex.EncodeToString(sum[:8]), "hug-land", "replay")
}

// ctl is the folder the land's git and gh calls run from while the replay
// folder may be emptied: the git common dir.
func (e Env) ctl(wt string) string {
	if e.common != "" {
		return e.common
	}
	return filepath.Dir(filepath.Dir(wt))
}

// approvalsStand re-reads each task's newest review answer (3qpxtb): an
// approval taken back while CI ran (an AMEND, a new review) stops the land
// before it pushes to main; the replay stays on ci/.
func (e Env) approvalsStand(rs []Request) error {
	if e.Review == nil {
		return nil
	}
	for _, r := range rs {
		now, ok := e.Review(r.ID)
		if !ok {
			continue
		}
		was, _ := ApprovedSHA(r.Review)
		got, approves := ApprovedSHA(now)
		if approves && got != "" && (strings.HasPrefix(got, was) || strings.HasPrefix(was, got)) {
			continue
		}
		what := "no review answer"
		if now != "" {
			what = fmt.Sprintf("it is %q", oneLine(now))
		}
		return taskFail(r.ID, fail(fmt.Sprintf("hug task review %s --by NAME", r.ID), "the approval of %s was taken back while CI ran (%s): nothing was pushed to main", r.ID, what))
	}
	return nil
}
