package app_test

import (
	"context"
	"database/sql"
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
	"github.com/veridit/hug/muninn/internal/search"
	"github.com/veridit/hug/muninn/internal/store"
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
		out = append(out, readIndex(t, f, "SELECT path FROM sources")...)
	}
	return out
}

// readIndex is the one column q gives, read from the index file itself and not
// through the app, whose pool may be on another generation.
func readIndex(t *testing.T, file, q string) []string {
	t.Helper()
	db, err := sql.Open("sqlite", store.FileURI(file)+"?mode=ro&_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rows, err := db.Query(q)
	if err != nil {
		t.Fatalf("read %s: %v", file, err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			t.Fatal(err)
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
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
// across hug mem store --export-json. Its pass must not write memories.json's
// sources into the index of the files (and the other way); it follows the
// store instead (below: one open App across both switches).
func TestIndexPassAfterTheExportFollowsTheStoreAndWritesNothingToTheFilesIndex(t *testing.T) {
	a, _ := migratedApp(t)
	for _, p := range filesIndexPaths(t) {
		if strings.HasSuffix(p, "memories.json") {
			t.Fatalf("setup: the files index already holds %s", p)
		}
	}
	if _, err := ingest.ExportJSON(app.NativePath()); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Reindex(context.Background()); err != nil { // the open process follows the store
		t.Fatalf("pass after the export: %v", err)
	}
	for _, p := range filesIndexPaths(t) {
		if strings.HasSuffix(p, "memories.json") {
			t.Fatalf("the index of the files got a source of memories.json: %s", p)
		}
	}
}

func TestIndexPassHeldAcrossTheExportWritesNothingToTheFilesIndex(t *testing.T) {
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
	if !ran || err != nil {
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
	return plantFileSourceKey(t, a, id, "planted_"+id)
}

func plantFileSourceKey(t *testing.T, a *app.App, id, key string) string {
	t.Helper()
	p, err := (ingest.FileStore{Root: filepath.Join(filepath.Dir(app.NativePath()), "memories")}).Path(id)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.DB.Exec(`INSERT INTO sources(kind, path, mtime_ns, size, file_hash) VALUES('native', ?, 1, 1, 'x')`, p); err != nil {
		t.Fatal(err)
	}
	if _, err := a.DB.Exec(`INSERT INTO units(source_id, key, content_hash, kind, body, active) SELECT id, ?, 'h', 'memory', 'planted body', 1 FROM sources WHERE path=?`, key, p); err != nil {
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
	// The state crab's copy had: the index of memories.json holds a memory file
	// as a source (the path a real file will have) AND memories.json's own unit
	// for the same memory, same key. The seed once failed on UNIQUE sources.path,
	// then on UNIQUE units.source_id, units.key.
	plantFileSourceKey(t, a, "mem_fx_alpha", "mem_fx_alpha")
	plantFileSource(t, a, "mem_fx_beta") // and one with a unit of its own key
	rep, err := a.MigrateToFiles(context.Background())
	if err != nil {
		t.Fatalf("migrate with memory-file sources in the live index: %v", err)
	}
	if rep.Count != 3 {
		t.Fatalf("moved %d", rep.Count)
	}
	// the planted rows are gone, each memory is one unit on its own file
	files, _ := filepath.Glob(filepath.Join(filepath.Dir(app.NativePath()), "files.index-*.db"))
	if len(files) != 1 {
		t.Fatalf("files indexes: %v", files)
	}
	out := readIndex(t, files[0], "SELECT COUNT(*) FROM units WHERE key LIKE 'mem_fx_%' OR key LIKE 'planted_%'")
	if len(out) != 1 || out[0] != "3" {
		t.Fatalf("units of the three memories in the files index: %q", out)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(app.NativePath()), "memories", ".migrated")); err != nil {
		t.Fatal(err)
	}
}

// indexPathsOf are the source paths of the index files named pattern, read
// from disk (see filesIndexPaths).
func indexPathsOf(t *testing.T, pattern string) []string {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(filepath.Dir(app.NativePath()), pattern))
	var out []string
	for _, f := range files {
		out = append(out, readIndex(t, f, "SELECT path FROM sources")...)
	}
	return out
}

// One App kept open, as hug mcp is, across the switches in both directions:
// after each it remembers a memory, finds it at once, its passes run, and
// neither index holds a source of the other mode (crab, review of 3903f6048).
func TestOneOpenAppFollowsTheStoreAcrossExportAndMigrate(t *testing.T) {
	ctx := context.Background()
	a, cwd := migratedApp(t)
	b := a.Bound("", cwd)
	step := func(name, text, word string) {
		t.Helper()
		if name != "files" { // the first thing a long-running process does after a switch
			if _, err := a.Reindex(ctx); err != nil {
				t.Fatalf("%s: the first pass after the switch: %v", name, err)
			}
		}
		u, _, err := b.Remember(ctx, a, text, "fact", "", nil)
		if err != nil {
			t.Fatalf("%s: remember: %v", name, err)
		}
		if _, err := a.Reindex(ctx); err != nil {
			t.Fatalf("%s: a pass of the same open app: %v", name, err)
		}
		if got, err := a.DB.Resolve(u.SID); err != nil || !got.Active || got.Key != u.Key {
			t.Fatalf("%s: the index does not hold what was remembered: %+v %v", name, got, err)
		}
		res, err := a.Searcher.Search(ctx, word, search.Options{})
		found := false
		for _, r := range res {
			found = found || r.Unit.Key == u.Key
		}
		if err != nil || !found {
			t.Fatalf("%s: search %q does not find %s: %v (%d results)", name, word, u.Key, err, len(res))
		}
		for _, p := range indexPathsOf(t, "files.index-*.db") {
			if strings.HasSuffix(p, "memories.json") {
				t.Fatalf("%s: the files index holds %s", name, p)
			}
		}
		for _, p := range indexPathsOf(t, "index-*.db") {
			if strings.HasSuffix(p, ".md") {
				t.Fatalf("%s: the index of memories.json holds %s", name, p)
			}
		}
	}
	step("files", "Synthetic zebrafiles marker is first", "zebrafiles")
	if _, err := ingest.ExportJSON(app.NativePath()); err != nil {
		t.Fatal(err)
	}
	step("after export", "Synthetic zebraexport marker is second", "zebraexport")
	if _, err := a.MigrateToFiles(ctx); err != nil {
		t.Fatal(err)
	}
	step("after migrate", "Synthetic zebramigrate marker is third", "zebramigrate")
	if _, err := ingest.ExportJSON(app.NativePath()); err != nil {
		t.Fatal(err)
	}
	step("after the second export", "Synthetic zebraback marker is fourth", "zebraback")
}

// A switch in the middle of a pass heals: the pass runs once more with the
// options of the new mode, and the caller sees no error.
func TestAPassThatMeetsASwitchRunsAgainInTheNewMode(t *testing.T) {
	a, _ := migratedApp(t)
	n := 0
	index.PassHook = func(stage string) {
		if stage == "source" && n == 0 {
			n++
			if _, err := ingest.ExportJSON(app.NativePath()); err != nil {
				t.Error(err)
			}
		}
	}
	t.Cleanup(func() { index.PassHook = func(string) {} })
	if _, err := a.Reindex(context.Background()); err != nil {
		t.Fatalf("pass across the export: %v", err)
	}
	if n != 1 {
		t.Fatalf("the hook ran %d times", n)
	}
	if hasMD(sourcePaths(t, a)) {
		t.Fatalf("the index of memories.json holds memory files: %v", sourcePaths(t, a))
	}
}

// Only a second switch in a row reaches the caller.
func TestASecondSwitchInARowReachesTheCaller(t *testing.T) {
	a, _ := migratedApp(t)
	flips := 0
	index.PassHook = func(stage string) {
		if stage != "source" || flips >= 2 {
			return
		}
		flips++
		var err error
		if flips == 1 {
			_, err = ingest.ExportJSON(app.NativePath())
		} else {
			_, err = ingest.MigrateToFiles(app.NativePath())
		}
		if err != nil {
			t.Error(err)
		}
	}
	t.Cleanup(func() { index.PassHook = func(string) {} })
	_, err := a.Reindex(context.Background())
	if !errors.Is(err, index.ErrModeChanged) {
		t.Fatalf("two switches in a row: %v", err)
	}
}
