package ingest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A dry run counts what the real run counts: two items of one origin add one
// memory (crab review 7, small).
func TestMergeImportFilesDryRunCountsTwoItemsOfOneOriginOnce(t *testing.T) {
	native, _, _ := migrated(t, 1)
	now := time.Now()
	it := Imported{Origin: "repo:demo/same", Content: "synthetic text", Scope: "project:demo", Active: true, Created: now, Updated: now}
	dry, _, err := MergeImportFiles(native, []Imported{it, it}, true, nil)
	if err != nil {
		t.Fatal(err)
	}
	real, _, err := MergeImportFiles(native, []Imported{it, it}, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if dry.Added != 1 || dry != real {
		t.Fatalf("dry %+v, real %+v: want Added 1 in both", dry, real)
	}
}

// A memory file that exists and cannot be read is not "not there": the
// import stops, names the file and gives a fix, found by the import id, by
// the line id and by the origin.
func TestMergeImportFilesStopsOnAFileItCannotRead(t *testing.T) {
	for _, how := range []string{"import id", "line id", "origin"} {
		t.Run(how, func(t *testing.T) {
			native, _, s := migrated(t, 1)
			now := time.Now()
			it := Imported{Origin: "repo:demo/dmg", Content: "synthetic text", Scope: "project:demo", Active: true, Created: now, Updated: now}
			id := importID(it.Origin)
			var fi *FilesIndex
			switch how {
			case "line id":
				it.ID, id = "mem_00000000000000d1", "mem_00000000000000d1"
				it.Origin = "repo:demo/other"
			case "origin":
				fi = &FilesIndex{ByOrigin: func(string) ([]string, error) { return []string{id}, nil }, Consumed: func() (string, int64) { g, n, _ := s.JournalState(); return g, n }}
			}
			p, err := s.Path(id)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte("not a memory\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			before, _ := s.IDs()
			_, _, err = MergeImportFiles(native, []Imported{it}, false, fi)
			if err == nil || !strings.Contains(err.Error(), p) || !strings.Contains(err.Error(), "\nfix: ") {
				t.Fatalf("error %v: want the file %s and a fix: line", err, p)
			}
			if after, _ := s.IDs(); len(after) != len(before) {
				t.Fatalf("%d files before, %d after", len(before), len(after))
			}
		})
	}
}
