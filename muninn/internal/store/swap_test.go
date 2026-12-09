package store

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// crab 23:10Z, mutant a: index.current never names a missing file. Swap to
// a generation that is not there is refused with a fix, and the pointer
// stays byte-identical, whatever the caller does.
func TestSwapRefusesAMissingGeneration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "muninn.db")
	d, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	d.Close()
	pointer := filepath.Join(filepath.Dir(path), "index.current")
	before, err := os.ReadFile(pointer)
	if err != nil {
		t.Fatal(err)
	}
	err = Swap(path, "index-000002.db")
	if err == nil {
		t.Fatal("Swap to index-000002.db, which does not exist, succeeded: index.current names a missing file")
	}
	if !strings.Contains(err.Error(), "\nfix: ") {
		t.Errorf("Swap's refusal names no fix: %v", err)
	}
	after, _ := os.ReadFile(pointer)
	if !bytes.Equal(before, after) {
		t.Errorf("after the refused Swap index.current is %q, want %q unchanged", after, before)
	}
	if _, err := os.Stat(pointer + ".tmp"); err == nil {
		t.Errorf("the refused Swap left %s.tmp", pointer)
	}
	// The generation present: Swap goes through.
	b, err := os.ReadFile(filepath.Join(filepath.Dir(path), strings.TrimSpace(string(before))))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(path), "index-000002.db"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Swap(path, "index-000002.db"); err != nil {
		t.Fatalf("Swap to an existing generation: %v", err)
	}
	if got, _ := Current(path); got != "index-000002.db" {
		t.Errorf("after Swap index.current names %q, want index-000002.db", got)
	}
}
