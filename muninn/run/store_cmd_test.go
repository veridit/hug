package run

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/muninn/internal/app"
	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/store"
)

// hug mem store is the one place a person starts the move to memory files and
// the way back; every fix: line of the migration names one of its flags.
func TestStoreCommandMigratesChecksExportsAndAdopts(t *testing.T) {
	memHome(t)
	ids := rememberN(t, 3)
	if _, _, code := runCLI(t, "", "index"); code != 0 {
		t.Fatal("index failed")
	}
	native := app.NativePath()
	dir := filepath.Dir(native)

	out, errOut, code := runCLI(t, "", "store", "--migrate")
	if code != 0 || !strings.Contains(out, "3 memories") {
		t.Fatalf("migrate: code %d out %q err %q", code, out, errOut)
	}
	if !ingest.FilesMode(native) {
		t.Fatal("no marker after hug mem store --migrate")
	}
	if _, err := os.Stat(native); err == nil {
		t.Fatal("memories.json is still there after the switch")
	}
	// the index was built before the marker: a search right after finds a memory.
	if out, _, _ := runCLI(t, "", "search", "quartz"); !strings.Contains(out, "memory number") {
		t.Fatalf("search after the switch finds nothing: %q", out)
	}
	if out, errOut, code := runCLI(t, "", "store", "--check"); code != 0 || !strings.Contains(out, "no differences") {
		t.Fatalf("check: code %d %q %q", code, out, errOut)
	}

	// the way back
	out, errOut, code = runCLI(t, "", "store", "--export-json")
	if code != 0 || !strings.Contains(out, "3 memories") {
		t.Fatalf("export: code %d out %q err %q", code, out, errOut)
	}
	b, err := os.ReadFile(native)
	if err != nil || !strings.Contains(string(b), ids[0]) {
		t.Fatalf("memories.json after export: %v %q", err, b)
	}

	// a lost marker: adopt checks against the newest backup and writes it again.
	runCLI(t, "", "list") // the open folds the export back into the files
	if err := os.Remove(store.MigratedMarker(dir)); err != nil {
		t.Fatal(err)
	}
	os.Remove(native)
	out, errOut, code = runCLI(t, "", "store", "--adopt")
	if code != 0 || !strings.Contains(out, "adopted") || !ingest.FilesMode(native) {
		t.Fatalf("adopt: code %d out %q err %q marker %v", code, out, errOut, ingest.FilesMode(native))
	}
}

func TestStoreCommandWantsExactlyOneFlag(t *testing.T) {
	memHome(t)
	for _, args := range [][]string{{"store"}, {"store", "--check", "--adopt"}} {
		_, errOut, code := runCLI(t, "", args...)
		if code == 0 || !strings.Contains(errOut, "fix: hug mem store --check") {
			t.Fatalf("%v: code %d err %q", args, code, errOut)
		}
	}
}

func TestStoreCheckExitsNonZeroOnADifference(t *testing.T) {
	memHome(t)
	rememberN(t, 2)
	if _, errOut, code := runCLI(t, "", "store", "--migrate"); code != 0 {
		t.Fatal(errOut)
	}
	fs := ingest.FileStore{Root: filepath.Join(filepath.Dir(app.NativePath()), "memories")}
	ids, _ := fs.IDs()
	m, _ := fs.Read(ids[0])
	if err := os.Remove(mustPath(t, fs, m.ID)); err != nil {
		t.Fatal(err)
	}
	out, _, code := runCLI(t, "", "store", "--check")
	if code == 0 || !strings.Contains(out, m.ID+": no file") {
		t.Fatalf("check of a store with a file gone: code %d out %q", code, out)
	}
}

func mustPath(t *testing.T, fs ingest.FileStore, id string) string {
	t.Helper()
	p, err := fs.Path(id)
	if err != nil {
		t.Fatal(err)
	}
	return p
}
