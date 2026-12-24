package ingest

import (
	"errors"
	"os"
	"testing"
	"time"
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
