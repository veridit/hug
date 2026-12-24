package ingest

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/store"
)

// migratedWithoutMarker is a store whose files are the store but whose marker
// is lost: the case hug mem store --adopt exists for.
func migratedWithoutMarker(t *testing.T, n int) (native string, mems []NativeMemory) {
	t.Helper()
	native, mems = migFixture(t, n)
	if _, err := MigrateToFiles(native); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(store.MigratedMarker(filepath.Dir(native))); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(native); err == nil {
		t.Fatal("setup: memories.json is still there")
	}
	return native, mems
}

func TestAdoptWritesTheMarkerWhenTheFilesHoldTheBackup(t *testing.T) {
	native, mems := migratedWithoutMarker(t, 12)
	built := 0
	rep, err := AdoptFiles(native, func() error { built++; return nil })
	if err != nil {
		t.Fatal(err)
	}
	if !FilesMode(native) {
		t.Fatal("no marker after adopt")
	}
	if built != 1 {
		t.Fatalf("the index was built %d times before the marker, want 1", built)
	}
	if rep.Count != len(mems) || !strings.Contains(rep.Backup, "memories.json.bak-") {
		t.Fatalf("report %+v", rep)
	}
	// the marker works as the migration's: a new memory file is not a difference.
	if again, err := AdoptFiles(native, nil); err != nil || again.Count != 0 {
		t.Fatalf("a second adopt (marker there) must be a no-op: %+v %v", again, err)
	}
}

func TestAdoptRefusesWhenAMemoryHasNoFile(t *testing.T) {
	native, mems := migratedWithoutMarker(t, 12)
	fs := FileStore{Root: filesRoot(native)}
	if err := fs.remove(mems[3].ID); err != nil {
		t.Fatal(err)
	}
	_, err := AdoptFiles(native, func() error { t.Fatal("the index was built for a store that failed the check"); return nil })
	if err == nil || !strings.Contains(err.Error(), mems[3].ID) || !strings.Contains(err.Error(), "\nfix: hug mem store --check") {
		t.Fatalf("adopt of a store missing a file: %v", err)
	}
	if FilesMode(native) {
		t.Fatal("marker written for a store that failed the check")
	}
}

func TestAdoptAcceptsAFileChangedAfterTheBackupAndRefusesOneChangedWithoutAnUpdate(t *testing.T) {
	native, mems := migratedWithoutMarker(t, 12)
	fs := FileStore{Root: filesRoot(native)}
	newer, _ := fs.Read(mems[0].ID)
	newer.Content += " edited later"
	newer.Updated = newer.Updated.Add(time.Hour)
	if err := fs.Write(newer); err != nil {
		t.Fatal(err)
	}
	odd, _ := fs.Read(mems[1].ID)
	odd.Content += " edited with no new Updated"
	if err := fs.Write(odd); err != nil {
		t.Fatal(err)
	}
	_, err := AdoptFiles(native, nil)
	if err == nil || !strings.Contains(err.Error(), mems[1].ID) || strings.Contains(err.Error(), mems[0].ID) {
		t.Fatalf("want a refusal naming only %s: %v", mems[1].ID, err)
	}
	if err := fs.Write(mems[1]); err != nil { // put it back
		t.Fatal(err)
	}
	if _, err := AdoptFiles(native, nil); err != nil {
		t.Fatalf("adopt with one newer file: %v", err)
	}
}

func TestAdoptRefusesAMemoriesJSONThatHoldsMemories(t *testing.T) {
	native, _ := migFixture(t, 3)
	_, err := AdoptFiles(native, nil)
	if err == nil || !strings.Contains(err.Error(), "\nfix: hug mem store --migrate") {
		t.Fatalf("adopt with a memories.json that has rows: %v", err)
	}
}

func TestAdoptRefusesWithNoBackupToCheckAgainst(t *testing.T) {
	native, _ := migratedWithoutMarker(t, 3)
	for _, b := range existingBackups(filepath.Dir(native)) {
		os.Remove(b)
	}
	_, err := AdoptFiles(native, nil)
	if err == nil || !strings.Contains(err.Error(), "fix: ") || FilesMode(native) {
		t.Fatalf("adopt with no backup: %v, marker %v", err, FilesMode(native))
	}
}

func TestCheckFilesListsTheDifferencesOfAFolderAndItsSource(t *testing.T) {
	native, mems := migFixture(t, 6)
	if _, err := MigrateToFilesWith(native, nil); err != nil {
		t.Fatal(err)
	}
	// after the switch the source is the dated backup
	diffs, err := CheckFiles(native)
	if err != nil || len(diffs) != 0 {
		t.Fatalf("clean store: %v %v", diffs, err)
	}
	fs := FileStore{Root: filesRoot(native)}
	if err := fs.remove(mems[2].ID); err != nil {
		t.Fatal(err)
	}
	m, _ := fs.Read(mems[4].ID)
	m.Content += " x"
	if err := fs.Write(m); err != nil {
		t.Fatal(err)
	}
	diffs, err = CheckFiles(native)
	if err != nil || len(diffs) != 2 {
		t.Fatalf("want 2 differences: %v %v", diffs, err)
	}
	joined := strings.Join(diffs, "\n")
	if !strings.Contains(joined, mems[2].ID+": no file") || !strings.Contains(joined, mems[4].ID+": differs") {
		t.Fatalf("differences: %s", joined)
	}
}

func TestExportJSONWritesAMemoriesJSONAnOlderHugReadsAndLeavesTheFiles(t *testing.T) {
	native, mems := migFixture(t, 10)
	if _, err := MigrateToFiles(native); err != nil {
		t.Fatal(err)
	}
	fs := FileStore{Root: filesRoot(native)}
	extra := NativeMemory{ID: "mem_00000000000000ff", Content: "written after the switch", Category: "fact", Scope: "global", Active: true,
		Created: time.Now().UTC(), Updated: time.Now().UTC()}
	if err := fs.WriteJournaled(extra); err != nil {
		t.Fatal(err)
	}
	n, err := ExportJSON(native)
	if err != nil || n != len(mems)+1 {
		t.Fatalf("export: %d %v", n, err)
	}
	b, err := os.ReadFile(native)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := readRows(b)
	if err != nil {
		t.Fatal(err)
	}
	want, err := fs.List()
	if err != nil {
		t.Fatal(err)
	}
	sameMemories(t, rows, want)
	ids, _ := fs.IDs()
	if len(ids) != len(mems)+1 {
		t.Fatalf("the files were touched: %d", len(ids))
	}
	// the new version meeting its own export changes nothing.
	fr, err := FoldIn(native)
	if err != nil || fr.Folded != 0 || fr.Conflicts != 0 {
		t.Fatalf("fold of the export: %+v %v", fr, err)
	}
	after, _ := fs.List()
	sameMemories(t, after, want)
}

func TestExportJSONStopsOnADamagedFileAndWritesNothing(t *testing.T) {
	native, mems := migFixture(t, 4)
	if _, err := MigrateToFiles(native); err != nil {
		t.Fatal(err)
	}
	fs := FileStore{Root: filesRoot(native)}
	p, perr := fs.Path(mems[1].ID)
	if perr != nil {
		t.Fatal(perr)
	}
	if err := os.WriteFile(p, []byte("garbage"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := ExportJSON(native)
	if err == nil || !strings.Contains(err.Error(), mems[1].ID) || !strings.Contains(err.Error(), "\nfix: ") {
		t.Fatalf("export with a damaged file: %v", err)
	}
	if _, serr := os.Stat(native); !errors.Is(serr, os.ErrNotExist) {
		t.Fatal("memories.json written although a file is damaged")
	}
}

func TestExportJSONRefusesAStoreThatIsNotFiles(t *testing.T) {
	native, _ := migFixture(t, 2)
	_, err := ExportJSON(native)
	if err == nil || !strings.Contains(err.Error(), "\nfix: ") {
		t.Fatalf("export of a store that is memories.json: %v", err)
	}
}
