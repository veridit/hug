package tui

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"

	tea "github.com/charmbracelet/bubbletea"
)

// zg8hme: the file is the save, git is the history. A write that holds the
// board's turn (hold) is shown at once; its commit runs in a goroutine of its
// own, started in the same step, and gives the turn back when it ends. The
// next write, a quit, a reload and the editor wait for it; a delivery to an
// agent starts only after it, and not at all when it failed.

// commitJob is one commit running off the UI thread.
type commitJob struct {
	id, subject string
	done        chan struct{} // closed when the commit ended and the turn is back
	err         error         // the commit's error, read after done
	delivered   bool          // a delivery already waits on it
}

// commitDoneMsg says a commit ended; a failure is shown wherever the reader is.
type commitDoneMsg struct{ job *commitJob }

// heldTurn is the turn one step holds: release gives it back, unless finish
// handed it to a commit, which gives it back when it ends.
type heldTurn struct {
	release func()
	handed  bool
}

// committer is shared by every copy of the model, like the delivery queue.
type committer struct {
	mu      sync.Mutex
	running []*commitJob // started, not ended
	cur     *heldTurn    // the turn the step in progress holds (UI thread only)
	last    *commitJob   // the newest started (UI thread only)
	pending []*commitJob // started in this step: afterUpdate asks for their end
}

// commitWaiting, when set, is called each time a wait is about to block on a
// commit that is still running: a test learns that the step waits (it cannot
// tell a wait from a step that is slow).
var commitWaiting atomic.Pointer[func()]

// waitAll returns when every commit started has ended.
func (c *committer) waitAll() {
	if c == nil {
		return
	}
	for {
		c.mu.Lock()
		var j *commitJob
		if len(c.running) > 0 {
			j = c.running[0]
		}
		c.mu.Unlock()
		if j == nil {
			return
		}
		select {
		case <-j.done:
		default:
			if h := commitWaiting.Load(); h != nil {
				(*h)()
			}
			<-j.done
		}
	}
}

func (c *committer) inflight() bool {
	if c == nil {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.running) > 0
}

func (c *committer) forget(j *commitJob) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for i, r := range c.running {
		if r == j {
			c.running = append(c.running[:i:i], c.running[i+1:]...)
			return
		}
	}
}

// waitCommits waits for the commits of earlier writes (quit, reload, editor).
func (m model) waitCommits() { m.commits.waitAll() }

// commitNow commits in this step, after any commit off the thread: two
// commits never meet on git's index lock.
func (m *model) commitNow(subject string) error {
	m.commits.waitAll()
	return m.opts.Commit(subject)
}

// commitWrite commits what finish just wrote. Inside a hold the commit runs
// off the UI thread and hands the turn on; otherwise it runs here.
func (m *model) commitWrite(id, subject string) error {
	c := m.commits
	if c == nil || c.cur == nil || c.cur.handed {
		return m.commitNow(subject)
	}
	h, commit := c.cur, m.opts.Commit
	h.handed = true
	j := &commitJob{id: id, subject: subject, done: make(chan struct{})}
	c.mu.Lock()
	c.running = append(c.running, j)
	c.mu.Unlock()
	c.last = j
	c.pending = append(c.pending, j)
	go func() {
		defer func() {
			// Last: the turn is back before anything waits on the end.
			h.release()
			c.forget(j)
			close(j.done)
		}()
		defer func() {
			if p := recover(); p != nil {
				j.err = fmt.Errorf("commit panicked: %v", p)
			}
		}()
		j.err = commit(subject)
	}()
	return nil
}

// commitFor is the commit of the write to id that finish just started, once,
// for the delivery of that write to wait on.
func (m *model) commitFor(id string) *commitJob {
	c := m.commits
	if c == nil || c.last == nil || c.last.id != id || c.last.delivered {
		return nil
	}
	c.last.delivered = true
	return c.last
}

// startCommitWaits are the commands that bring each commit's end to Update.
func (m model) startCommitWaits() tea.Cmd {
	c := m.commits
	if c == nil || len(c.pending) == 0 {
		return nil
	}
	var cmds []tea.Cmd
	for _, j := range c.pending {
		cmds = append(cmds, func() tea.Msg { <-j.done; return commitDoneMsg{j} })
	}
	c.pending = nil
	return tea.Batch(cmds...)
}

// applyCommitDone shows a failed commit as an error with the task's id and a
// fix; the file stays, and the next commit takes it along.
func (m *model) applyCommitDone(msg commitDoneMsg) {
	if msg.job.err == nil {
		return
	}
	text := strings.TrimSpace(msg.job.err.Error())
	if !strings.Contains(text, "fix:") {
		text += "\nfix: the change to " + msg.job.id + " is saved in its file; the next hug task command that writes commits it"
	}
	m.message = "commit of " + msg.job.id + " failed: " + text
}
