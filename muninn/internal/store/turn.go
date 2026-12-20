package store

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/veridit/hug/internal/flock"
)

// The write turn: one hug process at a time runs a write flow (an index pass,
// a forget, a remember) against this database. Waiting for SQLite's lock
// alone failed under load (2026-11-16, seid: 233 of 239 forgets): its busy
// handler polls, so a late arrival can jump the queue, and busy_timeout is
// one budget for the whole queue, not per holder: 20 forgets of ~1.5 s each,
// or one cold index pass of 32 s, used it up and the waiters got
// "database is locked (5) (SQLITE_BUSY)". The turn is a lock file waited on
// in the kernel, with no deadline while the queue moves: a waiter gives up
// only when one holder has held it for TurnStuckAfter, and then names it.

// TurnStuckAfter is how long one holder may hold the turn before a waiter
// gives up. Far beyond any normal write: a cold index of 12,700 memories took
// 33 s (2026-11-16); a full re-embed can take minutes.
var TurnStuckAfter = 20 * time.Minute

// TurnNoticeAfter, TurnNoticeEvery and TurnNotice tell a waiter why nothing
// happens: first after TurnNoticeAfter, then every TurnNoticeEvery or when the
// holder changes, so an agent never watches minutes of silence.
var (
	TurnNoticeAfter = 2 * time.Second
	TurnNoticeEvery = 15 * time.Second
	TurnNotice      func(holder string, waited time.Duration)
)

// TurnPoll is how often a waiter looks at who holds the turn.
var TurnPoll = 250 * time.Millisecond

// The waiter's clock when it begins, and its look every TurnPoll, which
// brings the time of the look. Tests set both to prove the stuck clock
// runs per holder on a clock they move, not the runner's.
var (
	turnNow  = time.Now
	turnPoll = func(d time.Duration) (<-chan time.Time, func()) {
		t := time.NewTicker(d)
		return t.C, t.Stop
	}
)

// TurnTrace, when set (tests), is told each write-turn event of this
// process: "wait" (WriteTurn begins to wait), "take" and "drop".
var TurnTrace func(event string)

func traceTurn(event string) {
	if TurnTrace != nil {
		TurnTrace(event)
	}
}

// StmtTrace, when set (tests), is told the SQL of each statement the
// store's pooled connections prepare, exec or query. Unset it costs one
// nil check. Tests count work with it instead of timing it.
var StmtTrace func(query string)

func traceStmt(query string) {
	if StmtTrace != nil {
		StmtTrace(query)
	}
}

// BusyTimeout is the SQLite busy_timeout in milliseconds for every connection.
// Inside the turn a writer only waits for short statements outside it.
const BusyTimeout = 30000

// Holder is who holds the write turn, as it wrote itself down.
type Holder struct {
	PID   int       `json:"pid"`
	Cmd   string    `json:"cmd"`
	Since time.Time `json:"since"`
}

func (h Holder) String() string {
	if h.PID == 0 {
		return "another hug process"
	}
	return fmt.Sprintf("pid %d (%s) since %s", h.PID, h.Cmd, h.Since.Local().Format("15:04:05"))
}

// TurnStuckError is returned when one holder kept the turn past TurnStuckAfter.
type TurnStuckError struct {
	Holder Holder
	Held   time.Duration
}

func (e *TurnStuckError) Error() string {
	fix := "fix: wait for the other hug process to finish, then retry"
	if e.Holder.PID != 0 {
		fix = fmt.Sprintf("fix: wait for pid %d to finish, or stop it (kill %d), then retry", e.Holder.PID, e.Holder.PID)
	}
	return fmt.Sprintf("memory writes are held by %s for %s, far longer than any normal write\n%s", e.Holder, e.Held.Round(time.Second), fix)
}

// A rebuild writes its own file only: it takes its own turn (LockPath), and
// remember never waits on it.
func (d *DB) turnPath() string   { return d.LockPath() + ".write.lock" }
func (d *DB) holderPath() string { return d.LockPath() + ".writer" }

// TurnHolder reads who holds the write turn of the database at path, if anyone wrote it down.
func TurnHolder(dbPath string) (Holder, bool) {
	b, err := os.ReadFile(dbPath + ".writer")
	if err != nil || len(b) == 0 {
		return Holder{}, false
	}
	var h Holder
	if json.Unmarshal(b, &h) != nil {
		return Holder{}, false
	}
	return h, h.PID != 0
}

func (d *DB) took(release func()) func() {
	cmd := filepath.Base(os.Args[0])
	if len(os.Args) > 1 {
		cmd += " " + strings.Join(os.Args[1:], " ")
	}
	if len(cmd) > 120 {
		cmd = cmd[:117] + "..."
	}
	b, _ := json.Marshal(Holder{PID: os.Getpid(), Cmd: cmd, Since: time.Now().UTC()})
	traceTurn("take")
	os.WriteFile(d.holderPath(), b, 0o600)
	var once sync.Once
	return func() {
		once.Do(func() {
			os.WriteFile(d.holderPath(), nil, 0o600)
			traceTurn("drop")
			release()
			d.checkpoint() // after the turn is let go, never under it
		})
	}
}

// CheckpointAfter is the WAL size from which a dropped turn checkpoints:
// SQLite's default auto-checkpoint size (1000 pages of 4 KiB). Open moves
// SQLite's own to 64 MiB (rsb08b): it ran inside a COMMIT, so the fsync of
// the database (2-8.5 s on a loaded Windows runner) held the turn.
var CheckpointAfter int64 = 4 << 20

// checkpointing, when set (tests), runs just before a checkpoint.
var checkpointing func(d *DB)

// checkpoint copies the WAL into the database (PASSIVE: it waits for no
// reader or writer, and another process may write meanwhile) once the WAL
// has grown past CheckpointAfter. It runs with no turn held. It takes the
// pooled connection only if it is free within 100 ms: a caller that drops
// the turn with a transaction still open must not deadlock on itself; the
// next drop checkpoints then.
func (d *DB) checkpoint() {
	// Both files' WALs: muninn.db and the index generation (1qe1xk).
	var big bool
	for _, p := range []string{d.Path, d.IndexPath()} {
		if fi, err := os.Stat(p + "-wal"); err == nil && fi.Size() >= CheckpointAfter {
			big = true
		}
	}
	if !big {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	conn, err := d.DB.Conn(ctx)
	cancel()
	if err != nil {
		return
	}
	defer conn.Close()
	if checkpointing != nil {
		checkpointing(d)
	}
	var busy, log, done int
	conn.QueryRowContext(context.Background(), `PRAGMA wal_checkpoint(PASSIVE)`).Scan(&busy, &log, &done)
}

type turnKey struct{}

// HasTurn reports whether ctx carries this process's write turn on d. Pass
// that context (or context.WithoutCancel of it) to nested write flows: a
// second wait on the turn from inside it would block forever.
func (d *DB) HasTurn(ctx context.Context) bool { return ctx.Value(turnKey{}) == d.LockPath() }

// TryWriteTurn takes the turn only if it is free (hooks never queue).
func (d *DB) TryWriteTurn(ctx context.Context) (context.Context, func(), bool, error) {
	if d.HasTurn(ctx) {
		return ctx, func() {}, true, nil
	}
	release, ok, err := flock.TryAcquire(d.turnPath())
	if err != nil || !ok {
		return ctx, func() {}, false, err
	}
	// Under the turn the generation cannot be swapped: write to the current one.
	if err := d.Refresh(); err != nil {
		release()
		return ctx, func() {}, false, err
	}
	return context.WithValue(ctx, turnKey{}, d.LockPath()), d.took(release), true, nil
}

// WriteTurn waits for the write turn and returns a context that carries it.
// The release func is safe to call more than once.
func (d *DB) WriteTurn(ctx context.Context) (context.Context, func(), error) {
	if d.HasTurn(ctx) {
		return ctx, func() {}, nil
	}
	traceTurn("wait")
	type result struct {
		release func()
		err     error
	}
	got := make(chan result, 1)
	var mu sync.Mutex
	abandoned := false
	go func() {
		release, err := flock.Acquire(d.turnPath())
		mu.Lock()
		defer mu.Unlock()
		if abandoned {
			if err == nil {
				release()
			}
			return
		}
		got <- result{release, err}
	}()
	// A waiter that gives up must not leave the lock taken behind it.
	abandon := func() {
		mu.Lock()
		defer mu.Unlock()
		abandoned = true
		select {
		case r := <-got:
			if r.err == nil {
				r.release()
			}
		default:
		}
	}
	start := turnNow()
	var seen Holder
	seenAt := start
	var noticedAt time.Time
	var noticedHolder Holder
	look, stop := turnPoll(TurnPoll)
	defer stop()
	for {
		select {
		case r := <-got:
			if r.err != nil {
				return ctx, func() {}, r.err
			}
			if err := d.Refresh(); err != nil {
				r.release()
				return ctx, func() {}, err
			}
			return context.WithValue(ctx, turnKey{}, d.LockPath()), d.took(r.release), nil
		case <-ctx.Done():
			abandon()
			return ctx, func() {}, ctx.Err()
		case now := <-look:
			// The stuck clock is per holder and counts only what this waiter
			// watched: a queue that moves never times out, and a holder file
			// left by a killed process (the kernel already freed its lock)
			// cannot make a fresh waiter give up.
			h, _ := TurnHolder(d.LockPath())
			if h != seen {
				seen, seenAt = h, now
			}
			if TurnNotice != nil && now.Sub(start) >= TurnNoticeAfter &&
				(noticedAt.IsZero() || now.Sub(noticedAt) >= TurnNoticeEvery || (h != noticedHolder && now.Sub(noticedAt) >= TurnNoticeAfter)) {
				noticedAt, noticedHolder = now, h
				TurnNotice(h.String(), now.Sub(start))
			}
			if held := now.Sub(seenAt); held > TurnStuckAfter {
				abandon()
				return ctx, func() {}, &TurnStuckError{Holder: h, Held: held}
			}
		}
	}
}

// ExplainBusy adds who holds the write turn and a fix line to a SQLITE_BUSY
// error; other errors pass through.
func ExplainBusy(dbPath string, err error) error {
	if err == nil || !strings.Contains(err.Error(), "SQLITE_BUSY") {
		return err
	}
	h, ok := TurnHolder(dbPath)
	if !ok {
		return fmt.Errorf("%w\nheld by: a short write outside the queue\nfix: retry the command", err)
	}
	return fmt.Errorf("%w\nheld by: %s\nfix: wait for pid %d to finish, then retry", err, h, h.PID)
}
