package app_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/app"
	"github.com/veridit/hug/muninn/internal/config"
	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/trigger"
)

// migratedApp is a store of three memories moved to files, the app reopened on
// the files index (fr2205 C2c). Synthetic data, a scratch HUG_HOME.
func migratedApp(t *testing.T) (*app.App, string) {
	t.Helper()
	ctx := context.Background()
	root := t.TempDir()
	if real, err := filepath.EvalSymlinks(root); err == nil {
		root = real
	}
	t.Setenv("HUG_HOME", filepath.Join(root, "muninn"))
	t.Setenv("HUG_NO_EMBED", "1")
	t.Setenv("JCODE_HOME", "")
	cfg := config.Defaults()
	cfg.Embedder = "none"
	cfg.RelativeFloor = 0
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	cwd := filepath.Join(root, "work")
	if err := os.MkdirAll(cwd, 0o700); err != nil {
		t.Fatal(err)
	}
	var mems []ingest.NativeMemory
	for _, n := range []string{"alpha", "beta", "gamma"} {
		mems = append(mems, ingest.NativeMemory{ID: "mem_fx_" + n, Content: "Synthetic " + n + " quartz fact stays", Category: "fact", Scope: "global", Active: true, Strength: 1, Created: time.Now(), Updated: time.Now()})
	}
	if err := ingest.SaveNative(app.NativePath(), mems); err != nil {
		t.Fatal(err)
	}
	a, err := app.Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.Reindex(ctx); err != nil {
		t.Fatal(err)
	}
	native := app.NativePath()
	fs := ingest.FileStore{Root: filepath.Join(filepath.Dir(native), "memories")}
	if _, err := ingest.MigrateToFilesWith(native, func() error {
		_, _, err := index.BuildFilesIndex(ctx, a.DB, a.Indexer, fs, a.IndexOptions())
		return err
	}); err != nil {
		t.Fatal(err)
	}
	a.Close()
	a, err = app.Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Close() })
	return a, cwd
}

func activeFiles(t *testing.T, a *app.App) map[string]ingest.NativeMemory {
	t.Helper()
	fs := ingest.FileStore{Root: filepath.Join(filepath.Dir(app.NativePath()), "memories")}
	all, _, err := fs.Scan()
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]ingest.NativeMemory{}
	for _, m := range all {
		out[m.ID] = m
	}
	return out
}

// A remember, the same remember again and a forget on a migrated store write
// the memory files and the index, never memories.json, and recall sees each
// step at once.
func TestRememberReinforceForgetOnAMigratedStore(t *testing.T) {
	ctx := context.Background()
	a, cwd := migratedApp(t)
	b := a.Bound("", cwd)
	before := len(activeFiles(t, a))
	if before != 3 {
		t.Fatalf("fixture holds %d files, want 3", before)
	}
	u, re, err := b.Remember(ctx, a, "Synthetic delta quartz fact is new", "fact", "", nil)
	if err != nil || re {
		t.Fatalf("remember: reinforced=%v err=%v", re, err)
	}
	if _, err := os.Stat(app.NativePath()); err == nil {
		t.Fatal("remember wrote memories.json on a migrated store")
	}
	files := activeFiles(t, a)
	if len(files) != 4 || files[u.Key].Content != "Synthetic delta quartz fact is new" {
		t.Fatalf("files after remember: %d, memory %q: %+v", len(files), u.Key, files[u.Key])
	}
	if got, err := a.DB.Resolve(u.SID); err != nil || !got.Active {
		t.Fatalf("index after remember: %+v %v", got, err)
	}
	// The write indexed the memory's own file, not a source named memories.json.
	wantPath, _ := ingest.FileStore{Root: filepath.Join(filepath.Dir(app.NativePath()), "memories")}.Path(u.Key)
	if o, err := a.Origin(u); err != nil || o.Path != wantPath {
		t.Fatalf("the unit's source is %q (%v), want the memory file %q", o.Path, err, wantPath)
	}
	// ...and ran no pass (t0qap9 check 6): the journal still holds the line
	// no pass has read.
	if stale, err := a.Indexer.FilesStale(ingest.FileStore{Root: filepath.Join(filepath.Dir(app.NativePath()), "memories")}); err != nil || !stale {
		t.Fatalf("after a remember: stale=%v err=%v; want true (the write indexed its file only, no pass ran)", stale, err)
	}
	u2, re, err := b.Remember(ctx, a, "Synthetic delta quartz fact is new", "fact", "", nil)
	if err != nil || !re || u2.SID != u.SID {
		t.Fatalf("second remember: reinforced=%v sid %s want %s err=%v", re, u2.SID, u.SID, err)
	}
	files = activeFiles(t, a)
	if len(files) != 4 || files[u.Key].Strength != 2 {
		t.Fatalf("after reinforce: %d files, strength %d; want 4 and 2", len(files), files[u.Key].Strength)
	}
	if _, err := b.Forget(ctx, a, u.SID); err != nil {
		t.Fatal(err)
	}
	if files = activeFiles(t, a); files[u.Key].Active {
		t.Fatal("forget left the memory file active")
	}
	if got, err := a.DB.Resolve(u.SID); err == nil && got.Active {
		t.Fatal("forget left the unit active in the index")
	}
	if _, err := os.Stat(app.NativePath()); err == nil {
		t.Fatal("memories.json exists after the writes")
	}
}

// A trigger on a migrated store: stated on a reinforce it fills the memory
// that has none, a different one is refused and writes nothing, and the same
// text with a new trigger under --supersedes replaces it in place. Each step
// changes the file (the test says so when it does not).
func TestTriggersOnAMigratedStore(t *testing.T) {
	ctx := context.Background()
	a, cwd := migratedApp(t)
	b := a.Bound("", cwd)
	text := "Synthetic epsilon quartz fact with a trigger"
	u, _, err := b.Remember(ctx, a, text, "fact", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := activeFiles(t, a)[u.Key]; got.Trigger != nil {
		t.Fatalf("step 0: a plain memory has trigger %+v", got.Trigger)
	}
	first := &trigger.Trigger{When: "reviewing synthetic epsilon history"}
	if _, re, err := b.RememberPlaced(ctx, a, text, "fact", "", nil, "", "", "", app.RememberDecision{Trigger: first}); err != nil || !re {
		t.Fatalf("step 1 reinforce with a trigger: reinforced=%v err=%v", re, err)
	}
	got := activeFiles(t, a)[u.Key]
	if got.Trigger == nil || got.Trigger.When != first.When || got.Strength != 2 {
		t.Fatalf("step 1: file has trigger %+v strength %d, want %q and 2", got.Trigger, got.Strength, first.When)
	}
	other := &trigger.Trigger{When: "auditing something else"}
	if _, _, err := b.RememberPlaced(ctx, a, text, "fact", "", nil, "", "", "", app.RememberDecision{Trigger: other}); err == nil {
		t.Fatal("step 2: a different trigger on the same text was accepted")
	}
	if now := activeFiles(t, a)[u.Key]; now.Trigger.When != first.When || now.Strength != 2 {
		t.Fatalf("step 2: the refused write changed the file: %+v strength %d", now.Trigger, now.Strength)
	}
	if _, _, err := b.RememberPlaced(ctx, a, text, "fact", "", nil, "", "", "", app.RememberDecision{Trigger: other, Supersedes: u.SID, NewReason: "a correction"}); err != nil {
		t.Fatalf("step 3 supersede: %v", err)
	}
	if now := activeFiles(t, a)[u.Key]; now.Trigger == nil || now.Trigger.When != other.When {
		t.Fatalf("step 3: file trigger %+v, want %q", now.Trigger, other.When)
	}
	if _, err := os.Stat(app.NativePath()); err == nil {
		t.Fatal("memories.json exists after the writes")
	}
}

// zetaBehindTheIndex writes a memory file the way another process does, with
// a journal line, after the index last looked, and says it is stale.
func zetaBehindTheIndex(t *testing.T, a *app.App, b app.Binding) (ingest.FileStore, string) {
	t.Helper()
	ctx := context.Background()
	probe, _, err := b.Remember(ctx, a, "Synthetic probe quartz fact for the scope", "fact", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.FreshFor(ctx, nil); err != nil {
		t.Fatal(err)
	}
	fs := ingest.FileStore{Root: filepath.Join(filepath.Dir(app.NativePath()), "memories")}
	if stale, err := a.Indexer.FilesStale(fs); err != nil || stale {
		t.Fatalf("before the other write: stale=%v err=%v, want false", stale, err)
	}
	text := "Synthetic zeta quartz fact written by another process"
	m := ingest.NativeMemory{ID: "mem_fx_zeta", SID: "zetaaa", Content: text, Category: "fact", Scope: probe.Scope, Active: true, Strength: 1, Created: time.Now(), Updated: time.Now()}
	if err := fs.WriteJournaled(m); err != nil {
		t.Fatal(err)
	}
	if stale, err := a.Indexer.FilesStale(fs); err != nil || !stale {
		t.Fatalf("after another process wrote: stale=%v err=%v, want true", stale, err)
	}
	return fs, text
}

// A remember of a text another process wrote a moment ago, before any index
// pass read it, reinforces that memory: one file, strength 2.
func TestRememberSeesAFileTheIndexHasNotRead(t *testing.T) {
	a, cwd := migratedApp(t)
	b := a.Bound("", cwd)
	_, text := zetaBehindTheIndex(t, a, b)
	if _, re, err := b.Remember(context.Background(), a, text, "fact", "", nil); err != nil || !re {
		t.Fatalf("remember of the same text: reinforced=%v err=%v, want true", re, err)
	}
	files := activeFiles(t, a)
	n := 0
	for _, f := range files {
		if f.Content == text {
			n++
		}
	}
	if n != 1 || files["mem_fx_zeta"].Strength != 2 {
		t.Fatalf("%d files with the text, strength %d; want 1 and 2", n, files["mem_fx_zeta"].Strength)
	}
}

// FreshFor reads the files another process wrote (the journal says so, two
// stats' worth) and the file then carries the short id the index holds.
func TestFreshForReadsFilesWrittenBehindTheIndex(t *testing.T) {
	ctx := context.Background()
	a, cwd := migratedApp(t)
	fs, _ := zetaBehindTheIndex(t, a, a.Bound("", cwd))
	if _, err := a.DB.Resolve("mem_fx_zeta"); err == nil {
		t.Fatal("the index knew the file before any pass")
	}
	if err := a.FreshFor(ctx, nil); err != nil {
		t.Fatal(err)
	}
	got, err := a.DB.Resolve("mem_fx_zeta")
	if err != nil {
		t.Fatalf("after FreshFor the index lacks the file's memory: %v", err)
	}
	// The index is the authority for short ids: the file carries its sid.
	file, err := fs.Read("mem_fx_zeta")
	if err != nil || file.SID != got.SID || got.SID == "zetaaa" {
		t.Fatalf("file sid %q (%v), index sid %q: want equal, and not the unallocated zetaaa", file.SID, err, got.SID)
	}
	// The write-back of the sid journaled the file again, so one more pass
	// records its new stat; then nothing is left (the sid is now equal).
	if err := a.FreshFor(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if stale, err := a.Indexer.FilesStale(fs); err != nil || stale {
		t.Fatalf("after the second FreshFor: stale=%v err=%v, want false", stale, err)
	}
}

// A forget whose memory is put back between the write and its readback (a
// stale sync) fails with the fix: line, never reports a success it does not
// have (tn8bmn), on memory files as on memories.json.
func TestForgetOnAMigratedStoreFailsWhenTheMemoryIsPutBack(t *testing.T) {
	ctx := context.Background()
	a, cwd := migratedApp(t)
	b := a.Bound("", cwd)
	u, _, err := b.Remember(ctx, a, "Synthetic eta quartz fact to forget", "fact", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	fs := ingest.FileStore{Root: filepath.Join(filepath.Dir(app.NativePath()), "memories")}
	app.WriteLanded = func() {
		m, err := fs.Read(u.Key)
		if err != nil {
			t.Error(err)
			return
		}
		if m.Active {
			t.Error("the hook ran before the forget wrote the file")
		}
		m.Active = true
		if err := fs.WriteJournaled(m); err != nil {
			t.Error(err)
		}
	}
	t.Cleanup(func() { app.WriteLanded = func() {} })
	_, err = b.Forget(ctx, a, u.SID)
	if err == nil || !strings.Contains(err.Error(), "forget did not hold") || !strings.Contains(err.Error(), "\nfix: hug mem forget "+u.SID) {
		t.Fatalf("forget with the memory put back: %v", err)
	}
}

// Dream walks the memory files before it scans: a file changed by hand, with
// no journal line, is in the index when the scan reads it (crab review 5.4).
func TestDreamWalksTheFilesBeforeItScans(t *testing.T) {
	ctx := context.Background()
	a, _ := migratedApp(t)
	fs := ingest.FileStore{Root: filepath.Join(filepath.Dir(app.NativePath()), "memories")}
	if err := a.FreshFor(ctx, nil); err != nil {
		t.Fatal(err)
	}
	m, err := fs.Read("mem_fx_alpha")
	if err != nil {
		t.Fatal(err)
	}
	m.Content += " handedited"
	if err := fs.Write(m); err != nil { // no journal line
		t.Fatal(err)
	}
	if err := a.FreshFor(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if u, _ := a.DB.Resolve("mem_fx_alpha"); strings.Contains(u.Body, "handedited") {
		t.Fatal("step 0: a pass without a walk saw the hand edit")
	}
	// Dream's later steps (holds, tidy) have not moved to files yet and
	// refuse; the walk is its first step and has run by then. Remove the
	// allowance with the last of those callers.
	if _, err := a.Dream(ctx, true); err != nil && !errors.Is(err, ingest.ErrMigrated) {
		t.Fatal(err)
	}
	if u, err := a.DB.Resolve("mem_fx_alpha"); err != nil || !strings.Contains(u.Body, "handedited") {
		t.Fatalf("after dream the unit holds %q (%v), want the hand edit", u.Body, err)
	}
}

// Binding.MergeImportOn on memory files: an item is added once, found again
// by the index (unchanged), and the memory it made is in the index after a
// pass; one forgotten here stays forgotten.
func TestMergeImportOnAMigratedStore(t *testing.T) {
	ctx := context.Background()
	a, cwd := migratedApp(t)
	b := a.Bound("", cwd)
	items := []ingest.Imported{{Origin: "repo:demo/mem_pulled", Content: "Synthetic imported quartz rule", Category: "fact", Scope: "global", Active: true, Created: time.Now(), Updated: time.Now()}}
	st, err := b.MergeImportOn(a, app.NativePath(), items, false)
	if err != nil || st.Added != 1 {
		t.Fatalf("first import: %+v %v", st, err)
	}
	if err := a.FreshFor(ctx, nil); err != nil {
		t.Fatal(err)
	}
	var sid string
	if err := a.DB.QueryRow(`SELECT sid FROM units WHERE origin=?`, "repo:demo/mem_pulled").Scan(&sid); err != nil {
		t.Fatalf("the imported memory is not in the index after a pass: %v", err)
	}
	st, err = b.MergeImportOn(a, app.NativePath(), items, false)
	if err != nil || st.Unchanged != 1 || st.Added != 0 {
		t.Fatalf("second import: %+v %v, want unchanged", st, err)
	}
	if _, err := b.Forget(ctx, a, sid); err != nil {
		t.Fatal(err)
	}
	st, err = b.MergeImportOn(a, app.NativePath(), items, false)
	if err != nil || st.Added != 0 {
		t.Fatalf("import after a forget: %+v %v", st, err)
	}
	n := 0
	for _, m := range activeFiles(t, a) {
		if m.Origin == "repo:demo/mem_pulled" {
			n++
			if m.Active {
				t.Fatal("the forgotten memory is active again")
			}
		}
	}
	if n != 1 {
		t.Fatalf("%d memories with the origin, want 1", n)
	}
}
