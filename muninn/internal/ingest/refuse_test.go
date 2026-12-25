package ingest

import (
	"errors"
	"os"
	"strings"
	"testing"
)

// On a migrated store a reader or writer of memories.json must refuse, not
// answer from an empty file (crab review 5.6). The migration, the fold and
// the legacy writers' own marker check are the only ways past.
func TestMemoriesJSONRefusesOnAMigratedStore(t *testing.T) {
	native, _ := migFixture(t, 3)
	// Before the switch everything works: the control for each call below.
	if _, err := LoadNative(native); err != nil {
		t.Fatalf("before the switch: %v", err)
	}
	if _, err := MigrateToFiles(native); err != nil {
		t.Fatal(err)
	}
	calls := map[string]func() error{
		"LoadNative":   func() error { _, err := LoadNative(native); return err },
		"LoadSnapshot": func() error { _, err := LoadSnapshot(native); return err },
		"LockNative": func() error {
			u, err := LockNative(native)
			if err == nil {
				u()
			}
			return err
		},
		"UpdateNative": func() error {
			return UpdateNative(native, func(m []NativeMemory) ([]NativeMemory, bool, error) { return m, false, nil })
		},
		// MergeImport and MarkSynced moved to the files (importfiles.go).
		"MergeSave": func() error { return MergeSave(native, nil, nil) },
	}
	for name, call := range calls {
		err := call()
		if !errors.Is(err, ErrMigrated) || !strings.Contains(err.Error(), "\nfix: hug upgrade") {
			t.Errorf("%s on a migrated store: %v, want ErrMigrated with a fix: line", name, err)
		}
	}
	if _, err := os.Stat(native); err == nil {
		t.Error("memories.json exists after the switch and the refusals")
	}
	// Another file in the same folder is not the store: no refusal.
	other := native + ".bak-x"
	if err := os.WriteFile(other, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadNative(other); err != nil {
		t.Errorf("a backup file next to the store is refused: %v", err)
	}
}
