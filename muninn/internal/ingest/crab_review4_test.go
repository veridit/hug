package ingest

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/store"
)

// crab review 4, fr2205: two older hugs forget at once. The one that took its
// time first commits last, after a replay already passed the other's row. Its
// forget must still be replayed: a mark on at_ns alone skips it for good.
func TestCrabForgetCommittedLateIsStillReplayed(t *testing.T) {
	native, mems := migFixture(t, 5)
	if _, err := MigrateToFiles(native); err != nil {
		t.Fatal(err)
	}
	s := FileStore{Root: filesRoot(native)}
	base := time.Now().UTC().Add(time.Second)
	forget := func(id string, at time.Time) {
		t.Helper()
		m, err := s.Read(id)
		if err != nil {
			t.Fatal(err)
		}
		db, err := store.Open(filepath.Join(filepath.Dir(native), "muninn.db"))
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		if _, err := db.Exec(`INSERT INTO memory_fixes(at_ns,action,sid) VALUES(?,'forget',?)`, at.UnixNano(), m.SID); err != nil {
			t.Fatal(err)
		}
		if _, err := FoldIn(native); err != nil {
			t.Fatal(err)
		}
	}
	forget(mems[0].ID, base.Add(50*time.Millisecond))
	forget(mems[1].ID, base) // stamped earlier, committed later
	for i := 0; i < 2; i++ {
		m, err := s.Read(mems[i].ID)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		if m.Active {
			t.Errorf("forget %d is lost: memory %s is still active", i, m.ID)
		}
	}
}
