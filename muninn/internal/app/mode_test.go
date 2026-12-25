package app_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/app"
	"github.com/veridit/hug/muninn/internal/config"
	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/ingest"
)

// legacyApp is a store of three memories in memories.json, indexed, app open.
func legacyApp(t *testing.T) *app.App {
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
	t.Cleanup(func() { a.Close() })
	if _, err := a.Reindex(ctx); err != nil {
		t.Fatal(err)
	}
	return a
}

// sourcePaths are the paths of the sources of the index this app reads.
func sourcePaths(t *testing.T, a *app.App) []string {
	t.Helper()
	rows, err := a.DB.Query(`SELECT path FROM sources`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			t.Fatal(err)
		}
		out = append(out, p)
	}
	return out
}

// filesIndexPaths are the source paths in the files index(es) on disk, read
// with sqlite3 (a process that is still open reads whichever index the marker
// names now; this looks at the file itself).
func filesIndexPaths(t *testing.T) []string {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(filepath.Dir(app.NativePath()), "files.index-*.db"))
	if len(files) == 0 {
		t.Fatal("no files index on disk")
	}
	var out []string
	for _, f := range files {
		b, err := exec.Command("sqlite3", f, "SELECT path FROM sources").CombinedOutput()
		if err != nil {
			t.Fatalf("sqlite3 %s: %v %s", f, err, b)
		}
		out = append(out, strings.Fields(string(b))...)
	}
	return out
}

func hasMD(paths []string) bool {
	for _, p := range paths {
		if strings.HasSuffix(p, ".md") {
			return true
		}
	}
	return false
}

// crab final review: a process that opened the store as files keeps running
// across hug mem store --export-json. Its index pass must stop, not write
// memories.json's sources into the index of the files (and the other way).
func TestIndexPassStopsWhenFilesModeEndsBeforeItStarts(t *testing.T) {
	a, _ := migratedApp(t)
	for _, p := range filesIndexPaths(t) {
		if strings.HasSuffix(p, "memories.json") {
			t.Fatalf("setup: the files index already holds %s", p)
		}
	}
	if _, err := ingest.ExportJSON(app.NativePath()); err != nil {
		t.Fatal(err)
	}
	_, err := a.Reindex(context.Background())
	if !errors.Is(err, index.ErrModeChanged) || !strings.Contains(err.Error(), "\nfix: ") {
		t.Fatalf("pass after the export: %v", err)
	}
	for _, p := range filesIndexPaths(t) {
		if strings.HasSuffix(p, "memories.json") {
			t.Fatalf("the index of the files got a source of memories.json: %s", p)
		}
	}
}

func TestIndexPassStopsWhenFilesModeEndsInTheMiddleOfIt(t *testing.T) {
	a, _ := migratedApp(t)
	ran := false // the hook runs inside the pass, between its sources
	index.PassHook = func(stage string) {
		if stage == "source" {
			index.PassHook = func(string) {}
			if _, err := ingest.ExportJSON(app.NativePath()); err != nil {
				t.Error(err)
			}
			ran = true
		}
	}
	t.Cleanup(func() { index.PassHook = func(string) {} })
	_, err := a.Reindex(context.Background())
	if !ran || !errors.Is(err, index.ErrModeChanged) {
		t.Fatalf("pass held across the export: hook ran %v, err %v", ran, err)
	}
	for _, p := range filesIndexPaths(t) {
		if strings.HasSuffix(p, "memories.json") {
			t.Fatalf("source of memories.json in the files index: %s", p)
		}
	}
}

func TestIndexPassStopsWhenTheMigrationEndsInTheMiddleOfIt(t *testing.T) {
	a := legacyApp(t)
	index.PassHook = func(stage string) {
		if stage == "source" {
			index.PassHook = func(string) {}
			if _, err := ingest.MigrateToFiles(app.NativePath()); err != nil {
				t.Error(err)
			}
		}
	}
	t.Cleanup(func() { index.PassHook = func(string) {} })
	_, err := a.Reindex(context.Background())
	if !errors.Is(err, index.ErrModeChanged) {
		t.Fatalf("pass held across the migration: %v", err)
	}
	if hasMD(sourcePaths(t, a)) {
		t.Fatalf("memory files in the index of memories.json: %v", sourcePaths(t, a))
	}
}

// A store already in that state repairs itself: the pass over memories.json
// drops the memory files its index holds, and the move to files seeds fine.
func plantFileSource(t *testing.T, a *app.App, id string) string {
	t.Helper()
	p, err := (ingest.FileStore{Root: filepath.Join(filepath.Dir(app.NativePath()), "memories")}).Path(id)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.DB.Exec(`INSERT INTO sources(kind, path, mtime_ns, size, file_hash) VALUES('native', ?, 1, 1, 'x')`, p); err != nil {
		t.Fatal(err)
	}
	if _, err := a.DB.Exec(`INSERT INTO units(source_id, key, content_hash, kind, body, active) SELECT id, 'planted_'||?, 'h', 'memory', 'planted body', 1 FROM sources WHERE path=?`, id, p); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPassOverMemoriesJSONDropsMemoryFilesLeftInItsIndex(t *testing.T) {
	a := legacyApp(t)
	// the file exists, so the ordinary pruning of vanished sources does not remove it
	fs := ingest.FileStore{Root: filepath.Join(filepath.Dir(app.NativePath()), "memories")}
	if err := fs.Write(ingest.NativeMemory{ID: "mem_fx_zz", Content: "left by another mode", Category: "fact", Scope: "global", Active: true, Created: time.Now(), Updated: time.Now()}); err != nil {
		t.Fatal(err)
	}
	plantFileSource(t, a, "mem_fx_zz")
	if !hasMD(sourcePaths(t, a)) {
		t.Fatal("setup: no planted source")
	}
	if _, err := a.Reindex(context.Background()); err != nil {
		t.Fatal(err)
	}
	if hasMD(sourcePaths(t, a)) {
		t.Fatalf("the pass left memory files in the index of memories.json: %v", sourcePaths(t, a))
	}
	var n int
	if err := a.DB.QueryRow(`SELECT COUNT(*) FROM units WHERE key LIKE 'planted_%'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("units of the dropped source: %d %v", n, err)
	}
}

func TestMigrationSeedsAnIndexThatHoldsMemoryFileSources(t *testing.T) {
	a := legacyApp(t)
	// the planted row has the path a real file will have: the seed inserted it again (UNIQUE sources.path)
	p := plantFileSource(t, a, "mem_fx_alpha")
	_ = p
	rep, err := a.MigrateToFiles(context.Background())
	if err != nil {
		t.Fatalf("migrate with memory-file sources in the live index: %v", err)
	}
	if rep.Count != 3 {
		t.Fatalf("moved %d", rep.Count)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(app.NativePath()), "memories", ".migrated")); err != nil {
		t.Fatal(err)
	}
}
