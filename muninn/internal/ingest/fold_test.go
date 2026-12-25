package ingest

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/shortid"
)

// migrated gives a store of n memories already migrated; an older hug then
// writes memories.json with SaveNative, the code path it still runs.
func migrated(t *testing.T, n int) (native string, mems []NativeMemory, s FileStore) {
	t.Helper()
	native, mems = migFixture(t, n)
	if _, err := MigrateToFiles(native); err != nil {
		t.Fatal(err)
	}
	return native, mems, FileStore{Root: filesRoot(native)}
}

func journalIDs(t *testing.T, s FileStore) map[string]bool {
	t.Helper()
	_, ids, _, err := s.JournalFrom(0)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for _, id := range ids {
		out[id] = true
	}
	return out
}

func TestFoldInTakesAWriteOfAnOlderHug(t *testing.T) {
	native, _, s := migrated(t, 30)
	fresh := NativeMemory{ID: "mem_00000000000000aa", Content: "written by an older hug", Active: true, Created: time.Now().UTC(), Updated: time.Now().UTC()}
	if err := SaveNative(native, []NativeMemory{fresh}); err != nil { // missing = empty: it holds only its own
		t.Fatal(err)
	}
	rep, err := FoldIn(native)
	if err != nil {
		t.Fatal(err)
	}
	if m, err := s.Read(fresh.ID); err != nil || m.Content != fresh.Content {
		t.Fatalf("the older hug's memory is not a file after the fold: %v", err)
	}
	if rep.Folded != 1 {
		t.Errorf("folded %d, want 1", rep.Folded)
	}
	if _, err := os.Stat(native); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("memories.json is still there: %v", err)
	}
	if b, err := os.ReadFile(rep.Moved); err != nil || !strings.Contains(string(b), fresh.Content) {
		t.Errorf("the folded file %q is not kept (err %v)", rep.Moved, err)
	}
	if !strings.Contains(filepath.Base(rep.Moved), "memories.json.folded-") {
		t.Errorf("moved to %q, want memories.json.folded-UTC", rep.Moved)
	}
	if !journalIDs(t, s)[fresh.ID] {
		t.Error("the journal does not name the folded memory: the index would not see it")
	}
	// The small file did not delete the 30 others.
	if all, _ := s.List(); len(all) != 31 {
		t.Errorf("%d files after the fold, want 31: absent rows are not deletions", len(all))
	}
}

// crab hole 2: an import keeps the upstream time, so "newer than the
// migration" would drop it. The baseline (the dated backup) decides.
func TestFoldInTakesAnImportThatKeepsAnOlderTime(t *testing.T) {
	native, mems, s := migrated(t, 20)
	imp := NativeMemory{ID: "imp_00000000000000bb", Content: "imported, upstream time", Active: true, Origin: "engram:up1",
		Created: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), Updated: time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC)}
	edited := mems[4]
	edited.Content, edited.Updated = "edited by import", time.Date(2019, 1, 1, 0, 0, 0, 0, time.UTC) // older than the original
	wantSID := mems[4].SID
	edited.SID = shortid.Full(edited.ID)[:len(wantSID)+2] // an older hug may extend a short id; the file's stays
	if err := SaveNative(native, []NativeMemory{imp, edited}); err != nil {
		t.Fatal(err)
	}
	if _, err := FoldIn(native); err != nil {
		t.Fatal(err)
	}
	if m, err := s.Read(imp.ID); err != nil || m.Content != imp.Content {
		t.Errorf("the import with an old stamp was dropped: %v", err)
	}
	if m, _ := s.Read(edited.ID); m.Content != "edited by import" {
		t.Errorf("an edit with an old stamp was dropped: %q", m.Content)
	} else if m.SID != wantSID {
		t.Errorf("the edit changed the short id from %q to %q", wantSID, m.SID)
	}
}

// An older hug that loaded the whole file before the migration and saves it
// afterwards holds every row as it was: nothing of it may come back.
func TestFoldInOfAStaleFullSnapshotResurrectsAndOverwritesNothing(t *testing.T) {
	native, mems := migFixture(t, 25)
	stale, _ := LoadNative(native) // the older hug's copy in memory
	if _, err := MigrateToFiles(native); err != nil {
		t.Fatal(err)
	}
	s := FileStore{Root: filesRoot(native)}
	// This version meanwhile edits one memory and purges another.
	m, _ := s.Read(mems[2].ID)
	m.Content = "edited by the new version"
	if err := s.Write(m); err != nil {
		t.Fatal(err)
	}
	gone, _ := s.Path(mems[8].ID)
	if err := os.Remove(gone); err != nil {
		t.Fatal(err)
	}
	if err := SaveNative(native, stale); err != nil { // the older hug saves its stale snapshot
		t.Fatal(err)
	}
	rep, err := FoldIn(native)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Folded != 0 || rep.Conflicts != 0 {
		t.Errorf("folded %d, conflicts %d from a snapshot that changed nothing, want 0 and 0", rep.Folded, rep.Conflicts)
	}
	if got, _ := s.Read(mems[2].ID); got.Content != "edited by the new version" {
		t.Errorf("the stale row overwrote the new edit: %q", got.Content)
	}
	if _, err := s.Read(mems[8].ID); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a purged memory came back from a stale snapshot: %v", err)
	}
	if rep.Moved == "" {
		t.Error("the folded memories.json was not moved aside: it would be folded again")
	}
}

func TestFoldInWhenBothSidesChangedOneMemory(t *testing.T) {
	type side struct {
		retired bool
		updated time.Duration // after the original
		content string
	}
	for _, c := range []struct {
		name       string
		store, old side
		winner     string // "store" or "old"
	}{
		{"old retires, store edits", side{false, time.Hour, "store edit"}, side{true, 2 * time.Hour, "old retire"}, "old"},
		{"store retires, old edits later", side{true, time.Hour, "store retire"}, side{false, 5 * time.Hour, "old edit"}, "store"},
		{"both edit, old later", side{false, time.Hour, "store edit"}, side{false, 2 * time.Hour, "old edit"}, "old"},
		{"both edit, store later", side{false, 3 * time.Hour, "store edit"}, side{false, 2 * time.Hour, "old edit"}, "store"},
	} {
		t.Run(c.name, func(t *testing.T) {
			native, mems, s := migrated(t, 12)
			id := mems[0].ID // active in the fixture
			apply := func(m NativeMemory, sd side) NativeMemory {
				m.Content, m.Updated = sd.content, mems[0].Updated.Add(sd.updated)
				if sd.retired {
					m.Active = false
				}
				return m
			}
			if err := s.Write(apply(mems[0], c.store)); err != nil {
				t.Fatal(err)
			}
			if err := SaveNative(native, []NativeMemory{apply(mems[0], c.old)}); err != nil {
				t.Fatal(err)
			}
			rep, err := FoldIn(native)
			if err != nil {
				t.Fatal(err)
			}
			want, lose := c.store.content, c.old.content
			if c.winner == "old" {
				want, lose = c.old.content, c.store.content
			}
			if m, _ := s.Read(id); m.Content != want {
				t.Errorf("the file holds %q, want %q", m.Content, want)
			}
			if rep.Conflicts != 1 {
				t.Errorf("conflicts %d, want 1", rep.Conflicts)
			}
			kept, err := os.ReadFile(filepath.Join(s.Root, "_conflicts", id+".md"))
			if err != nil || !strings.Contains(string(kept), lose) {
				t.Errorf("the loser is not kept in _conflicts/%s.md (err %v)", id, err)
			}
		})
	}
}

// A memory the new version purged and an older hug edited does not come back,
// and the edit is kept.
func TestFoldInOfAnEditOfAPurgedMemoryKeepsItInConflicts(t *testing.T) {
	native, mems, s := migrated(t, 10)
	p, _ := s.Path(mems[1].ID)
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	e := mems[1]
	e.Content, e.Updated = "edited after the purge", e.Updated.Add(time.Hour)
	if err := SaveNative(native, []NativeMemory{e}); err != nil {
		t.Fatal(err)
	}
	rep, err := FoldIn(native)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Read(e.ID); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a purged memory was resurrected by an older hug's edit: %v", err)
	}
	if b, err := os.ReadFile(filepath.Join(s.Root, "_conflicts", e.ID+".md")); err != nil || !strings.Contains(string(b), "edited after the purge") || rep.Conflicts != 1 {
		t.Errorf("the edit is not kept in _conflicts (err %v, conflicts %d)", err, rep.Conflicts)
	}
}

func TestFoldInWithoutMemoriesJSONDoesNothingAndTakesNoLock(t *testing.T) {
	native, _, _ := migrated(t, 5)
	before := Loads.Load()
	rep, err := FoldIn(native)
	if err != nil || rep != (FoldReport{}) {
		t.Fatalf("fold with nothing to fold: %+v, %v", rep, err)
	}
	if Loads.Load() != before {
		t.Error("fold-in with no memories.json still loaded a store")
	}
	if _, err := os.Stat(native + ".lock"); err == nil {
		// the migration made it; the point is only that nothing waits
		release, ok, _ := tryLockFile(native + ".lock")
		if !ok {
			t.Error("memories.json.lock is held by a fold with nothing to do")
		} else {
			release()
		}
	}
}

func TestFoldInIsRepeatableAfterAKillBeforeTheMove(t *testing.T) {
	native, _, s := migrated(t, 10)
	fresh := NativeMemory{ID: "mem_00000000000000cc", Content: "once", Active: true, Created: time.Now().UTC(), Updated: time.Now().UTC()}
	if err := SaveNative(native, []NativeMemory{fresh}); err != nil {
		t.Fatal(err)
	}
	errKilled := errors.New("killed")
	migrateHook = func(stage string, n int) error {
		if stage == "fold-before-move" {
			return errKilled
		}
		return nil
	}
	_, err := FoldIn(native)
	migrateHook = func(string, int) error { return nil }
	if !errors.Is(err, errKilled) {
		t.Fatalf("kill did not stop the fold: %v", err)
	}
	if _, err := os.Stat(native); err != nil {
		t.Fatalf("memories.json moved before the fold finished: %v", err)
	}
	rep, err := FoldIn(native)
	if err != nil {
		t.Fatal(err)
	}
	if m, err := s.Read(fresh.ID); err != nil || m.Content != "once" {
		t.Errorf("after the kill and the second fold: %v", err)
	}
	if all, _ := s.List(); len(all) != 11 {
		t.Errorf("%d files, want 11 (no duplicate from folding twice, rep %+v)", len(all), rep)
	}
}
