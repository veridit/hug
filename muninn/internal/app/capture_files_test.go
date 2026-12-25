package app_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/muninn/internal/app"
	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/scopetest"
)

func filesOfFixture() ingest.FileStore {
	return ingest.FileStore{Root: filepath.Join(filepath.Dir(app.NativePath()), "memories")}
}

func readFile(t *testing.T, id string) ingest.NativeMemory {
	t.Helper()
	m, err := filesOfFixture().Read(id)
	if err != nil {
		t.Fatalf("memory file %s: %v", id, err)
	}
	return m
}

func capFiles(t *testing.T) []ingest.NativeMemory {
	t.Helper()
	all, _, err := filesOfFixture().Scan()
	if err != nil {
		t.Fatal(err)
	}
	var out []ingest.NativeMemory
	for _, m := range all {
		if strings.HasPrefix(m.ID, "cap_") {
			out = append(out, m)
		}
	}
	return out
}

func noMemoriesJSON(t *testing.T) {
	t.Helper()
	if _, err := os.Stat(app.NativePath()); err == nil {
		t.Fatal("memories.json exists on a migrated store")
	}
}

// Capture on memory files (fr2205 C3): an exact duplicate reinforces the
// memory's file once, a new proposal is one new file, no memories.json.
func TestCaptureOnFilesReinforcesAndCreates(t *testing.T) {
	f := scopetest.New(t)
	f.Migrate(t)
	b := f.Bind(t, "alpha")
	u := f.Units["Alpha"]
	model := fakeCapture(t, f, line("fact", "high", u.Body, ""))
	start := readFile(t, u.Key).Strength
	r, err := b.Capture(context.Background(), f.App, captureOpts("files-reinforce"))
	if err != nil || len(r.Actions) != 1 || r.Actions[0].Action != "reinforce" {
		t.Fatalf("reinforce: %+v %v", r, err)
	}
	if m := readFile(t, u.Key); m.Strength != start+1 || len(m.CaptureEvents) != 1 {
		t.Fatalf("file after reinforce: strength %d, receipts %d; want %d and 1", m.Strength, len(m.CaptureEvents), start+1)
	}
	// The same chunk again (a replay): the receipt says it was applied.
	if r, err = b.Capture(context.Background(), f.App, captureOpts("files-reinforce")); err != nil || r.Processed != 0 {
		t.Fatalf("replay: %+v %v", r, err)
	}
	if m := readFile(t, u.Key); m.Strength != start+1 {
		t.Fatalf("replay reinforced again: strength %d", m.Strength)
	}
	model.reply = line("decision", "high", "Synthetic files capture quartz proposal is new and durable.", "")
	if r, err = b.Capture(context.Background(), f.App, captureOpts("files-create")); err != nil || len(r.Actions) != 1 || r.Actions[0].Action == "skip" {
		t.Fatalf("create: %+v %v", r, err)
	}
	made := capFiles(t)
	if len(made) != 1 || !made[0].Active || made[0].Content != "Synthetic files capture quartz proposal is new and durable." || made[0].SID == "" {
		t.Fatalf("created files: %+v", made)
	}
	noMemoriesJSON(t)
}

// A capture killed after its memory was written and before its checkpoint
// (the same shape as the memories.json test): the retry finds the receipt,
// makes no second memory and reinforces nothing, also when the model answers
// differently the second time.
func TestCaptureOnFilesRetryAfterTheCheckpointFailed(t *testing.T) {
	for _, changed := range []bool{false, true} {
		f := scopetest.New(t)
		f.Migrate(t)
		b := f.Bind(t, "alpha")
		model := fakeCapture(t, f, line("decision", "high", "Original synthetic quartz files proposal remains durable.", ""))
		if _, err := f.App.DB.Exec(`CREATE TRIGGER mem.interrupt_checkpoint BEFORE INSERT ON capture_seen BEGIN SELECT RAISE(FAIL,'synthetic interruption'); END;`); err != nil {
			t.Fatal(err)
		}
		o := captureOpts("files-interrupted")
		if _, err := b.Capture(context.Background(), f.App, o); err == nil {
			t.Fatal("the checkpoint was not interrupted")
		}
		if n := len(capFiles(t)); n != 1 {
			t.Fatalf("after the interrupted capture: %d capture files, want 1", n)
		}
		if _, err := f.App.DB.Exec(`DROP TRIGGER interrupt_checkpoint`); err != nil {
			t.Fatal(err)
		}
		if changed {
			model.reply = line("decision", "high", "Regenerated synthetic proposal must not append another memory.", "")
		}
		r, err := b.Capture(context.Background(), f.App, o)
		if err != nil || r.Processed != 1 || len(r.Actions) != 1 || r.Actions[0].Action != "skip" {
			t.Fatalf("changed=%v retry: %+v %v", changed, r, err)
		}
		got := capFiles(t)
		if len(got) != 1 || got[0].Strength != 1 || got[0].Content != "Original synthetic quartz files proposal remains durable." {
			t.Fatalf("changed=%v retry changed the memory: %+v", changed, got)
		}
	}
}

// A correction proposal writes the new memory first and retires the original
// after. A kill between them leaves both active, the new one whole and
// journaled: nothing is lost, and the repeat retires the original without
// a second copy.
func TestCaptureOnFilesKillBetweenTheNewMemoryAndTheRetire(t *testing.T) {
	f := scopetest.New(t)
	f.Migrate(t)
	b := f.Bind(t, "alpha")
	old := f.Units["Alpha"]
	fakeCapture(t, f, line("correction", "high", "Synthetic files correction replaces the alpha policy.", old.SID))
	t.Cleanup(func() { app.CaptureHook = func(string) error { return nil } })
	app.CaptureHook = func(stage string) error {
		if stage == "created" {
			return errors.New("synthetic kill between the new memory and the retire")
		}
		return nil
	}
	o := captureOpts("files-kill-between")
	if _, err := b.Capture(context.Background(), f.App, o); err == nil || !strings.Contains(err.Error(), "synthetic kill") {
		t.Fatalf("capture: %v", err)
	}
	made := capFiles(t)
	if len(made) != 1 || !made[0].Active {
		t.Fatalf("new memory after the kill: %+v", made)
	}
	if !readFile(t, old.Key).Active {
		t.Fatal("the original was retired before the new memory was written to completion")
	}
	_, ids, _, err := filesOfFixture().JournalFrom(0)
	if err != nil || !contains(ids, made[0].ID) {
		t.Fatalf("the new memory is not in the journal: %v %v", ids, err)
	}
	app.CaptureHook = func(string) error { return nil }
	f.App.DB.Exec(`DELETE FROM capture_lock`)
	if _, err := b.Capture(context.Background(), f.App, o); err != nil {
		t.Fatalf("repeat: %v", err)
	}
	if got := capFiles(t); len(got) != 1 {
		t.Fatalf("the repeat made %d capture memories, want still 1", len(got))
	}
	if readFile(t, old.Key).Active {
		t.Fatal("the repeat did not retire the original")
	}
	if u, err := f.App.DB.Resolve(old.SID); err != nil || u.Active {
		t.Fatalf("index after the repeat: %+v %v", u, err)
	}
}

func contains(ids []string, id string) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

// Correct (owner correction) on files: the new correction is written first,
// the original retired after; a failure after both restores the original
// and retires the correction, and no memory file is deleted.
func TestCorrectOnFiles(t *testing.T) {
	f := scopetest.New(t)
	f.Migrate(t)
	b := f.Bind(t, "alpha")
	ctx := context.Background()
	old := f.Units["Alpha"]
	if _, err := f.App.DB.Exec(`CREATE TRIGGER mem.fail_owner_correction BEFORE INSERT ON suppressed BEGIN SELECT RAISE(FAIL,'synthetic suppression failure'); END`); err != nil {
		t.Fatal(err)
	}
	filesBefore := len(allIDs(t))
	_, _, err := b.Correct(ctx, f.App, old.SID, "A corrected synthetic quartz deployment policy.")
	if err == nil || !strings.Contains(err.Error(), "synthetic suppression failure") {
		t.Fatalf("missing failure: %v", err)
	}
	if !readFile(t, old.Key).Active {
		t.Fatal("a failed correction left the original retired")
	}
	if len(allIDs(t)) != filesBefore+1 {
		t.Fatalf("files %d, want %d: the correction is kept (retired), nothing deleted", len(allIDs(t)), filesBefore+1)
	}
	for _, m := range allMems(t) {
		if strings.HasPrefix(m.ID, "cor_") && m.Active {
			t.Fatal("the failed correction is still active")
		}
	}
	if _, err := f.App.DB.Exec(`DROP TRIGGER fail_owner_correction`); err != nil {
		t.Fatal(err)
	}
	u, backup, err := b.Correct(ctx, f.App, old.SID, "A second corrected synthetic quartz policy.")
	if err != nil {
		t.Fatal(err)
	}
	if backup == "" || !strings.HasPrefix(u.Key, "cor_") || !u.Active {
		t.Fatalf("correction: %+v backup %q", u, backup)
	}
	if readFile(t, old.Key).Active || !readFile(t, u.Key).Active || readFile(t, u.Key).CaptureSupersedes != old.SID {
		t.Fatal("after a correction the original must be retired and the new one active, naming what it supersedes")
	}
	noMemoriesJSON(t)
}

func allMems(t *testing.T) []ingest.NativeMemory {
	t.Helper()
	all, _, err := filesOfFixture().Scan()
	if err != nil {
		t.Fatal(err)
	}
	return all
}

func allIDs(t *testing.T) []string {
	var ids []string
	for _, m := range allMems(t) {
		ids = append(ids, m.ID)
	}
	return ids
}

// Rescope and rescope batch on files: only the moved memories' files change,
// the index follows, memories.json is never written.
func TestRescopeOnFiles(t *testing.T) {
	f := scopetest.New(t)
	f.Migrate(t)
	global := f.Bind(t, "global")
	ctx := context.Background()
	shared, jg := f.Units["Shared"], f.Units["JcodeGlobal"]
	target := "project:matrix-project"
	if _, err := global.Rescope(ctx, f.App, shared.SID, target, false); err != nil {
		t.Fatal(err)
	}
	if m := readFile(t, shared.Key); m.Scope != target {
		t.Fatalf("single rescope: file scope %q", m.Scope)
	}
	if u, err := f.App.DB.Resolve(shared.SID); err != nil || u.Scope != target {
		t.Fatalf("index after single rescope: %+v %v", u, err)
	}
	before := readFile(t, f.Units["Personal"].Key)
	res, err := global.RescopeBatch(ctx, f.App, []app.RescopeItem{{Ref: jg.SID, Target: target}}, false, false)
	if err != nil || len(res.Moved) != 1 || res.Backup == "" {
		t.Fatalf("batch: %+v %v", res, err)
	}
	if m := readFile(t, jg.Key); m.Scope != target {
		t.Fatalf("batch rescope: file scope %q", m.Scope)
	}
	if after := readFile(t, f.Units["Personal"].Key); !after.Updated.Equal(before.Updated) || after.Scope != before.Scope {
		t.Fatal("a memory that was not moved was written")
	}
	if u, err := f.App.DB.Resolve(jg.SID); err != nil || u.Scope != target {
		t.Fatalf("index after batch: %+v %v", u, err)
	}
	// The batch is checked before it writes: one bad line, nothing moves.
	bad := []app.RescopeItem{{Ref: f.Units["Personal"].SID, Target: target}, {Ref: "nosuch", Target: target}}
	if _, err := global.RescopeBatch(ctx, f.App, bad, false, false); err == nil {
		t.Fatal("a bad line was accepted")
	}
	if m := readFile(t, f.Units["Personal"].Key); m.Scope != before.Scope {
		t.Fatal("a refused batch moved a memory")
	}
	noMemoriesJSON(t)
}

// A reinforcement whose checkpoint failed is not applied twice: the receipt
// row and the file's CaptureEvents say it landed.
func TestCaptureOnFilesReinforceRetryAddsNoSecondStrength(t *testing.T) {
	f := scopetest.New(t)
	f.Migrate(t)
	b := f.Bind(t, "alpha")
	u := f.Units["Alpha"]
	fakeCapture(t, f, line("fact", "high", u.Body, ""))
	start := readFile(t, u.Key).Strength
	if _, err := f.App.DB.Exec(`CREATE TRIGGER mem.interrupt_checkpoint BEFORE INSERT ON capture_seen BEGIN SELECT RAISE(FAIL,'synthetic interruption'); END;`); err != nil {
		t.Fatal(err)
	}
	o := captureOpts("files-reinforce-retry")
	if _, err := b.Capture(context.Background(), f.App, o); err == nil {
		t.Fatal("the checkpoint was not interrupted")
	}
	if got := readFile(t, u.Key).Strength; got != start+1 {
		t.Fatalf("after the interrupted capture strength %d, want %d", got, start+1)
	}
	if _, err := f.App.DB.Exec(`DROP TRIGGER interrupt_checkpoint`); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Capture(context.Background(), f.App, o); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, u.Key).Strength; got != start+1 {
		t.Fatalf("the retry reinforced again: strength %d, want %d", got, start+1)
	}
}

// Correct writes the correction first: while the originals are not yet
// retired the correction is already a whole, active, journaled file.
func TestCorrectOnFilesWritesTheCorrectionBeforeRetiringTheOriginal(t *testing.T) {
	f := scopetest.New(t)
	f.Migrate(t)
	b := f.Bind(t, "alpha")
	old := f.Units["Alpha"]
	seen := false
	t.Cleanup(func() { app.CaptureHook = func(string) error { return nil } })
	app.CaptureHook = func(stage string) error {
		if stage != "correction-created" {
			return nil
		}
		seen = true
		if !readFile(t, old.Key).Active {
			t.Error("the original was retired before the correction was written")
		}
		_, ids, _, _ := filesOfFixture().JournalFrom(0)
		n := 0
		for _, m := range allMems(t) {
			if strings.HasPrefix(m.ID, "cor_") && m.Active && contains(ids, m.ID) {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%d active journaled correction files at the kill point, want 1", n)
		}
		return nil
	}
	if _, _, err := b.Correct(context.Background(), f.App, old.SID, "A synthetic corrected quartz policy, order check."); err != nil {
		t.Fatal(err)
	}
	if !seen {
		t.Fatal("the kill point was not reached")
	}
}

// A rescope batch finds every file before it writes one.
func TestRescopeBatchOnFilesWritesNothingWhenAFileIsMissing(t *testing.T) {
	f := scopetest.New(t)
	f.Migrate(t)
	global := f.Bind(t, "global")
	shared, jg := f.Units["Shared"], f.Units["JcodeGlobal"]
	// Moves run in id order: the missing file sorts after the other one, so
	// a batch without the up-front check would have moved that one first.
	p, err := filesOfFixture().Path(shared.Key)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	target := "project:matrix-project"
	before := readFile(t, jg.Key)
	_, err = global.RescopeBatch(context.Background(), f.App, []app.RescopeItem{{Ref: shared.SID, Target: target}, {Ref: jg.SID, Target: target}}, false, false)
	if err == nil {
		t.Fatal("a batch with a missing file was accepted")
	}
	if got := readFile(t, jg.Key); got.Scope != before.Scope || !got.Updated.Equal(before.Updated) {
		t.Fatalf("the batch moved %s before it found the missing file", jg.Key)
	}
}

// A rescope batch killed halfway reports and records only what it moved; the
// repeat moves the rest, and no memory is copied.
func TestRescopeBatchOnFilesStoppedHalfwayReportsWhatItMoved(t *testing.T) {
	f := scopetest.New(t)
	f.Migrate(t)
	global := f.Bind(t, "global")
	jg, shared := f.Units["JcodeGlobal"], f.Units["Shared"] // moved in id order: jg first
	target := "project:matrix-project"
	items := []app.RescopeItem{{Ref: shared.SID, Target: target}, {Ref: jg.SID, Target: target}}
	t.Cleanup(func() { app.CaptureHook = func(string) error { return nil } })
	app.CaptureHook = func(stage string) error {
		if stage == "rescope-moved" {
			return errors.New("synthetic kill after the first move")
		}
		return nil
	}
	res, err := global.RescopeBatch(context.Background(), f.App, items, false, false)
	if err == nil || !strings.Contains(err.Error(), "synthetic kill") {
		t.Fatalf("batch: %v", err)
	}
	if len(res.Moved) != 1 || res.Moved[0].Ref != jg.SID {
		t.Fatalf("reported moved %+v, want only %s", res.Moved, jg.SID)
	}
	if readFile(t, jg.Key).Scope != target || readFile(t, shared.Key).Scope == target {
		t.Fatal("files after the stop: the first must be moved and the second not")
	}
	var n int
	if err := f.App.DB.QueryRow(`SELECT count(*) FROM memory_fixes WHERE action='rescope'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("fix trail rows %d (%v), want 1", n, err)
	}
	app.CaptureHook = func(string) error { return nil }
	before := len(allIDs(t))
	if _, err := global.RescopeBatch(context.Background(), f.App, items, false, false); err != nil {
		t.Fatal(err)
	}
	if readFile(t, shared.Key).Scope != target || len(allIDs(t)) != before {
		t.Fatal("the repeat did not finish the move, or copied a memory")
	}
}
