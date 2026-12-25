package app_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/internal/flock"
	"github.com/veridit/hug/muninn/internal/app"
	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/scopetest"
	"github.com/veridit/hug/muninn/internal/shortid"
)

// memoryBytes is every memory file of the store, by path.
func memoryBytes(t *testing.T) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	root := filesOfFixture().Root
	err := filepath.Walk(root, func(p string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() || !strings.HasSuffix(p, ".md") {
			return err
		}
		b, e := os.ReadFile(p)
		out[p] = b
		return e
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func sameBytes(a, b map[string][]byte) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if !bytes.Equal(v, b[k]) {
			return false
		}
	}
	return true
}

// Tidy (placement) on memory files: a dry run writes nothing, an apply moves
// the native memory (same id and short id) and copies the upstream one with a
// detached identity, the backup names no memories.json, and undo by rescope
// still works.
func TestTidyApplyOnAMigratedStore(t *testing.T) {
	f := scopetest.New(t)
	f.Migrate(t)
	ctx := context.Background()
	native, up := f.Units["Shared"], f.Units["OutsideNote"]
	p := reviewedPlan(native, up)
	before := memoryBytes(t)
	dry, err := f.App.ApplyTidy(ctx, p, "", true)
	if err != nil || len(dry.Moves) != 2 || dry.Backup != "" {
		t.Fatalf("dry=%+v err=%v", dry, err)
	}
	if !sameBytes(before, memoryBytes(t)) {
		t.Fatal("dry run wrote memory files")
	}
	result, err := f.App.ApplyTidy(ctx, p, "", false)
	if err != nil || len(result.Moves) != 2 {
		t.Fatalf("result=%+v err=%v", result, err)
	}
	if _, err := os.Stat(app.NativePath()); err == nil {
		t.Fatal("tidy wrote memories.json on a migrated store")
	}
	moved := readFile(t, native.Key)
	if moved.Scope != "client:other" || !moved.Active || moved.SID != native.SID && moved.SID != "" {
		t.Fatalf("native memory after tidy: %+v", moved)
	}
	copyMem := readFile(t, result.Moves[1].Ref)
	if copyMem.Scope != "client:other" || copyMem.Content != up.Body || !copyMem.Active || copyMem.Origin != "tidy:"+up.Origin {
		t.Fatalf("copy of the upstream memory: %+v", copyMem)
	}
	u, err := f.App.DB.Resolve(result.Moves[1].Ref)
	if err != nil || u.Scope != "client:other" || u.SID == up.SID || !f.App.DB.IsSuppressed(up.SID) {
		t.Fatalf("index after tidy: %+v err=%v suppressed=%v", u, err, f.App.DB.IsSuppressed(up.SID))
	}
	if _, err := os.Stat(filepath.Join(result.Backup, "files.json")); err != nil {
		t.Fatalf("no backup of the files: %v", err)
	}
	b := f.App.Bound("", f.Cwd)
	for i, un := range []struct{ scope string }{{native.Scope}, {up.Scope}} {
		if _, err = b.Rescope(ctx, f.App, result.Moves[i].Ref, un.scope, true); err != nil {
			t.Fatalf("undo by rescope %d: %v", i, err)
		}
	}
	if got := readFile(t, native.Key); got.Scope != native.Scope {
		t.Fatalf("undone native scope %q, want %q", got.Scope, native.Scope)
	}
}

// A failed apply puts every memory back: the moved file as it was, the copy
// retired (no file is deleted), nothing suppressed.
func TestTidyFailureRestoresMemoryFiles(t *testing.T) {
	f := scopetest.New(t)
	f.Migrate(t)
	p := reviewedPlan(f.Units["Shared"], f.Units["OutsideNote"])
	before := memoryBytes(t)
	if _, err := f.App.DB.Exec(`CREATE TRIGGER mem.tidy_files_failure BEFORE INSERT ON suppressed BEGIN SELECT RAISE(FAIL,'synthetic suppression failure'); END`); err != nil {
		t.Fatal(err)
	}
	result, err := f.App.ApplyTidy(context.Background(), p, "", false)
	if err == nil || len(result.Moves) != 0 {
		t.Fatalf("result=%+v err=%v", result, err)
	}
	after := memoryBytes(t)
	for path, b := range before {
		if !bytes.Equal(after[path], b) {
			t.Fatalf("%s was not restored", path)
		}
	}
	for path := range after {
		if _, ok := before[path]; ok {
			continue
		}
		m, e := ingest.ReadMemoryFile(path)
		if e != nil || m.Active {
			t.Fatalf("the copy %s is %+v (%v), want a retired file", path, m, e)
		}
	}
	if f.App.DB.IsSuppressed(f.Units["OutsideNote"].SID) {
		t.Fatal("failed apply left a suppression")
	}
	if u, err := f.App.DB.Resolve(f.Units["Shared"].SID); err != nil || u.Scope != "global" {
		t.Fatalf("the native memory after a failed apply: %+v %v", u, err)
	}
}

// A memory file edited behind the index is not moved on a stale plan.
func TestTidyRefusesAFileEditedBehindTheIndex(t *testing.T) {
	f := scopetest.New(t)
	f.Migrate(t)
	p := reviewedPlan(f.Units["Shared"])
	m := readFile(t, f.Units["Shared"].Key)
	m.Content = "changed since indexing"
	if err := filesOfFixture().WriteJournaled(m); err != nil {
		t.Fatal(err)
	}
	before := memoryBytes(t)
	if _, err := f.App.ApplyTidy(context.Background(), p, "", false); err == nil {
		t.Fatal("an edit behind the index was accepted")
	}
	if !sameBytes(before, memoryBytes(t)) {
		t.Fatal("the refused apply wrote a file")
	}
}

// A tidy copy that already exists as a file stops the apply.
func TestTidyRefusesAnExistingCopyOnFiles(t *testing.T) {
	f := scopetest.New(t)
	f.Migrate(t)
	p := reviewedPlan(f.Units["OutsideNote"])
	if _, _, err := ingest.MergeImportFiles(app.NativePath(), []ingest.Imported{{Origin: "tidy:" + p.Entries[0].Origin, Content: "existing local copy", Active: true, Scope: "personal"}}, false, nil); err != nil {
		t.Fatal(err)
	}
	before := memoryBytes(t)
	if _, err := f.App.ApplyTidy(context.Background(), p, "", false); err == nil {
		t.Fatal("overwrote an existing tidy copy")
	}
	if !sameBytes(before, memoryBytes(t)) {
		t.Fatal("the refused apply wrote a file")
	}
}

// Duplicates on memory files: keeper strength and the copies first, the
// retirements after; undo restores the bytes of what existed and retires what
// was created.
func TestTidyDuplicatesOnAMigratedStore(t *testing.T) {
	for _, upstream := range []bool{false, true} {
		name := map[bool]string{false: "native", true: "upstream"}[upstream]
		t.Run(name, func(t *testing.T) {
			f := scopetest.New(t)
			p := duplicatePlanFixtureMode(t, f, upstream, true)
			ctx := context.Background()
			before := memoryBytes(t)
			dry, err := f.App.ApplyTidy(ctx, p, "", true)
			if err != nil || len(dry.Retirements) != 1 || dry.Backup != "" || !sameBytes(before, memoryBytes(t)) {
				t.Fatalf("dry=%+v %v", dry, err)
			}
			result, err := f.App.ApplyTidy(ctx, p, "", false)
			if err != nil || len(result.Retirements) != 1 {
				t.Fatalf("result=%+v err=%v", result, err)
			}
			if _, err := os.Stat(app.NativePath()); err == nil {
				t.Fatal("memories.json written on a migrated store")
			}
			keeper, retired := p.Duplicates[0].Keeper, p.Duplicates[0].Retire[0]
			foundKeeper, foundRetired := false, false
			for _, m := range allMems(t) {
				if m.SID == keeper.SID && m.Active {
					foundKeeper = m.Strength == keeper.Strength+retired.Strength && m.Content == keeper.Text
				}
				if m.RetiredInto == keeper.SID {
					foundRetired = !m.Active && m.RetiredOrigin == retired.Origin && m.Content == retired.Text
				}
			}
			if !foundKeeper || !foundRetired || !f.App.DB.IsSuppressed(retired.SID) {
				t.Fatalf("keeper=%v retired=%v suppressed=%v", foundKeeper, foundRetired, f.App.DB.IsSuppressed(retired.SID))
			}
			if err = f.App.UndoTidy(ctx, result.Backup); err != nil {
				t.Fatal(err)
			}
			after := memoryBytes(t)
			for path, b := range before {
				if !bytes.Equal(after[path], b) {
					t.Fatalf("undo did not restore %s", path)
				}
			}
			for path := range after {
				if _, ok := before[path]; !ok {
					if m, e := ingest.ReadMemoryFile(path); e != nil || m.Active {
						t.Fatalf("created %s is %+v (%v) after undo, want retired", path, m, e)
					}
				}
			}
			if f.App.DB.IsSuppressed(retired.SID) {
				t.Fatal("suppression survived undo")
			}
			if u, err := f.App.DB.Resolve(retired.SID); err != nil || !u.Active {
				t.Fatalf("undo lost the original: %+v %v", u, err)
			}
		})
	}
}

// Killed after the keeper and the copies are written, before any retirement:
// both memories are active and whole, the journal names the keeper, and a
// repeat finishes with the same strength (it is not added twice).
func TestTidyDuplicatesKilledBetweenKeeperAndRetirement(t *testing.T) {
	f := scopetest.New(t)
	p := duplicatePlanFixtureMode(t, f, false, true)
	keeper, retired := p.Duplicates[0].Keeper, p.Duplicates[0].Retire[0]
	type killed struct{}
	var stages []string
	app.TidyHook = func(stage string) error {
		stages = append(stages, stage)
		if stage != "dupes-keeper-written" {
			return nil
		}
		for _, m := range allMems(t) {
			if m.SID == retired.SID && !m.Active {
				t.Errorf("the retirement of %s was written before the hook", m.ID)
			}
			if m.SID == keeper.SID && m.Strength != keeper.Strength+retired.Strength {
				t.Errorf("the keeper has strength %d at the hook, want %d", m.Strength, keeper.Strength+retired.Strength)
			}
		}
		panic(killed{}) // a kill: no error return, so no rollback runs
	}
	t.Cleanup(func() { app.TidyHook = func(string) error { return nil } })
	func() {
		defer func() {
			if r := recover(); r == nil {
				t.Fatalf("the hook did not stop the apply, stages %v", stages)
			} else if _, ok := r.(killed); !ok {
				panic(r)
			}
		}()
		f.App.ApplyTidy(context.Background(), p, "", false)
	}()
	// Nothing rolled back: both memories are active and whole, the keeper holds the sum.
	for _, m := range allMems(t) {
		if m.SID == retired.SID && !m.Active {
			t.Fatalf("after the kill %s is retired", m.ID)
		}
		if m.SID == keeper.SID && (!m.Active || m.Strength != keeper.Strength+retired.Strength) {
			t.Fatalf("after the kill the keeper is %+v, want active with strength %d", m, keeper.Strength+retired.Strength)
		}
	}
	// A repeat of the same plan is refused as stale (the keeper's fingerprint
	// holds its strength, which the first try changed) and changes nothing: no
	// strength counts twice. (A new scan after a real kill does count the retired
	// strength again; that is only a ranking number.)
	app.TidyHook = func(string) error { return nil }
	before := memoryBytes(t)
	if _, err := f.App.ApplyTidy(context.Background(), p, "", false); err == nil || !strings.Contains(err.Error(), "stale or duplicate plan") {
		t.Fatalf("repeat of the same plan after a kill: %v", err)
	}
	if !sameBytes(before, memoryBytes(t)) {
		t.Fatal("the refused repeat wrote a file")
	}
}

// An error while the apply still holds its locks rolls back: the rollback lets
// go of them first and takes them again (it would wait for itself otherwise).
func TestTidyDuplicatesErrorWhileLockedRollsBack(t *testing.T) {
	f := scopetest.New(t)
	p := duplicatePlanFixtureMode(t, f, false, true)
	keeper, retired := p.Duplicates[0].Keeper, p.Duplicates[0].Retire[0]
	stopped := errors.New("stopped while locked")
	app.TidyHook = func(stage string) error {
		if stage == "dupes-keeper-written" {
			return stopped
		}
		return nil
	}
	t.Cleanup(func() { app.TidyHook = func(string) error { return nil } })
	if _, err := f.App.ApplyTidy(context.Background(), p, "", false); !errors.Is(err, stopped) {
		t.Fatalf("apply: %v", err)
	}
	for _, m := range allMems(t) {
		if m.SID == retired.SID && !m.Active {
			t.Fatalf("after the error %s is retired", m.ID)
		}
		if m.SID == keeper.SID && m.Strength != keeper.Strength {
			t.Fatalf("after the error the keeper has strength %d, want %d", m.Strength, keeper.Strength)
		}
	}
}

// A rollback puts back only what the apply wrote (crab review 8): a memory
// another session changed after the apply let go of its lock stays changed.
func TestTidyDuplicatesRollbackKeepsAChangeMadeMeanwhile(t *testing.T) {
	f := scopetest.New(t)
	p := duplicatePlanFixtureMode(t, f, false, true)
	keeper, retired := p.Duplicates[0].Keeper, p.Duplicates[0].Retire[0]
	var keeperID, retiredID string
	for _, m := range allMems(t) {
		switch m.SID {
		case keeper.SID:
			keeperID = m.ID
		case retired.SID:
			retiredID = m.ID
		}
	}
	lockedDuringRollback := false
	app.TidyHook = func(stage string) error {
		if stage == "rollback-locked" { // the rollback holds the id lock of the keeper
			lock := filepath.Join(filesOfFixture().Root, ".locks", "i-"+shortid.Full(keeperID)[:2]+".lock")
			if release, ok, err := flock.TryAcquire(lock); err != nil || ok {
				t.Errorf("the rollback does not hold the id lock of %s (free %v, %v)", keeperID, ok, err)
				if ok {
					release()
				}
			}
			lockedDuringRollback = true
		}
		if stage == "dupes-unlocked" { // another session reinforces the keeper through the normal path
			if _, ok, _, err := ingest.ReinforceFile(app.NativePath(), keeperID, "", time.Now()); err != nil || !ok {
				t.Errorf("reinforce in the hook: %v %v", ok, err)
			}
		}
		return nil
	}
	t.Cleanup(func() { app.TidyHook = func(string) error { return nil } })
	if _, err := f.App.DB.Exec(`CREATE TRIGGER mem.tidy_dupes_failure BEFORE INSERT ON suppressed BEGIN SELECT RAISE(FAIL,'synthetic suppression failure'); END`); err != nil {
		t.Fatal(err)
	}
	_, err := f.App.ApplyTidy(context.Background(), p, "", false)
	if err == nil || !strings.Contains(err.Error(), "changed by another session") || !strings.Contains(err.Error(), keeperID) || !strings.Contains(err.Error(), "\nfix: ") {
		t.Fatalf("apply: %v", err)
	}
	if !lockedDuringRollback {
		t.Fatal("the rollback never ran")
	}
	if got := readFile(t, keeperID); got.Strength != keeper.Strength+retired.Strength+1 {
		t.Fatalf("the reinforcement of the keeper was lost: strength %d, want %d", got.Strength, keeper.Strength+retired.Strength+1)
	}
	if got := readFile(t, retiredID); !got.Active {
		t.Fatal("the retired duplicate was not put back (it still held what the apply wrote)")
	}
}

// The same for placement, where nothing was locked while the apply ran.
func TestTidyPlacementRollbackKeepsAChangeMadeMeanwhile(t *testing.T) {
	f := scopetest.New(t)
	f.Migrate(t)
	p := reviewedPlan(f.Units["Shared"], f.Units["OutsideNote"])
	shared := f.Units["Shared"].Key
	n := 0
	app.TidyHook = func(stage string) error {
		if stage != "placement-moved" {
			return nil
		}
		if n++; n == 1 { // after the first move: another session reinforces the moved memory
			if _, ok, _, err := ingest.ReinforceFile(app.NativePath(), shared, "", time.Now()); err != nil || !ok {
				t.Errorf("reinforce in the hook: %v %v", ok, err)
			}
		}
		return nil
	}
	t.Cleanup(func() { app.TidyHook = func(string) error { return nil } })
	before := readFile(t, shared)
	if _, err := f.App.DB.Exec(`CREATE TRIGGER mem.tidy_files_failure BEFORE INSERT ON suppressed BEGIN SELECT RAISE(FAIL,'synthetic suppression failure'); END`); err != nil {
		t.Fatal(err)
	}
	_, err := f.App.ApplyTidy(context.Background(), p, "", false)
	if err == nil || !strings.Contains(err.Error(), "changed by another session") || !strings.Contains(err.Error(), shared) {
		t.Fatalf("apply: %v (hook ran %d times)", err, n)
	}
	if got := readFile(t, shared); got.Strength != before.Strength+1 {
		t.Fatalf("the reinforcement was lost: strength %d, want %d", got.Strength, before.Strength+1)
	}
}

// A duplicate whose file was edited behind the index is not retired.
func TestTidyDuplicatesRefuseAFileEditedBehindTheIndex(t *testing.T) {
	f := scopetest.New(t)
	p := duplicatePlanFixtureMode(t, f, false, true)
	m := readFile(t, "dupe_old")
	m.Content = "Synthetic unindexed edit must never be retired."
	if err := filesOfFixture().WriteJournaled(m); err != nil {
		t.Fatal(err)
	}
	before := memoryBytes(t)
	if _, err := f.App.ApplyTidy(context.Background(), p, "", false); err == nil {
		t.Fatal("an edit behind the index was accepted")
	}
	if !sameBytes(before, memoryBytes(t)) {
		t.Fatal("the refused apply wrote a file")
	}
}

// Undo refuses when a memory changed after the apply.
func TestTidyDuplicatesUndoRefusesAfterALaterWrite(t *testing.T) {
	f := scopetest.New(t)
	p := duplicatePlanFixtureMode(t, f, false, true)
	result, err := f.App.ApplyTidy(context.Background(), p, "", false)
	if err != nil {
		t.Fatal(err)
	}
	keeper := readFile(t, "dupe_new")
	keeper.Strength += 7
	if err := filesOfFixture().WriteJournaled(keeper); err != nil {
		t.Fatal(err)
	}
	before := memoryBytes(t)
	if err := f.App.UndoTidy(context.Background(), result.Backup); err == nil {
		t.Fatal("undo overwrote a later change")
	}
	if !sameBytes(before, memoryBytes(t)) {
		t.Fatal("the refused undo wrote a file")
	}
}

// An upstream duplicate whose copy already is a memory file the index has not
// read is not copied again: the apply stops and writes nothing.
func TestTidyDuplicatesRefuseAnUnindexedCopyOfAnUpstreamMemory(t *testing.T) {
	f := scopetest.New(t)
	p := duplicatePlanFixtureMode(t, f, true, true)
	keeper := p.Duplicates[0].Keeper
	now := time.Now()
	if err := filesOfFixture().WriteJournaled(ingest.NativeMemory{ID: "mem_00000000000000e1", Origin: keeper.Origin, Content: "Synthetic unindexed local copy.", Category: "fact", Scope: "global", Active: true, Strength: 1, Created: now, Updated: now}); err != nil {
		t.Fatal(err)
	}
	before := memoryBytes(t)
	if _, err := f.App.ApplyTidy(context.Background(), p, "", false); err == nil || !strings.Contains(err.Error(), "unindexed native copy") {
		t.Fatalf("apply: %v, want the unindexed copy refused", err)
	}
	if !sameBytes(before, memoryBytes(t)) {
		t.Fatal("the refused apply wrote a file")
	}
}
