package ingest

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
)

// kavntb: JcodeFiles and so JcodeImportItems list files in ascending path
// order, never in map order.
func TestJcodeFilesAscending(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "projects"), 0o755)
	os.WriteFile(filepath.Join(dir, "global.json"), []byte(`{"memories":{}}`), 0o644)
	for i := 0; i < 12; i++ {
		os.WriteFile(filepath.Join(dir, "projects", string(rune('a'+i))+"x.json"), []byte(`{"memories":{}}`), 0o644)
	}
	files, err := JcodeFiles(dir, "jcode")
	if err != nil || len(files) != 13 {
		t.Fatalf("%d files, %v: want 13", len(files), err)
	}
	if !sort.SliceIsSorted(files, func(i, j int) bool { return files[i].Path < files[j].Path }) {
		t.Fatalf("not in ascending path order: %v", files)
	}
}
