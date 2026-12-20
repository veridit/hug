package store

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// 2026-11-16 (me51r2): waiters behind a long holder got SQLITE_BUSY once
// busy_timeout's 30 s ran out for the queue as a whole. Through the write
// turn the stuck clock runs per holder: a queue whose combined time is
// several times the deadline never makes a waiter give up, as long as it
// moves. The waiter runs on a clock the test moves (5tnm5e): eight holders
// of 0.9 s each, 7.2 s of queue against a 1 s deadline, judged by what the
// waiter saw, never by how long the runner took.
func TestWriteTurnQueueOutlastsPerHolderDeadline(t *testing.T) {
	path := filepath.Join(t.TempDir(), "m.db")
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	waiter, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer waiter.Close()
	var mu sync.Mutex
	clock := time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC)
	look := make(chan time.Time)
	oldStuck, oldNow, oldPoll := TurnStuckAfter, turnNow, turnPoll
	TurnStuckAfter = time.Second
	turnNow = func() time.Time { mu.Lock(); defer mu.Unlock(); return clock }
	turnPoll = func(time.Duration) (<-chan time.Time, func()) { return look, func() {} }
	defer func() { TurnStuckAfter, turnNow, turnPoll = oldStuck, oldNow, oldPoll }()

	// The real lock stays taken until the queue has passed; the queue the
	// waiter watches is the holder file, which each holder writes down.
	_, release, ok, err := first.TryWriteTurn(context.Background())
	if err != nil || !ok {
		t.Fatalf("first holder: ok=%v err=%v", ok, err)
	}
	defer release()
	got := make(chan error, 1)
	go func() {
		_, drop, err := waiter.WriteTurn(context.Background())
		if err == nil {
			drop()
		}
		got <- err
	}()
	// One look of the waiter at the clock moved by step, sent twice: the
	// second send returns only once the waiter judged the first, so the
	// holder file changes only between looks.
	queued := time.Duration(0)
	lookAt := func(holder int, step time.Duration) {
		t.Helper()
		mu.Lock()
		clock = clock.Add(step)
		now := clock
		mu.Unlock()
		queued += step
		for range 2 {
			select {
			case look <- now:
			case err := <-got:
				t.Fatalf("holder %d of 8, %s into the queue: the waiter returned %v; the stuck clock must run per holder (1 s each), not for the whole queue", holder+1, queued, err)
			}
		}
	}
	lookAt(-1, 0) // the waiter waits, its clock begun
	const holders = 8
	for i := 0; i < holders; i++ {
		b, _ := json.Marshal(Holder{PID: 70000 + i, Cmd: "hug mem remember " + strconv.Itoa(i), Since: clock})
		if err := os.WriteFile(waiter.holderPath(), b, 0o600); err != nil {
			t.Fatal(err)
		}
		lookAt(i, 100*time.Millisecond) // a new holder: its clock starts
		lookAt(i, 800*time.Millisecond) // 0.8 s held, under the 1 s deadline
	}
	// The queue has passed: the turn is let go and the waiter takes it.
	release()
	if err := <-got; err != nil {
		t.Fatalf("after a moving queue of %s the waiter failed: %v", queued, err)
	}
}

// The turn lets one process in at a time: children of other processes each
// write inside it, and none finds another inside. TurnStuckAfter is the
// default (20 min), so no deadline is in play; a hang is go test's timeout.
func TestWriteTurnOneHolderAtATimeAcrossProcesses(t *testing.T) {
	if p := os.Getenv("TURN_CHILD_DB"); p != "" {
		db, err := Open(p)
		if err != nil {
			os.Stdout.WriteString("open: " + err.Error())
			os.Exit(1)
		}
		defer db.Close()
		_, release, err := db.WriteTurn(context.Background())
		if err != nil {
			os.Stdout.WriteString("turn: " + err.Error())
			os.Exit(1)
		}
		// Prove exclusivity: nobody else is inside while we are.
		marker := p + ".inside"
		if _, err := os.Stat(marker); err == nil {
			os.Stdout.WriteString("two holders at once")
			os.Exit(1)
		}
		os.WriteFile(marker, nil, 0o600)
		// Stay inside a moment, so a second holder would find the marker.
		time.Sleep(100 * time.Millisecond)
		if _, err := db.Exec(`INSERT INTO meta(key,value) VALUES(?, 'x')`, os.Getenv("TURN_CHILD_ID")); err != nil {
			os.Stdout.WriteString("write: " + err.Error())
			os.Exit(1)
		}
		os.Remove(marker)
		release()
		os.Exit(0)
	}
	path := filepath.Join(t.TempDir(), "m.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	const children = 8
	cmds := make([]*exec.Cmd, children)
	outs := make([]*strings.Builder, children)
	for i := range cmds {
		cmds[i] = exec.Command(os.Args[0], "-test.run=^TestWriteTurnOneHolderAtATimeAcrossProcesses$")
		cmds[i].Env = append(os.Environ(), "TURN_CHILD_DB="+path, "TURN_CHILD_ID=c"+strconv.Itoa(i))
		outs[i] = &strings.Builder{}
		cmds[i].Stdout, cmds[i].Stderr = outs[i], outs[i]
		if err := cmds[i].Start(); err != nil {
			t.Fatal(err)
		}
	}
	for i, c := range cmds {
		if err := c.Wait(); err != nil {
			t.Fatalf("child %d: %v\n%s", i, err, outs[i])
		}
	}
	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var n int
	db.QueryRow(`SELECT count(*) FROM meta WHERE value='x'`).Scan(&n)
	if n != children {
		t.Fatalf("writes %d, want %d", n, children)
	}
}

// A holder that keeps the turn far past any normal write: the waiter gives
// up, names the holder and gives a fix line, and does not leave the lock taken.
// The waiter runs on a clock the test moves (967881): the looks it takes
// are the ones the test sends, so the notices counted are those of 300 ms
// of test time, never of how many ticks a runner ran.
func TestWriteTurnStuckHolderIsNamed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "m.db")
	holder, _ := Open(path)
	defer holder.Close()
	waiter, _ := Open(path)
	defer waiter.Close()
	var mu sync.Mutex
	clock := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	look := make(chan time.Time)
	oldStuck, oldNow, oldPoll := TurnStuckAfter, turnNow, turnPoll
	TurnStuckAfter = 300 * time.Millisecond
	turnNow = func() time.Time { mu.Lock(); defer mu.Unlock(); return clock }
	turnPoll = func(time.Duration) (<-chan time.Time, func()) { return look, func() {} }
	defer func() { TurnStuckAfter, turnNow, turnPoll = oldStuck, oldNow, oldPoll }()
	var noticed atomic.Value
	var notices atomic.Int32
	oldNotice, oldAfter, oldEvery := TurnNotice, TurnNoticeAfter, TurnNoticeEvery
	TurnNotice = func(h string, waited time.Duration) { noticed.Store(h); notices.Add(1) }
	TurnNoticeAfter, TurnNoticeEvery = 50*time.Millisecond, 100*time.Millisecond
	defer func() { TurnNotice, TurnNoticeAfter, TurnNoticeEvery = oldNotice, oldAfter, oldEvery }()

	_, release, err := holder.WriteTurn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	got := make(chan error, 1)
	go func() {
		_, _, err := waiter.WriteTurn(context.Background())
		got <- err
	}()
	// One look of the waiter at the clock moved by step, sent twice: the
	// second send returns only once the waiter judged the first.
	lookAfter := func(step time.Duration) (err error, done bool) {
		mu.Lock()
		clock = clock.Add(step)
		now := clock
		mu.Unlock()
		for range 2 {
			select {
			case look <- now:
			case err = <-got:
				return err, true
			}
		}
		return nil, false
	}
	// Looks every 10 ms of test time: the notices come at 50 ms, then every
	// 100 ms (150, 250), and the waiter gives up once the holder has held
	// for more than 300 ms of what it watched.
	var waited time.Duration
	var err2 error
	for {
		e, done := lookAfter(10 * time.Millisecond)
		waited += 10 * time.Millisecond
		if done {
			err2 = e
			break
		}
		if waited > time.Second {
			t.Fatalf("the waiter was still waiting after %s of test time against a 300 ms stuck deadline", waited)
		}
	}
	err = err2
	var stuck *TurnStuckError
	if !errors.As(err, &stuck) {
		t.Fatalf("want TurnStuckError, got %v", err)
	}
	pid := strconv.Itoa(os.Getpid())
	if msg := err.Error(); !strings.Contains(msg, "pid "+pid) || !strings.Contains(msg, "\nfix: ") {
		t.Fatalf("error must name the holder and end with a fix line:\n%s", msg)
	}
	if h, _ := noticed.Load().(string); !strings.Contains(h, "pid "+pid) {
		t.Fatalf("waiting notice must name the holder, got %q", h)
	}
	// Notices from 50 ms every 100 ms of a 320 ms wait: at 50, 150 and 250.
	// The waiter keeps saying it is waiting, not once and then silence.
	if n := notices.Load(); n != 3 {
		t.Fatalf("waiting notice said %d times in %s of test time, want 3 (at 50, 150 and 250 ms)", n, waited)
	}
	release()
	// The abandoned wait must not keep the lock. Its goroutine wakes on the
	// release, takes the lock and drops it again, so the turn can be held
	// for a moment (Windows CI, run 43921466087): free within 2 s, not at once.
	var again func()
	var ok bool
	for deadline := time.Now().Add(2 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		_, again, ok, err = waiter.TryWriteTurn(context.Background())
		if err != nil || ok || time.Now().After(deadline) {
			break
		}
	}
	if err != nil || !ok {
		t.Fatalf("turn not free after the holder released: ok=%v err=%v", ok, err)
	}
	again()
	if h, ok := TurnHolder(path); ok {
		t.Fatalf("holder file not cleared: %+v", h)
	}
}

// The turn is reentrant through its context, so nested write flows (forget
// calls Reindex) do not wait on themselves; a hook's TryWriteTurn never waits.
func TestWriteTurnNestsAndTryDoesNotWait(t *testing.T) {
	// Each wait below ends by itself when the code is right. A defect makes
	// it wait on a turn only this test could release: the guard is a hang
	// bound, far under the stuck deadline (20 min) and over any runner's lag.
	const guard = 30 * time.Second
	path := filepath.Join(t.TempDir(), "m.db")
	db, _ := Open(path)
	defer db.Close()
	other, _ := Open(path)
	defer other.Close()
	ctx, release, err := db.WriteTurn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	done := make(chan error, 1)
	go func() {
		_, inner, err := db.WriteTurn(ctx)
		if err == nil {
			inner()
		}
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(guard):
		t.Fatal("nested WriteTurn waited on its own turn")
	}
	if !db.HasTurn(context.WithoutCancel(ctx)) {
		t.Fatal("WithoutCancel must keep the turn")
	}
	type try struct {
		ok  bool
		err error
	}
	tried := make(chan try, 1)
	go func() {
		_, _, ok, err := other.TryWriteTurn(context.Background())
		tried <- try{ok, err}
	}()
	select {
	case r := <-tried:
		if r.ok || r.err != nil {
			t.Fatalf("TryWriteTurn while held: ok=%v err=%v", r.ok, r.err)
		}
	case <-time.After(guard):
		t.Fatal("TryWriteTurn waited for a turn held by another connection")
	}
}

func TestExplainBusyNamesHolder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "m.db")
	db, _ := Open(path)
	defer db.Close()
	busy := errors.New("database is locked (5) (SQLITE_BUSY)")
	if err := ExplainBusy(path, busy); !strings.Contains(err.Error(), "\nfix: ") {
		t.Fatalf("no fix line: %v", err)
	}
	_, release, _ := db.WriteTurn(context.Background())
	defer release()
	err := ExplainBusy(path, busy)
	if !strings.Contains(err.Error(), "held by: pid "+strconv.Itoa(os.Getpid())) || !strings.Contains(err.Error(), "\nfix: wait for pid") {
		t.Fatalf("holder not named: %v", err)
	}
	if other := errors.New("other"); ExplainBusy(path, other) != other {
		t.Fatal("non-busy errors pass through")
	}
}
