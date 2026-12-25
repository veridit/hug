package daemon

import (
	"path/filepath"
	"testing"

	"github.com/veridit/hug/muninn/internal/index"
)

// In files mode NativePath is empty and filepath.Dir("") is ".": the daemon
// watched its own working folder. It watches the memory files' folder, where
// the journal is (fr2205 crab review 5.5).
func TestWatchesTheFilesFolderInFilesMode(t *testing.T) {
	root := filepath.Join(t.TempDir(), "memories")
	if got := nativeDir(index.Options{FilesRoot: root}); got != root {
		t.Fatalf("files mode watches %q, want %q", got, root)
	}
	native := filepath.Join(t.TempDir(), "memories.json")
	if got := nativeDir(index.Options{NativePath: native}); got != filepath.Dir(native) {
		t.Fatalf("legacy mode watches %q, want %q", got, filepath.Dir(native))
	}
}
