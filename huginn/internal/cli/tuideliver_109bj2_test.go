package cli

import (
	"context"
	"strings"
	"sync"
	"testing"
)

// 109bj2: hug tui's delivery runs after its write gave the board's turn
// back, off the screen's thread. It takes the turn for its writes only; it
// writes with a Store of its own.

// deliveryBoard is a board with a task that has a request by jhf, the
// coordinator crab with a live session, and the TUI's session open on it.
func deliveryBoard(t *testing.T, jc *fakeJcode) (a *App, s *session, id string) {
	t.Helper()
	a = boardApp(t)
	a.JcodeHomes = []string{jc.at(t, a)}
	id = execute(t, a, "new", "Tags", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	execute(t, a, "request", id, "first ask", "--as", "jhf")
	execute(t, a, "coordinator", "crab")
	var err error
	if s, err = a.open(context.Background()); err != nil {
		t.Fatal(err)
	}
	s.s.Snapshot = false
	s.s.Invalidate()
	// Registered after the board's TempDir, so it runs before its removal:
	// an open cache keeps its file open on Windows. A test registers its own
	// wait for a delivery's goroutine after this call, so that runs first.
	t.Cleanup(func() { s.c.Close() })
	return a, s, id
}

// turnProbe is a board turn a test can look at: held says who has it.
type turnProbe struct {
	mu    sync.Mutex
	asked chan struct{} // a taker is waiting for it
}

func (p *turnProbe) take() func() {
	select {
	case p.asked <- struct{}{}:
	default:
	}
	p.mu.Lock()
	return p.mu.Unlock
}

// The turn is not held while the session is searched for (a daemon may be
// slow: the screen's next write would wait on it), and is held, whole, for
// the receipt's write and its commit.
func TestDeliveryTakesTheTurnForItsWritesOnly(t *testing.T) {
	t.Parallel()
	jc := newFakeJcode(t)
	jc.session(t, "crab", 2000, true)
	a, s, id := deliveryBoard(t, jc)
	p := &turnProbe{asked: make(chan struct{}, 8)}
	freeDuringLookup := false
	jc.block = func() {
		freeDuringLookup = p.mu.TryLock()
		if freeDuringLookup {
			p.mu.Unlock()
		}
	}
	heldAtCommit := true
	commit := func(msg string) error {
		if p.mu.TryLock() {
			heldAtCommit = false
			p.mu.Unlock()
		}
		return s.commit(msg)
	}
	if _, err := a.DeliverIn(s.s, s.r.Dir, s.r.Root, id, "request", "jhf", commit, p.take); err != nil {
		t.Fatal(err)
	}
	if !freeDuringLookup {
		t.Fatal("the board's turn was held while the session was searched for: the screen's next write waits on it")
	}
	if !heldAtCommit {
		t.Fatal("the receipt's commit ran without the board's turn")
	}
}

// A receipt is never written while someone else holds the turn.
func TestDeliveryWritesNoReceiptWhileAnotherHoldsTheTurn(t *testing.T) {
	t.Parallel()
	jc := newFakeJcode(t)
	jc.session(t, "crab", 2000, true)
	a, s, id := deliveryBoard(t, jc)
	p := &turnProbe{asked: make(chan struct{}, 8)}
	p.mu.Lock() // another writer has the turn
	freed := false
	done := make(chan error, 1)
	go func() {
		_, err := a.DeliverIn(s.s, s.r.Dir, s.r.Root, id, "request", "jhf", s.commit, p.take)
		done <- err
	}()
	// Also when the test fails early: free the turn, wait for the goroutine.
	var ended bool
	t.Cleanup(func() {
		if !freed {
			p.mu.Unlock()
		}
		if !ended {
			<-done
		}
	})
	<-p.asked // the delivery has searched and now waits for the turn
	if f := taskFile(t, a, id); strings.Contains(f, " request 1 delivered") {
		t.Fatalf("a receipt was written while another holds the turn:\n%s", f)
	}
	freed = true
	p.mu.Unlock()
	err := <-done
	ended = true
	if err != nil {
		t.Fatal(err)
	}
	if f := taskFile(t, a, id); !strings.Contains(f, " request 1 delivered to crab") {
		t.Fatalf("no receipt after the turn was free:\n%s", f)
	}
}

// The screen goes on writing with its Store while a delivery runs: the two
// share no Store (Actor, Action and the receipt's quiet mark are plain
// fields), and the reader's write still marks the answer to it read. Run it
// with -race: a delivery on the screen's own Store is a data race.
func TestDeliveryAndTheScreenWriteWithTheirOwnStores(t *testing.T) {
	t.Parallel()
	jc := newFakeJcode(t)
	jc.session(t, "crab", 2000, true)
	a, s, id := deliveryBoard(t, jc)
	execute(t, a, "design", id, "should type leave the rows?", "--as", "nautilus", "--for", "jhf")
	execute(t, a, "answer", id, "drop it", "--as", "jhf")
	s.s.Actor = "nautilus"
	inLookup, gate := make(chan struct{}), make(chan struct{})
	jc.block = func() { close(inLookup); <-gate }
	deliver := a.tuiDeliver(s)
	done := make(chan error, 1)
	go func() { _, err := deliver(id, "request", "jhf"); done <- err }()
	var once sync.Once
	open := func() { once.Do(func() { close(gate) }) }
	var ended bool
	t.Cleanup(func() { // also when the test fails early
		open()
		if !ended {
			<-done
		}
	})
	<-inLookup
	open()
	// The reader writes while the delivery writes its receipt.
	for i := 0; ; i++ {
		release := s.turn()
		_, err := s.s.Note(id, "dropping type "+strings.Repeat("x", i))
		release()
		if err != nil {
			t.Fatal(err)
		}
		select {
		case err := <-done:
			ended = true
			if err != nil {
				t.Fatal(err)
			}
			if f := taskFile(t, a, id); !strings.Contains(f, "nautilus read the answer") || !strings.Contains(f, " request 1 delivered to crab") {
				t.Fatalf("the reader's answer is not read, or no receipt:\n%s", f)
			}
			return
		default:
		}
	}
}
