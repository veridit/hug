package ingest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// 8nxz9j: the files are compared with the backup of the move itself, the one
// the marker names, never an older one that only sorts later by name
// ('bak-upgrade-...' sorts after 'bak-20261226').

// withOldUpgradeBackup writes memories.json.bak-upgrade-... into the folder
// before the move: older rows (one memory, old content), dated 17 November.
func withOldUpgradeBackup(t *testing.T, native string, mems []NativeMemory) string {
	t.Helper()
	old := mems[0]
	old.Content = "OLD content of a hug upgrade backup"
	old.Updated = old.Updated.Add(-24 * time.Hour)
	p := filepath.Join(filepath.Dir(native), "memories.json.bak-upgrade-20261117T230203Z")
	if err := SaveNative(p, []NativeMemory{old}); err != nil {
		t.Fatal(err)
	}
	when := time.Date(2026, 11, 17, 23, 2, 3, 0, time.UTC)
	if err := os.Chtimes(p, when, when); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestCheckAndAdoptUseTheBackupOfTheMoveNotAnOlderUpgradeBackup(t *testing.T) {
	native, mems := migFixture(t, 5)
	old := withOldUpgradeBackup(t, native, mems)
	rep, err := MigrateToFiles(native)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(filepath.Base(rep.Backup), "memories.json.bak-2") {
		t.Fatalf("the move's backup is %s", rep.Backup)
	}
	if !(old > rep.Backup) {
		t.Fatalf("setup: the old backup %s must sort after the move's %s, or this test proves nothing", old, rep.Backup)
	}
	diffs, from, err := CheckFilesFrom(native)
	if err != nil || len(diffs) != 0 || from != rep.Backup {
		t.Fatalf("right after a move: diffs %v from %s (want %s) err %v", diffs, from, rep.Backup, err)
	}
	// the marker is lost: adopt picks the newest backup by when it was written,
	// not by name, and checks against that
	if err := os.Remove(filepath.Join(filepath.Dir(native), "memories", ".migrated")); err != nil {
		t.Fatal(err)
	}
	got, err := AdoptFiles(native, nil)
	if err != nil || got.Backup != rep.Backup {
		t.Fatalf("adopt used %q (want %s): %v", got.Backup, rep.Backup, err)
	}
	if n := newestBackup(filepath.Dir(native)); n != rep.Backup {
		t.Fatalf("newestBackup = %s, want %s", n, rep.Backup)
	}
}

// The marker names the baseline: even when another backup was written later,
// it is the one the check uses.
func TestCheckUsesTheBackupTheMarkerNames(t *testing.T) {
	native, mems := migFixture(t, 4)
	rep, err := MigrateToFiles(native)
	if err != nil {
		t.Fatal(err)
	}
	other := withOldUpgradeBackup(t, native, mems)
	future := time.Now().Add(48 * time.Hour)
	if err := os.Chtimes(other, future, future); err != nil {
		t.Fatal(err)
	}
	diffs, from, err := CheckFilesFrom(native)
	if err != nil || len(diffs) != 0 || from != rep.Backup {
		t.Fatalf("diffs %v from %s (marker names %s) err %v", diffs, from, rep.Backup, err)
	}
}

// A file changed after the backup (its Updated is later) is the store moving
// on, not a difference; the fix line names the backup compared with and never
// advises putting back an older file.
func TestAFileChangedAfterTheBackupIsNotAskedToBePutBack(t *testing.T) {
	native, mems := migFixture(t, 4)
	rep, err := MigrateToFiles(native)
	if err != nil {
		t.Fatal(err)
	}
	fs := FileStore{Root: filesRoot(native)}
	m, _ := fs.Read(mems[1].ID)
	m.Content += " edited after the move"
	m.Updated = m.Updated.Add(time.Hour)
	if err := fs.Write(m); err != nil {
		t.Fatal(err)
	}
	if d, _, err := CheckFilesFrom(native); err != nil || len(d) != 0 {
		t.Fatalf("a file written after the backup: %v %v", d, err)
	}
	line := CheckFixLine(true, rep.Backup, 2)
	for _, bad := range []string{"put each file", "newest memories.json.bak"} {
		if strings.Contains(line, bad) {
			t.Errorf("fix line advises %q: %s", bad, line)
		}
	}
	for _, want := range []string{"fix: ", filepath.Base(rep.Backup), "hug mem forget ID", "older"} {
		if !strings.Contains(line, want) {
			t.Errorf("fix line lacks %q: %s", want, line)
		}
	}
}
