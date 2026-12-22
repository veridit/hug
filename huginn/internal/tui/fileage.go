package tui

import (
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
// when the head moved.
func (a *ageLog) times(root string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	out, err := git(root, "rev-parse", "-q", "--verify", "HEAD")
	head := strings.TrimSpace(out)
	if err != nil || head == "" || head == a.head {
		return
	}
	a.head, a.at = head, readFileAges(root)
	a.known.Store(&a.at)
}

// agesMsg says file ages were read after a reload drew the board.
type agesMsg struct{}

// readAges reads the file ages at the current head, after a reload.
func (m model) readAges() tea.Cmd {
	if m.ages == nil || m.store == nil {
		return nil
	}
	ages, root := m.ages, m.store.Root
	return func() tea.Msg {
		ages.times(root)
		return agesMsg{}
	}
}

// readFileAges reads the age of every file below a task folder
// (<group>/<id>/<name>, three parts or more) from git's history of root.
// Commits come newest first; a rename carries what is found further back
// over to the new name, and a deletion ends the history of that name.
func readFileAges(root string) map[string]fileAge {
	log, err := git(root, "log", "--no-color", "--relative", "-M", "--name-status", "--diff-filter=AMRD", "--format=\x01%ct", "--", ":(glob)*/*/**")
	if err != nil {
		return nil
	}
	out := map[string]fileAge{}
	alias := map[string]string{} // a name in older history -> the name it has now; "" for a deleted one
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
			if name == "" {
				continue
			}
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
		case 'D':
			alias[f[1]] = ""
		}
	}
	for name, a := range out {
		if a.added == 0 {
			delete(out, name) // only edits are known: not an attach time
		}
	}
	return out
}

// fileAgeOf is the age of t's file name, when git has it.
func (m model) fileAgeOf(t task.Task, name string) (fileAge, bool) {
	a, ok := m.ages.latest()[task.FolderOf(t)+"/"+name]
	return a, ok && a.added > 0
}
