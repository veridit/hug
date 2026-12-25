package run

import (
	"os"
	"os/exec"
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

	out, errOut, code := runCLI(t, "", "store", "--migrate", "--yes")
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
	if _, errOut, code := runCLI(t, "", "store", "--migrate", "--yes"); code != 0 { // forward again
		t.Fatal(errOut)
	}
	if err := os.Remove(store.MigratedMarker(dir)); err != nil {
		t.Fatal(err)
	}
	os.Remove(native)
	out, errOut, code = runCLI(t, "", "store", "--adopt")
	if code != 0 || !strings.Contains(out, "adopted") || !ingest.FilesMode(native) {
		t.Fatalf("adopt: code %d out %q err %q marker %v", code, out, errOut, ingest.FilesMode(native))
	}
}

// Moving a person's memories needs that person's yes: without --yes the command
// changes nothing and says what it would do (crab review 9).
func TestStoreMigrateWithoutYesChangesNothingAndSaysWhatItWouldDo(t *testing.T) {
	memHome(t)
	rememberN(t, 3)
	native := app.NativePath()
	before, err := os.ReadFile(native)
	if err != nil {
		t.Fatal(err)
	}
	out, errOut, code := runCLI(t, "", "store", "--migrate")
	all := out + errOut
	if code == 0 || !strings.Contains(all, "3 memories") || !strings.Contains(all, "memories.json.bak-") ||
		!strings.Contains(all, "fix: ask the person whose memories these are, then hug mem store --migrate --yes") {
		t.Fatalf("without --yes: code %d out %q err %q", code, out, errOut)
	}
	after, err := os.ReadFile(native)
	if err != nil || string(after) != string(before) || ingest.FilesMode(native) {
		t.Fatalf("without --yes something changed: %v marker %v", err, ingest.FilesMode(native))
	}
	if ids, _ := (ingest.FileStore{Root: filepath.Join(filepath.Dir(native), "memories")}).IDs(); len(ids) != 0 {
		t.Fatalf("without --yes %d files were written", len(ids))
	}
	if out, errOut, code := runCLI(t, "", "store", "--migrate", "--yes"); code != 0 {
		t.Fatalf("with --yes: %d %q %q", code, out, errOut)
	}
	if !ingest.FilesMode(native) {
		t.Fatal("no marker after --migrate --yes")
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
	if _, errOut, code := runCLI(t, "", "store", "--migrate", "--yes"); code != 0 {
		t.Fatal(errOut)
	}
	fs := ingest.FileStore{Root: filepath.Join(filepath.Dir(app.NativePath()), "memories")}
	ids, _ := fs.IDs()
	m, _ := fs.Read(ids[0])
	if err := os.Remove(mustPath(t, fs, m.ID)); err != nil {
		t.Fatal(err)
	}
	out, errOut, code := runCLI(t, "", "store", "--check")
	if code == 0 || !strings.Contains(out, m.ID+": no file") {
		t.Fatalf("check of a store with a file gone: code %d out %q", code, out)
	}
	// on a migrated store --migrate does nothing: the fix says what does.
	if strings.Contains(errOut, "fix: hug mem store --migrate") || !strings.Contains(errOut, "memories.json.bak-") {
		t.Fatalf("the fix: line of --check on a migrated store: %q", errOut)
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

// What a person who goes back really gets (crab review 9.3): after
// --export-json the next command of this hug must not fold memories.json in
// again and rename it away; the store is memories.json again, the files stay,
// and --migrate --yes can move it forward once more.
func TestExportJSONEndsFilesModeSoTheNextCommandDoesNotUndoIt(t *testing.T) {
	memHome(t)
	rememberN(t, 3)
	native := app.NativePath()
	dir := filepath.Dir(native)
	if _, errOut, code := runCLI(t, "", "store", "--migrate", "--yes"); code != 0 {
		t.Fatal(errOut)
	}
	if _, errOut, code := runCLI(t, "", "remember", "four written on files"); code != 0 {
		t.Fatal(errOut)
	}
	out, errOut, code := runCLI(t, "", "store", "--export-json")
	if code != 0 || !strings.Contains(out, "4 memories") || !strings.Contains(out, "next: ") {
		t.Fatalf("export: %d %q %q", code, out, errOut)
	}
	if ingest.FilesMode(native) {
		t.Fatal("the marker is still there after the export: the next command folds memories.json back")
	}
	// the next command of this hug leaves memories.json where an older hug reads it
	if out, _, _ := runCLI(t, "", "list"); strings.Count(out, "\n") < 4 {
		t.Fatalf("list after the export: %q", out)
	}
	b, err := os.ReadFile(native)
	if err != nil || !strings.Contains(string(b), "four written on files") {
		t.Fatalf("memories.json after the next command: %v %q", err, b)
	}
	if m, _ := filepath.Glob(filepath.Join(dir, "memories.json.folded-*")); len(m) != 0 {
		t.Fatalf("the export was folded away again: %v", m)
	}
	// a write now goes to memories.json, as an older hug would have it
	if _, errOut, code := runCLI(t, "", "remember", "five written after going back"); code != 0 {
		t.Fatal(errOut)
	}
	b, _ = os.ReadFile(native)
	if !strings.Contains(string(b), "five written after going back") {
		t.Fatal("a remember after the export did not go to memories.json")
	}
	if out, _, _ := runCLI(t, "", "search", "going back"); !strings.Contains(out, "five written") {
		t.Fatalf("search after going back: %q", out)
	}
	// and forward again: the files folder is still there, the move catches up.
	if out, errOut, code := runCLI(t, "", "store", "--migrate", "--yes"); code != 0 || !strings.Contains(out, "5 memories") {
		t.Fatalf("migrate again: %d %q %q", code, out, errOut)
	}
	if _, err := os.Stat(filepath.Join(dir, "memories", ".exported")); err == nil {
		t.Fatal("memories/.exported is still there after the files are the store again")
	}
	if out, _, _ := runCLI(t, "", "search", "going back"); !strings.Contains(out, "five written") {
		t.Fatalf("search after moving forward again: %q", out)
	}
}

// The real older hug, when HUG_OLD_HUG names one: after the export it finds
// every memory in memories.json, the ones written on files too.
func TestExportJSONAnOlderHugReadsWhatItGot(t *testing.T) {
	old := os.Getenv("HUG_OLD_HUG")
	if old == "" {
		t.Skip("HUG_OLD_HUG is not set: the real older binary is not available")
	}
	home := memHome(t)
	rememberN(t, 2)
	if _, errOut, code := runCLI(t, "", "store", "--migrate", "--yes"); code != 0 {
		t.Fatal(errOut)
	}
	runCLI(t, "", "remember", "three written on files about leeks")
	if _, errOut, code := runCLI(t, "", "store", "--export-json"); code != 0 {
		t.Fatal(errOut)
	}
	oldHug := func(args ...string) ([]byte, error) {
		cmd := exec.Command(old, append([]string{"mem"}, args...)...)
		for _, kv := range os.Environ() {
			if !strings.HasPrefix(kv, "HUG_OLD_HUG=") {
				cmd.Env = append(cmd.Env, kv)
			}
		}
		cmd.Env = append(cmd.Env, "HUG_HOME="+home)
		return cmd.CombinedOutput()
	}
	if b, err := oldHug("index"); err != nil {
		t.Fatalf("the older hug index after the export: %v\n%s", err, b)
	}
	b, err := oldHug("list")
	if err != nil || strings.Count(string(b), "memory number")+strings.Count(string(b), "leeks") < 3 {
		t.Fatalf("the older hug after the export: %v\n%s", err, b)
	}
}
