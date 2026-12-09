package cache

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/internal/task"
)

// shippedFile is a doing task with a shipped note and an open check: under
// schema 36 Parse cached a shipped-not-done finding for it.
const shippedFile = "---\nid: 7zg9mf\ntitle: Filter the list\nstate: doing\ntype: feature\nassignee: [\"crab\"]\nstage: active\ndoing_since: \"2026-11-20T10:00\"\n---\n\n" +
	"## Goal\nThe list opens with open work.\n\n## Purpose\nP.\n\n## Principle\nQ.\n\n## Depends on\n\n## Acceptance\n- [x] built\n- [ ] a key test\n\n" +
	"## Notes\n\nshipped in v0.1.0 (61bfb21)\n\n## History\n- 2026-11-20T10:00 todo -> doing/active (take)\n"

// fxd9xd (crab's ruling 2026-12-09): the board-state codes left Parse, so
// a cache written under schema 36 (with shipped-not-done in its findings
// column) is rebuilt, never read: this hug's lint does not serve 36's
// board-state finding.
func TestSchema36CacheRebuiltNotRead(t *testing.T) {
	root := t.TempDir()
	put(t, root, "7/7zg9mf.md", []byte(shippedFile))
	old := time.Now().Add(-time.Hour)
	if e := os.Chtimes(filepath.Join(root, "7/7zg9mf.md"), old, old); e != nil {
		t.Fatal(e)
	}
	if SchemaVersion == "36" {
		t.Fatalf("SchemaVersion is still 36: the board-state findings 36 cached would be served\nfix: bump SchemaVersion in huginn/internal/cache/cache.go")
	}
	common := t.TempDir()
	db := filepath.Join(common, "huginn", "cache-"+SchemaVersion+".db")
	// A v36 cache at this hug's path: schema_version 36, a shipped-not-done
	// finding stored for the task.
	func() {
		defer func(v string) { schema = v }(schema)
		schema = "36"
		c := openTest(t, root, db, nil)
		defer c.Close()
		if _, e := c.Lint(context.Background()); e != nil {
			t.Fatal(e)
		}
		if _, e := c.db.Exec(`UPDATE tasks SET findings=? WHERE path='7/7zg9mf.md'`, `[{"path":"7/7zg9mf.md","line":1,"problem":"shipped, but doing: release v0.1.0 contains commit 61bfb21 naming 7zg9mf (its note says so) and check 2 is open; crab: does it hold, or strike it?","code":"shipped-not-done","fix":"hug task check 7zg9mf 2"}]`); e != nil {
			t.Fatal(e)
		}
	}()
	c := openTest(t, root, db, nil)
	defer c.Close()
	st, e := c.Sync(context.Background())
	if e != nil || !st.Rebuilt {
		t.Fatalf("a v36 cache was read, not rebuilt: %+v %v", st, e)
	}
	fs, e := c.Lint(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	for _, f := range fs {
		if task.FindingCode(f.Problem) == "shipped-not-done" {
			t.Fatalf("schema %s serves 36's shipped-not-done: %s", SchemaVersion, f.Problem)
		}
	}
}
