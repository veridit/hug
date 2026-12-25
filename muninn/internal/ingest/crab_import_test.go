package ingest

import (
	"testing"
	"time"
)

// A memory forgotten here is found again by the id an import gives it even
// when the index knows nothing of it (it lags, or it is damaged): the same
// line pulled again is unchanged and adds no twin.
func TestMergeImportFilesFindsAForgottenMemoryWithoutTheIndex(t *testing.T) {
	native, _, s := migrated(t, 1)
	blind := &FilesIndex{
		ByOrigin: func(string) ([]string, error) { return nil, nil },
		// The index has read the whole journal: the tail is empty too.
		Consumed: func() (string, int64) { g, n, _ := s.JournalState(); return g, n },
	}
	items := []Imported{{Origin: "repo:demo/mem_x", Content: "synthetic pulled text", Category: "fact", Scope: "project:demo", Active: true, Created: time.Now(), Updated: time.Now()}}
	st, written, err := MergeImportFiles(native, items, false, blind)
	if err != nil || st.Added != 1 || len(written) != 1 {
		t.Fatalf("first: %+v %v", st, err)
	}
	if _, err := ForgetManyChangedWith(native, []string{written[0].ID}, nil); err != nil {
		t.Fatal(err)
	}
	st, written, err = MergeImportFiles(native, items, false, blind)
	if err != nil || st.Added != 0 || st.Unchanged != 1 || len(written) != 0 {
		t.Fatalf("second pull: %+v written %d err %v, want unchanged and nothing written", st, len(written), err)
	}
	if m, err := s.Read(importID("repo:demo/mem_x")); err != nil || m.Active {
		t.Fatalf("the forgotten memory is %+v (%v), want inactive", m, err)
	}
}

// An item that cannot be imported (it would cross a client boundary) stops
// the call before any file is written, the earlier items too.
func TestMergeImportFilesWritesNothingWhenAnItemIsRefused(t *testing.T) {
	native, _, s := migrated(t, 1)
	now := time.Now()
	first := []Imported{{Origin: "repo:client:a:p/x", Content: "synthetic text one", Scope: "client:a:p", Active: true, Created: now, Updated: now}}
	if _, _, err := MergeImportFiles(native, first, false, nil); err != nil {
		t.Fatal(err)
	}
	before, _ := s.IDs()
	items := []Imported{
		{Origin: "repo:demo/new", Content: "synthetic text two", Scope: "project:demo", Active: true, Created: now, Updated: now},
		{Origin: "repo:client:a:p/x", Content: "synthetic text one, moved to another client", Scope: "client:b:p", Active: true, Created: now, Updated: now},
	}
	if _, _, err := MergeImportFiles(native, items, false, nil); err == nil {
		t.Fatal("an import across a client boundary was accepted")
	}
	if after, _ := s.IDs(); len(after) != len(before) {
		t.Fatalf("%d files before, %d after a refused call: the first item was written", len(before), len(after))
	}
}
