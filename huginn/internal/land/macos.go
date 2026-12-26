package land

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/veridit/hug/huginn/internal/ghrun"
)

// p9eehn: on a Mac, GitHub's macOS runners are the scarce ones. The land runs
// the macOS shards' own command here, niced, on the land commit at once, and
// does not wait for GitHub's macOS jobs when they have not started. It is a
// shortcut in waiting, never in testing: every unit of every job still runs
// on the exact commit that reaches main, and test-shards (which needs the
// macOS shards) is replaced by the same checks here, over the artifacts of
// the ubuntu and windows shards and the macOS ran-/all- files made here.

func (e Env) goos() string {
	if e.OS != "" {
		return e.OS
	}
	return runtime.GOOS
}

// macLocal says whether this land runs the macOS tests itself.
func (e Env) macLocal() bool { return e.goos() == "darwin" }

func (e Env) host() string {
	if e.Host != "" {
		return e.Host
	}
	h, err := os.Hostname()
	if err != nil || h == "" {
		return "this Mac"
	}
	return h
}

// macRun is the local macOS test run: one process per shard in the land
// worktree, each shard asked for before it starts (3qqbwm).
type macRun struct {
	*localCheck
	// dir gets its ran-macos-K.txt and all-macos.txt, then the other OSs'.
	dir string
	// logs is the land's own folder next to the replay worktree: the log of
	// the run lives there, so the fix: line of a red run can name it.
	logs    string
	sha     string
	command string
	// views carries the newest read of GitHub's run from waitCI, the only
	// reader of it: the shard scheduler asks no one else (cap 1, newest wins).
	views chan ghrun.Run

	mu       sync.Mutex
	ran      map[int]bool // shards whose files are in dir: run here or saved from an earlier land of this commit
	unsaved  []int        // run here and not yet recorded green
	ranOrder []int
}

// offer gives the scheduler the newest view of GitHub's run; it never blocks
// (waitCI is the only caller).
func (m *macRun) offer(v ghrun.Run) {
	if m == nil {
		return
	}
	select {
	case <-m.views:
	default:
	}
	m.views <- v
}

func (m *macRun) ranHere(k int) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.ran[k]
}

func (m *macRun) markRan(k int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ran[k] = true
	m.unsaved = append(m.unsaved, k)
	m.ranOrder = append(m.ranOrder, k)
}

// takeUnsaved returns the shards run here since the last call.
func (m *macRun) takeUnsaved() []int {
	m.mu.Lock()
	defer m.mu.Unlock()
	u := m.unsaved
	m.unsaved = nil
	return u
}

var macShardName = regexp.MustCompile(`macos (\d+)/(\d+)`)

// macShardOf is the shard number K of a job named like "test (macos K/N)".
func macShardOf(name string) (k, n int, ok bool) {
	m := macShardName.FindStringSubmatch(name)
	if m == nil {
		return 0, 0, false
	}
	k, _ = strconv.Atoi(m[1])
	n, _ = strconv.Atoi(m[2])
	return k, n, true
}

type macAct int

const (
	macWait macAct = iota // a macOS job is still going on GitHub, or none is listed yet
	macRun1               // run shard next here
	macDone               // every macOS job ended green or is covered here
	macStop               // a macOS job failed on GitHub: the land judges it
)

// planMac is the question asked before each shard (3qqbwm): of the macOS jobs
// in v, the lowest whose job has not started a step and is not run here is
// next. A job that has started a step is left to GitHub: while it goes the
// answer is macWait, when it ended green it counts, when it failed macStop.
// A job cancelled with no step (no machine) has not started: it is run here.
func planMac(v ghrun.Run, ran func(int) bool) (next int, act macAct) {
	var ks []int
	jobs := map[int]ghrun.Job{}
	for _, j := range v.Jobs {
		if !isMacJob(j.Name) {
			continue
		}
		if k, _, ok := macShardOf(j.Name); ok {
			ks = append(ks, k)
			jobs[k] = j
		}
	}
	if len(ks) == 0 {
		return 0, macWait
	}
	sort.Ints(ks)
	for _, k := range ks { // a failure on GitHub first: no shard is run for a land that is red
		if j := jobs[k]; !ran(k) && len(j.Steps) > 0 && j.Conclusion != "" && j.Conclusion != "success" {
			return 0, macStop
		}
	}
	act = macDone
	for _, k := range ks {
		j := jobs[k]
		switch {
		case ran(k):
		case len(j.Steps) == 0:
			return k, macRun1
		case j.Conclusion == "":
			act = macWait
		}
	}
	return 0, act
}

// ghGreenShards are the shards whose GitHub job ended green and that were not
// run here: their ran-/all- files come from the job's artifact.
func ghGreenShards(v ghrun.Run, m *macRun) []int {
	var ks []int
	for _, j := range v.Jobs {
		if k, _, ok := macShardOf(j.Name); ok && isMacJob(j.Name) && j.Conclusion == "success" && !m.ranHere(k) {
			ks = append(ks, k)
		}
	}
	sort.Ints(ks)
	return ks
}

// startMac starts the local macOS run of sha in wt. It runs nothing until
// waitCI has shown it GitHub's run; then, before each shard, it asks which
// one to run. saved holds the files of shards an earlier land of this same
// commit ran green (greens says which): they count as run.
func (e Env) startMac(ctx context.Context, wt, sha string, fd *folder, saved string, greens map[string]bool) *macRun {
	cctx, cancel := context.WithCancel(ctx)
	dir, err := os.MkdirTemp("", "hug-land-macos-")
	logs := filepath.Dir(wt)
	m := &macRun{dir: dir, logs: logs, sha: short(sha), command: e.macCommand(), views: make(chan ghrun.Run, 1), ran: map[int]bool{},
		localCheck: &localCheck{Step: "macOS tests", key: "macos", log: filepath.Join(logs, "macos-"+short(sha)+".log"), done: make(chan struct{}), cancel: cancel}}
	if err != nil {
		m.err = fmt.Errorf("could not make a directory for the macOS run: %v", err)
		close(m.done)
		return m
	}
	m.reuse(saved, greens, e)
	go func() {
		defer close(m.done)
		m.err = e.runMacShards(cctx, wt, m, fd)
	}()
	return m
}

// reuse counts the shards with a green record on this commit and their saved
// files as run: the files are copied into dir.
func (m *macRun) reuse(saved string, greens map[string]bool, e Env) {
	files, _ := filepath.Glob(filepath.Join(saved, "ran-macos-*.txt"))
	for _, f := range files {
		k, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(filepath.Base(f), "ran-macos-"), ".txt"))
		if err != nil || !greens["macos"+strconv.Itoa(k)] {
			continue
		}
		if k == 1 {
			if _, err := os.Stat(filepath.Join(saved, "all-macos.txt")); err != nil {
				continue
			}
		}
		ok := copyFile(f, filepath.Join(m.dir, filepath.Base(f))) == nil
		if k == 1 && ok {
			ok = copyFile(filepath.Join(saved, "all-macos.txt"), filepath.Join(m.dir, "all-macos.txt")) == nil
		}
		if ok {
			m.ran[k] = true
			e.say("macOS shard %d: green on %s already (recorded); not run again", k, m.sha)
		}
	}
}

// runMacShards is the local run: ask, run one shard, ask again, until every
// macOS job has ended green or is covered here. It ends at once, with no
// error, when a macOS job failed on GitHub: the land judges that.
func (e Env) runMacShards(ctx context.Context, wt string, m *macRun, fd *folder) error {
	first := true
	for {
		var v ghrun.Run
		select {
		case v = <-m.views:
		case <-ctx.Done():
			return ctx.Err()
		}
		k, act := planMac(v, m.ranHere)
		switch act {
		case macDone, macStop:
			return nil
		case macWait:
			continue
		}
		e.say("macOS shard %d: GitHub has not started it; running it on this Mac (%s)", k, e.host())
		appendLog := !first
		first = false
		if err := fd.guardLogged(ctx, "macOS tests", m.log, func() error {
			return e.runNiced(ctx, wt, m.command, m.dir, m.log, appendLog, strconv.Itoa(k))
		}); err != nil {
			return err
		}
		m.markRan(k)
	}
}

// skipLine is the report the tmux tests print when the CPU was too busy to
// run them (tui/tmux skipReport): "hug: N screen tests skipped: CPU busy: ...".
var skipLine = regexp.MustCompile(`(?m)^hug: (\d+) screen tests? skipped: CPU busy`)

// macSkipNote says how many screen tests the macOS shards skipped on this
// Mac, read from the shard logs in dir, or "" for none (hx6xj7): the shard
// passes, since GitHub's Linux jobs run those tests with no guard, and the
// land's result line says so.
func macSkipNote(dir string) string {
	logs, _ := filepath.Glob(filepath.Join(dir, "pkg-*.log"))
	n := 0
	for _, l := range logs {
		b, err := os.ReadFile(l)
		if err != nil {
			continue
		}
		for _, m := range skipLine.FindAllSubmatch(b, -1) {
			c, _ := strconv.Atoi(string(m[1]))
			n += c
		}
	}
	if n == 0 {
		return ""
	}
	noun := "tests"
	if n == 1 {
		noun = "test"
	}
	return fmt.Sprintf("%d screen %s skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs", n, noun)
}

func (e Env) macCommand() string {
	if strings.TrimSpace(e.MacCommand) != "" {
		return e.MacCommand
	}
	return "scripts/ci-local-macos"
}

func (e Env) shardsCommand() string {
	if strings.TrimSpace(e.ShardsCommand) != "" {
		return e.ShardsCommand
	}
	return "scripts/ci-local-shards"
}

// runNiced runs 'command DIR ARGS' with sh in wt at the lowest priority, the
// output in log; an error carries the first failing line.
func (e Env) runNiced(ctx context.Context, wt, command, dir, log string, appendLog bool, args ...string) error {
	flag := os.O_CREATE | os.O_WRONLY | os.O_TRUNC
	if appendLog {
		flag = os.O_CREATE | os.O_WRONLY | os.O_APPEND
	}
	f, err := os.OpenFile(log, flag, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	cmd := exec.CommandContext(ctx, "nice", append([]string{"-n", "19", "sh", "-c", command + ` "$@"`, "sh", dir}, args...)...)
	cmd.Dir = wt
	cmd.Stdout, cmd.Stderr = f, f
	ownGroup(cmd)
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		b, _ := os.ReadFile(log)
		lines := strings.Split(strings.TrimSpace(string(b)), "\n")
		return fmt.Errorf("%s: %v: %s", command, err, firstFailing(lines))
	}
	return nil
}

func isMacJob(name string) bool    { return jobID(name) == "test" && strings.Contains(name, "macos") }
func isShardsJob(name string) bool { return jobID(name) == "test-shards" }

// macDecide judges an unfinished or red run v on a Mac. It returns a verdict
// when the land can go on, an error when it must stop, and neither when
// GitHub's other jobs are still going.
//
// Covered by the local run: the macOS test jobs that did not run a step or
// are still going, and test-shards. Stopping: any other job that failed, a
// macOS job that ran a step and failed, and a red local run.
func (e Env) macDecide(ctx context.Context, wt string, rs []Request, run string, v ghrun.Run, lr *localRun) (*verdict, error) {
	all := ids(rs, " ")
	red, covered, pending := judgeMac(v)
	if len(red) > 0 {
		f := fail(fmt.Sprintf("fix the defect on the branch of %s, push it, then hug land %s   (a red job is never rerun)", all, all),
			"CI run %s is red: %s; main unchanged", run, strings.Join(red, ", "))
		f.RedRun, f.RedJobs = run, redJobIDs(v)
		return nil, f
	}
	if r := lr.red(); r != nil {
		return nil, e.localRed(ctx, wt, rs, lr.sha, run, r)
	}
	if pending || len(covered) == 0 {
		return nil, nil
	}
	// sbbwt5: a local check that still works is not waited for here: waitCI
	// reads GitHub's run again each round, so a green or red run on GitHub
	// decides at once and the queued-for line keeps showing.
	if !lr.allEnded() {
		return nil, nil
	}
	r, err := lr.await(ctx, true)
	if err != nil {
		return nil, fail("hug land "+all, "stopped: %v", err)
	}
	lr.recordGreens()
	if r != nil {
		return nil, e.localRed(ctx, wt, rs, lr.sha, run, r)
	}
	m := lr.mac
	// The run was read before the local one ended, minutes ago: a macOS job
	// that was queued or running then may have failed since. Read it again.
	var v2 ghrun.Run
	if err := e.retry("gh run view "+run, func() error {
		var err error
		v2, err = ghrun.View(ctx, e.GH, wt, run)
		return err
	}); err != nil {
		return nil, fail(fmt.Sprintf("gh run view %s   (then hug land %s)", run, all), "gh could not read CI run %s after the macOS tests: %v", run, err)
	}
	if v2.Green() {
		return &verdict{Run: run, Jobs: len(v2.Jobs)}, nil
	}
	red2, covered2, pending2 := judgeMac(v2)
	if len(red2) > 0 {
		f := fail(fmt.Sprintf("fix the defect on the branch of %s, push it, then hug land %s   (a red job is never rerun)", all, all),
			"CI run %s is red: %s (read again after the macOS tests); main unchanged", run, strings.Join(red2, ", "))
		f.RedRun, f.RedJobs = run, redJobIDs(v2)
		return nil, f
	}
	if pending2 || len(covered2) == 0 {
		return nil, nil
	}
	v, covered = v2, covered2
	e.say("macOS tests green on this Mac (%s)%s; GitHub's %s did not run: checking test-shards here", e.host(), macShardsSaid(m), strings.Join(covered, ", "))
	if err := e.localShards(ctx, wt, rs, run, m, lr.fd, ghGreenShards(v, m)); err != nil {
		return nil, err
	}
	ok := 0
	for _, j := range v.Jobs {
		if j.Conclusion == "success" {
			ok++
		}
	}
	local := "on " + e.host() + " (macOS shards, and test-shards' checks over every OS's artifacts)"
	if note := macSkipNote(m.dir); note != "" {
		local += "; " + note
	}
	return &verdict{Run: run, Jobs: ok, Local: local}, nil
}

// localShards is test-shards, here: the ubuntu and windows ran-/all- files of
// the GitHub run are downloaded next to the macOS ones, and the command runs
// over all three. A missing artifact or a unit no shard ran stops the land.
func (e Env) localShards(ctx context.Context, wt string, rs []Request, run string, m *macRun, fd *folder, ghMac []int) error {
	all := ids(rs, " ")
	dl, err := os.MkdirTemp("", "hug-land-artifacts-")
	if err != nil {
		return fail("hug land "+all, "%v", err)
	}
	defer os.RemoveAll(dl)
	if err := e.downloadShards(ctx, wt, run, dl, ghMac); err != nil {
		return fail(fmt.Sprintf("gh run download %s -D DIR -p 'shard-ubuntu-*' -p 'shard-windows-*'   (then hug land %s)", run, all), "the shard artifacts of CI run %s could not be downloaded: %v; nothing landed", run, err)
	}
	err = filepath.Walk(dl, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(p, ".txt") {
			return err
		}
		return copyFile(p, filepath.Join(m.dir, filepath.Base(p)))
	})
	if err != nil {
		return fail("hug land "+all, "could not collect the shard artifacts of CI run %s: %v", run, err)
	}
	slog := filepath.Join(m.logs, "shards-"+m.sha+".log")
	if err := fd.guardLogged(ctx, "test-shards' checks", slog, func() error { return e.runNiced(ctx, fd.wt, e.shardsCommand(), m.dir, slog, false) }); err != nil {
		if x := emptied(err); x != nil {
			return fail(fmt.Sprintf("hug land %s   (the folder log, with who was in it: %s)", all, x.log), "%v; main unchanged", x)
		}
		return fail(fmt.Sprintf("fix it on the branch of %s, push it, then hug land %s   (the log: %s)", all, all, slog),
			"test-shards' checks failed on this Mac (%s): %v; main unchanged", e.host(), err)
	}
	return nil
}

// DownloadTimeout bounds one try of the shard artifacts' download (g5rw1v): they
// are megabytes, so the 20 s of a gh query does not fit a poor network.
var DownloadTimeout = 5 * time.Minute

// downloadShards downloads the shard artifacts of CI run into dl.
// ghMac are the macOS shards that ran green on GitHub: their artifacts too (3qqbwm).
func (e Env) downloadShards(ctx context.Context, wt, run, dl string, ghMac []int) error {
	// Each try starts with an empty folder: gh refuses a file that is there
	// ('file exists'), so a try cut short would fail every retry.
	return e.retry("gh run download "+run, func() error {
		ents, _ := os.ReadDir(dl)
		for _, x := range ents {
			os.RemoveAll(filepath.Join(dl, x.Name()))
		}
		args := []string{"run", "download", run, "-D", dl, "-p", "shard-ubuntu-*", "-p", "shard-windows-*"}
		for _, k := range ghMac {
			args = append(args, "-p", "shard-macos-"+strconv.Itoa(k))
		}
		_, err := ghrun.OutputWithin(ctx, e.GH, wt, DownloadTimeout, args...)
		return err
	})
}

func copyFile(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(to)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// judgeMac sorts the jobs of v that did not succeed: red (a failure the local
// run cannot cover), covered (macOS jobs that ran no step or are still going,
// and test-shards) and whether any other job is still going.
func judgeMac(v ghrun.Run) (red, covered []string, pending bool) {
	for _, j := range v.Jobs {
		switch {
		case j.Conclusion == "success":
		case isMacJob(j.Name):
			if len(j.Steps) > 0 && j.Conclusion != "" {
				red = append(red, j.Name+"="+j.Conclusion+" (it ran on GitHub)")
			} else {
				covered = append(covered, j.Name)
			}
		case isShardsJob(j.Name):
			covered = append(covered, j.Name)
		case j.Conclusion == "":
			pending = true
		default:
			red = append(red, j.Name+"="+j.Conclusion)
		}
	}
	return red, covered, pending
}

// macShardsSaid names the shards that ran here, for the land's line.
func macShardsSaid(m *macRun) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.ranOrder) == 0 {
		return ""
	}
	var ks []string
	for _, k := range m.ranOrder {
		ks = append(ks, strconv.Itoa(k))
	}
	return " (shards " + strings.Join(ks, ", ") + " ran here, the rest on GitHub)"
}
