package tui

import (
	"testing"

	"github.com/veridit/hug/muninn/internal/scopetest"
)

// The detail view reads the metadata of a memory that is a file (fr2205): the
// source path is the .md, not memories.json.
func TestNativeMetaReadsAMemoryFile(t *testing.T) {
	f := scopetest.New(t)
	f.Migrate(t)
	u, err := f.App.DB.Resolve(f.Units["Shared"].SID)
	if err != nil {
		t.Fatal(err)
	}
	meta, err := nativeMeta(f.App, u)
	if err != nil {
		t.Fatalf("nativeMeta: %v", err)
	}
	if meta.ID != u.Key || meta.Content != u.Body || meta.Created.IsZero() {
		t.Fatalf("meta %+v for unit %s", meta, u.Key)
	}
}
