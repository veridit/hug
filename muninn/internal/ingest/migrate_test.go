package ingest

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/internal/flock"
	"github.com/veridit/hug/muninn/internal/store"
	"github.com/veridit/hug/muninn/internal/trigger"
)

// synthetic fixtures only: no text of a real memory is ever used here.
func migFixture(t *testing.T, n int) (native string, mems []NativeMemory) {
	t.Helper()
	dir := t.TempDir()
	native = filepath.Join(dir, "memories.json")
	base := time.Date(2026, 11, 1, 8, 0, 0, 0, time.UTC)
	for i := 0; i < n; i++ {
		m := NativeMemory{ID: fmt.Sprintf("mem_%016x", i+1), Content: fmt.Sprintf("synthetic memory %d\r\nline two --- not a fence\n---\nend", i),
			Category: "fact", Scope: "global", Active: true, Strength: i % 5,
			Created: base.Add(time.Duration(i) * time.Minute), Updated: base.Add(time.Duration(i)*time.Minute + time.Second)}
		switch i % 7 {
		case 1:
			m.Origin, m.OriginHash = fmt.Sprintf("engram:s%d", i), "h"
		case 2:
			m.Trigger = &trigger.Trigger{When: "editing go"}
			m.Tags = []string{"x", "y"}
		case 3:
			m.Active, m.RetiredInto = false, "mem_0000000000000001"
		case 4:
			m.Content = strings.TrimSuffix(m.Content, "end") // no final newline either way
		}
		mems = append(mems, m)
	}
	if err := SaveNative(native, mems); err != nil {
		t.Fatal(err)
	}
	return native, mems
}

func filesRoot(native string) string { return filepath.Join(filepath.Dir(native), "memories") }

func asJSON(t *testing.T, m NativeMemory) string {
	t.Helper()
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// sameMemories compares by ID and by every field (the JSON of each).
func sameMemories(t *testing.T, got, want []NativeMemory) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%d memories, want %d", len(got), len(want))
	}
	w := map[string]string{}
	for _, m := range want {
		w[m.ID] = asJSON(t, m)
	}
	for _, m := range got {
		if w[m.ID] == "" {
			t.Fatalf("memory %s is not in the source", m.ID)
		}
		if g := asJSON(t, m); g != w[m.ID] {
			t.Fatalf("memory %s differs:\n got  %s\n want %s", m.ID, g, w[m.ID])
		}
	}
}

func TestMigrateCopiesEveryMemoryAndRetiresTheFile(t *testing.T) {
	native, _ := migFixture(t, 120)
	orig, _ := os.ReadFile(native)
	want, err := LoadNative(native)
	if err != nil {
		t.Fatal(err)
	}
	rep, err := MigrateToFiles(native)
	if err != nil {
		t.Fatal(err)
	}
	got, err := FileStore{Root: filesRoot(native)}.List()
	if err != nil {
		t.Fatal(err)
	}
	sameMemories(t, got, want)
	if rep.Count != 120 {
		t.Errorf("report count %d, want 120", rep.Count)
	}
	if _, err := os.Stat(native); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("memories.json still there after the switch: %v", err)
	}
	if b, err := os.ReadFile(rep.Backup); err != nil || !bytes.Equal(b, orig) {
		t.Errorf("backup %q is not byte-identical to the source (err %v)", rep.Backup, err)
	}
	if !strings.HasPrefix(filepath.Base(rep.Backup), "memories.json.bak-") {
		t.Errorf("backup name %q, want memories.json.bak-DATE", rep.Backup)
	}
	if _, err := os.Stat(store.MigratedMarker(filepath.Dir(native))); err != nil {
		t.Errorf("no .migrated marker: %v", err)
	}
	// Running it again is a no-op, not a second backup.
	rep2, err := MigrateToFiles(native)
	if err != nil || rep2.Backup != "" {
		t.Errorf("second run: backup %q err %v, want nothing to do", rep2.Backup, err)
	}
}

func TestMigrateKeepsServingMemoriesJSONAndTakesNoLockWhileCopying(t *testing.T) {
	native, _ := migFixture(t, 60)
	var seen int
	migrateHook = func(stage string, n int) error {
		if stage != "copy" || n != 30 {
			return nil
		}
		seen++
		if _, err := os.Stat(native); err != nil {
			t.Errorf("memories.json is gone in the middle of the copy: %v", err)
		}
		if _, err := os.Stat(store.MigratedMarker(filepath.Dir(native))); err == nil {
			t.Error("the switch marker exists in the middle of the copy")
		}
		release, ok, err := flock.TryAcquire(native + ".lock")
		if err != nil || !ok {
			t.Errorf("memories.json.lock is held while copying (ok=%v err=%v): an older hug's write would wait", ok, err)
		} else {
			release()
		}
		return nil
	}
	defer func() { migrateHook = func(string, int) error { return nil } }()
	if _, err := MigrateToFiles(native); err != nil {
		t.Fatal(err)
	}
	if seen != 1 {
		t.Fatalf("the copy hook ran %d times, want 1", seen)
	}
}

func TestMigrateCopiesWhatChangedWhileItCopied(t *testing.T) {
	native, mems := migFixture(t, 80)
	migrateHook = func(stage string, n int) error {
		if stage != "copy" || n != 40 {
			return nil
		}
		// An older hug, still running, writes the way it always did.
		return UpdateNative(native, func(ms []NativeMemory) ([]NativeMemory, bool, error) {
			out := []NativeMemory{}
			for _, m := range ms {
				switch m.ID {
				case mems[5].ID: // forgotten
					continue
				case mems[6].ID: // edited
					m.Content, m.Updated = "edited meanwhile", m.Updated.Add(time.Hour)
				}
				out = append(out, m)
			}
			out = append(out, NativeMemory{ID: "mem_00000000000000ff", Content: "added meanwhile", Active: true, Created: time.Now().UTC(), Updated: time.Now().UTC()})
			return out, true, nil
		})
	}
	defer func() { migrateHook = func(string, int) error { return nil } }()
	rep, err := MigrateToFiles(native)
	if err != nil {
		t.Fatal(err)
	}
	s := FileStore{Root: filesRoot(native)}
	got, _ := s.List()
	if len(got) != 80 {
		t.Fatalf("%d files, want 80 (80 - 1 forgotten + 1 added)", len(got))
	}
	if _, err := s.Read(mems[5].ID); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the forgotten memory is still a file: %v", err)
	}
	if m, _ := s.Read(mems[6].ID); m.Content != "edited meanwhile" {
		t.Errorf("the edit made during the copy is lost: %q", m.Content)
	}
	if m, err := s.Read("mem_00000000000000ff"); err != nil || m.Content != "added meanwhile" {
		t.Errorf("the memory added during the copy is lost: %v", err)
	}
	// Under the lock only the three changed ones were touched: not 80.
	if rep.LockedWrites != 3 || rep.LockedReads > 3 {
		t.Errorf("under the lock: %d writes %d reads, want 3 writes and at most 3 reads (only what changed)", rep.LockedWrites, rep.LockedReads)
	}
}

func TestMigrateResumesAfterAKillAtEveryStage(t *testing.T) {
	for _, kill := range []struct {
		stage string
		n     int
	}{{"copy", 1}, {"copy", 33}, {"verify", 10}, {"before-lock", 0}, {"before-rename", 0}, {"after-rename", 0}} {
		t.Run(fmt.Sprintf("%s-%d", kill.stage, kill.n), func(t *testing.T) {
			native, _ := migFixture(t, 50)
			want, _ := LoadNative(native)
			orig, _ := os.ReadFile(native)
			errKilled := errors.New("killed")
			migrateHook = func(stage string, n int) error {
				if stage == kill.stage && n == kill.n {
					return errKilled
				}
				return nil
			}
			_, err := MigrateToFiles(native)
			migrateHook = func(string, int) error { return nil }
			if !errors.Is(err, errKilled) {
				t.Fatalf("the kill at %s %d did not stop the run: %v", kill.stage, kill.n, err)
			}
			if _, err := MigrateToFiles(native); err != nil {
				t.Fatalf("the run after the kill: %v", err)
			}
			got, _ := FileStore{Root: filesRoot(native)}.List()
			sameMemories(t, got, want)
			baks, _ := filepath.Glob(filepath.Join(filepath.Dir(native), "memories.json.bak-*"))
			if len(baks) != 1 {
				t.Fatalf("%d backups, want 1: %v", len(baks), baks)
			}
			if b, err := os.ReadFile(baks[0]); err != nil || !bytes.Equal(b, orig) {
				t.Errorf("backup %q is not the source (err %v)", baks[0], err)
			}
			if _, err := os.Stat(store.MigratedMarker(filepath.Dir(native))); err != nil {
				t.Errorf("no marker after the resumed run: %v", err)
			}
			if _, err := os.Stat(native); err == nil {
				t.Error("memories.json still there after the resumed run")
			}
		})
	}
}

func TestMigrateRefusesASecondRunAtTheSameTime(t *testing.T) {
	native, _ := migFixture(t, 20)
	var inner error
	migrateHook = func(stage string, n int) error {
		if stage == "copy" && n == 10 {
			_, inner = MigrateToFiles(native)
		}
		return nil
	}
	defer func() { migrateHook = func(string, int) error { return nil } }()
	if _, err := MigrateToFiles(native); err != nil {
		t.Fatal(err)
	}
	if inner == nil || !strings.Contains(inner.Error(), "\nfix: ") {
		t.Errorf("a second migration at the same time: %v, want a refusal with a fix: line", inner)
	}
}

func TestMigrateStopsOnAnyDifferenceAndChangesNothing(t *testing.T) {
	native, _ := migFixture(t, 40)
	orig, _ := os.ReadFile(native)
	migrateHook = func(stage string, n int) error {
		if stage != "verify" || n != 5 {
			return nil
		}
		// A file that no longer equals its source row (disk fault, another writer).
		s := FileStore{Root: filesRoot(native)}
		m, _ := s.Read("mem_0000000000000021")
		m.Content += " corrupted"
		return s.Write(m)
	}
	defer func() { migrateHook = func(string, int) error { return nil } }()
	_, err := MigrateToFiles(native)
	if err == nil || !strings.Contains(err.Error(), "\nfix: ") {
		t.Fatalf("a differing file was not refused with a fix: line: %v", err)
	}
	if b, rerr := os.ReadFile(native); rerr != nil || !bytes.Equal(b, orig) {
		t.Errorf("memories.json was changed or removed after a failed verify (%v)", rerr)
	}
	if _, err := os.Stat(store.MigratedMarker(filepath.Dir(native))); err == nil {
		t.Error("the marker was written after a failed verify")
	}
}

func tryLockFile(p string) (func(), bool, error) { return flock.TryAcquire(p) }

// A killed run copied a memory that an older hug forgets before the next
// run: the next run does not keep its file.
func TestMigrateDropsTheCopyOfAMemoryForgottenAfterAKill(t *testing.T) {
	native, mems := migFixture(t, 30)
	errKilled := errors.New("killed")
	migrateHook = func(stage string, n int) error {
		if stage == "copy" && n == 20 {
			return errKilled
		}
		return nil
	}
	_, err := MigrateToFiles(native)
	migrateHook = func(string, int) error { return nil }
	if !errors.Is(err, errKilled) {
		t.Fatal(err)
	}
	forgotten := mems[3].ID // copied by the killed run
	if err := UpdateNative(native, func(ms []NativeMemory) ([]NativeMemory, bool, error) {
		var out []NativeMemory
		for _, m := range ms {
			if m.ID != forgotten {
				out = append(out, m)
			}
		}
		return out, true, nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := MigrateToFiles(native); err != nil {
		t.Fatal(err)
	}
	if _, err := (FileStore{Root: filesRoot(native)}).Read(forgotten); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the forgotten memory is still a file: %v", err)
	}
	// The migration deletes no memory file: the copy is kept aside.
	if kept, _ := filepath.Glob(filepath.Join(filesRoot(native), "_stale-*", forgotten+".md")); len(kept) != 1 {
		t.Errorf("the forgotten memory's copy is not in memories/_stale-*/ (%v)", kept)
	}
}

// The lock is held for a fraction of the migration: the copy and verify of
// 22k memories run without it. Ratio, never an absolute time.
func TestMigrateBenchLockHeldIsAFractionOfTheRun(t *testing.T) {
	if os.Getenv("HUG_BENCH") == "" {
		t.Skip("HUG_BENCH=1 runs the benchmark tests")
	}
	native, _ := migFixture(t, 22064)
	start := time.Now()
	rep, err := MigrateToFiles(native)
	if err != nil {
		t.Fatal(err)
	}
	total := time.Since(start)
	t.Logf("22064 memories: run %v, memories.json.lock held %v (%d reads, %d writes under it)", total, rep.LockHeld, rep.LockedReads, rep.LockedWrites)
	if rep.LockHeld*10 > total {
		t.Errorf("the lock was held %v of a %v run: more than a tenth", rep.LockHeld, total)
	}
}

// crab 4/5: an existing backup is never replaced; a taken name makes another.
func TestMigrateNeverReplacesABackup(t *testing.T) {
	native, _ := migFixture(t, 10)
	taken := filepath.Join(filepath.Dir(native), "memories.json.bak-"+time.Now().UTC().Format("20060102"))
	if err := os.WriteFile(taken, []byte("an earlier backup\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// An existing backup alone does not make it a store with memory files.
	rep, err := MigrateToFiles(native)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(taken); string(b) != "an earlier backup\n" {
		t.Errorf("the earlier backup was replaced: %q", b)
	}
	if rep.Backup == taken || rep.Backup == "" {
		t.Errorf("new backup %q, want another name", rep.Backup)
	}
	if b, _ := os.ReadFile(rep.Backup); !strings.Contains(string(b), "synthetic memory 0") {
		t.Error("the new backup does not hold the source")
	}
}

// The state with neither store never exists: at the marker memories.json is
// still there, and a kill after it leaves one equal to its baseline.
func TestMigrateNeverLeavesNeitherStore(t *testing.T) {
	native, _ := migFixture(t, 10)
	migrateHook = func(stage string, n int) error {
		if stage == "after-rename" { // the marker is written; memories.json not yet removed
			if !fileExists(native) || !fileExists(store.MigratedMarker(filepath.Dir(native))) {
				t.Error("at the marker memories.json or the marker is missing")
			}
			if baks, _ := filepath.Glob(native + ".bak-*"); len(baks) != 1 {
				t.Errorf("backups at the marker: %v, want 1", baks)
			}
			return errors.New("killed")
		}
		return nil
	}
	defer func() { migrateHook = func(string, int) error { return nil } }()
	if _, err := MigrateToFiles(native); err == nil {
		t.Fatal("want the kill")
	}
	migrateHook = func(string, int) error { return nil }
	fr, err := FoldIn(native)
	if err != nil || fr.Folded != 0 || fr.Conflicts != 0 {
		t.Errorf("a memories.json equal to its baseline folded %+v (%v), want nothing", fr, err)
	}
}

// crab 7: one sync of the filesystem before the switch.
func TestMigrateSyncsBeforeTheMarker(t *testing.T) {
	native, _ := migFixture(t, 10)
	ran := false
	migrateHook = func(stage string, n int) error {
		if stage == "sync" {
			ran = true
			if fileExists(store.MigratedMarker(filepath.Dir(native))) {
				t.Error("the marker exists before the sync")
			}
		}
		return nil
	}
	defer func() { migrateHook = func(string, int) error { return nil } }()
	if _, err := MigrateToFiles(native); err != nil {
		t.Fatal(err)
	}
	if !ran {
		t.Error("no sync stage before the marker")
	}
}

// crab 2 and d: files without a marker or a migration in progress, or a
// memories.json that is missing while files or backups exist, is not a new
// store: stop with a fix, delete nothing.
func TestMigrateStopsWhenTheStateIsNotANewStore(t *testing.T) {
	t.Run("files without marker", func(t *testing.T) {
		native, _ := migFixture(t, 12)
		if _, err := MigrateToFiles(native); err != nil {
			t.Fatal(err)
		}
		os.Remove(store.MigratedMarker(filepath.Dir(native)))
		_, err := MigrateToFiles(native)
		if err == nil || !strings.Contains(err.Error(), "\nfix: ") {
			t.Fatalf("want a refusal with a fix: line, got %v", err)
		}
		if got, _ := (FileStore{Root: filesRoot(native)}).List(); len(got) != 12 {
			t.Errorf("%d files, want 12", len(got))
		}
	})
	t.Run("files and a memories.json, no marker", func(t *testing.T) {
		native, _ := migFixture(t, 12)
		rep, err := MigrateToFiles(native)
		if err != nil {
			t.Fatal(err)
		}
		os.Remove(store.MigratedMarker(filepath.Dir(native)))
		if err := os.Link(rep.Backup, native); err != nil { // an old memories.json came back
			t.Fatal(err)
		}
		_, err = MigrateToFiles(native)
		if err == nil || !strings.Contains(err.Error(), "\nfix: ") {
			t.Fatalf("files without a marker beside a memories.json: %v, want a refusal", err)
		}
		if got, _ := (FileStore{Root: filesRoot(native)}).List(); len(got) != 12 {
			t.Errorf("%d files, want 12", len(got))
		}
	})
	t.Run("memories.json missing, backup exists", func(t *testing.T) {
		native, _ := migFixture(t, 12)
		if err := os.Rename(native, native+".bak-20260101"); err != nil {
			t.Fatal(err)
		}
		_, err := MigrateToFiles(native)
		if err == nil || !strings.Contains(err.Error(), "\nfix: ") {
			t.Fatalf("a missing memories.json beside a backup is not a new store: %v", err)
		}
		if fileExists(store.MigratedMarker(filepath.Dir(native))) {
			t.Error("a marker was written")
		}
	})
	t.Run("truly new", func(t *testing.T) {
		dir := t.TempDir()
		rep, err := MigrateToFiles(filepath.Join(dir, "memories.json"))
		if err != nil || rep.Count != 0 {
			t.Fatalf("a new store: %+v %v", rep, err)
		}
		if !fileExists(store.MigratedMarker(dir)) {
			t.Error("no marker for a new store")
		}
	})
}

// crab review 2, fix 3: .migrating is written only after rules c and d have
// passed, and a leftover one is removed on the migrated path; else a leftover
// file makes a lost marker look like a resumed run and skips rule c.
func TestMigrateWritesTheStateFileOnlyAfterTheRulesPassed(t *testing.T) {
	root := func(native string) string { return filepath.Join(filesRoot(native), ".migrating") }
	t.Run("refusal c leaves none", func(t *testing.T) {
		native, _ := migFixture(t, 12)
		if _, err := MigrateToFiles(native); err != nil {
			t.Fatal(err)
		}
		os.Remove(store.MigratedMarker(filepath.Dir(native)))
		if _, err := MigrateToFiles(native); err == nil {
			t.Fatal("want the refusal of rule c")
		}
		if fileExists(root(native)) {
			t.Error("rule c refused but memories/.migrating was written")
		}
	})
	t.Run("refusal d leaves none", func(t *testing.T) {
		native, _ := migFixture(t, 12)
		os.Rename(native, native+".bak-20260101")
		if _, err := MigrateToFiles(native); err == nil {
			t.Fatal("want the refusal of rule d")
		}
		if fileExists(root(native)) {
			t.Error("rule d refused but memories/.migrating was written")
		}
	})
	t.Run("leftover removed on the migrated path, a lost marker is still refused", func(t *testing.T) {
		native, _ := migFixture(t, 12)
		if _, err := MigrateToFiles(native); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(root(native), []byte("{\"started\":\"2026-01-01T00:00:00Z\"}\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := MigrateToFiles(native); err != nil {
			t.Fatal(err)
		}
		if fileExists(root(native)) {
			t.Error("the migrated path left memories/.migrating")
		}
		os.Remove(store.MigratedMarker(filepath.Dir(native)))
		if _, err := MigrateToFiles(native); err == nil {
			t.Error("a lost marker was taken for a resumed run")
		}
	})
}
