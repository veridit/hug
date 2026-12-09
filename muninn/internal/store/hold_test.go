package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// crab 23:21Z, mutant reread: holdGeneration reads index.current again
// under the .use lock. A swap and cleanup between the first read and the
// lock delete the generation just read; Open must end on the new one.
func TestOpenRereadsThePointerUnderTheLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "muninn.db")
	d, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	d.Close()
	dir := filepath.Dir(path)
	b, err := os.ReadFile(filepath.Join(dir, "index-000001.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "index-000002.db"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	swaps := 0
	afterPointerRead = func(name string) {
		if name != "index-000001.db" || swaps > 0 {
			return
		}
		swaps++
		if err := Swap(path, "index-000002.db"); err != nil {
			t.Fatal(err)
		}
		cleanup(path)
		if _, err := os.Stat(filepath.Join(dir, "index-000001.db")); !os.IsNotExist(err) {
			t.Fatalf("cleanup kept index-000001.db (%v): the test swapped nothing away", err)
		}
	}
	defer func() { afterPointerRead = nil }()
	d, err = Open(path)
	if err != nil {
		t.Fatalf("Open after a swap and cleanup between the pointer read and the lock: %v", err)
	}
	defer d.Close()
	if swaps != 1 {
		t.Fatalf("the hook swapped %d times, want 1", swaps)
	}
	if g := d.Generation(); g != "index-000002.db" {
		t.Fatalf("Open handed out %s, which cleanup deleted; want index-000002.db", g)
	}
	if _, err := os.Stat(filepath.Join(dir, "index-000001.db")); !os.IsNotExist(err) {
		t.Errorf("index-000001.db is back after Open (%v)", err)
	}
}

// crab 23:21Z, mutant statgen: index.current naming a generation that is
// not there is an error with a fix, and Open creates no such file.
func TestOpenRefusesAPointerToAMissingGeneration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "muninn.db")
	d, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	d.Close()
	dir := filepath.Dir(path)
	if err := os.WriteFile(filepath.Join(dir, "index.current"), []byte("index-000009.db\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	d, err = Open(path)
	if err == nil {
		d.Close()
		t.Fatal("Open followed index.current to index-000009.db, which does not exist")
	}
	msg := err.Error()
	if !strings.Contains(msg, "names index-000009.db, which does not exist") || !strings.Contains(msg, "\nfix: printf '%s\\n' index-000001.db > ") {
		t.Errorf("Open's error: %v\nwant it to name index-000009.db as missing and the fix pointing at index-000001.db", err)
	}
	for _, s := range []string{"", "-wal", "-shm", "-journal"} {
		if _, err := os.Stat(filepath.Join(dir, "index-000009.db"+s)); err == nil {
			t.Errorf("Open created index-000009.db%s", s)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "index.current")); string(b) != "index-000009.db\n" {
		t.Errorf("Open rewrote index.current to %q", b)
	}
}
