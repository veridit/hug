package ingest

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/store"
)

func journalHas(t *testing.T, s FileStore, id string) bool {
	t.Helper()
	_, ids, _, err := s.JournalFrom(0)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

// A kill at each point of WriteJournaled leaves a journal line whenever the
// file may differ from what the index read, and a repeat finishes the job.
func TestWriteJournaledKillAtEveryPoint(t *testing.T) {
	for _, stage := range []string{"wj-before", "wj-journaled", "wj-written"} {
		t.Run(stage, func(t *testing.T) {
			native, mems := migFixture(t, 3)
			if _, err := MigrateToFiles(native); err != nil {
				t.Fatal(err)
			}
			s := FileStore{Root: filesRoot(native)}
			os.Remove(s.journal())
			m := mems[0]
			m.Strength, m.Updated = 99, time.Now().UTC()
			killed := errors.New("killed")
			old := migrateHook
			migrateHook = func(st string, n int) error {
				if st == stage {
					return killed
				}
				return nil
			}
			err := s.WriteJournaled(m)
			migrateHook = old
			if !errors.Is(err, killed) {
				t.Fatalf("hook %s did not stop the write: %v", stage, err)
			}
			got, err := s.Read(m.ID)
			if err != nil {
				t.Fatal(err)
			}
			changed := got.Strength == 99
			if changed && !journalHas(t, s, m.ID) {
				t.Errorf("killed at %s: the file changed and the journal has no line for it", stage)
			}
			if stage == "wj-before" && changed {
				t.Errorf("killed before anything: the file already changed")
			}
			if stage != "wj-before" && !journalHas(t, s, m.ID) {
				t.Errorf("killed at %s: no journal line", stage)
			}
			if err := s.WriteJournaled(m); err != nil {
				t.Fatal(err)
			}
			if got, _ = s.Read(m.ID); got.Strength != 99 || !journalHas(t, s, m.ID) {
				t.Errorf("repeat did not finish: strength %d", got.Strength)
			}
		})
	}
}

// A memory whose file already holds the row is journalled all the same: the
// repeat of a killed writer must still tell the index.
func TestWriteJournaledJournalsAnUnchangedFile(t *testing.T) {
	native, mems := migFixture(t, 2)
	if _, err := MigrateToFiles(native); err != nil {
		t.Fatal(err)
	}
	s := FileStore{Root: filesRoot(native)}
	os.Remove(s.journal())
	got, _ := s.Read(mems[0].ID)
	if err := s.WriteJournaled(got); err != nil {
		t.Fatal(err)
	}
	if !journalHas(t, s, got.ID) {
		t.Error("an unchanged file was not journalled")
	}
}

// Rows up to the mark are not replayed again at every open.
func TestReplayOldForgetsMovesItsMarkAfterTheJournal(t *testing.T) {
	native, mems := migFixture(t, 4)
	if _, err := MigrateToFiles(native); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Dir(native)
	s := FileStore{Root: filesRoot(native)}
	m, _ := s.Read(mems[0].ID)
	db, err := store.Open(filepath.Join(dir, "muninn.db"))
	if err != nil {
		t.Fatal(err)
	}
	at := time.Now().UTC().Add(time.Second)
	if _, err := db.Exec(`INSERT INTO memory_fixes(at_ns,action,sid) VALUES(?,'forget',?)`, at.UnixNano(), m.SID); err != nil {
		t.Fatal(err)
	}
	db.Close()
	if _, err := FoldIn(native); err != nil {
		t.Fatal(err)
	}
	if got := readReplayMark(s); got != at.UnixNano() {
		t.Fatalf("mark %d, want %d", got, at.UnixNano())
	}
	if !journalHas(t, s, m.ID) {
		t.Fatal("not journalled")
	}
	// Within the lookback (7 days) a row is read again: it changes nothing
	// and costs a journal line.
	os.Remove(s.journal())
	if _, err := FoldIn(native); err != nil {
		t.Fatal(err)
	}
	if !journalHas(t, s, m.ID) {
		t.Error("a row inside the lookback was not read again")
	}
	// A row older than the lookback before the mark is not read at every open.
	if err := writeReplayMark(s, at.Add(8*24*time.Hour).UnixNano()); err != nil {
		t.Fatal(err)
	}
	os.Remove(s.journal())
	if _, err := FoldIn(native); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(s.journal()); err == nil {
		t.Error("the FoldIn replayed a row older than the lookback")
	}
}

// Only a missing table is "nothing": any other query error is an error.
func TestForgetsSinceReportsAQueryErrorOtherThanAMissingTable(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "muninn.db")
	if err := os.WriteFile(p, []byte("this is not a database, not even close to one"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := store.ForgetsSince(p, 0); err == nil {
		t.Error("a damaged database answered 'nothing'")
	}
}

// An index pass that reads the journal after the first line and the file
// before the rename has seen the old file: the second line is what makes it
// look again.
func TestWriteJournaledSecondLineReachesAReaderThatConsumedTheFirst(t *testing.T) {
	native, mems := migFixture(t, 2)
	if _, err := MigrateToFiles(native); err != nil {
		t.Fatal(err)
	}
	s := FileStore{Root: filesRoot(native)}
	var next int64
	old := migrateHook
	migrateHook = func(st string, n int) error {
		if st == "wj-journaled" {
			var err error
			_, _, next, err = s.JournalFrom(0)
			return err
		}
		return nil
	}
	m := mems[0]
	m.Strength = 77
	err := s.WriteJournaled(m)
	migrateHook = old
	if err != nil {
		t.Fatal(err)
	}
	_, ids, _, _ := s.JournalFrom(next)
	if len(ids) != 1 || ids[0] != m.ID {
		t.Errorf("after the reader's offset the journal holds %v, want [%s]", ids, m.ID)
	}
}
