package app_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/app"
	"github.com/veridit/hug/muninn/internal/config"
	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/ingest"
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
