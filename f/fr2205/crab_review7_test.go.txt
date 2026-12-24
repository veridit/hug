package project

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/ingest"
)

// A memory whose file is damaged stops the sync before anything is written:
// it must not get a twin, and its line must stay in the shared notes file.
func TestCrabSyncWithADamagedMemoryFile(t *testing.T) {
	for _, own := range []bool{true, false} {
		name := map[bool]string{true: "written here", false: "pulled"}[own]
		t.Run(name, func(t *testing.T) {
			p := Project{ID: "rc-dmg", Label: "demo", Root: t.TempDir()}
			now := time.Now().UTC()
			var mems []ingest.NativeMemory
			if own {
				mems = append(mems, ingest.NativeMemory{ID: "mem_00000000000000c1", SID: "ccc111", Content: "Synthetic rule about slate", Category: "fact", Scope: p.Scope(), Active: true, Strength: 1, Created: now, Updated: now})
			}
			store, fs := migratedStore(t, mems...)
			if !own {
				b, _ := json.Marshal(Line{ID: "mem_00000000000000c1", Content: "Synthetic rule about slate", Category: "fact", Active: true, Created: now, Updated: now})
				if err := os.MkdirAll(filepath.Dir(p.File()), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p.File(), append(b, '\n'), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := Sync(p, store, false); err != nil {
				t.Fatal(err)
			}
			all, _, _ := fs.Scan()
			if len(all) != 1 {
				t.Fatalf("setup: %d memories", len(all))
			}
			file := ""
			filepath.Walk(fs.Root, func(path string, fi os.FileInfo, err error) error {
				if err == nil && !fi.IsDir() && filepath.Base(path) != "" && len(filepath.Base(path)) > len(all[0].ID) && filepath.Base(path)[:len(all[0].ID)] == all[0].ID {
					file = path
				}
				return nil
			})
			if file == "" {
				t.Fatal("no file found")
			}
			if err := os.WriteFile(file, []byte("not a memory\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			before, _ := os.ReadFile(p.File())
			ids, _ := fs.IDs()
			_, err := Sync(p, store, false)
			t.Logf("sync says: %v", err)
			if after, _ := os.ReadFile(p.File()); string(after) != string(before) {
				t.Errorf("the notes file changed:\nbefore %s\nafter  %s", before, after)
			}
			if now, _ := fs.IDs(); len(now) != len(ids) {
				t.Errorf("%d memory files before, %d after: a twin", len(ids), len(now))
			}
			if err == nil {
				t.Error("the sync did not say that a memory file is damaged")
			}
		})
	}
}
