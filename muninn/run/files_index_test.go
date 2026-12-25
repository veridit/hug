package run

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/muninn/internal/app"
	"github.com/veridit/hug/muninn/internal/ingest"
)

// A memory file a person edits by hand has no journal line: only a walk of
// the files sees it, and hug mem index is that walk (fr2205 crab review 5.4).
func TestIndexFindsAHandEditedMemoryFile(t *testing.T) {
	memHome(t)
	rememberN(t, 2)
	if _, _, code := runCLI(t, "", "index"); code != 0 {
		t.Fatal("index failed")
	}
	if _, err := ingest.MigrateToFiles(app.NativePath()); err != nil {
		t.Fatal(err)
	}
	if _, _, code := runCLI(t, "", "index"); code != 0 {
		t.Fatal("index after the switch failed")
	}
	fs := ingest.FileStore{Root: filepath.Join(filepath.Dir(app.NativePath()), "memories")}
	ids, err := fs.IDs()
	if err != nil || len(ids) != 2 {
		t.Fatalf("files after the switch: %v %v", ids, err)
	}
	m, err := fs.Read(ids[0])
	if err != nil {
		t.Fatal(err)
	}
	m.Content += " handedited"
	if err := fs.Write(m); err != nil { // no journal line: a hand edit
		t.Fatal(err)
	}
	if out, _, _ := runCLI(t, "", "list", "--json"); strings.Contains(out, "handedited") {
		t.Fatal("step 0: the edit was visible before any pass")
	}
	if _, _, code := runCLI(t, "", "index"); code != 0 {
		t.Fatal("index failed")
	}
	if out, _, _ := runCLI(t, "", "list", "--json"); !strings.Contains(out, "handedited") {
		t.Fatalf("hug mem index did not find the hand-edited file: %s", out)
	}
}
