package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/veridit/hug/huginn/internal/task"
)

// 109bj2: nothing that grows with the board's history runs on the UI thread.
// A write refreshes the board; the file ages (a git log over the whole
// history) are read after it, off the UI thread.

// blockAgeLog makes the git log that reads file ages wait for the returned
// release; every other git call goes through. entered says the age log was
// asked for (and is waiting).
func blockAgeLog(t *testing.T) (entered <-chan struct{}, release func()) {
	t.Helper()
	gate, in := make(chan struct{}), make(chan struct{}, 8)
	hook := func(root string, args ...string) (string, error) {
		if slices.Contains(args, "--name-status") {
			in <- struct{}{}
			<-gate
		}
		return realGit(root, args...)
	}
	gitHook.Store(&hook)
	done := false
	release = func() {
		if !done {
			done = true
			close(gate)
		}
	}
	t.Cleanup(func() { release(); gitHook.Store(nil) })
	return in, release
}

// upThread runs step on the model and says when it ended; if the age log is
// asked for before that, the UI thread waits on git: it fails at once, not
// when the test times out.
func upThread(t *testing.T, entered <-chan struct{}, what string, step func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { defer close(done); step() }()
	select {
	case <-done:
	case <-entered:
		t.Fatalf("%s: the UI thread waits on a blocked read of git (the file ages or a delivery)", what)
	}
}

// Check 1: with an age read that blocks, a request, a tick and an answer each
// draw their result and take the next key.
func TestOwnWritesDoNotWaitOnTheAgeLog(t *testing.T) {
	m, ids, commit := closeBoard(t)
	m.opts.User = "jhf"
	m.width, m.height = 120, 30
	m.resize()
	m.setView("list")
	m.clamp()
	// The head moves, so the ages are due at the first write.
	commit(time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC), "another agent wrote")
	if _, e := m.store.Design(ids["Oscar"], "which way?", "nautilus", "jhf"); e != nil {
		t.Fatal(e)
	}
	commit(time.Date(2026, 11, 3, 1, 0, 0, 0, time.UTC), "a design question")
	m.refresh("")
	// Every write of the TUI commits, so the head moves at each one.
	n := 0
	m.opts.Commit = func(msg string) error {
		n++
		commit(time.Date(2026, 11, 4, 0, n, 0, 0, time.UTC), msg)
		return nil
	}
	entered, release := blockAgeLog(t)
	m = selectRow(t, m, ids["Oscar"])
	var after tea.Cmd
	upThread(t, entered, "request", func() {
		m = press(m, "r")
		for _, r := range "make it so" {
			m = press(m, string(r))
		}
		m, after = key(m, "enter")
	})
	if !strings.Contains(m.message, "requested "+ids["Oscar"]) {
		t.Fatalf("request: message %q", m.message)
	}
	upThread(t, entered, "the next key after a request", func() { m = press(m, "j", "k") })
	upThread(t, entered, "answer", func() {
		m = press(m, "a")
		for _, r := range "this way" {
			m = press(m, string(r))
		}
		m = press(m, "enter")
	})
	if !strings.Contains(m.message, ids["Oscar"]) || n < 2 {
		t.Fatalf("answer: message %q after %d commits; want it to name the task, the request and the answer committed", m.message, n)
	}
	upThread(t, entered, "tick", func() {
		m = press(m, "enter")
		for i := 0; i < 8 && m.detailPane != focusAcceptance; i++ {
			m = press(m, "l")
		}
		m = press(m, " ", "enter")
	})
	if text := ansi.Strip(m.detailText(mustSelected(t, m))); !strings.Contains(text, "☑ 1. C") {
		t.Fatalf("tick: the check is not shown ticked:\n%s", text)
	}
	upThread(t, entered, "the next key after the tick", func() { m = press(m, "j") })
	// The ages are asked for after the write, as a command: they arrive when
	// git answers.
	msgs := messagesOf(after)
	release()
	for got := false; !got; {
		select {
		case msg := <-msgs:
			_, got = msg.(agesMsg)
		case <-time.After(10 * time.Second):
			t.Fatal("the write asked for no file ages after it")
		}
	}
}

// Check 3: after new commits only those are read for the ages, and what
// comes out is what a full read gives: for a change, a rename (which keeps the
// time it had), a file deleted and added again, and a rewritten history.
func TestAgesOfNewCommitsAreReadOnlyFromThem(t *testing.T) {
	root := t.TempDir()
	at := func(h int) time.Time { return time.Date(2026, 12, 1, h, 0, 0, 0, time.UTC) }
	put := func(name, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	commit := func(h int, msg string) {
		t.Helper()
		gitAt(t, root, at(h), "add", "-A")
		gitAt(t, root, at(h), "commit", "-q", "-m", msg)
	}
	gitAt(t, root, at(0), "init", "-q", "-b", "hug/tasks")
	put("p/t1/a.txt", "a one")
	commit(1, "a")
	put("p/t1/b.txt", "b one which is long enough to be a rename later")
	commit(2, "b")
	put("p/t1/d.txt", "d one")
	commit(3, "d")

	var reads [][]string
	hook := func(r string, args ...string) (string, error) {
		if slices.Contains(args, "--name-status") {
			reads = append(reads, args)
		}
		return realGit(r, args...)
	}
	gitHook.Store(&hook)
	t.Cleanup(func() { gitHook.Store(nil) })
	log := &ageLog{}
	check := func(what string, wantReads int, ranged bool) {
		t.Helper()
		reads = nil
		log.times(root)
		got := log.latest()
		if len(reads) != wantReads {
			t.Fatalf("%s: %d age logs read, want %d: %v", what, len(reads), wantReads, reads)
		}
		if wantReads == 1 && slices.ContainsFunc(reads[0], func(a string) bool { return strings.Contains(a, "..") }) != ranged {
			t.Fatalf("%s: ranged=%v wanted; the log read was %v", what, !ranged, reads[0])
		}
		gitHook.Store(nil)
		want := readFileAges(root)
		gitHook.Store(&hook)
		if !maps.Equal(got, want) {
			t.Fatalf("%s: ages\n got %v\nwant %v (a full read)", what, got, want)
		}
	}
	check("first read", 1, false)
	check("nothing new", 0, false)
	put("p/t1/a.txt", "a two")
	commit(4, "a changed")
	check("one change", 1, true)
	if err := os.Rename(filepath.Join(root, "p/t1/b.txt"), filepath.Join(root, "p/t1/c.txt")); err != nil {
		t.Fatal(err)
	}
	commit(5, "b renamed")
	check("a rename", 1, true)
	gitAt(t, root, at(6), "rm", "-q", "p/t1/d.txt")
	commit(6, "d deleted")
	put("p/t1/d.txt", "d two")
	commit(7, "d added again")
	put("p/t1/e.txt", "e")
	put("p/t1/c.txt", "c changed after its rename but not renamed in this range")
	commit(8, "e added, c changed")
	check("deleted and added again, c changed", 1, true)
	if a := log.latest()["p/t1/c.txt"]; a.added != at(2).Unix() || a.changed != at(8).Unix() {
		t.Fatalf("c kept its added time through the rename: %+v, want added %d changed %d", a, at(2).Unix(), at(8).Unix())
	}
	// History rewritten: the old head is not an ancestor, so a full read.
	gitAt(t, root, at(9), "reset", "-q", "--hard", "HEAD~2")
	put("p/t1/f.txt", "f")
	commit(10, "f on the rewritten history")
	check("rewritten history", 1, false)
}

// A file renamed onto a name that was there (and deleted) has the renamed file's age,
// every time (the merge reads a map).
func TestRenameOntoAnExistingNameKeepsTheRenamedFilesAge(t *testing.T) {
	for i := 0; i < 20; i++ {
		root := t.TempDir()
		at := func(h int) time.Time { return time.Date(2026, 12, 1, h, 0, 0, 0, time.UTC) }
		put := func(name, text string) {
			if err := os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		gitAt(t, root, at(0), "init", "-q", "-b", "hug/tasks")
		put("p/t1/old.txt", "the file that is there, with a text of its own, long enough")
		put("p/t1/new.txt", "the file that is renamed onto it, with another text altogether")
		for i, n := range []string{"p/t1/old.txt", "p/t1/new.txt"} {
			gitAt(t, root, at(3+4*i), "add", n)
			gitAt(t, root, at(3+4*i), "commit", "-q", "-m", n)
		}
		log := &ageLog{}
		log.times(root)
		gitAt(t, root, at(19), "rm", "-q", "p/t1/old.txt")
		gitAt(t, root, at(19), "commit", "-q", "-m", "the name is free")
		gitAt(t, root, at(20), "mv", "p/t1/new.txt", "p/t1/old.txt")
		gitAt(t, root, at(20), "commit", "-q", "-m", "rename onto the name")
		log.times(root)
		want := readFileAges(root)
		if got := log.latest(); !maps.Equal(got, want) {
			t.Fatalf("run %d: ages\n got %v\nwant %v (a full read)", i, got, want)
		}
	}
}

// Check 2: a delivery asks git about every session folder; it runs off the UI
// thread. The write is shown at once and takes the next key; the receipt is
// shown when the delivery ends, on the task it was for, also when the reader
// moved on, and Run waits for a delivery begun before the quit.
func TestDeliveryDoesNotWaitOnTheUIThread(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := stageBoard(t)
	m.opts.User = "jhf"
	m.width, m.height = 120, 30
	m.resize()
	m.setView("list")
	m.clamp()
	gate, entered, onUI := make(chan struct{}), make(chan struct{}, 4), make(chan struct{}, 4)
	var once sync.Once
	release := func() { once.Do(func() { close(gate) }) }
	t.Cleanup(release)
	m.opts.Deliver = func(id, kind, by string) (string, error) {
		// Called from the step itself (deliver is on the stack) is the UI
		// thread; from its own goroutine it is not.
		if buf := make([]byte, 1<<16); strings.Contains(string(buf[:runtime.Stack(buf, false)]), "(*model).deliver(") {
			onUI <- struct{}{}
		}
		entered <- struct{}{}
		<-gate
		if _, err := m.store.Delivered(id, task.Item{Kind: kind, N: 1}, "crab", "session_crab_1_ab", ""); err != nil {
			return "", err
		}
		return "pending, delivered to crab (session_crab_1_ab)", nil
	}
	m = selectRow(t, m, "ffffff")
	var cmd tea.Cmd
	upThread(t, onUI, "request", func() {
		m = press0(m, "r")
		for _, r := range "make it per board" {
			m = press0(m, string(r))
		}
		m, cmd = key(m, "enter")
	})
	if !strings.Contains(m.message, "requested ffffff") || strings.Contains(m.message, "pending") {
		t.Fatalf("message %q: want the write shown at once, with no receipt yet", m.message)
	}
	started := m.deliveries.started
	_ = cmd
	if len(started) != 1 {
		t.Fatalf("%d deliveries started by the request, want 1", len(started))
	}
	// The delivery runs as a command; the reader moves to another task and
	// the program is quitting meanwhile.
	msgs := messagesOf(started[0])
	<-entered
	moved := ""
	upThread(t, onUI, "the next key", func() {
		m = press0(m, "esc")
		for _, i := range m.indices() {
			if m.visible[i].ID != "ffffff" {
				m.cursor, moved = i, m.visible[i].ID
				break
			}
		}
	})
	if moved == "" || mustSelected(t, m).ID != moved {
		t.Fatalf("the reader did not move off the task: %q", moved)
	}
	quit := make(chan struct{})
	go func() { m.waitDeliveries(); close(quit) }()
	select {
	case <-quit:
		t.Fatal("Run would return while a delivery is still running: its receipt would be lost")
	default:
	}
	release()
	var msg tea.Msg
	for ok := false; !ok; {
		msg = <-msgs
		_, ok = msg.(deliveredMsg)
	}
	<-quit
	next, _ := m.Update(msg)
	m = next.(model)
	if got := mustSelected(t, m).ID; got != moved {
		t.Fatalf("the receipt moved the reader to %s from %s", got, moved)
	}
	var tk task.Task
	for _, x := range m.all {
		if x.ID == "ffffff" {
			tk = x
		}
	}
	if page := ansi.Strip(m.detailText(tk)); !strings.Contains(page, "· pending, delivered to crab") {
		t.Fatalf("the receipt is not on ffffff after the delivery ended:\n%s", page)
	}
}

// press0 is press without running the deliveries a step starts.
func press0(m model, ks ...string) model {
	for _, k := range ks {
		m, _ = key(m, k)
	}
	return m
}

// A quick quit: bubbletea drops the commands it has not run when the program
// ends. The delivery is not one of them: Run's wait ends, and Deliver was
// called once, though the command was never run.
func TestQuitWaitsOnlyForDeliveriesNotForTheirCommands(t *testing.T) {
	// Serial: stageBoard writes a package variable.
	m := stageBoard(t)
	m.opts.User = "jhf"
	m.width, m.height = 120, 30
	m.resize()
	m.setView("list")
	m.clamp()
	var mu sync.Mutex
	calls := 0
	m.opts.Deliver = func(id, kind, by string) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		calls++
		return "pending, delivered to crab", nil
	}
	m = selectRow(t, m, "ffffff")
	m = press0(m, "r")
	for _, r := range "make it per board" {
		m = press0(m, string(r))
	}
	m, _ = key(m, "enter") // the command it returns is never run
	m.waitDeliveries()
	mu.Lock()
	defer mu.Unlock()
	if calls != 1 {
		t.Fatalf("Deliver was called %d times, want once, with the command never run", calls)
	}
}
