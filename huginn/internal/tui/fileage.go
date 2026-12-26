package tui

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/veridit/hug/huginn/internal/task"
)

// File ages (65kjn8). Attach notes carry no time and mtime is wrong after a
// clone or a sync, so a file's age comes from git on hug/tasks: added is
// when the commit that added it (the newest one, when it was detached and
// attached again; a rename keeps the time it had) and changed the newest
// commit that added or edited it. One git log over the files of every task
// is read per branch head, never on the UI thread: a reload draws with the
// ages already known (as closeLog does, adqdfe) and readAges asks git
// after it.

// fileAge is when a task file was added to hug/tasks and when it last
// changed, as unix seconds.
type fileAge struct{ added, changed int64 }

// ageLog knows file ages by path below the store root ("p/abc123/a.txt").
type ageLog struct {
	mu    sync.Mutex
	head  string
	at    map[string]fileAge
	known atomic.Pointer[map[string]fileAge] // at, readable while git runs
}

// latest is the ages as of the last read, without starting git.
func (a *ageLog) latest() map[string]fileAge {
	if a == nil {
		return nil
	}
	if at := a.known.Load(); at != nil {
		return *at
	}
	return nil
}

// times reads the ages at the current head; the log is read again only
// when the head moved, and then only the commits since the old head when it
// is still an ancestor (109bj2: the whole history took 5 to 10 s on a board
// with 36,000 commits). A history rewritten reads in full.
func (a *ageLog) times(root string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	out, err := git(root, "rev-parse", "-q", "--verify", "HEAD")
	head := strings.TrimSpace(out)
	if err != nil || head == "" || head == a.head {
		return
	}
	next := map[string]fileAge(nil)
	if a.head != "" && a.at != nil {
		if _, err := git(root, "merge-base", "--is-ancestor", a.head, head); err == nil {
			if since := readFileAgesSince(root, a.head+".."+head, a.at); since != nil {
				next = since
			}
		}
	}
	if next == nil {
		next = readFileAges(root)
	}
	a.head, a.at = head, next
	a.known.Store(&a.at)
}

// agesMsg says file ages were read after a reload drew the board.
type agesMsg struct{}

// readAges reads the file ages at the current head, after a reload.
func (m model) readAges() tea.Cmd {
	if m.ages == nil || m.store == nil || !inGitCheckout(m.store.Root) {
		return nil
	}
	ages, root, commits := m.ages, m.store.Root, m.commits
	return func() tea.Msg {
		commits.waitAll()
		ages.times(root)
		return agesMsg{}
	}
}

// inGitCheckout says whether dir is in a Git checkout (a .git folder or file
// in it or above it): a few stats, so it is safe on the UI thread. Without
// one there is no history to ask and no command is made.
func inGitCheckout(dir string) bool {
	for d := filepath.Clean(dir); ; {
		if _, err := os.Stat(filepath.Join(d, ".git")); err == nil {
			return true
		}
		up := filepath.Dir(d)
		if up == d {
			return false
		}
		d = up
	}
}

// readFileAges reads the age of every file below a task folder
// (<group>/<id>/<name>, three parts or more) from git's history of root.
// Commits come newest first; a rename carries what is found further back
// over to the new name.
func readFileAges(root string) map[string]fileAge {
	return readFileAgesSince(root, "", nil)
}

// readFileAgesSince is the ages after the commits of rng (a revision range
// "old..new", or "" for the whole history) were read on top of old, the ages
// at the start of rng: a name in rng takes its times from rng, what rng does
// not say comes from old, and a rename in rng carries old's times to the new
// name. nil when git cannot say.
func readFileAgesSince(root, rng string, old map[string]fileAge) map[string]fileAge {
	args := []string{"log", "--no-color", "--relative", "-M", "--name-status", "--diff-filter=AMR", "--format=\x01%ct"}
	if rng != "" {
		args = append(args, rng)
	}
	log, err := git(root, append(args, "--", ":(glob)*/*/**")...)
	if err != nil {
		return nil
	}
	out := map[string]fileAge{}
	alias := map[string]string{} // a name in older history -> the name it has now
	final := func(p string) string {
		if f, ok := alias[p]; ok {
			return f
		}
		return p
	}
	var ct int64
	for _, line := range strings.Split(log, "\n") {
		if strings.HasPrefix(line, "\x01") {
			ct, _ = strconv.ParseInt(strings.TrimSpace(line[1:]), 10, 64)
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) < 2 || f[0] == "" {
			continue
		}
		switch f[0][0] {
		case 'A', 'M':
			name := final(f[1])
			a := out[name]
			if f[0][0] == 'A' && a.added == 0 {
				a.added = ct
			}
			if a.changed == 0 {
				a.changed = ct
			}
			out[name] = a
		case 'R':
			if len(f) < 3 {
				continue
			}
			name := final(f[2])
			delete(alias, f[2])
			alias[f[1]] = name
		}
	}
	if rng == "" {
		return out
	}
	// The older history is old: a name that was renamed in rng hands its
	// times to the new name, and a name rng did not touch keeps them.
	merged := make(map[string]fileAge, len(old)+len(out))
	moved := map[string]fileAge{}
	for name, a := range old {
		if to, renamed := alias[name]; renamed {
			moved[to] = a
			continue
		}
		merged[name] = a
	}
	// A file renamed onto a name that was there is the renamed file's age,
	// whatever order the map is read in.
	for to, a := range moved {
		merged[to] = a
	}
	for name, n := range out {
		// rng's times are newer, so they win, but what rng did not set
		// (added, when it only changed the file) stays from before.
		merged[name] = mergeAge(n, merged[name])
	}
	return merged
}

// mergeAge is a newer reading over an older one: its non-zero times win.
func mergeAge(newer, older fileAge) fileAge {
	if newer.added == 0 {
		newer.added = older.added
	}
	if newer.changed == 0 {
		newer.changed = older.changed
	}
	return newer
}

// fileAgeOf is the age of t's file name, when git has it.
func (m model) fileAgeOf(t task.Task, name string) (fileAge, bool) {
	a, ok := m.ages.latest()[task.FolderOf(t)+"/"+name]
	return a, ok
}
