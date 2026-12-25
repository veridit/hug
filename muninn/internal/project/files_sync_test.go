package project

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/ingest"
)

// migratedStore is a store holding the given memories, moved to files.
func migratedStore(t *testing.T, mems ...ingest.NativeMemory) (store string, fs ingest.FileStore) {
	t.Helper()
	store = filepath.Join(t.TempDir(), "memories.json")
	if err := ingest.SaveNative(store, mems); err != nil {
		t.Fatal(err)
	}
	if _, err := ingest.MigrateToFiles(store); err != nil {
		t.Fatal(err)
	}
	return store, ingest.FileStore{Root: filepath.Join(filepath.Dir(store), "memories")}
}

func filesActive(t *testing.T, fs ingest.FileStore, scope string) []ingest.NativeMemory {
	t.Helper()
	all, _, err := fs.Scan()
	if err != nil {
		t.Fatal(err)
	}
	var out []ingest.NativeMemory
	for _, m := range all {
		if m.Scope == scope && m.Active {
			out = append(out, m)
		}
	}
	return out
}

// Sync on memory files (fr2205): a capture synced to the notes file and read
// back stays one memory; forgotten here, it stays forgotten through every
// later sync, and the file says so for other clones.
func TestSyncOnFilesKeepsAForgottenCaptureForgotten(t *testing.T) {
	repo := t.TempDir()
	p := Project{ID: "rc-demo", Label: "demo", Root: repo}
	now := time.Now().UTC()
	store, fs := migratedStore(t, ingest.NativeMemory{ID: "cap_0123456789abcdef", SID: "abc123", Content: "Run make check before pushing", Category: "fact", Scope: p.Scope(), Active: true, Strength: 1, Created: now, Updated: now, Origin: "capture:jcode:s:abc:0", Trust: "high"},
		ingest.NativeMemory{ID: "mem_00000000000000b2", SID: "bbb222", Content: "A plain memory without an origin", Category: "fact", Scope: p.Scope(), Active: true, Strength: 1, Created: now, Updated: now})
	for i := 0; i < 3; i++ {
		if _, err := Sync(p, store, false); err != nil {
			t.Fatalf("sync %d: %v", i+1, err)
		}
	}
	if got := filesActive(t, fs, p.Scope()); len(got) != 2 {
		t.Fatalf("after 3 syncs: %+v, want the two memories, no twins", got)
	}
	// MarkSynced gave the plain memory its repo origin, and no twin appeared.
	if plain, err := fs.Read("mem_00000000000000b2"); err != nil || plain.Origin != originFor(p, "mem_00000000000000b2") || plain.OriginHash == "" {
		t.Fatalf("plain memory after sync: origin %q hash %q (%v)", plain.Origin, plain.OriginHash, err)
	}
	if _, err := os.Stat(store); err == nil {
		t.Fatal("sync wrote memories.json on a migrated store")
	}
	if _, err := ingest.ForgetManyChangedWith(store, []string{"cap_0123456789abcdef"}, nil); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if _, err := Sync(p, store, false); err != nil {
			t.Fatal(err)
		}
	}
	got := filesActive(t, fs, p.Scope())
	if len(got) != 1 || got[0].ID != "mem_00000000000000b2" {
		t.Fatalf("after the forget and two syncs: %+v, want only the plain memory active", got)
	}
	lines, err := ReadFile(p.File())
	if err != nil || len(lines) != 2 {
		t.Fatalf("file lines %+v (%v)", lines, err)
	}
	for _, l := range lines {
		if l.ID == "cap_0123456789abcdef" && l.Active {
			t.Fatal("the file still says the forgotten capture is active")
		}
	}
}

// A memory that came from the repo and was forgotten here does not come back
// by a pull: not when the line is the same, not when upstream edited it
// (the local change, the forget, is kept), and not on any sync after.
func TestSyncOnFilesPullDoesNotResurrectAForgottenMemory(t *testing.T) {
	for _, upstreamEdit := range []bool{false, true} {
		name := "same line"
		if upstreamEdit {
			name = "edited upstream"
		}
		t.Run(name, func(t *testing.T) {
			repo := t.TempDir()
			p := Project{ID: "rc-pull", Label: "demo", Root: repo}
			store, fs := migratedStore(t)
			line := Line{ID: "mem_00000000000000f1", Content: "Synthetic pulled rule about quartz", Category: "fact", Active: true, Created: time.Now().UTC(), Updated: time.Now().UTC()}
			write := func(l Line) {
				t.Helper()
				if err := os.MkdirAll(filepath.Dir(p.File()), 0o755); err != nil {
					t.Fatal(err)
				}
				b, _ := json.Marshal(l)
				if err := os.WriteFile(p.File(), append(b, '\n'), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			write(line)
			st, err := Sync(p, store, false)
			if err != nil || st.Imported.Added != 1 {
				t.Fatalf("first pull: %+v %v", st.Imported, err)
			}
			got := filesActive(t, fs, p.Scope())
			if len(got) != 1 {
				t.Fatalf("after the pull: %+v", got)
			}
			if _, err := ingest.ForgetManyChangedWith(store, []string{got[0].ID}, nil); err != nil {
				t.Fatal(err)
			}
			pulled := line
			if upstreamEdit {
				pulled.Content, pulled.Updated = "Synthetic pulled rule about quartz, reworded upstream", time.Now().UTC()
			}
			write(pulled) // the pull: the file as the remote has it
			st, err = Sync(p, store, false)
			if err != nil {
				t.Fatal(err)
			}
			if n := len(filesActive(t, fs, p.Scope())); n != 0 {
				t.Fatalf("the pull brought the forgotten memory back (%d active)", n)
			}
			wantKept, wantUnchanged := 0, 1
			if upstreamEdit {
				wantKept, wantUnchanged = 1, 0
			}
			if st.Imported.LocalKept != wantKept || st.Imported.Unchanged != wantUnchanged {
				t.Fatalf("import stats %+v, want kept %d unchanged %d", st.Imported, wantKept, wantUnchanged)
			}
			if _, err := Sync(p, store, false); err != nil { // and the next sync, on the file it wrote
				t.Fatal(err)
			}
			all, _, _ := fs.Scan()
			n := 0
			for _, m := range all {
				if m.Scope == p.Scope() {
					n++
					if m.Active {
						t.Fatalf("active again after the second sync: %+v", m)
					}
				}
			}
			if n != 1 {
				t.Fatalf("%d memories of the project, want 1 (no twin)", n)
			}
		})
	}
}

// HeldLines reads the project's memories of memory files, one scope only.
func TestHeldLinesOnFiles(t *testing.T) {
	repo := t.TempDir()
	p := Project{ID: "rc-held", Label: "demo", Root: repo}
	now := time.Now().UTC()
	store, _ := migratedStore(t,
		ingest.NativeMemory{ID: "mem_00000000000000a1", SID: "aaa111", Content: "Someone prefers tabs in this repository", Category: "fact", Scope: p.Scope(), Active: true, Strength: 1, Created: now, Updated: now},
		ingest.NativeMemory{ID: "mem_00000000000000a2", SID: "aaa222", Content: "Other scope note", Category: "fact", Scope: "global", Active: true, Strength: 1, Created: now, Updated: now})
	g := &Gate{Terms: []string{"Someone"}}
	held, err := HeldLines(p, store, g, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(held) != 1 || held[0].ID != "mem_00000000000000a1" {
		t.Fatalf("held %+v, want the project's line that names a person", held)
	}
}
