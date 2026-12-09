package store

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/veridit/hug/internal/flock"
)

// rsb08b: SQLite's WAL auto-checkpoint ran inside a COMMIT, under hug's
// write turn, and its fsync of the database held the turn 2-8.5 s on a
// loaded Windows runner (stress run 47748425569). A COMMIT under the turn
// now never checkpoints: the database file does not grow while the turn is
// held, however much is written. The dropped turn checkpoints, with the
// turn free (another process can take it), and the WAL stays bounded.
func TestCheckpointRunsAfterTheTurnNotUnderIt(t *testing.T) {
	path := t.TempDir() + "/m.db"
	d, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if _, err := d.Exec(`CREATE TABLE IF NOT EXISTS mem.ckpt_probe(x TEXT)`); err != nil {
		t.Fatal(err)
	}
	old := CheckpointAfter
	CheckpointAfter = 1 << 20
	t.Cleanup(func() { CheckpointAfter = old; checkpointing = nil })
	var free []bool // per checkpoint: could another process take the turn?
	checkpointing = func(*DB) {
		rel, ok, err := flock.TryAcquire(d.turnPath())
		if err == nil && ok {
			rel()
		}
		free = append(free, ok)
	}
	size := func(p string) int64 {
		fi, err := os.Stat(p)
		if err != nil {
			return 0
		}
		return fi.Size()
	}
	// Settle what Open wrote, so the database file's size is the start.
	d.Exec(`PRAGMA wal_checkpoint(TRUNCATE)`)
	free = nil
	db0 := size(path)

	ctx, release, err := d.WriteTurn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	row := strings.Repeat("x", 3000)
	for i := 0; i < 3000; i++ { // ~9 MB in 30 commits: past SQLite's 1000-page auto-checkpoint
		if i%100 == 0 {
			if _, err := d.ExecContext(ctx, `BEGIN IMMEDIATE`); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := d.ExecContext(ctx, `INSERT INTO ckpt_probe VALUES(?)`, row); err != nil {
			t.Fatal(err)
		}
		if i%100 == 99 {
			if _, err := d.ExecContext(ctx, `COMMIT`); err != nil {
				t.Fatal(err)
			}
		}
	}
	dbHeld, walHeld := size(path), size(path+"-wal")
	release()
	dbAfter := size(path)
	t.Logf("CHECKPOINT database %d bytes before, %d after 9 MB of commits under the turn (WAL %d), %d once the turn dropped; checkpoints with the turn free: %v",
		db0, dbHeld, walHeld, dbAfter, free)
	if dbHeld != db0 {
		t.Errorf("the database file grew from %d to %d bytes while the turn was held: a COMMIT checkpointed under the turn (rsb08b)", db0, dbHeld)
	}
	if walHeld < 8<<20 {
		t.Fatalf("the WAL holds %d bytes after 9 MB of commits: the writes did not go where the test assumes", walHeld)
	}
	if len(free) != 1 || !free[0] {
		t.Errorf("checkpoints when the turn dropped: %v (each: was the turn free), want one with the turn free", free)
	}
	if dbAfter < db0+8<<20 {
		t.Errorf("the database file is %d bytes once the turn dropped, want the 9 MB copied in (%d at the start)", dbAfter, db0)
	}
	// The next write starts the WAL over and cuts it back (journal_size_limit).
	_, release, err = d.WriteTurn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	d.Exec(`INSERT INTO ckpt_probe VALUES('one')`)
	release()
	if w := size(path + "-wal"); w > 1<<20 {
		t.Errorf("the WAL is %d bytes after a checkpointed WAL started over, want it cut back", w)
	}
}
