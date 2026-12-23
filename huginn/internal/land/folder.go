package land

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// nc3z5e: the local checks run in the land's own replay folder. When one
// fails, the folder is compared with the land commit before the failure is
// judged: HEAD other than the commit, a tracked file missing or changed, or
// no folder is the land's own problem, never the branch's. The land rebuilds
// the folder at the same commit and runs that step again, once; a second
// time it stops with a fix: that is hug land again. A failure with the
// folder whole is judged as before and never run again. Untracked files are
// ignored: tests write them.

// maxNamed is how many lost files a message names before it gives a count.
const maxNamed = 5

// emptiedError is the stop of a land whose folder was emptied again after it
// was rebuilt (twice), or lost files and could not be rebuilt: the land's own
// problem, not the branch's.
type emptiedError struct {
	folder, log, what string
	twice             bool
}

func (x *emptiedError) Error() string {
	if x.twice {
		return fmt.Sprintf("the land's own folder %s was emptied twice during the local checks (%s); the branch is not at fault", x.folder, x.what)
	}
	return fmt.Sprintf("the land's own folder %s lost files and could not be rebuilt (%s); the branch is not at fault", x.folder, x.what)
}

// folder is the replay folder wt of the land commit sha, shared by the local
// checks that run in it.
type folder struct {
	e               Env
	wt, common, sha string
	log             string // what the land logs about the folder when it finds it damaged
	mu              sync.Mutex
	gen             int    // rebuilds so far
	lastLost        string // what the last rebuild was for
}

func (e Env) newFolder(wt, sha string) *folder {
	return &folder{e: e, wt: wt, common: filepath.Dir(filepath.Dir(wt)), sha: sha,
		log: filepath.Join(filepath.Dir(wt), "folder-"+short(sha)+".log")}
}

// damage is what a folder lacks of the land commit.
type damage struct {
	missing, changed []string // tracked files absent, tracked files that differ
	gone             bool     // no folder
	head             string   // what is wrong with its HEAD, "" when right
}

// emptied: files missing, the folder gone or HEAD elsewhere. Changed files
// alone are not: a step may rewrite a tracked file itself.
func (d damage) emptied() bool { return d.gone || d.head != "" || len(d.missing) > 0 }

func named(names []string) string {
	more := ""
	if len(names) > maxNamed {
		names, more = names[:maxNamed], fmt.Sprintf(" and %d more", len(names)-maxNamed)
	}
	return strings.Join(names, ", ") + more
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

func (d damage) String() string {
	var parts []string
	switch {
	case len(d.missing) > 0:
		parts = append(parts, fmt.Sprintf("lost %d tracked %s (%s)", len(d.missing), plural(len(d.missing), "file", "files"), named(d.missing)))
	case d.gone:
		parts = append(parts, "is gone")
	case d.head != "":
		parts = append(parts, d.head)
	}
	if n := len(d.changed); n > 0 {
		if len(parts) > 0 {
			parts = append(parts, fmt.Sprintf("%d changed (%s)", n, named(d.changed)))
		} else {
			parts = append(parts, fmt.Sprintf("has %d changed tracked %s (%s)", n, plural(n, "file", "files"), named(d.changed)))
		}
	}
	return strings.Join(parts, "; ")
}

// guard runs run, a local check in the folder (see guardLogged).
func (fd *folder) guard(ctx context.Context, step string, run func() error) error {
	return fd.guardLogged(ctx, step, "", run)
}

// guardLogged runs run, a local check in the folder whose output goes to log.
// The folder is compared with the land commit at the end of the run, green or
// red: a green run over a folder that lost files is no evidence (go test ./...
// passes over packages that are gone). Whole, the result stands. Emptied (or
// rebuilt under the run), the folder is rebuilt and run goes again, once; a
// second time the land stops with an emptiedError. Only changed files: a red
// run is rebuilt and run once more, and failing again it is an ordinary
// failure naming the files the step changes.
func (fd *folder) guardLogged(ctx context.Context, step, log string, run func() error) error {
	for attempt := 0; ; attempt++ {
		gen := fd.generation()
		err := run()
		if ctx.Err() != nil {
			return err
		}
		d, under, rebuildErr := fd.judge(ctx, gen, err != nil, attempt == 0)
		if rebuildErr != nil {
			what := step + " passed"
			if err != nil {
				what = step + " failed (" + oneLine(err.Error()) + ")"
			}
			return &emptiedError{folder: fd.wt, log: fd.log, what: what + "; rebuild: " + oneLine(rebuildErr.Error())}
		}
		bad := d.emptied() || under
		if err == nil && !bad {
			return nil
		}
		if err != nil && !bad && len(d.changed) == 0 {
			return err
		}
		desc := d.String()
		if desc == "" {
			desc = fd.lastLost
		}
		if attempt > 0 {
			if bad {
				what := step + " passed again"
				if err != nil {
					what = step + " failed again (" + oneLine(err.Error()) + ")"
				}
				return &emptiedError{folder: fd.wt, log: fd.log, what: what + ": the folder " + desc, twice: true}
			}
			return fmt.Errorf("%w; the step changes tracked files: %s", err, named(d.changed))
		}
		first := ""
		if log != "" {
			first = log + ".first"
			if os.Rename(log, first) != nil {
				first = ""
			}
		}
		fd.appendLog("%s: first run's log: %s\n", fd.e.now().Format("15:04:05.000"), first)
		how := "passed, which is no evidence over such a folder"
		if err != nil {
			how = "failed (" + oneLine(err.Error()) + ")"
		}
		fd.e.say("the land's own folder %s %s when the %s %s; rebuilt it at %s, running the %s again (log: %s)", fd.wt, desc, step, how, short(fd.sha), step, fd.log)
	}
}

func (fd *folder) generation() int {
	fd.mu.Lock()
	defer fd.mu.Unlock()
	return fd.gen
}

// judge compares the folder with the land commit after a run that started at
// generation gen. under: another check rebuilt the folder while this one ran.
// A folder that is emptied, or changed when failed and mayRebuild, is logged
// and rebuilt here, under the lock, so two failed checks rebuild it once.
func (fd *folder) judge(ctx context.Context, gen int, failed, mayRebuild bool) (d damage, under bool, err error) {
	fd.mu.Lock()
	defer fd.mu.Unlock()
	d = fd.inspectDamage(ctx)
	under = fd.gen != gen
	if mayRebuild && (d.emptied() || (failed && len(d.changed) > 0)) {
		fd.snapshot(ctx, d.String())
		if err := fd.rebuild(ctx); err != nil {
			return d, under, err
		}
		fd.gen++
		fd.lastLost = d.String()
	}
	return d, under, nil
}

func (fd *folder) appendLog(format string, a ...any) {
	f, err := os.OpenFile(fd.log, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, format, a...)
}

// inspect describes what the folder lacks of the land commit, "" when whole.
func (fd *folder) inspect(ctx context.Context) string { return fd.inspectDamage(ctx).String() }

// inspectDamage compares the folder with the land commit: HEAD, the tracked
// files of the commit that are absent, and those that differ (git diff
// --name-only -z HEAD: no status letters, no quoting). Untracked files are
// ignored: tests write them.
func (fd *folder) inspectDamage(ctx context.Context) damage {
	ctx = context.WithoutCancel(ctx)
	var d damage
	if st, err := os.Stat(fd.wt); err != nil || !st.IsDir() {
		d.gone = true
	}
	if !d.gone {
		if _, err := os.Lstat(filepath.Join(fd.wt, ".git")); err != nil {
			d.head = "has no .git"
		} else if head, err := fd.e.git(ctx, fd.wt, "rev-parse", "HEAD"); err != nil {
			d.head = "has no readable HEAD"
		} else if head != fd.sha {
			d.head = "is at " + short(head) + ", not " + short(fd.sha)
		}
	}
	gone := map[string]bool{}
	if tree, err := fd.e.git(ctx, fd.common, "ls-tree", "-r", "--name-only", "-z", fd.sha); err == nil {
		for _, p := range strings.Split(tree, "\x00") {
			if p == "" {
				continue
			}
			if _, err := os.Lstat(filepath.Join(fd.wt, p)); err != nil {
				d.missing = append(d.missing, p)
				gone[p] = true
			}
		}
	}
	if !d.gone && d.head == "" {
		out, _ := fd.e.git(ctx, fd.wt, "diff", "--name-only", "-z", "HEAD")
		for _, p := range strings.Split(out, "\x00") {
			if p != "" && !gone[p] {
				d.changed = append(d.changed, p)
			}
		}
	}
	sort.Strings(d.missing)
	sort.Strings(d.changed)
	return d
}

// snapshot logs what a later reader needs to find who emptied the folder:
// the times of the folder and of its parent, and the processes whose working
// folder is in the parent. Best effort.
func (fd *folder) snapshot(ctx context.Context, lost string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	f, err := os.OpenFile(fd.log, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	parent := filepath.Dir(fd.wt)
	fmt.Fprintf(f, "=== %s: %s %s\n", fd.e.now().Format("2006-01-02 15:04:05.000"), fd.wt, lost)
	for _, d := range []string{fd.wt, parent} {
		fmt.Fprintf(f, "--- ls -la %s\n", d)
		out, err := exec.CommandContext(ctx, "ls", "-la", d).CombinedOutput()
		f.Write(out)
		if err != nil {
			fmt.Fprintf(f, "(%v)\n", err)
		}
	}
	fmt.Fprintf(f, "--- processes with a working folder under %s (lsof -d cwd)\n", parent)
	out, err := exec.CommandContext(ctx, "lsof", "-d", "cwd", "-Fpcn").Output()
	if err != nil && len(out) == 0 {
		fmt.Fprintf(f, "(lsof: %v)\n", err)
		return
	}
	pid, cmd := "", ""
	for _, l := range strings.Split(string(out), "\n") {
		if l == "" {
			continue
		}
		switch l[0] {
		case 'p':
			pid = l[1:]
		case 'c':
			cmd = l[1:]
		case 'n':
			if strings.HasPrefix(l[1:], parent) {
				fmt.Fprintf(f, "pid %s %s cwd %s\n", pid, cmd, l[1:])
			}
		}
	}
}

// rebuild makes the folder again at the land commit.
func (fd *folder) rebuild(ctx context.Context) error {
	ctx = context.WithoutCancel(ctx)
	fd.e.removeWorktree(ctx, fd.common, fd.wt)
	if _, err := fd.e.git(ctx, fd.common, "worktree", "add", "--quiet", "--detach", fd.wt, fd.sha); err != nil {
		return err
	}
	return nil
}

// emptied reports whether err is the stop of an emptied folder.
func emptied(err error) *emptiedError {
	var x *emptiedError
	if errors.As(err, &x) {
		return x
	}
	return nil
}
