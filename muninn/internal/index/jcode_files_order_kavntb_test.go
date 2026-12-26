package index_test

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"testing"

	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/store"
	"github.com/veridit/hug/muninn/internal/testutil"
)

// kavntb, crab's probe: a jcode memory dir with several project files must
// index the same every time. IndexJcode walked a map of files, so the order
// of files, and with it unit and concept ids and the "ascending id" visit
// order, changed per run (8 files: communities and search differed in 5 of 5
// repeat builds).
func TestSeveralJcodeFilesIndexTwiceSame(t *testing.T) {
	const files, builds = 8, 6
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "jc", "projects"), 0o755); err != nil {
		t.Fatal(err)
	}
	r := rand.New(rand.NewSource(5))
	for f := 0; f < files; f++ {
		mems := map[string]any{}
		for i := 0; i < 96/files; i++ {
			id := fmt.Sprintf("mem_%d_%02d", f, i)
			mems[id] = map[string]any{"id": id, "content": synthetic(r, f*12+i), "active": true, "category": "fact", "updated_at": "2026-12-01T00:00:00Z"}
		}
		b, _ := json.Marshal(map[string]any{"memories": mems})
		if err := os.WriteFile(filepath.Join(dir, "jc", "projects", fmt.Sprintf("p%d.json", f)), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var wantUnits, wantComm, wantSearch string
	for run := 0; run < builds; run++ {
		db, err := store.Open(filepath.Join(dir, fmt.Sprintf("r%d.db", run)))
		if err != nil {
			t.Fatal(err)
		}
		ix := &index.Indexer{DB: db, Embedder: &testutil.FakeEmbedder{Dim: 64}}
		o := index.Options{NativePath: filepath.Join(dir, "none.json"), Jcode: []index.JcodeSource{{Dir: filepath.Join(dir, "jc"), Prefix: "jcode"}}}
		if _, err := ix.Run(context.Background(), o); err != nil {
			t.Fatal(err)
		}
		units := dump(t, db, `SELECT id, sid, key FROM units ORDER BY id`)
		comm, se := dump(t, db, unitCommunitiesBySID), searchDump(t, db)
		db.Close()
		if units == "" || comm == "" {
			t.Fatalf("build %d: no units or communities: the test compares nothing", run)
		}
		if run == 0 {
			wantUnits, wantComm, wantSearch = units, comm, se
			continue
		}
		if units != wantUnits {
			t.Errorf("build %d: unit ids differ from build 0 (file order)", run)
		}
		if comm != wantComm {
			t.Errorf("build %d: unit_communities differ from build 0", run)
		}
		if se != wantSearch {
			t.Errorf("build %d: search answers differ from build 0", run)
		}
	}
}
