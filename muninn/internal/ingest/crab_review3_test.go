package ingest

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/store"
)

// crab review 3, fr2205: an older hug's forget is replayed, killed between the
// file and the journal, then repeated. The index must still learn of it, or
// recall keeps showing a memory a person asked to forget.
func TestCrabReplayedForgetReachesTheJournalAfterAKill(t *testing.T) {
	native, mems := migFixture(t, 5)
	if _, err := MigrateToFiles(native); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Dir(native)
	s := FileStore{Root: filesRoot(native)}
	m, err := s.Read(mems[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(filepath.Join(dir, "muninn.db"))
	if err != nil {
		t.Fatal(err)
	}
	at := time.Now().UTC().Add(time.Second)
	if _, err := db.Exec(`INSERT INTO memory_fixes(at_ns,action,sid) VALUES(?,'forget',?)`, at.UnixNano(), m.SID); err != nil {
		t.Fatal(err)
	}
	db.Close()
	// What a replay killed before the journal had done.
	m.Active, m.Updated = false, time.Unix(0, at.UnixNano()).UTC()
	if err := s.Write(m); err != nil {
		t.Fatal(err)
	}
	os.Remove(s.journal())
	if _, err := FoldIn(native); err != nil {
		t.Fatal(err)
	}
	_, ids, _, err := s.JournalFrom(0)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range ids {
		if id == m.ID {
			return
		}
	}
	t.Errorf("the forgotten memory is not in the journal %v: recall would keep showing it", ids)
}
