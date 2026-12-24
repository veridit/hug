package ingest

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/store"
)

// The replay of an older hug's forget rows leaves alone: a row from before the
// marker, a memory restored after the forget (newer Updated), a memory this
// version already retired. Only the first is retired, and only it is journalled.
func TestReplayOldForgetsLeavesWhatIsNotAnOldHugsForget(t *testing.T) {
	native, _ := migFixture(t, 8)
	if _, err := MigrateToFiles(native); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Dir(native)
	s := FileStore{Root: filesRoot(native)}
	id := func(i int) string { return fmt.Sprintf("mem_%016x", i+1) }
	sid := func(i int) string {
		m, err := s.Read(id(i))
		if err != nil || m.SID == "" {
			t.Fatalf("memory %d: sid %q err %v", i, m.SID, err)
		}
		return m.SID
	}
	retire, beforeMarker, restored, already := 0, 5, 2, 3 // fixture i%7==3 is inactive
	if m, _ := s.Read(id(already)); m.Active {
		t.Fatal("fixture: memory 3 should be inactive")
	}
	later := time.Now().UTC().Add(time.Hour)
	m, _ := s.Read(id(restored))
	m.Updated = later.Add(time.Hour) // restored after the forget
	if err := s.Write(m); err != nil {
		t.Fatal(err)
	}
	d, err := store.Open(filepath.Join(dir, "muninn.db"))
	if err != nil {
		t.Fatal(err)
	}
	ins := func(sid string, at time.Time) {
		t.Helper()
		if _, err := d.Exec(`INSERT INTO mem.memory_fixes(at_ns,action,sid) VALUES(?,?,?)`, at.UnixNano(), "forget", sid); err != nil {
			t.Fatal(err)
		}
	}
	ins(sid(retire), later)
	ins(sid(beforeMarker), time.Now().UTC().Add(-time.Hour))
	ins(sid(restored), later)
	ins(sid(already), later)
	d.Close()

	got, err := FoldIn(native)
	if err != nil {
		t.Fatal(err)
	}
	if got.Retired != 1 {
		t.Errorf("retired %d, want 1", got.Retired)
	}
	for i, want := range map[int]bool{retire: false, beforeMarker: true, restored: true} {
		if m, _ := s.Read(id(i)); m.Active != want {
			t.Errorf("memory %d active=%v, want %v", i, m.Active, want)
		}
	}
	_, ids, _, _ := s.JournalFrom(0)
	ids = slices.Compact(ids) // before and after the file
	if len(ids) != 1 || ids[0] != id(retire) {
		t.Errorf("journal %v, want only %s", ids, id(retire))
	}
}
