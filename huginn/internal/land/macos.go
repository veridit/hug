package land

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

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

// macRun is the local macOS test run: a process in the land worktree.
type macRun struct {
	// dir gets its ran-macos-K.txt and all-macos.txt, then the other OSs'.
	dir     string
	log     string
	command string
	done    chan struct{}
	err     error
	cancel  context.CancelFunc
}

// stop ends the run if it still goes and removes its files.
func (m *macRun) stop() {
	m.cancel()
	<-m.done
	_ = os.RemoveAll(m.dir)
}

// startMac starts the macOS shards' command in wt, niced.
func (e Env) startMac(ctx context.Context, wt, sha string) *macRun {
	cctx, cancel := context.WithCancel(ctx)
	dir, err := os.MkdirTemp("", "hug-land-macos-")
	m := &macRun{dir: dir, command: e.macCommand(), done: make(chan struct{}), cancel: cancel}
	if err != nil {
		m.err = fmt.Errorf("could not make a directory for the macOS run: %v", err)
		close(m.done)
		return m
	}
	m.log = filepath.Join(dir, "macos.log")
	go func() {
		defer close(m.done)
		m.err = e.runNiced(cctx, wt, m.command, dir, m.log)
	}()
	return m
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

// runNiced runs 'command DIR' with sh in wt at the lowest priority, the
// output in log; an error carries the first failing line.
func (e Env) runNiced(ctx context.Context, wt, command, dir, log string) error {
	f, err := os.Create(log)
	if err != nil {
		return err
	}
	defer f.Close()
	cmd := exec.CommandContext(ctx, "nice", "-n", "19", "sh", "-c", command+` "$1"`, "sh", dir)
	cmd.Dir = wt
	cmd.Stdout, cmd.Stderr = f, f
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
func (e Env) macDecide(ctx context.Context, wt string, rs []Request, run string, v ghrun.Run, m *macRun) (*verdict, error) {
	all := ids(rs, " ")
	var red, covered []string
	pending := false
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
	if len(red) > 0 {
		return nil, fail(fmt.Sprintf("fix the defect on the branch of %s, push it, then hug land %s   (a red job is never rerun)", all, all),
			"CI run %s is red: %s; main unchanged", run, strings.Join(red, ", "))
	}
	select {
	case <-m.done:
		if m.err != nil {
			return nil, fail(fmt.Sprintf("fix the failure on the branch of %s, push it, then hug land %s   (the macOS log: %s)", all, all, m.log),
				"the macOS tests failed on this Mac (%s): %v; main unchanged", e.host(), m.err)
		}
	default:
	}
	if pending || len(covered) == 0 {
		return nil, nil
	}
	select {
	case <-m.done:
	case <-ctx.Done():
		return nil, fail("hug land "+all, "stopped: %v", ctx.Err())
	}
	if m.err != nil {
		return nil, fail(fmt.Sprintf("fix the failure on the branch of %s, push it, then hug land %s   (the macOS log: %s)", all, all, m.log),
			"the macOS tests failed on this Mac (%s): %v; main unchanged", e.host(), m.err)
	}
	e.say("macOS tests green on this Mac (%s); GitHub's %s did not run: checking test-shards here", e.host(), strings.Join(covered, ", "))
	if err := e.localShards(ctx, wt, rs, run, m); err != nil {
		return nil, err
	}
	ok := 0
	for _, j := range v.Jobs {
		if j.Conclusion == "success" {
			ok++
		}
	}
	return &verdict{Run: run, Jobs: ok, Local: "on " + e.host() + " (macOS shards, and test-shards' checks over every OS's artifacts)"}, nil
}

// localShards is test-shards, here: the ubuntu and windows ran-/all- files of
// the GitHub run are downloaded next to the macOS ones, and the command runs
// over all three. A missing artifact or a unit no shard ran stops the land.
func (e Env) localShards(ctx context.Context, wt string, rs []Request, run string, m *macRun) error {
	all := ids(rs, " ")
	dl, err := os.MkdirTemp("", "hug-land-artifacts-")
	if err != nil {
		return fail("hug land "+all, "%v", err)
	}
	defer os.RemoveAll(dl)
	if _, err := e.gh(ctx, wt, "gh run download "+run, "run", "download", run, "-D", dl, "-p", "shard-ubuntu-*", "-p", "shard-windows-*"); err != nil {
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
	if err := e.runNiced(ctx, wt, e.shardsCommand(), m.dir, filepath.Join(dl, "shards.log")); err != nil {
		return fail(fmt.Sprintf("fix it on the branch of %s, push it, then hug land %s", all, all),
			"test-shards' checks failed on this Mac (%s): %v; main unchanged", e.host(), err)
	}
	return nil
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
