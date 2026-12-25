package ingest

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// crab review, fr2205 B. Both start from a store of 50 synthetic memories.

func crabCount(t *testing.T, native string) int {
	t.Helper()
	got, err := FileStore{Root: filesRoot(native)}.List()
	if err != nil {
		t.Fatal(err)
	}
	return len(got)
}

// 1: killed after memories.json became the backup, before the marker. Any hug
// then finds no memories.json and writes a small one. The migration runs again.
func TestCrabKillAfterRenameThenAnotherWriter(t *testing.T) {
	native, _ := migFixture(t, 50)
	old := migrateHook
	migrateHook = func(stage string, n int) error {
		if stage == "after-rename" {
			return errors.New("killed")
		}
		return nil
	}
	_, err := MigrateToFiles(native)
	migrateHook = old
	if err == nil {
		t.Fatal("want the kill")
	}
	now := time.Now().UTC()
	if err := SaveNative(native, []NativeMemory{{ID: "mem_aaaaaaaaaaaaaaaa", Content: "synthetic new", Active: true, Created: now, Updated: now}}); err != nil {
		t.Fatal(err)
	}
	rep, err := MigrateToFiles(native)
	t.Logf("second run: err=%v count=%d resumed=%v", err, rep.Count, rep.Resumed)
	baks, _ := filepath.Glob(filepath.Join(filepath.Dir(native), "memories.json.bak-*"))
	for _, b := range baks {
		raw, _ := os.ReadFile(b)
		rows, _ := readRows(raw)
		t.Logf("backup %s holds %d memories", filepath.Base(b), len(rows))
	}
	if n := crabCount(t, native); n != 51 {
		t.Errorf("files hold %d memories, want 51", n)
	}
}

// 2: a migrated store loses only its marker (a restore or copy that skips
// dotfiles). The migration runs again.
func TestCrabMarkerLost(t *testing.T) {
	native, _ := migFixture(t, 50)
	if _, err := MigrateToFiles(native); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(filesRoot(native), ".migrated")); err != nil {
		t.Fatal(err)
	}
	rep, err := MigrateToFiles(native)
	t.Logf("second run: err=%v count=%d", err, rep.Count)
	if n := crabCount(t, native); n != 50 {
		t.Errorf("files hold %d memories, want 50", n)
	}
}

// 3: a fold killed between writing the files and the journal, then repeated.
func TestCrabFoldKilledBeforeJournal(t *testing.T) {
	native, _ := migFixture(t, 5)
	if _, err := MigrateToFiles(native); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	m := NativeMemory{ID: "mem_bbbbbbbbbbbbbbbb", Content: "synthetic late", Active: true, Created: now, Updated: now}
	if err := SaveNative(native, []NativeMemory{m}); err != nil {
		t.Fatal(err)
	}
	rows, err := loadNative(native)
	if err != nil {
		t.Fatal(err)
	}
	s := FileStore{Root: filesRoot(native)}
	if err := s.Write(rows[0]); err != nil { // what the killed fold had done
		t.Fatal(err)
	}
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
	t.Errorf("the folded memory is not in the journal %v, so the index never learns of it", ids)
}
