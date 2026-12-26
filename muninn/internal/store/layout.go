package store

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"modernc.org/sqlite"

	"github.com/veridit/hug/internal/env"
	"github.com/veridit/hug/internal/flock"
	"github.com/veridit/hug/internal/sharefile"
	"github.com/veridit/hug/internal/shellquote"
)

// The index in its own database (1qe1xk). muninn.db keeps what cannot be
// rebuilt from the memory files (short ids, suppressions, inferred types,
// injections, the fix trail, dream items, capture bookkeeping); the derived
// index (units, full-text search, vectors, the concept graph, neighbour
// lists and their queues) lives in a generation file, index-NNNNNN.db, that
// the one line in index.current names. A full rebuild writes
// index-<g+1>.db.new beside the live generation and swaps it in by renaming
// index.current: a database is never renamed or deleted while it is open
// (renaming a file over a live WAL database reads the new file through the
// old WAL, silently: DESIGN-1qe1xk.md). Every process that has a generation
// open holds a shared lock on its .use file; a generation that is not
// current is deleted only once an exclusive try-lock on that file succeeds.
//
// Every opener finds the index through Current, and the swap is Swap: there
// is no second way to name the index file.

// IndexTables are the tables that live in the index generation.
var IndexTables = []string{"sources", "units", "units_fts", "embeddings", "sketches", "qvecs", "neighbors",
	"index_pending", "index_deltas", "index_gen", "concepts", "unit_concepts", "communities", "unit_communities",
	"graph_vertex", "graph_community", "graph_save_units", "unit_anchors"}

// indexMetaKeys are the meta keys that describe the index; they live in
// its index_meta table, the rest in muninn.db's meta.
var indexMetaKeys = map[string]bool{"pipeline_hash": true, "pipeline_query_prefix": true, "source_recipe": true,
	"anchor_recipe": true, "graph_m": true, "graph_moved": true,
	// the journal position the index has read: a fact about this index (fr2205)
	"files_journal_gen": true, "files_journal_off": true,
	"units_branch": true}

// layout names a store's index files: muninn.db's are index.current and
// index-NNNNNN.db beside it; another database file's (tests) carry its name
// as a prefix, so two stores can share a folder.
type layout struct{ dir, prefix string }

func layoutOf(memPath string) layout {
	base := filepath.Base(memPath)
	prefix := ""
	if base != "muninn.db" {
		prefix = base + "."
	}
	// Memories kept as files (fr2205) have an index of their own, named
	// files.index-NNNNNN.db: an older hug, which still reads memories.json,
	// writes index.current's generation and removes every unit its small
	// file does not hold. It never opens this one.
	if _, err := os.Stat(MigratedMarker(filepath.Dir(memPath))); err == nil {
		prefix += "files."
	}
	return layout{filepath.Dir(memPath), prefix}
}

func (l layout) pointer() string         { return filepath.Join(l.dir, l.prefix+"index.current") }
func (l layout) rebuildLock() string     { return filepath.Join(l.dir, l.prefix+"index.rebuild.lock") }
func (l layout) genName(n int) string    { return fmt.Sprintf("%sindex-%06d.db", l.prefix, n) }
func (l layout) path(name string) string { return filepath.Join(l.dir, name) }

var genRe = regexp.MustCompile(`^index-([0-9]{6})\.db$`)

// genNumber is n of a valid generation name, or 0.
func (l layout) genNumber(name string) int {
	if !strings.HasPrefix(name, l.prefix) {
		return 0
	}
	m := genRe.FindStringSubmatch(strings.TrimPrefix(name, l.prefix))
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

// generations lists the generation files in the folder, oldest first, and
// the highest number used by any generation or build.
func (l layout) generations() (names []string, highest int) {
	entries, _ := os.ReadDir(l.dir)
	for _, e := range entries {
		name := e.Name()
		if n := l.genNumber(strings.TrimSuffix(name, ".new")); n > 0 {
			highest = max(highest, n)
			if !strings.HasSuffix(name, ".new") {
				names = append(names, name)
			}
		}
	}
	sort.Strings(names)
	return names, highest
}

// Current reads the generation index.current names: "" when there is no
// pointer yet (a store from before 1qe1xk, or a new one), an error naming
// the fix when it holds anything but a generation name in its own folder.
func Current(memPath string) (string, error) {
	l := layoutOf(memPath)
	b, err := sharefile.ReadFile(l.pointer())
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	name := strings.TrimSpace(string(b))
	if l.genNumber(name) == 0 {
		return "", l.badPointer(fmt.Sprintf("holds %q, not an index generation name (%sindex-NNNNNN.db, no folder)", name, l.prefix))
	}
	return name, nil
}

// badPointer is the error of a pointer Open cannot follow, with the fix:
// name the newest generation there is, or remove the pointer so the next
// open starts an empty index the next pass fills from the memory files.
func (l layout) badPointer(what string) error {
	gens, _ := l.generations()
	fix := fmt.Sprintf("fix: rm %s (hug mem index then rebuilds the index from the memory files)", shellquote.Quote(shellquote.Current(), l.pointer()))
	if len(gens) > 0 {
		fix = fmt.Sprintf("fix: printf '%%s\\n' %s > %s", gens[len(gens)-1], shellquote.Quote(shellquote.Current(), l.pointer()))
	}
	return fmt.Errorf("hug: %s %s\n%s", l.pointer(), what, fix)
}

// Swap makes name the current generation: index.current is written beside
// itself and renamed over (the one rename; sharefile.Rename replaces a file
// others have open, on Windows too).
func Swap(memPath, name string) error { return swapIn(layoutOf(memPath), name) }

func swapIn(l layout, name string) error {
	if l.genNumber(name) == 0 {
		return fmt.Errorf("swap: %q is not an index generation name", name)
	}
	// index.current never names a missing file, whatever the caller does
	// (crab 23:10Z): a build is renamed to its name before it is swapped in.
	if _, err := os.Stat(l.path(name)); err != nil {
		return fmt.Errorf("hug: will not point %s at %s, which does not exist (%v); the index in use is unchanged\nfix: hug mem index --rebuild",
			filepath.Base(l.pointer()), name, err)
	}
	tmp := l.pointer() + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(name + "\n"); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return sharefile.Rename(tmp, l.pointer())
}

// afterPointerRead runs between holdGeneration's first read of the pointer
// and its lock: a test swaps and cleans up there. nil in production.
var afterPointerRead func(name string)

// holdGeneration takes the shared lock on the current generation's .use
// file and returns its name: the pointer is read again under the lock, so a
// swap and cleanup between the read and the lock cannot hand out a
// generation being deleted. "" means there is no pointer.
func holdGeneration(memPath string) (name string, release func(), err error) {
	l := layoutOf(memPath)
	for i := 0; ; i++ {
		name, err := Current(memPath)
		if err != nil || name == "" {
			return name, nil, err
		}
		if afterPointerRead != nil {
			afterPointerRead(name)
		}
		release, err := flock.AcquireShared(l.path(name) + ".use")
		if err != nil {
			return "", nil, err
		}
		again, err := Current(memPath)
		if err == nil && again == name {
			if _, err := os.Stat(l.path(name)); err != nil {
				release()
				return "", nil, l.badPointer(fmt.Sprintf("names %s, which does not exist (%v)", name, err))
			}
			return name, release, nil
		}
		release()
		if err != nil {
			return "", nil, err
		}
		if i > 100 {
			return "", nil, fmt.Errorf("hug: %s keeps changing\nfix: retry when hug mem index --rebuild has finished", l.pointer())
		}
	}
}

// The pool. Every connection opens an index generation as main and
// attaches muninn.db as mem, both read-write: unqualified names find the
// index's tables in main first and the memory tables in mem, so the 248
// call sites that join across the two (stats, dream, tidy) keep their SQL.
// A BEGIN IMMEDIATE locks both files, as it locked the one file before;
// the generation a rebuild writes is never one a pool has open.
//
// genConnector knows the generation its new connections open. Refresh
// moves it to the one index.current names (a swap happened); connections
// still on the old one are dropped when database/sql next hands them out
// (ResetSession), except inside a transaction, and the old generation's
// .use lock is let go with its last connection.

type genRef struct {
	name    string
	release func() // the shared lock on name.use; nil for a build
	refs    int
}

type genConnector struct {
	memPath string
	file    func(name string) string // the file a generation name opens
	txlock  string
	memMode string // "rwc" for the live pool, "ro" for a build until Finish, then "rw"
	mu      sync.Mutex
	cur     *genRef
}

func (c *genConnector) current() *genRef {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cur
}

// switchTo makes name the generation new connections open.
func (c *genConnector) switchTo(name string, release func()) {
	c.mu.Lock()
	old := c.cur
	c.cur = &genRef{name: name, release: release}
	free := old != nil && old.refs == 0
	c.mu.Unlock()
	if free && old.release != nil {
		old.release()
	}
}

func (c *genConnector) unref(g *genRef) {
	c.mu.Lock()
	g.refs--
	free := g.refs == 0 && g != c.cur
	c.mu.Unlock()
	if free && g.release != nil {
		g.release()
	}
}

// close lets the current generation go (the pool is closed).
func (c *genConnector) close() {
	c.mu.Lock()
	g := c.cur
	c.cur = &genRef{}
	free := g != nil && g.refs == 0
	c.mu.Unlock()
	if free && g.release != nil {
		g.release()
	}
}

func (c *genConnector) Driver() driver.Driver { return nil }

func (c *genConnector) Connect(ctx context.Context) (driver.Conn, error) {
	c.mu.Lock()
	g := c.cur
	g.refs++
	memMode := c.memMode
	c.mu.Unlock()
	if g.name == "" {
		c.unref(g)
		return nil, errors.New("hug: the memory store is closed")
	}
	conn, err := openAttached(ctx, c.file(g.name), "rw", c.txlock, c.memPath, memMode)
	if err != nil {
		c.unref(g)
		return nil, err
	}
	return &genConn{inner: conn, gen: g, c: c}, nil
}

// openAttached opens one connection: main is file, muninn.db attached as mem.
func openAttached(ctx context.Context, file, mode, txlock, memPath, memMode string) (driver.Conn, error) {
	sc, err := sqlite.NewConnector(FileURI(file) + "?mode=" + mode + "&" + pragmas(txlock))
	if err != nil {
		return nil, err
	}
	conn, err := sc.Connect(ctx)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", filepath.Base(file), err)
	}
	ex := conn.(driver.ExecerContext)
	if _, err := ex.ExecContext(ctx, `ATTACH DATABASE ? AS mem`, []driver.NamedValue{{Ordinal: 1, Value: FileURI(memPath) + "?mode=" + memMode}}); err != nil {
		conn.Close()
		return nil, fmt.Errorf("attach %s: %w", filepath.Base(memPath), err)
	}
	if memMode != "ro" {
		if _, err := ex.ExecContext(ctx, memPragmas, nil); err != nil {
			conn.Close()
			return nil, fmt.Errorf("%s pragmas: %w", filepath.Base(memPath), err)
		}
	}
	return conn, nil
}

// memPragmas are store.Open's per-database pragmas, for the attached file.
const memPragmas = `PRAGMA mem.journal_mode=WAL; PRAGMA mem.synchronous=NORMAL; PRAGMA mem.journal_size_limit=0;
PRAGMA mem.mmap_size=1073741824; PRAGMA mem.cache_size=-32768;`

// pragmas are store.Open's (see the comment there).
func pragmas(txlock string) string {
	return "_pragma=busy_timeout(" + strconv.Itoa(BusyTimeout) + ")&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=synchronous(NORMAL)" +
		"&_pragma=wal_autocheckpoint(16384)&_pragma=journal_size_limit(0)" +
		"&_pragma=mmap_size(1073741824)&_pragma=cache_size(-32768)&_txlock=" + txlock
}

// genConn is one pooled connection on generation gen. inTx tracks a
// transaction begun by SQL (BEGIN ... COMMIT, as index steps do) or by
// BeginTx: such a connection is never dropped for a newer generation.
type genConn struct {
	inner driver.Conn
	gen   *genRef
	c     *genConnector
	inTx  bool
}

func (g *genConn) stale() bool { return !g.inTx && g.c.current() != g.gen }

func (g *genConn) Prepare(q string) (driver.Stmt, error) { return g.inner.Prepare(q) }
func (g *genConn) PrepareContext(ctx context.Context, q string) (driver.Stmt, error) {
	traceStmt(q)
	return g.inner.(driver.ConnPrepareContext).PrepareContext(ctx, q)
}
func (g *genConn) Close() error {
	err := g.inner.Close()
	g.c.unref(g.gen)
	return err
}
func (g *genConn) Begin() (driver.Tx, error) { //nolint:staticcheck // driver.Conn requires it
	return g.BeginTx(context.Background(), driver.TxOptions{})
}
func (g *genConn) BeginTx(ctx context.Context, o driver.TxOptions) (driver.Tx, error) {
	tx, err := g.inner.(driver.ConnBeginTx).BeginTx(ctx, o)
	if err != nil {
		return nil, err
	}
	g.inTx = true
	return genTx{tx, g}, nil
}
func (g *genConn) ExecContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Result, error) {
	traceStmt(q)
	r, err := g.inner.(driver.ExecerContext).ExecContext(ctx, q, args)
	g.track(q, err)
	return r, err
}
func (g *genConn) QueryContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	traceStmt(q)
	return g.inner.(driver.QueryerContext).QueryContext(ctx, q, args)
}
func (g *genConn) Ping(ctx context.Context) error { return g.inner.(driver.Pinger).Ping(ctx) }
func (g *genConn) ResetSession(ctx context.Context) error {
	if g.stale() {
		return driver.ErrBadConn
	}
	return g.inner.(driver.SessionResetter).ResetSession(ctx)
}
func (g *genConn) IsValid() bool { return !g.stale() && g.inner.(driver.Validator).IsValid() }

// track follows BEGIN/COMMIT/ROLLBACK run as SQL.
func (g *genConn) track(q string, err error) {
	w := strings.ToUpper(strings.TrimSpace(q))
	switch {
	case strings.HasPrefix(w, "BEGIN"):
		g.inTx = err == nil
	case strings.HasPrefix(w, "COMMIT"), strings.HasPrefix(w, "END"):
		if err == nil {
			g.inTx = false
		}
	case strings.HasPrefix(w, "ROLLBACK") && !strings.HasPrefix(strings.Join(strings.Fields(w), " "), "ROLLBACK TO"):
		g.inTx = false
	}
}

type genTx struct {
	driver.Tx
	g *genConn
}

func (t genTx) Commit() error   { t.g.inTx = false; return t.Tx.Commit() }
func (t genTx) Rollback() error { t.g.inTx = false; return t.Tx.Rollback() }

// openPool opens the store's pool on the generation it holds.
func openPool(memPath, name string, release func(), build string) (*sql.DB, *genConnector) {
	l := layoutOf(memPath)
	c := &genConnector{memPath: memPath, txlock: "immediate", memMode: "rwc", file: l.path}
	if build != "" {
		// A rebuild attaches muninn.db read-only: BEGIN IMMEDIATE takes a
		// read transaction on a read-only attachment, so the build's steps
		// never hold muninn.db's write lock against remember (crab 23:55Z,
		// TestRebuildPassesLeaveMuninnDBWriteLockFree). A unit whose short
		// id needs a muninn.db write waits for Finish (ErrSIDDeferred).
		c.file = func(string) string { return build }
		c.memMode = "ro"
	}
	c.cur = &genRef{name: name, release: release}
	db := sql.OpenDB(c)
	db.SetMaxOpenConns(1) // single writer; WAL lets other processes read
	return db, c
}

// Refresh moves the pool to the generation index.current names, if a
// rebuild swapped one in since: the next statement outside a transaction
// reads the new generation. A connection inside a transaction finishes on
// the generation it began on.
func (d *DB) Refresh() error {
	if d.gen == nil || d.build != "" {
		return nil
	}
	name, err := Current(d.Path)
	if err != nil {
		return err
	}
	if name == "" || name == d.gen.current().name {
		return nil
	}
	name, release, err := holdGeneration(d.Path)
	if err != nil {
		return err
	}
	if name == "" {
		return nil
	}
	if name == d.gen.current().name {
		release()
		return nil
	}
	d.gen.switchTo(name, release)
	// Idle connections on the old generation go now, and its lock with them.
	d.DB.SetMaxIdleConns(0)
	d.DB.SetMaxIdleConns(2)
	return nil
}

// LockPath names the file a pass's lock files hang off: the build's own
// for a rebuild, so it never takes a live pass's lock.
func (d *DB) LockPath() string {
	if d.build != "" {
		return d.build
	}
	return d.Path
}

// Generation is the index generation the pool reads now.
func (d *DB) Generation() string {
	if d.gen == nil {
		return ""
	}
	if d.build != "" {
		return filepath.Base(d.build)
	}
	return d.gen.current().name
}

// IndexPath is the file the pool's index generation lives in.
func (d *DB) IndexPath() string {
	if d.build != "" {
		return d.build
	}
	return layoutOf(d.Path).path(d.Generation())
}

// Close closes the pool and lets its generation go.
func (d *DB) Close() error {
	err := d.DB.Close()
	if d.gen != nil {
		d.gen.close()
	}
	return err
}

// ReadOnly opens the store for reading only, with no migration: main is
// the current generation, muninn.db attached as mem (tidy.ReadGraph).
func ReadOnly(memPath string) (*sql.DB, func(), error) {
	name, release, err := holdGeneration(memPath)
	if err != nil {
		return nil, nil, err
	}
	if name == "" {
		return nil, nil, fmt.Errorf("hug: %s has no index yet\nfix: hug mem index", filepath.Dir(memPath))
	}
	l := layoutOf(memPath)
	db := sql.OpenDB(roConnector{l.path(name), memPath})
	db.SetMaxOpenConns(1)
	return db, func() { db.Close(); release() }, nil
}

type roConnector struct{ file, memPath string }

func (c roConnector) Driver() driver.Driver { return nil }
func (c roConnector) Connect(ctx context.Context) (driver.Conn, error) {
	return openAttached(ctx, c.file, "ro", "deferred", c.memPath, "ro")
}

// SplitPause marks the gap between a write's muninn.db transaction and its
// index transaction: with HUG_TEST_SPLIT_PAUSE set (tests), it creates that
// file and waits to be killed there.
func SplitPause() {
	p := env.Get(env.TestSplitPause)
	if p == "" {
		return
	}
	os.WriteFile(p, nil, 0o600)
	for {
		time.Sleep(time.Hour)
	}
}

// BuildPause marks the moment a rebuild's new file exists and nothing has
// it open: no journal, no lock file yet (4qxnpt); a rebuild killed here
// leaves the bare index-NNNNNN.db.new, which the next open deletes. With
// HUG_TEST_BUILD_PAUSE set (tests), it creates that file and waits for one
// byte on stdin.
func BuildPause() {
	p := env.Get(env.TestBuildPause)
	if p == "" {
		return
	}
	os.WriteFile(p, nil, 0o600)
	os.Stdin.Read(make([]byte, 1))
}

// Cleanup deletes what no process uses: generations that are not current
// and whose .use lock is free, and builds (.new) left by a rebuild that is
// not running. It runs at each pass start.
func (d *DB) Cleanup() {
	if d.gen == nil || d.build != "" {
		return
	}
	cleanup(d.Path)
}

func cleanup(memPath string) {
	l := layoutOf(memPath)
	cur, err := Current(memPath)
	if err != nil || cur == "" {
		return
	}
	entries, _ := os.ReadDir(l.dir)
	rebuilding := true
	if rel, ok, err := flock.TryAcquire(l.rebuildLock()); err == nil && ok {
		rebuilding = false
		defer rel()
	}
	for _, e := range entries {
		name := e.Name()
		switch {
		case strings.HasSuffix(name, ".new") && l.genNumber(strings.TrimSuffix(name, ".new")) > 0:
			if !rebuilding {
				removeDB(l.path(name))
			}
		case buildLeftover(l, name):
			// A dead build's turn and pass locks (LockPath): nobody holds them
			// once no rebuild runs.
			if !rebuilding {
				os.Remove(l.path(name))
			}
		case l.genNumber(name) > 0 && name != cur:
			rel, ok, err := flock.TryAcquire(l.path(name) + ".use")
			if err != nil || !ok {
				continue
			}
			removeDB(l.path(name))
			rel()
			os.Remove(l.path(name) + ".use")
		case strings.HasSuffix(name, ".use") && l.genNumber(strings.TrimSuffix(name, ".use")) > 0:
			if _, err := os.Stat(l.path(strings.TrimSuffix(name, ".use"))); os.IsNotExist(err) {
				os.Remove(l.path(name))
			}
		}
	}
}

// removeDB deletes a database file and its journals.
func removeDB(p string) {
	for _, s := range []string{"", "-wal", "-shm", "-journal"} {
		os.Remove(p + s)
	}
}

// MovedFix is what a hug from before 1qe1xk says when it reads or writes
// the index in muninn.db, which the move left as guards: no apostrophes,
// it is an SQL string literal.
const MovedFix = "hug: this hug is older than v0.7.137 and cannot use this memory store: its index moved out of muninn.db " +
	"into its own file (index.current names it); fix: restart it (jcode: mcp action=reload server=hug; " +
	"Claude/Codex: quit and reopen the app), or upgrade it (brew upgrade veridit/tap/hug)"

// The guards. After the move, muninn.db keeps every moved name, so that a
// hug from before it (an MCP server started earlier keeps running) cannot
// make an empty index there: its schema is all CREATE ... IF NOT EXISTS,
// a no-op on a name that exists. A name an old schema indexes must stay a
// table (SQLite checks "views may not be indexed" before IF NOT EXISTS):
// those five are stub tables with one row, the old index and trigger
// names, triggers that refuse every write with MovedFix, and a generated
// column (id, a units read) whose read fails with it. The other thirteen
// are views whose read fails with MovedFix (json_extract with a bad path,
// as OldHugView) and whose writes INSTEAD OF triggers refuse.
var stubGuards = map[string]struct {
	indexes  [][2]string // name, columns
	triggers string      // trigger name prefix: <prefix>i, u, d
	read     string      // the generated column whose read fails: SELECT * and every
	// read naming it end with the fix (an old hug's reads of units name id;
	// of the others, SELECT * or the pair columns, which come before it)
}{
	"units": {[][2]string{{"units_hash", "content_hash"}, {"units_scope", "scope, active, kind, content_hash"},
		{"units_sid", "sid"}, {"units_origin", "origin"}}, "units_a", "id"},
	"neighbors":        {[][2]string{{"neighbors_nbr", "nbr_id"}}, "neighbors_gen_", "hug_fix"},
	"unit_concepts":    {[][2]string{{"unit_concepts_c", "concept_id"}}, "unit_concepts_moved_", "hug_fix"},
	"unit_communities": {[][2]string{{"unit_communities_u", "unit_id"}}, "unit_communities_moved_", "hug_fix"},
	"unit_anchors":     {[][2]string{{"unit_anchors_anchor", "anchor, unit_id"}}, "unit_anchors_moved_", "hug_fix"},
}

// viewTriggers are the trigger names an old schema creates on a viewed name.
var viewTriggers = map[string]string{"graph_vertex": "graph_vertex_gen_", "graph_community": "graph_community_gen_",
	"communities": "communities_gen_"}

func movedRead() string { return `json_extract('{}', '` + MovedFix + `')` }

// guardSQL is the DDL that puts the guard for table in muninn.db (mem),
// with the columns the index generation (main) gives it.
func guardSQL(table string, cols []string) []string {
	raise := `SELECT RAISE(ABORT, '` + MovedFix + `');`
	if g, ok := stubGuards[table]; ok {
		var plain []string
		for _, c := range cols {
			if c != g.read {
				plain = append(plain, c)
			}
		}
		qs := []string{
			`CREATE TABLE mem.` + table + `(hug_moved INTEGER, ` + strings.Join(plain, ", ") + `)`,
			`INSERT INTO mem.` + table + `(hug_moved) VALUES(1)`,
		}
		if g.read != "" {
			qs = append(qs, `ALTER TABLE mem.`+table+` ADD COLUMN `+g.read+` AS (`+movedRead()+`) VIRTUAL`)
		}
		for _, ix := range g.indexes {
			qs = append(qs, `CREATE INDEX mem.`+ix[0]+` ON `+table+`(`+ix[1]+`)`)
		}
		for _, op := range []string{"INSERT", "UPDATE", "DELETE"} {
			name := g.triggers + strings.ToLower(op[:1])
			if table == "units" {
				name = map[string]string{"INSERT": "units_ai", "UPDATE": "units_au", "DELETE": "units_ad"}[op]
			}
			qs = append(qs, `CREATE TRIGGER mem.`+name+` BEFORE `+op+` ON `+table+` BEGIN `+raise+` END`)
		}
		return qs
	}
	nulls := make([]string, len(cols))
	for i := range nulls {
		nulls[i] = "NULL"
	}
	qs := []string{`CREATE VIEW mem.` + table + `(` + strings.Join(cols, ", ") + `) AS SELECT ` + strings.Join(nulls, ", ") +
		` WHERE ` + movedRead() + ` IS NULL`}
	prefix := viewTriggers[table]
	if prefix == "" {
		prefix = table + "_moved_"
	}
	for _, op := range []string{"INSERT", "UPDATE", "DELETE"} {
		qs = append(qs, `CREATE TRIGGER mem.`+prefix+strings.ToLower(op[:1])+` INSTEAD OF `+op+` ON `+table+` BEGIN `+raise+` END`)
	}
	return qs
}

// isGuard reports whether muninn.db's object name is the guard.
func isGuard(q interface {
	QueryRow(string, ...any) *sql.Row
}, table string) bool {
	var typ string
	if q.QueryRow(`SELECT type FROM mem.sqlite_master WHERE name=?`, table).Scan(&typ) != nil {
		return false
	}
	if _, stub := stubGuards[table]; stub {
		var n int
		q.QueryRow(`SELECT count(*) FROM pragma_table_info(?, 'mem') WHERE name='hug_moved'`, table).Scan(&n)
		return typ == "table" && n == 1
	}
	return typ == "view"
}

// installGuards drops what is left of the index in muninn.db (the tables
// the move copied out, the graph save's shadows) and puts the guards in
// their place. It runs inside migrateOnce's transaction, once a generation
// exists: the copy is complete before anything is dropped.
func (d *DB) installGuards() error {
	for _, shadow := range []string{"graph_save_vertex", "graph_save_community", "graph_save_communities"} {
		if _, err := d.Exec(`DROP TABLE IF EXISTS mem.` + shadow); err != nil {
			return err
		}
	}
	for _, t := range IndexTables {
		if isGuard(d, t) {
			continue
		}
		var typ string
		if d.QueryRow(`SELECT type FROM mem.sqlite_master WHERE name=?`, t).Scan(&typ) == nil {
			if _, err := d.Exec(`DROP ` + strings.ToUpper(typ) + ` mem.` + t); err != nil {
				return fmt.Errorf("drop moved %s: %w", t, err)
			}
		}
		// Old index or trigger names left on another table would turn a
		// guard's CREATE into an error.
		for _, q := range guardSQL(t, nil) {
			if f := strings.Fields(q); len(f) > 2 && (f[1] == "INDEX" || f[1] == "TRIGGER") {
				d.Exec(`DROP ` + f[1] + ` IF EXISTS ` + f[2])
			}
		}
		cols, err := d.columns(t)
		if err != nil {
			return err
		}
		for _, q := range guardSQL(t, cols) {
			if _, err := d.Exec(q); err != nil {
				return fmt.Errorf("guard %s: %w (%s)", t, err, q)
			}
		}
	}
	keys := make([]string, 0, len(indexMetaKeys))
	for k := range indexMetaKeys {
		keys = append(keys, "'"+k+"'")
	}
	_, err := d.Exec(`DELETE FROM mem.meta WHERE key IN (` + strings.Join(keys, ",") + `)`)
	return err
}

// columns lists table's columns in the index generation (main).
func (d *DB) columns(table string) ([]string, error) {
	rows, err := d.Query(`SELECT name FROM pragma_table_info(?, 'main') ORDER BY cid`, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cols []string
	for rows.Next() {
		var c string
		rows.Scan(&c)
		cols = append(cols, c)
	}
	if len(cols) == 0 {
		return nil, fmt.Errorf("index table %s has no columns", table)
	}
	return cols, rows.Err()
}

// firstGeneration gives a store with no index.current its first index
// generation, under the init lock. A store from before 1qe1xk has its index
// in muninn.db: it is copied, rows and full-text data as they are (no
// re-embedding, no re-tokenising), into index-000001.db.new, which is
// renamed and named in index.current. muninn.db is changed only after
// that, by Open's migration (installGuards), so a crash at any point
// leaves either the old store, untouched, or a complete generation.
func firstGeneration(memPath string) error {
	release, err := flock.Acquire(memPath + ".init.lock")
	if err != nil {
		return err
	}
	defer release()
	if name, err := Current(memPath); err != nil || name != "" {
		return err
	}
	l := layoutOf(memPath)
	_, highest := l.generations()
	name := l.genName(highest + 1)
	build := l.path(name) + ".new"
	removeDB(build)
	if err := copyIndex(build, memPath); err != nil {
		removeDB(build)
		return fmt.Errorf("move the index out of %s: %w\nfix: retry (hug mem stats); the store is unchanged", filepath.Base(memPath), err)
	}
	if err := os.Rename(build, l.path(name)); err != nil {
		return err
	}
	return Swap(memPath, name)
}

// copyIndex writes a new generation at build with the index tables of the
// store at memPath, if it has them.
func copyIndex(build, memPath string) error {
	sc, err := sqlite.NewConnector(FileURI(build) + "?mode=rwc&_pragma=busy_timeout(" + strconv.Itoa(BusyTimeout) + ")")
	if err != nil {
		return err
	}
	db := sql.OpenDB(sc)
	defer db.Close()
	db.SetMaxOpenConns(1)
	for _, q := range []string{`PRAGMA journal_mode=OFF`, `PRAGMA synchronous=OFF`, indexSchema} {
		if _, err := db.Exec(q); err != nil {
			return err
		}
	}
	if _, err := os.Stat(memPath); err != nil {
		return nil
	}
	if _, err := db.Exec(`ATTACH DATABASE ? AS old`, FileURI(memPath)+"?mode=rw"); err != nil {
		return err
	}
	var legacy int
	if err := db.QueryRow(`SELECT count(*) FROM old.sqlite_master WHERE type='table' AND name='units'
	  AND NOT EXISTS(SELECT 1 FROM pragma_table_info('units','old') WHERE name='hug_moved')`).Scan(&legacy); err != nil {
		return err
	}
	if legacy == 0 {
		return nil
	}
	// Triggers off while copying: the full-text rows are copied as they
	// are, and index_gen is copied, not counted again.
	var triggers []string
	rows, err := db.Query(`SELECT name FROM main.sqlite_master WHERE type='trigger'`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var n string
		rows.Scan(&n)
		triggers = append(triggers, n)
	}
	rows.Close()
	if _, err := db.Exec(`BEGIN`); err != nil {
		return err
	}
	defer db.Exec(`ROLLBACK`)
	for _, t := range triggers {
		if _, err := db.Exec(`DROP TRIGGER main.` + t); err != nil {
			return err
		}
	}
	tables := append([]string(nil), IndexTables...)
	tables = append(tables, "units_fts_data", "units_fts_idx", "units_fts_docsize", "units_fts_config")
	for _, t := range tables {
		if t == "units_fts" {
			continue
		}
		var have int
		db.QueryRow(`SELECT count(*) FROM old.sqlite_master WHERE type='table' AND name=?`, t).Scan(&have)
		if have == 0 {
			continue
		}
		var cols []string
		rows, err := db.Query(`SELECT n.name FROM pragma_table_info(?, 'main') n
		  WHERE n.name IN (SELECT name FROM pragma_table_info(?, 'old')) ORDER BY n.cid`, t, t)
		if err != nil {
			return err
		}
		for rows.Next() {
			var c string
			rows.Scan(&c)
			cols = append(cols, `"`+c+`"`)
		}
		rows.Close()
		list := strings.Join(cols, ",")
		if _, err := db.Exec(`DELETE FROM main.` + t); err != nil {
			return err
		}
		if _, err := db.Exec(`INSERT INTO main.` + t + `(` + list + `) SELECT ` + list + ` FROM old.` + t); err != nil {
			return fmt.Errorf("copy %s: %w", t, err)
		}
	}
	keys := make([]string, 0, len(indexMetaKeys))
	for k := range indexMetaKeys {
		keys = append(keys, "'"+k+"'")
	}
	if _, err := db.Exec(`INSERT INTO main.index_meta(key, value) SELECT key, value FROM old.meta WHERE key IN (` + strings.Join(keys, ",") + `)`); err != nil {
		return err
	}
	if _, err := db.Exec(indexSchema); err != nil {
		return err
	}
	if _, err := db.Exec(`COMMIT`); err != nil {
		return err
	}
	if _, err := db.Exec(`DETACH DATABASE old`); err != nil {
		return err
	}
	var ok string
	if err := db.QueryRow(`PRAGMA main.quick_check`).Scan(&ok); err != nil || ok != "ok" {
		return fmt.Errorf("the copy fails its check: %s %v", ok, err)
	}
	return nil
}

// ErrRebuilding is returned by BeginBuild while another rebuild runs.
var ErrRebuilding = errors.New("a rebuild of the index is running")

// Build is a rebuild in progress: a pool on index-<g+1>.db.new with
// muninn.db attached, which no reader ever opens. Seed copies what can be
// kept from the live generation; Finish renames the file and swaps it in.
type Build struct {
	*DB
	memPath, name string
	release       func()
	l             layout
	// Carried is what SeedFiles took over from the live index: unit id ->
	// its text hash and active flag. The neighbour list of such a unit is
	// kept (exj7gq); a pass that rewrites it with the same hash and flag
	// queues nothing for it.
	Carried map[int64]CarriedUnit
}

// CarriedUnit is a seeded unit whose neighbour list was copied.
type CarriedUnit struct {
	Hash   string
	Active bool
}

// BeginBuild takes index.rebuild.lock (busy: ErrRebuilding, with a fix),
// deletes any build a killed rebuild left, and creates a fresh one.
func BeginBuild(memPath string) (*Build, error) { return beginBuild(memPath, layoutOf(memPath)) }

// BeginFilesBuild is BeginBuild for the index of a store whose memories are
// files (files.index-NNNNNN.db), made before the marker exists: the
// migration builds it, then writes the marker, and recall is never blank.
// It has its own rebuild lock.
func BeginFilesBuild(memPath string) (*Build, error) {
	return beginBuild(memPath, filesLayout(memPath))
}

func filesLayout(memPath string) layout {
	l := layoutOf(memPath)
	if !strings.HasSuffix(l.prefix, "files.") {
		l.prefix += "files."
	}
	return l
}

func beginBuild(memPath string, l layout) (*Build, error) {
	release, ok, err := flock.TryAcquire(l.rebuildLock())
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("%w\nfix: wait for it to finish (hug mem stats), then retry", ErrRebuilding)
	}
	entries, _ := os.ReadDir(l.dir)
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".new") && l.genNumber(strings.TrimSuffix(e.Name(), ".new")) > 0 {
			removeDB(l.path(e.Name()))
		}
	}
	_, highest := l.generations()
	name := l.genName(highest + 1)
	file := l.path(name) + ".new"
	if err := createIndex(file); err != nil {
		removeDB(file)
		release()
		return nil, err
	}
	db, c := openPool(memPath, name, nil, file)
	return &Build{DB: &DB{DB: db, Path: memPath, gen: c, build: file}, memPath: memPath, name: name, release: release, l: l}, nil
}

// createIndex writes an empty generation at file.
func createIndex(file string) error {
	sc, err := sqlite.NewConnector(FileURI(file) + "?mode=rwc&" + pragmas("immediate"))
	if err != nil {
		return err
	}
	db := sql.OpenDB(sc)
	defer db.Close()
	if _, err = db.Exec(indexSchema); err != nil {
		return err
	}
	// A generation built by this hug has the columns and fills them as it
	// reads: it is not an index "from before units had branch and repo", for
	// which the units_branch step forgets every stat and the journal position
	// and the next pass reads every memory file (bkeg94: 13-18 s in the first
	// hook after hug mem store --migrate).
	_, err = db.Exec(`INSERT OR IGNORE INTO index_meta(key, value) VALUES('units_branch', '1')`)
	return err
}

// Seed copies from the live generation what the rebuild keeps: the vectors
// of pipeline (content-addressed: text that did not change is not embedded
// again), and the sources and units with their stat and ident cleared, so
// every file is read again and every unit rewritten, keeping its id
// (injections and recall logs name units by id).
func (b *Build) Seed(live, pipeline string) error {
	if live == "" {
		return nil
	}
	ctx := context.Background()
	conn, err := b.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, `ATTACH DATABASE ? AS live`, FileURI(layoutOf(b.memPath).path(live))+"?mode=ro"); err != nil {
		return err
	}
	defer conn.ExecContext(ctx, `DETACH DATABASE live`)
	const units = `id, source_id, key, content_hash, kind, title, body, category, tags, scope, active, updated_ns, sid, origin, mtype, holds, mtrigger`
	for _, q := range []string{
		`BEGIN IMMEDIATE`,
		`INSERT OR IGNORE INTO main.embeddings(content_hash, pipeline_hash, dim, vec, qvec, sketch)
		  SELECT content_hash, pipeline_hash, dim, vec, qvec, sketch FROM live.embeddings WHERE pipeline_hash=?1`,
		`INSERT OR IGNORE INTO main.sketches(content_hash, pipeline_hash, sketch) SELECT content_hash, pipeline_hash, sketch FROM live.sketches WHERE pipeline_hash=?1`,
		`INSERT OR IGNORE INTO main.qvecs(content_hash, pipeline_hash, qvec) SELECT content_hash, pipeline_hash, qvec FROM live.qvecs WHERE pipeline_hash=?1`,
		`INSERT INTO main.sources(id, kind, path, mtime_ns, size, file_hash) SELECT id, kind, path, -1, -1, '' FROM live.sources`,
		`INSERT INTO main.units(` + units + `, ident) SELECT ` + units + `, '' FROM live.units`,
		`INSERT INTO main.index_meta(key, value) SELECT key, value FROM live.index_meta WHERE key IN ('source_recipe','anchor_recipe')`,
		`COMMIT`,
	} {
		args := []any{}
		if strings.Contains(q, "?1") {
			args = append(args, pipeline)
		}
		if _, err := conn.ExecContext(ctx, q, args...); err != nil {
			conn.ExecContext(ctx, `ROLLBACK`)
			return fmt.Errorf("seed the rebuild: %w", err)
		}
	}
	return nil
}

// SeedFiles is Seed for the index of memories kept as files: the units keep
// their ids, but each now belongs to the source row of its own file, named
// by paths (memory id -> file path), with its stat cleared so the pass reads
// every file once. The older hug's source rows and the units no file holds
// are dropped.
func (b *Build) SeedFiles(live, pipeline string, paths map[string]string) error {
	if err := b.Seed(live, pipeline); err != nil {
		return err
	}
	ctx := context.Background()
	conn, err := b.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	// A live index that already holds memory files as sources (a hug of the other
	// mode wrote them there, crab final review) is cleaned first, in this copy:
	// its units and sources go, then the seed goes on as for a clean index.
	prefix := ""
	for _, p := range paths {
		prefix = filepath.Dir(filepath.Dir(p)) + string(filepath.Separator)
		break
	}
	steps := []string{
		`BEGIN IMMEDIATE`,
	}
	if prefix != "" {
		steps = append(steps,
			`DELETE FROM main.units WHERE source_id IN (SELECT id FROM main.sources WHERE kind='native' AND substr(path, 1, length(`+sqlQuote(prefix)+`))=`+sqlQuote(prefix)+`)`,
			`DELETE FROM main.sources WHERE kind='native' AND substr(path, 1, length(`+sqlQuote(prefix)+`))=`+sqlQuote(prefix))
	}
	steps = append(steps,
		`CREATE TEMP TABLE IF NOT EXISTS file_map(key TEXT PRIMARY KEY, path TEXT NOT NULL) WITHOUT ROWID`,
		`DELETE FROM temp.file_map`)
	for _, q := range steps {
		if _, err := conn.ExecContext(ctx, q); err != nil {
			conn.ExecContext(ctx, `ROLLBACK`)
			return fmt.Errorf("seed the files index: %w", err)
		}
	}
	fail := func(err error) error {
		conn.ExecContext(ctx, `ROLLBACK`)
		return fmt.Errorf("seed the files index: %w", err)
	}
	ins, err := conn.PrepareContext(ctx, `INSERT INTO temp.file_map(key, path) VALUES(?, ?)`)
	if err != nil {
		return fail(err)
	}
	for k, p := range paths {
		if _, err := ins.ExecContext(ctx, k, p); err != nil {
			ins.Close()
			return fail(err)
		}
	}
	ins.Close()
	for _, q := range []string{
		`CREATE TEMP TABLE old_native AS SELECT id FROM main.sources WHERE kind='native'`,
		`INSERT INTO main.sources(kind, path, mtime_ns, size, file_hash) SELECT 'native', path, -1, -1, '' FROM temp.file_map`,
		`UPDATE main.units SET source_id=(SELECT s.id FROM main.sources s JOIN temp.file_map f ON f.path=s.path WHERE f.key=main.units.key)
		  WHERE source_id IN (SELECT id FROM temp.old_native) AND key IN (SELECT key FROM temp.file_map)`,
		`DELETE FROM main.units WHERE source_id IN (SELECT id FROM temp.old_native)`,
		`DELETE FROM main.sources WHERE id IN (SELECT id FROM temp.old_native)`,
		`DROP TABLE temp.old_native`,
		`DROP TABLE temp.file_map`,
		`COMMIT`,
	} {
		if _, err := conn.ExecContext(ctx, q); err != nil {
			return fail(err)
		}
	}
	if err := b.carryNeighbors(ctx, conn, live, pipeline); err != nil {
		return fmt.Errorf("seed the files index: %w", err)
	}
	return nil
}

// carryNeighbors copies the live index's neighbour lists for the units it
// can vouch for (exj7gq): the live vectors are of this pipeline and the
// unit has no queued work there. Nothing is carried when the pipeline
// differs: the switch then computes every list, as before. A list left out
// is computed by the pass; a unit the pass changes, adds or removes is
// detached and the lists that named it refilled (planNeighbors), and so is
// a neighbour the seed dropped or that is inactive (queued as removed).
func (b *Build) carryNeighbors(ctx context.Context, conn *sql.Conn, live, pipeline string) error {
	if _, err := conn.ExecContext(ctx, `ATTACH DATABASE ? AS live`, FileURI(layoutOf(b.memPath).path(live))+"?mode=ro"); err != nil {
		return err
	}
	defer conn.ExecContext(ctx, `DETACH DATABASE live`)
	var got string
	if err := conn.QueryRowContext(ctx, `SELECT COALESCE((SELECT value FROM live.index_meta WHERE key='pipeline_hash'), '')`).Scan(&got); err != nil {
		return err
	}
	if pipeline == "" || got != pipeline {
		return nil
	}
	for _, q := range []string{
		`BEGIN IMMEDIATE`,
		`CREATE TEMP TABLE carry AS SELECT id FROM main.units WHERE id NOT IN (SELECT unit_id FROM live.index_pending)`,
		// A neighbour that is gone or inactive is detached like a removed unit:
		// the lists that name it are refilled (planNeighbors).
		`INSERT INTO main.index_pending(unit_id, removed) SELECT DISTINCT nbr_id, 1 FROM live.neighbors
		  WHERE unit_id IN (SELECT id FROM temp.carry) AND nbr_id NOT IN (SELECT id FROM main.units WHERE active=1)`,
		`INSERT INTO main.neighbors(unit_id, nbr_id, sim) SELECT unit_id, nbr_id, sim FROM live.neighbors WHERE unit_id IN (SELECT id FROM temp.carry)`,
		`INSERT OR REPLACE INTO main.index_meta(key, value) SELECT key, value FROM live.index_meta WHERE key IN ('pipeline_hash','pipeline_query_prefix')`,
	} {
		if _, err := conn.ExecContext(ctx, q); err != nil {
			conn.ExecContext(ctx, `ROLLBACK`)
			return err
		}
	}
	rows, err := conn.QueryContext(ctx, `SELECT u.id, u.content_hash, u.active FROM main.units u WHERE u.id IN (SELECT id FROM temp.carry)`)
	if err != nil {
		conn.ExecContext(ctx, `ROLLBACK`)
		return err
	}
	b.Carried = map[int64]CarriedUnit{}
	for rows.Next() {
		var id int64
		var c CarriedUnit
		var active int
		if err := rows.Scan(&id, &c.Hash, &active); err != nil {
			rows.Close()
			conn.ExecContext(ctx, `ROLLBACK`)
			return err
		}
		c.Active = active != 0
		b.Carried[id] = c
	}
	rows.Close()
	if _, err := conn.ExecContext(ctx, `DROP TABLE temp.carry`); err != nil {
		conn.ExecContext(ctx, `ROLLBACK`)
		return err
	}
	_, err = conn.ExecContext(ctx, `COMMIT`)
	return err
}

// Abort deletes the build and lets the rebuild lock go.
func (b *Build) Abort() {
	b.DB.Close()
	removeDB(b.build)
	b.release()
}

// Finish closes the build, renames it to its generation name and makes it
// current (Swap). ctx must carry the write turn of the live store, so no
// write lands on the old generation after the swap; catchUp runs under it
// on the build first (the last writes since the build's own passes). Only
// catchUp's connections attach muninn.db read-write: it gives the units
// the passes left for it (ErrSIDDeferred) their short ids, while the live
// turn keeps remember, forget and capture out.
func (b *Build) Finish(catchUp func() error) (string, error) {
	defer b.release()
	if catchUp != nil {
		b.gen.mu.Lock()
		b.gen.memMode = "rw"
		b.gen.mu.Unlock()
		// The idle connection attaches muninn.db read-only: drop it.
		b.DB.DB.SetMaxIdleConns(0)
		b.DB.DB.SetMaxIdleConns(2)
		if err := catchUp(); err != nil {
			b.DB.Close()
			removeDB(b.build)
			return "", err
		}
	}
	if err := b.DB.Close(); err != nil {
		removeDB(b.build)
		return "", err
	}
	l := b.l
	final := l.path(b.name)
	for _, s := range []string{"-wal", "-shm"} {
		if _, err := os.Stat(b.build + s); err == nil {
			return "", fmt.Errorf("hug: %s%s is still there after close\nfix: hug mem index --rebuild", filepath.Base(b.build), s)
		}
	}
	if err := os.Rename(b.build, final); err != nil {
		removeDB(b.build)
		return "", err
	}
	if err := swapIn(l, b.name); err != nil {
		return "", err
	}
	return b.name, nil
}

// TurnOf runs f holding the live store's write turn.
func TurnOf(ctx context.Context, live *DB, f func(ctx context.Context) error) error {
	ctx, release, err := live.WriteTurn(ctx)
	if err != nil {
		return err
	}
	defer release()
	return f(ctx)
}

// Rebuilding reports that a rebuild of this store's index runs (its lock is
// held). A live pass then embeds nothing: the rebuild embeds every text for
// the generation that replaces this one, and a remember must not spend
// seconds on vectors about to be thrown away. Always false on a build.
func (d *DB) Rebuilding() bool {
	if d.gen == nil || d.build != "" {
		return false
	}
	release, ok, err := flock.TryAcquire(layoutOf(d.Path).rebuildLock())
	if err != nil {
		return false
	}
	if ok {
		release()
	}
	return !ok
}

// CopyTo writes a consistent copy of the store, muninn.db and its current
// index generation, to dst (a muninn.db path in another folder), as one
// built there: VACUUM INTO each file, then the pointer. For tests and
// fixtures.
func (d *DB) CopyTo(dst string) error {
	l := layoutOf(dst)
	if _, err := d.Exec(`VACUUM mem INTO ?`, dst); err != nil {
		return err
	}
	name := d.Generation()
	if _, err := d.Exec(`VACUUM main INTO ?`, l.path(name)); err != nil {
		return err
	}
	return Swap(dst, name)
}

// buildLeftover reports a lock file of a build (index-NNNNNN.db.new.*): its
// write turn, writer note and pass lock.
func buildLeftover(l layout, name string) bool {
	for _, s := range []string{".new.write.lock", ".new.writer", ".new.index.lock"} {
		if strings.HasSuffix(name, s) && l.genNumber(strings.TrimSuffix(name, s)) > 0 {
			return true
		}
	}
	return false
}

// MigratedMarker is the file whose presence says the memories are files
// (fr2205): dir is the data folder (muninn.db's).
func MigratedMarker(dir string) string { return filepath.Join(dir, "memories", ".migrated") }

// sqlQuote is s as an SQL string literal (a path that came from this process).
func sqlQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
