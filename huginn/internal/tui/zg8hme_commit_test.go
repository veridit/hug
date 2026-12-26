package tui

import (
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/veridit/hug/huginn/internal/task"
)

// zg8hme (c): the file is the save; the commit runs off the UI thread, with
// the board's turn held from the write to the end of the commit.

// commitRig is a board whose turn is a mutex and whose commit waits on gate.
// Serial tests: stageBoard writes package variables.
type commitRig struct {
	m        model
	gate     chan struct{}
	turn     sync.Mutex
	held     atomic.Int32 // 1 while a step or a commit holds the turn
	mu       sync.Mutex
	subjects []string
	heldAt   []bool // was the turn held when each commit ran
	ended    atomic.Int32
	err      error // what Commit returns
	boom     bool  // Commit panics
	opened   chan struct{}
	cmd      tea.Cmd // what the last request step returned
}

func newCommitRig(t *testing.T) *commitRig {
	t.Helper()
	r := &commitRig{gate: make(chan struct{}), opened: make(chan struct{}, 16)}
	m := stageBoard(t)
	m.opts.User = "jhf"
	m.width, m.height = 120, 30
	m.resize()
	m.setView("list")
	m.clamp()
	m.opts.Turn = func() func() {
		r.turn.Lock()
		r.held.Store(1)
		return func() { r.held.Store(0); r.turn.Unlock() }
	}
	m.opts.Commit = func(subject string) error {
		r.opened <- struct{}{}
		<-r.gate
		r.mu.Lock()
		r.subjects = append(r.subjects, subject)
		r.heldAt = append(r.heldAt, r.held.Load() == 1)
		r.mu.Unlock()
		r.ended.Add(1)
		if r.boom {
			panic("disk on fire")
		}
		return r.err
	}
	r.m = m
	t.Cleanup(r.open)
	return r
}

var openOnce sync.Map

func (r *commitRig) open() {
	if _, done := openOnce.LoadOrStore(r, true); !done {
		close(r.gate)
	}
}

func (r *commitRig) log() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.subjects...)
}

// request writes a request to id and says when the step ended; a step that
// waits on the commit never ends, and the test fails at once.
func (r *commitRig) request(t *testing.T, id, text string) (model, bool) {
	t.Helper()
	m := r.m
	for i := 0; i < 4 && m.detail; i++ {
		m = press0(m, "esc") // back to the rows from the last page
	}
	m = selectRow(t, m, id)
	m = press0(m, "r")
	for _, c := range text {
		m = press0(m, string(c))
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		m, r.cmd = key(m, "enter")
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatalf("the step of the request to %s did not end: it waits on the commit or the turn", id)
	}
	r.m = m
	return m, true
}

// R1: a failed write shows its error and starts no commit.
func TestFailedWriteStartsNoCommit(t *testing.T) {
	r := newCommitRig(t)
	m := r.m
	release := m.hold()
	m.finish(task.Result{Task: task.Task{ID: "ffffff"}, Changed: true}, errors.New("disk full\nfix: free some space"), "answer")
	release()
	if !strings.Contains(m.message, "disk full") {
		t.Fatalf("message %q, want the write's error", m.message)
	}
	r.open()
	m.waitCommits()
	if got := r.log(); len(got) != 0 || len(r.opened) != 0 {
		t.Fatalf("a failed write started a commit: %v (%d started)", got, len(r.opened))
	}
	if r.held.Load() != 0 {
		t.Fatal("the turn is still held after a failed write")
	}
}

// R2: the step returns while the commit still runs; the turn is held until
// the commit ends, then given back.
func TestCommitRunsOffTheStepAndHoldsTheTurn(t *testing.T) {
	r := newCommitRig(t)
	m, _ := r.request(t, "ffffff", "make it so")
	if !strings.Contains(m.message, "requested ffffff") {
		t.Fatalf("message %q, want the request shown at once", m.message)
	}
	<-r.opened // the commit began
	if r.ended.Load() != 0 {
		t.Fatal("the commit ended before it was let go: the step waited for it")
	}
	if r.held.Load() != 1 {
		t.Fatal("the step ended and the turn was given back while the commit runs")
	}
	r.open()
	m.waitCommits()
	if r.held.Load() != 0 {
		t.Fatal("the turn is held after the commit ended")
	}
	if got := r.log(); len(got) != 1 || got[0] != "hug task request ffffff" || !r.heldAt[0] {
		t.Fatalf("commits %v (turn held at the commit: %v), want one, under the turn", got, r.heldAt)
	}
}

// R2: a commit that panics gives the turn back and is shown as an error.
func TestPanickingCommitGivesTheTurnBack(t *testing.T) {
	r := newCommitRig(t)
	r.boom = true
	m, _ := r.request(t, "ffffff", "make it so")
	r.open()
	m.waitCommits()
	if r.held.Load() != 0 {
		t.Fatal("the turn is held after a commit that panicked")
	}
	next, _ := m.Update(commitDoneMsg{m.commits.last})
	m = next.(model)
	if !strings.Contains(m.message, "ffffff") || !strings.Contains(m.message, "disk on fire") || !strings.Contains(m.message, "fix:") {
		t.Fatalf("message %q, want the task, the panic and a fix line", m.message)
	}
}

// R3: three writes in a row: three commits, in order, each with its message,
// and each under the turn.
func TestThreeWritesCommitInOrderEachWithItsOwnMessage(t *testing.T) {
	r := newCommitRig(t)
	r.open() // commits run at once; the turn alone orders the writes
	for _, id := range []string{"ffffff", "eeeeee", "gggggg"} {
		r.request(t, id, "do "+id)
	}
	r.m.waitCommits()
	want := []string{"hug task request ffffff", "hug task request eeeeee", "hug task request gggggg"}
	got := r.log()
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("commits %v, want %v", got, want)
	}
	for i, h := range r.heldAt {
		if !h {
			t.Fatalf("commit %d ran without the turn", i)
		}
	}
}

// R3: a second write waits for the first one's commit; it does not run
// beside it.
func TestSecondWriteWaitsForTheFirstCommit(t *testing.T) {
	r := newCommitRig(t)
	// The board's turn does not lock here (the session's fallback): the
	// wait is the model's own.
	r.m.opts.Turn = func() func() { return func() {} }
	waiting := make(chan struct{}, 4)
	wait := func() { waiting <- struct{}{} }
	commitWaiting.Store(&wait)
	t.Cleanup(func() { commitWaiting.Store(nil) })
	r.request(t, "ffffff", "first")
	<-r.opened
	m := r.m
	for i := 0; i < 4 && m.detail; i++ {
		m = press0(m, "esc")
	}
	m = selectRow(t, m, "eeeeee")
	m = press0(m, "r")
	for _, c := range "second" {
		m = press0(m, string(c))
	}
	step := make(chan struct{})
	go func() { defer close(step); m, _ = key(m, "enter") }()
	// Its step waits for the first commit; it does not run beside it.
	select {
	case <-waiting:
	case <-step:
		t.Fatal("the second write was made while the first commit still runs")
	}
	r.open()
	<-step
	m.waitCommits()
	if got := r.log(); len(got) != 2 || got[0] != "hug task request ffffff" || got[1] != "hug task request eeeeee" {
		t.Fatalf("commits %v, want the first write's, then the second's", got)
	}
}

// R4: a failed commit is shown with the task's id and a fix line wherever the
// reader is, and stays through other messages; the file stays written.
func TestFailedCommitIsShownWhereverTheReaderIs(t *testing.T) {
	r := newCommitRig(t)
	r.err = errors.New("git commit: index.lock exists")
	m, _ := r.request(t, "ffffff", "make it so")
	m.setView("overview") // the reader looks elsewhere meanwhile
	r.open()
	m.waitCommits()
	next, _ := m.Update(commitDoneMsg{m.commits.last})
	m = next.(model)
	for _, want := range []string{"ffffff", "index.lock exists", "fix:"} {
		if !strings.Contains(m.message, want) {
			t.Fatalf("message %q lacks %q", m.message, want)
		}
	}
	for _, msg := range []any{agesMsg{}, closesMsg{}} {
		next, _ = m.Update(msg)
		m = next.(model)
	}
	if !strings.Contains(m.message, "commit of ffffff failed") {
		t.Fatalf("message %q went away on a message that is not a key", m.message)
	}
	d, err := m.store.Get("ffffff")
	if err != nil || len(d.Task.Requests) != 1 {
		t.Fatalf("the request is not in the file after a failed commit: %v %v", err, d.Task.Requests)
	}
}

// R5: quit, reload and the editor wait for a commit under way.
func TestQuitAndEditorWaitForTheCommit(t *testing.T) {
	r := newCommitRig(t)
	m, _ := r.request(t, "ffffff", "make it so")
	<-r.opened
	waiting := make(chan struct{}, 4)
	wait := func() { waiting <- struct{}{} }
	commitWaiting.Store(&wait)
	t.Cleanup(func() { commitWaiting.Store(nil) })
	returned := make(chan struct{})
	go func() { defer close(returned); m.waitCommits() }() // Run's quit and reload call this
	select {
	case <-waiting:
	case <-returned:
		t.Fatal("waitCommits returned while the commit runs")
	}
	r.open()
	<-returned
	if r.ended.Load() != 1 {
		t.Fatal("waitCommits returned before the commit ended")
	}
}

func TestEditorOpensAfterTheCommit(t *testing.T) {
	t.Setenv("EDITOR", "true")
	t.Setenv("VISUAL", "true")
	r := newCommitRig(t)
	m, _ := r.request(t, "ffffff", "make it so")
	<-r.opened
	tk, _ := m.selected()
	waiting := make(chan struct{}, 4)
	wait := func() { waiting <- struct{}{} }
	commitWaiting.Store(&wait)
	t.Cleanup(func() { commitWaiting.Store(nil) })
	opened := make(chan struct{})
	go func() { defer close(opened); m.runEditor(tk) }()
	select {
	case <-waiting:
	case <-opened:
		t.Fatal("the editor was opened while the commit runs")
	}
	r.open()
	<-opened
	if r.ended.Load() != 1 {
		t.Fatal("the editor opened before the commit ended")
	}
}

// R6: the delivery starts after the commit ended; it is never made when the
// commit failed.
func TestDeliveryStartsAfterTheCommitAndNotWhenItFailed(t *testing.T) {
	for _, fail := range []bool{false, true} {
		r := newCommitRig(t)
		if fail {
			r.err = errors.New("git commit failed")
		}
		var calls, endedAtCall atomic.Int32
		r.m.opts.Deliver = func(id, kind, by string) (string, error) {
			calls.Add(1)
			endedAtCall.Store(r.ended.Load())
			return "delivered to crab", nil
		}
		m, _ := r.request(t, "ffffff", "make it so")
		<-r.opened
		if calls.Load() != 0 {
			t.Fatalf("fail=%v: Deliver ran before the commit ended", fail)
		}
		r.open()
		m.waitCommits()
		m.waitDeliveries()
		switch {
		case fail && calls.Load() != 0:
			t.Fatalf("Deliver ran for a write git does not have")
		case !fail && (calls.Load() != 1 || endedAtCall.Load() != 1):
			t.Fatalf("Deliver ran %d times, with %d commits ended at the call; want once, after the commit", calls.Load(), endedAtCall.Load())
		}
	}
}

// R6: the close times are read at the head the commit made.
func TestCloseTimesAreReadAfterTheCommit(t *testing.T) {
	r := newCommitRig(t)
	var early atomic.Bool
	hook := func(root string, args ...string) (string, error) {
		if len(args) > 0 && args[0] == "rev-parse" && r.ended.Load() == 0 {
			early.Store(true)
		}
		return realGit(root, args...)
	}
	gitHook.Store(&hook)
	t.Cleanup(func() { gitHook.Store(nil) })
	r.m.closes = &closeLog{}
	m, _ := r.request(t, "ffffff", "make it so")
	<-r.opened
	if early.Load() {
		t.Fatal("the close times were read on the step, before the commit ended")
	}
	cmds := m.readCloses()
	waiting := make(chan struct{}, 4)
	wait := func() { waiting <- struct{}{} }
	commitWaiting.Store(&wait)
	t.Cleanup(func() { commitWaiting.Store(nil) })
	got := make(chan struct{})
	go func() { defer close(got); cmds() }()
	select {
	case <-waiting:
	case <-got:
		t.Fatal("readCloses returned before the commit ended")
	}
	msgs := messagesOf(r.cmd)
	r.open()
	<-got
	if early.Load() {
		t.Fatal("the close times were read before the commit ended")
	}
	// The write itself asks for them, after its commit.
	for done := false; !done; {
		select {
		case msg := <-msgs:
			_, done = msg.(closesMsg)
		case <-time.After(10 * time.Second):
			t.Fatal("the write asked for no close times after its commit")
		}
	}
}
