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
// was rebuilt (or could not be rebuilt): the land's own problem.
type emptiedError struct {
	folder, log, what string
}

func (x *emptiedError) Error() string {
	return fmt.Sprintf("the land's own folder %s was emptied twice during the local checks (%s); the branch is not at fault", x.folder, x.what)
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

// guard runs run, a local check in the folder. A failure is judged by the
// folder: whole, it is returned as it is; damaged, the folder is rebuilt and
// run goes again, once.
func (fd *folder) guard(ctx context.Context, step string, run func() error) error {
	for attempt := 0; ; attempt++ {
		gen := fd.generation()
		err := run()
		if err == nil || ctx.Err() != nil {
			return err
		}
		lost, rebuildErr := fd.judge(ctx, gen)
		if rebuildErr != nil {
			return &emptiedError{folder: fd.wt, log: fd.log, what: fmt.Sprintf("%s failed (%s) and the folder could not be rebuilt: %v", step, oneLine(err.Error()), rebuildErr)}
		}
		if lost == "" {
			return err
		}
		if attempt > 0 {
			return &emptiedError{folder: fd.wt, log: fd.log, what: fmt.Sprintf("%s failed again (%s): the folder %s", step, oneLine(err.Error()), lost)}
		}
		fd.e.say("the land's own folder %s %s while the %s ran (%s); rebuilt it at %s, running the %s again (log: %s)", fd.wt, lost, step, oneLine(err.Error()), short(fd.sha), step, fd.log)
	}
}

func (fd *folder) generation() int {
	fd.mu.Lock()
	defer fd.mu.Unlock()
	return fd.gen
}

// judge says what the folder lost since the run that started at generation
// gen, "" when it is whole and untouched. A damaged folder is logged and
// rebuilt here, under the lock, so two failed checks rebuild it once.
func (fd *folder) judge(ctx context.Context, gen int) (string, error) {
	fd.mu.Lock()
	defer fd.mu.Unlock()
	lost := fd.inspect(ctx)
	if lost == "" {
		if fd.gen != gen {
			return fd.lastLost, nil // another check rebuilt it under this run
		}
		return "", nil
	}
	fd.snapshot(ctx, lost)
	if err := fd.rebuild(ctx); err != nil {
		return "", err
	}
	fd.gen++
	fd.lastLost = lost
	return lost, nil
}

// inspect compares the folder with the land commit: "" when whole, else
// 'lost N tracked files (a, b, c and M more)' or what else is wrong.
func (fd *folder) inspect(ctx context.Context) string {
	ctx = context.WithoutCancel(ctx)
	gone := false
	if st, err := os.Stat(fd.wt); err != nil || !st.IsDir() {
		gone = true
	}
	var bad []string
	headNote := ""
	if !gone {
		if _, err := os.Lstat(filepath.Join(fd.wt, ".git")); err != nil {
			headNote = "has no .git"
		} else if head, err := fd.e.git(ctx, fd.wt, "rev-parse", "HEAD"); err != nil {
			headNote = "has no readable HEAD"
		} else if head != fd.sha {
			headNote = "is at " + short(head) + ", not " + short(fd.sha)
		}
	}
	if tree, err := fd.e.git(ctx, fd.common, "ls-tree", "-r", "--name-only", fd.sha); err == nil {
		for _, p := range strings.Split(tree, "\n") {
			if p == "" {
				continue
			}
			if _, err := os.Lstat(filepath.Join(fd.wt, p)); err != nil {
				bad = append(bad, p)
			}
		}
	}
	if !gone && headNote == "" {
		out, _ := fd.e.git(ctx, fd.wt, "status", "--porcelain", "--untracked-files=no")
		seen := map[string]bool{}
		for _, p := range bad {
			seen[p] = true
		}
		for _, l := range strings.Split(out, "\n") {
			if len(l) > 3 && !seen[l[3:]] {
				bad = append(bad, l[3:])
			}
		}
	}
	sort.Strings(bad)
	switch {
	case len(bad) > 0:
		names := bad
		more := ""
		if len(names) > maxNamed {
			names, more = names[:maxNamed], fmt.Sprintf(" and %d more", len(bad)-maxNamed)
		}
		s := "s"
		if len(bad) == 1 {
			s = ""
		}
		return fmt.Sprintf("lost %d tracked file%s (%s%s)", len(bad), s, strings.Join(names, ", "), more)
	case gone:
		return "is gone"
	case headNote != "":
		return headNote
	}
	return ""
}

// snapshot logs what a later reader needs to find who emptied the folder:
// the times of the folder and of its parent, and the processes whose working
// folder is in the parent. Best effort.
func (fd *folder) snapshot(ctx context.Context, lost string) {
	ctx = context.WithoutCancel(ctx)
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
