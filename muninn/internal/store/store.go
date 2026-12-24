// Package store is muninn's SQLite persistence layer (pure Go, WAL).
package store

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"github.com/veridit/hug/internal/flock"
)

// Unit is one recallable piece of text: a memory, or a markdown section.
type Unit struct {
	ID          int64
	SID         string
	Origin      string // stable identity, never the display id
	SourceID    int64
	Key         string // stable key within the source (memory id, or file#line)
	ContentHash string
	Ident       string // hash over text and metadata; unchanged ident = skip entirely
	Kind        string // "memory" | "section"
	Title       string
	Body        string
	Category    string
	Type        string // memory type: rule | preference | fact | record | "" (ingest.NativeMemory.Type)
	Holds       string // condition the memory holds under, "" for none (ingest.NativeMemory.Holds)
	Branch      string // git branch the memory is tied to, "" for none (ingest.NativeMemory.Branch)
	Repo        string // main checkout of that repository (ingest.NativeMemory.Repo)
	Trigger     string // when-then trigger, canonical JSON (trigger.Encode), "" for none (jrj1vq)
	Tags        []string
	Scope       string // "global" or a project identifier
	Active      bool
	Updated     time.Time
}

// DB wraps the database handle.
type DB struct {
	*sql.DB
	Path  string        // muninn.db
	gen   *genConnector // the index generation the pool opens
	build string        // a rebuild's .new file, when this pool writes one
}

// OldHugView is graph_state since 4vd1mz: an empty view in place of the
// gob table, so a hug from before v0.7.59 cannot write a graph built from
// nothing. An MCP server started before v0.7.54 never reloads itself, so
// such a hug keeps running (mbdfzs check 3). Its index pass reads
// graph_state before it writes it, and SQLite refuses the write (an UPSERT
// on a view) before any trigger could speak, so the read carries the fix:
// state is a json_extract with a bad path, whose error SQLite returns
// verbatim ("bad JSON path: '<text>'"). Nothing current reads state.
const OldHugView = `CREATE VIEW graph_state(id, state) AS SELECT 1, json_extract('{}', '` + OldHugFix + `') WHERE 1`

// OldHugViewMem creates OldHugView in muninn.db (attached as mem); SQLite
// stores it as OldHugView.
const OldHugViewMem = `CREATE VIEW mem.graph_state(id, state) AS SELECT 1, json_extract('{}', '` + OldHugFix + `') WHERE 1`

// OldHugFix is what a hug older than v0.7.59 says when it tries to index.
const OldHugFix = "hug: this hug mcp server is older than v0.7.59 and cannot write this memory store; " +
	"fix: restart it (jcode: mcp action=reload server=hug; Claude/Codex: quit and reopen the app). " +
	"The note was saved: the next current hug that writes or indexes (hug mem index) makes it searchable."

// oldHugView gives a store with the plain graph_state view the one that
// names the fix. A store whose graph_state is still the gob table keeps it
// until its first writer moves it (index.moveGraph).
func oldHugView(db *sql.DB) error {
	var typ, def string
	if err := db.QueryRow(`SELECT type, sql FROM mem.sqlite_master WHERE name='graph_state'`).Scan(&typ, &def); err != nil {
		return err
	}
	if typ != "view" || def == OldHugView {
		return nil
	}
	for _, q := range []string{`DROP VIEW mem.graph_state`, OldHugViewMem} {
		if _, err := db.Exec(q); err != nil {
			return err
		}
	}
	return nil
}

// memSchema is muninn.db's: what cannot be rebuilt from the memory files.
// Every name is qualified (mem.): the pool opens the index generation as
// main and attaches muninn.db as mem (layout.go).
const memSchema = `
CREATE TABLE IF NOT EXISTS mem.capture_backlog (session TEXT NOT NULL, message TEXT NOT NULL, PRIMARY KEY(session,message));
-- A hook chunk whose reply was still cut at max_tokens after the retry
-- (nmn6wf): seen, so capture goes on, and drained by a later hook at the
-- full cap. harness/home/harness_session say which transcript to read.
CREATE TABLE IF NOT EXISTS mem.capture_deferred (session TEXT NOT NULL, message TEXT NOT NULL, original TEXT NOT NULL DEFAULT '', harness TEXT NOT NULL, home TEXT NOT NULL, harness_session TEXT NOT NULL, at_ns INTEGER NOT NULL, PRIMARY KEY(session,message));
-- Memories whose stated condition (units.holds) has ended: recall skips
-- them, a dream item asks an agent to retire or keep them (ez50rb).
CREATE TABLE IF NOT EXISTS mem.holds_ended (sid TEXT PRIMARY KEY, holds TEXT NOT NULL, reason TEXT NOT NULL, at_ns INTEGER NOT NULL);
-- Memory fixes (rjk44w): one row per forget, and per remember that names
-- an old memory (reinforce, supersedes), with who, whether recall showed
-- it to that session first, and an optional reason. Recall never reads it.
-- A rescope (j13xs0) also fills old_scope, new_scope and mode (single|batch).
CREATE TABLE IF NOT EXISTS mem.memory_fixes (
  at_ns INTEGER NOT NULL, action TEXT NOT NULL, sid TEXT NOT NULL,
  new_sid TEXT NOT NULL DEFAULT '', session TEXT NOT NULL DEFAULT '',
  harness TEXT NOT NULL DEFAULT '', instance TEXT NOT NULL DEFAULT '',
  surface TEXT NOT NULL DEFAULT '', reason TEXT NOT NULL DEFAULT '',
  shown INTEGER NOT NULL DEFAULT 0, shown_ago_ns INTEGER NOT NULL DEFAULT 0,
  content_hash TEXT NOT NULL DEFAULT '',
  old_scope TEXT NOT NULL DEFAULT '', new_scope TEXT NOT NULL DEFAULT '',
  mode TEXT NOT NULL DEFAULT '');
CREATE INDEX IF NOT EXISTS mem.memory_fixes_at ON memory_fixes(at_ns);
CREATE INDEX IF NOT EXISTS mem.memory_fixes_sid ON memory_fixes(sid, at_ns);
CREATE TABLE IF NOT EXISTS mem.capture_bindings (session TEXT PRIMARY KEY, scope TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS mem.capture_seen (
 session TEXT NOT NULL, message TEXT NOT NULL, PRIMARY KEY(session,message)
);
CREATE TABLE IF NOT EXISTS mem.capture_state (
 session TEXT PRIMARY KEY, high_water INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS mem.capture_lock (id INTEGER PRIMARY KEY, token TEXT NOT NULL, expires_ns INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS mem.capture_reinforcements (
 event TEXT PRIMARY KEY, sid TEXT NOT NULL, at_ns INTEGER NOT NULL
);
-- A capture event applied to a memory file (fr2205): the row is written
-- before the file, the file's CaptureEvents say whether it landed.
CREATE TABLE IF NOT EXISTS mem.capture_receipts (
 receipt TEXT PRIMARY KEY, id TEXT NOT NULL, at_ns INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS mem.meta (key TEXT PRIMARY KEY, value TEXT NOT NULL);
-- Judgement items queued by "hug mem dream" for the driving agent (2026-11-12).
-- kind: dupes (keep which), place (where it belongs), ...; sids are space
-- separated; scope is the effective scope a session must see to get the item.
CREATE TABLE IF NOT EXISTS mem.dream_items (
  id INTEGER PRIMARY KEY, kind TEXT NOT NULL, key TEXT NOT NULL UNIQUE,
  sids TEXT NOT NULL, scope TEXT NOT NULL, instruction TEXT NOT NULL,
  created_ns INTEGER NOT NULL, handed_ns INTEGER NOT NULL DEFAULT 0,
  handed_to TEXT NOT NULL DEFAULT '', resolved_ns INTEGER NOT NULL DEFAULT 0,
  resolution TEXT NOT NULL DEFAULT '');
-- Last user turn per harness session, to notice breaks (start, return after
-- an absence, wrap-up) for handing out dream items.
CREATE TABLE IF NOT EXISTS mem.session_turns (
  session TEXT PRIMARY KEY, last_ns INTEGER NOT NULL, turns INTEGER NOT NULL,
  dream_cued_ns INTEGER NOT NULL DEFAULT 0);
-- The person's turns per clock hour (hour = unix seconds / 3600), for the
-- hour-of-week histogram that places the dream pass (vk9td0). Kept 8 weeks.
CREATE TABLE IF NOT EXISTS mem.activity_hours (hour INTEGER PRIMARY KEY, turns INTEGER NOT NULL);
-- Memory types inferred for memories whose source has no type field (jcode
-- memory files, untyped native memories): keyed by content hash, so a type
-- follows the text and survives re-indexing. A type stated on the memory
-- itself always wins. Written by "hug mem types".
CREATE TABLE IF NOT EXISTS mem.inferred_types (
  content_hash TEXT PRIMARY KEY, mtype TEXT NOT NULL, model TEXT NOT NULL, at_ns INTEGER NOT NULL
) WITHOUT ROWID;
-- Recall injections, for per-session dedupe and the web/TUI log. at_ns is
-- when recall chose the memory; delivered_ns when hug handed it to the agent
-- (jcode: the tool result that carried its block, x8zzzn), 0 until then and
-- for a block dropped with no tool call.
CREATE TABLE IF NOT EXISTS mem.injections (
  session TEXT NOT NULL, unit_id INTEGER NOT NULL, content_hash TEXT NOT NULL,
  harness TEXT NOT NULL, at_ns INTEGER NOT NULL, delivered_ns INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (session, content_hash)
);
-- Short ids (shortids.go): a sid names a memory, not a row.
CREATE TABLE IF NOT EXISTS mem.memory_ids (sid TEXT PRIMARY KEY, identity TEXT NOT NULL UNIQUE);
CREATE TABLE IF NOT EXISTS mem.suppressed (sid TEXT PRIMARY KEY);
CREATE TABLE IF NOT EXISTS mem.unit_aliases (alias TEXT NOT NULL,source_id INTEGER NOT NULL,key TEXT NOT NULL,PRIMARY KEY(alias,source_id,key));
-- Capture audit (capture_audit.go) and the board cues (recall/boardcue.go).
CREATE TABLE IF NOT EXISTS mem.capture_runs(id INTEGER PRIMARY KEY, at_ns INTEGER NOT NULL, session TEXT NOT NULL, record TEXT NOT NULL);
CREATE INDEX IF NOT EXISTS mem.capture_runs_time ON capture_runs(at_ns);
CREATE TABLE IF NOT EXISTS mem.capture_actions(run_id INTEGER NOT NULL, position INTEGER NOT NULL, record TEXT NOT NULL, PRIMARY KEY(run_id,position));
CREATE TABLE IF NOT EXISTS mem.board_cues(session TEXT NOT NULL, kind TEXT NOT NULL, at_ns INTEGER NOT NULL, PRIMARY KEY(session, kind));
CREATE TABLE IF NOT EXISTS mem.board_seen(session TEXT PRIMARY KEY, seen_ns INTEGER NOT NULL, edit_turns INTEGER NOT NULL DEFAULT 0);
CREATE TABLE IF NOT EXISTS mem.board_taken(session TEXT NOT NULL, id TEXT NOT NULL, PRIMARY KEY(session, id));
CREATE TABLE IF NOT EXISTS mem.board_lint(key TEXT PRIMARY KEY, at_ns INTEGER NOT NULL);
`

// indexSchema is an index generation's (main): everything derived from
// the memory files, rebuilt by hug mem index --rebuild.
const indexSchema = `
-- The meta keys that describe this index (layout.go indexMetaKeys).
CREATE TABLE IF NOT EXISTS index_meta (key TEXT PRIMARY KEY, value TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS sources (
  id INTEGER PRIMARY KEY,
  kind TEXT NOT NULL,          -- jcode | markdown | native
  path TEXT NOT NULL UNIQUE,
  mtime_ns INTEGER NOT NULL DEFAULT 0,
  size INTEGER NOT NULL DEFAULT 0,
  file_hash TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS units (
  id INTEGER PRIMARY KEY,
  source_id INTEGER NOT NULL REFERENCES sources(id) ON DELETE CASCADE,
  key TEXT NOT NULL,
  content_hash TEXT NOT NULL,
  ident TEXT NOT NULL DEFAULT '', -- hash of text + metadata: change detection
  kind TEXT NOT NULL,
  title TEXT NOT NULL DEFAULT '',
  body TEXT NOT NULL,
  category TEXT NOT NULL DEFAULT '',
  tags TEXT NOT NULL DEFAULT '',
  scope TEXT NOT NULL DEFAULT 'global',
  active INTEGER NOT NULL DEFAULT 1,
  updated_ns INTEGER NOT NULL DEFAULT 0,
  sid TEXT, origin TEXT,
  mtype TEXT NOT NULL DEFAULT '', holds TEXT NOT NULL DEFAULT '', mtrigger TEXT NOT NULL DEFAULT '',
  branch TEXT NOT NULL DEFAULT '', repo TEXT NOT NULL DEFAULT '',
  UNIQUE(source_id, key)
);
CREATE INDEX IF NOT EXISTS units_hash ON units(content_hash);
CREATE INDEX IF NOT EXISTS units_sid ON units(sid);
CREATE INDEX IF NOT EXISTS units_origin ON units(origin);
-- Covering index for scoped candidate scans (search never reads unit bodies
-- until the final few results).
CREATE INDEX IF NOT EXISTS units_scope ON units(scope, active, kind, content_hash);
CREATE VIRTUAL TABLE IF NOT EXISTS units_fts USING fts5(title, body, tags, content='units', content_rowid='id');
CREATE TRIGGER IF NOT EXISTS units_ai AFTER INSERT ON units BEGIN
  INSERT INTO units_fts(rowid, title, body, tags) VALUES (new.id, new.title, new.body, new.tags);
END;
CREATE TRIGGER IF NOT EXISTS units_ad AFTER DELETE ON units BEGIN
  INSERT INTO units_fts(units_fts, rowid, title, body, tags) VALUES ('delete', old.id, old.title, old.body, old.tags);
END;
CREATE TRIGGER IF NOT EXISTS units_au AFTER UPDATE ON units BEGIN
  INSERT INTO units_fts(units_fts, rowid, title, body, tags) VALUES ('delete', old.id, old.title, old.body, old.tags);
  INSERT INTO units_fts(rowid, title, body, tags) VALUES (new.id, new.title, new.body, new.tags);
END;
-- Content-addressed vectors: identical text shares one row; a recipe change
-- (pipeline_hash) invalidates exactly the affected rows.
CREATE TABLE IF NOT EXISTS embeddings (
  content_hash TEXT NOT NULL,
  pipeline_hash TEXT NOT NULL,
  dim INTEGER NOT NULL,
  vec BLOB NOT NULL,      -- normalised float32, little-endian
  qvec BLOB NOT NULL,     -- int8 quantised copy (4x smaller)
  sketch BLOB NOT NULL,   -- 1-bit sign sketch (32x smaller) for Hamming prefilter
  PRIMARY KEY (content_hash, pipeline_hash)
);
-- Narrow copy of the sketches so the Hamming prefilter reads ~100 bytes per
-- unit instead of every 4 KB embeddings row.
CREATE TABLE IF NOT EXISTS sketches (
  content_hash TEXT NOT NULL,
  pipeline_hash TEXT NOT NULL,
  sketch BLOB NOT NULL,
  PRIMARY KEY (content_hash, pipeline_hash)
) WITHOUT ROWID;
-- Narrow copy of the int8 vectors for the neighbour update, which reads
-- every active one (4vd1mz): in embeddings each qvec sits behind the 3 KB
-- float vector on overflow pages, and a cold read of all of them took
-- 635 ms of a 1.6 s forget on a 30,000-memory store (here: 430 ms).
CREATE TABLE IF NOT EXISTS qvecs (
  content_hash TEXT NOT NULL,
  pipeline_hash TEXT NOT NULL,
  qvec BLOB NOT NULL,
  PRIMARY KEY (content_hash, pipeline_hash)
) WITHOUT ROWID;
-- Incremental neighbour graph (k nearest by cosine), maintained per dirty unit.
CREATE TABLE IF NOT EXISTS neighbors (
  unit_id INTEGER NOT NULL,
  nbr_id INTEGER NOT NULL,
  sim REAL NOT NULL,
  PRIMARY KEY (unit_id, nbr_id)
);
CREATE INDEX IF NOT EXISTS neighbors_nbr ON neighbors(nbr_id);
-- Neighbour-list work an index pass committed but has not done yet
-- (t0qap9): units whose lists are recomputed (removed=0) or detached
-- (removed=1), in order. Written in the transaction that changed them and
-- consumed by the pass's neighbour step, so a pass cut off between its
-- short steps is finished by the next one.
CREATE TABLE IF NOT EXISTS index_pending (seq INTEGER PRIMARY KEY, unit_id INTEGER NOT NULL, removed INTEGER NOT NULL);
-- Concept-set changes written but not yet in the concept graph (t0qap9):
-- one row per unit change, old and new concept ids (comma-separated,
-- sorted). The index's communities step applies them in seq order as one
-- DF-Louvain update, the same update a one-transaction pass made, and
-- deletes them in the step that saves the graph.
CREATE TABLE IF NOT EXISTS index_deltas (seq INTEGER PRIMARY KEY, unit_id INTEGER NOT NULL, old TEXT NOT NULL, new TEXT NOT NULL);
-- Write generations of the derived index (t0qap9, crab ruling 1): every
-- row written to the neighbour lists or the concept graph bumps its
-- counter, by trigger, so a hug from before t0qap9 that writes them
-- directly bumps it too. A current hug computes with no lock and then
-- saves in a short step; it compares the counter it read before computing
-- with the one in its step, and on a change computes that step again from
-- what is stored now. The step's own writes bump the counter after the
-- comparison, so they never count against it.
CREATE TABLE IF NOT EXISTS index_gen (name TEXT PRIMARY KEY, n INTEGER NOT NULL) WITHOUT ROWID;
CREATE TRIGGER IF NOT EXISTS neighbors_gen_i AFTER INSERT ON neighbors BEGIN
  INSERT INTO index_gen(name, n) VALUES('neighbors', 1) ON CONFLICT(name) DO UPDATE SET n=n+1;
END;
CREATE TRIGGER IF NOT EXISTS neighbors_gen_u AFTER UPDATE ON neighbors BEGIN
  INSERT INTO index_gen(name, n) VALUES('neighbors', 1) ON CONFLICT(name) DO UPDATE SET n=n+1;
END;
CREATE TRIGGER IF NOT EXISTS neighbors_gen_d AFTER DELETE ON neighbors BEGIN
  INSERT INTO index_gen(name, n) VALUES('neighbors', 1) ON CONFLICT(name) DO UPDATE SET n=n+1;
END;
-- Concept graph (seid search): unigram concepts, unit membership, communities.
CREATE TABLE IF NOT EXISTS concepts (id INTEGER PRIMARY KEY, term TEXT NOT NULL UNIQUE);
CREATE TABLE IF NOT EXISTS unit_concepts (
  unit_id INTEGER NOT NULL, concept_id INTEGER NOT NULL,
  PRIMARY KEY (unit_id, concept_id)
);
CREATE INDEX IF NOT EXISTS unit_concepts_c ON unit_concepts(concept_id);
CREATE TABLE IF NOT EXISTS communities (concept_id INTEGER PRIMARY KEY, community_id INTEGER NOT NULL);
-- Per-unit concept counts by community (as in seid search's
-- section_communities): community expansion reads this instead of joining
-- every unit_concepts row of the query communities.
CREATE TABLE IF NOT EXISTS unit_communities (
  community_id INTEGER NOT NULL, unit_id INTEGER NOT NULL, n INTEGER NOT NULL,
  PRIMARY KEY (community_id, unit_id)
) WITHOUT ROWID;
CREATE INDEX IF NOT EXISTS unit_communities_u ON unit_communities(unit_id);
-- The concept graph (4vd1mz): each concept's weighted degree and packed
-- adjacency (uvarint id gap, weight), and each community's total degree;
-- its total weight is meta graph_m. graph_state held the whole graph as one
-- gob before; the first writer moves it here (index.moveGraph) and leaves an
-- empty view in its place.
CREATE TABLE IF NOT EXISTS graph_vertex (concept_id INTEGER PRIMARY KEY, k REAL NOT NULL, adj BLOB NOT NULL);
CREATE TABLE IF NOT EXISTS graph_community (community_id INTEGER PRIMARY KEY, sum_tot REAL NOT NULL);
-- Units whose unit_communities rows a staged concept graph save (bzfx0p,
-- index/graphsave.go) refreshes after its swap, in short steps. The save's
-- shadow tables (graph_save_vertex, graph_save_community,
-- graph_save_communities) exist only while it stages.
CREATE TABLE IF NOT EXISTS graph_save_units (unit_id INTEGER PRIMARY KEY);
-- The concept graph's write generation (index_gen 'graph'), as for the
-- neighbour lists above: graph_vertex, graph_community and communities.
CREATE TRIGGER IF NOT EXISTS graph_vertex_gen_i AFTER INSERT ON graph_vertex BEGIN
  INSERT INTO index_gen(name, n) VALUES('graph', 1) ON CONFLICT(name) DO UPDATE SET n=n+1;
END;
CREATE TRIGGER IF NOT EXISTS graph_vertex_gen_u AFTER UPDATE ON graph_vertex BEGIN
  INSERT INTO index_gen(name, n) VALUES('graph', 1) ON CONFLICT(name) DO UPDATE SET n=n+1;
END;
CREATE TRIGGER IF NOT EXISTS graph_vertex_gen_d AFTER DELETE ON graph_vertex BEGIN
  INSERT INTO index_gen(name, n) VALUES('graph', 1) ON CONFLICT(name) DO UPDATE SET n=n+1;
END;
CREATE TRIGGER IF NOT EXISTS graph_community_gen_i AFTER INSERT ON graph_community BEGIN
  INSERT INTO index_gen(name, n) VALUES('graph', 1) ON CONFLICT(name) DO UPDATE SET n=n+1;
END;
CREATE TRIGGER IF NOT EXISTS graph_community_gen_u AFTER UPDATE ON graph_community BEGIN
  INSERT INTO index_gen(name, n) VALUES('graph', 1) ON CONFLICT(name) DO UPDATE SET n=n+1;
END;
CREATE TRIGGER IF NOT EXISTS graph_community_gen_d AFTER DELETE ON graph_community BEGIN
  INSERT INTO index_gen(name, n) VALUES('graph', 1) ON CONFLICT(name) DO UPDATE SET n=n+1;
END;
CREATE TRIGGER IF NOT EXISTS communities_gen_i AFTER INSERT ON communities BEGIN
  INSERT INTO index_gen(name, n) VALUES('graph', 1) ON CONFLICT(name) DO UPDATE SET n=n+1;
END;
CREATE TRIGGER IF NOT EXISTS communities_gen_u AFTER UPDATE ON communities BEGIN
  INSERT INTO index_gen(name, n) VALUES('graph', 1) ON CONFLICT(name) DO UPDATE SET n=n+1;
END;
CREATE TRIGGER IF NOT EXISTS communities_gen_d AFTER DELETE ON communities BEGIN
  INSERT INTO index_gen(name, n) VALUES('graph', 1) ON CONFLICT(name) DO UPDATE SET n=n+1;
END;
-- Anchors a memory names (n7jbmx, package anchor): "path:a/b.go",
-- "file:b.go", "cmd:go test". Tool-call recall matches a call's anchors
-- here exactly. Written at index time, active units only.
CREATE TABLE IF NOT EXISTS unit_anchors (
  unit_id INTEGER NOT NULL, anchor TEXT NOT NULL, PRIMARY KEY (unit_id, anchor)
) WITHOUT ROWID;
CREATE INDEX IF NOT EXISTS unit_anchors_anchor ON unit_anchors(anchor, unit_id);
`

// Open opens (creating if needed) the memory store at path (muninn.db) and
// the index generation index.current names (layout.go). A store from before
// 1qe1xk has no pointer yet: Open moves its index out first
// (firstGeneration), and a new store starts an empty one.
func Open(path string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	// Memories are private: create the database owner-only before SQLite does
	// (SQLite would apply the umask, typically 0644), and tighten existing files.
	if f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600); err == nil {
		f.Close()
	}
	for _, p := range []string{path, path + "-wal", path + "-shm"} {
		if fi, err := os.Stat(p); err == nil && fi.Mode().Perm()&0o077 != 0 {
			os.Chmod(p, 0o600)
		}
	}
	name, release, err := holdGeneration(path)
	if err != nil {
		return nil, err
	}
	if name == "" {
		if err := firstGeneration(path); err != nil {
			return nil, err
		}
		if name, release, err = holdGeneration(path); err != nil {
			return nil, err
		}
		if name == "" {
			return nil, fmt.Errorf("hug: %s was not written\nfix: retry (hug mem stats)", layoutOf(path).pointer())
		}
	}
	// mmap: search scans the narrow tables; through the default pager every
	// page was a pread syscall (profiled at ~65% of a warm search).
	// _txlock=immediate: every BeginTx here writes. A deferred transaction
	// that reads first and then writes cannot upgrade after another process
	// commits, and SQLite returns SQLITE_BUSY at once without consulting
	// busy_timeout (2026-11-06: 4 concurrent capture hooks failed this way).
	// BEGIN IMMEDIATE takes the write lock up front and waits instead.
	// busy_timeout comes first: pragmas run in order, and switching a new
	// database to WAL needs a lock (2026-11-10: two first runs at once failed
	// "schema: database is locked" when busy_timeout came second).
	// wal_autocheckpoint(16384) and journal_size_limit(0) (rsb08b): a
	// COMMIT checkpoints only past 64 MiB of WAL, so in practice none fsyncs
	// the database inside hug's write turn (at SQLite's default 1000 pages,
	// a checkpoint inside an index step's COMMIT held the turn 2-8.5 s on a
	// loaded Windows runner). A dropped turn checkpoints from 4 MiB instead
	// (turn.go checkpoint); 64 MiB is the backstop for writes outside the
	// turn. The WAL file is cut back once it starts over.
	db, c := openPool(path, name, release, "")
	d := &DB{DB: db, Path: path, gen: c}
	// Read first, write only what is missing (6gtv7a). A store this hug has
	// opened before needs nothing: Open then runs reads only, takes no lock,
	// and a writer elsewhere (an index pass holds the write lock for minutes)
	// cannot hold it up, since WAL readers never wait on a writer.
	missing, err := d.readMissing()
	if err != nil {
		d.Close()
		return nil, fmt.Errorf("schema: %w", ExplainBusy(path, err))
	}
	if len(missing) > 0 {
		if err := d.migrate(); err != nil {
			d.Close()
			return nil, err
		}
		// What the schema wrote stays in the WAL until a turn drops; Open
		// holds no turn, so it checkpoints a large WAL itself (rsb08b).
		d.checkpoint()
	}
	return d, nil
}

// schemaNames are the names a schema creates, in its order.
func schemaNames(s string) []string {
	var names []string
	for _, m := range regexp.MustCompile(`CREATE (?:VIRTUAL )?(?:TABLE|INDEX|TRIGGER|VIEW) IF NOT EXISTS (?:mem\.)?(\w+)`).FindAllStringSubmatch(s, -1) {
		names = append(names, m[1])
	}
	return names
}

var (
	memObjects   = schemaNames(memSchema)
	indexObjects = schemaNames(indexSchema)
)

const (
	textColumn = `TEXT NOT NULL DEFAULT ''`
	intColumn  = `INTEGER NOT NULL DEFAULT 0`
)

// columnMigrations are the columns added to tables after they first shipped.
type columnMigration struct{ table, col, decl string }

// schema is the attached database the table lives in.
func (c columnMigration) schema() string {
	for _, t := range IndexTables {
		if t == c.table {
			return "main"
		}
	}
	return "mem"
}

var columnMigrations = []columnMigration{
	{"units", "mtype", textColumn}, // memory type (2026-11-15)
	{"units", "holds", textColumn}, // 2026-11-16
	// mtrigger (jrj1vq): the when-then trigger; "trigger" is an SQL keyword.
	{"units", "mtrigger", textColumn},
	// The git branch and repository a memory is tied to (fr2205): the dream
	// pass finds the ones to check by the index, not by reading every file.
	{"units", "branch", textColumn},
	{"units", "repo", textColumn},
	// Rescope rows in the fix trail (j13xs0): where a memory moved from and to.
	{"memory_fixes", "old_scope", textColumn},
	{"memory_fixes", "new_scope", textColumn},
	{"memory_fixes", "mode", textColumn},
	// When a recalled memory reached the agent (x8zzzn).
	{"injections", "delivered_ns", intColumn},
}

// backfills copy rows into a table added after its source table had data.
// need is true exactly when fill would add a row, so a store it ran on
// never needs it again (else every open would write).
var backfills = []struct{ name, need, fill string }{
	// One-time backfill for indexes written before the sketches table existed.
	{"sketches", `SELECT NOT EXISTS(SELECT 1 FROM sketches) AND EXISTS(SELECT 1 FROM embeddings)`,
		`INSERT OR IGNORE INTO sketches(content_hash, pipeline_hash, sketch)
	  SELECT content_hash, pipeline_hash, sketch FROM embeddings`},
	{"qvecs", `SELECT NOT EXISTS(SELECT 1 FROM qvecs) AND EXISTS(SELECT 1 FROM embeddings)`,
		`INSERT OR IGNORE INTO qvecs(content_hash, pipeline_hash, qvec)
	  SELECT content_hash, pipeline_hash, qvec FROM embeddings`},
	{"unit_communities", `SELECT NOT EXISTS(SELECT 1 FROM unit_communities) AND EXISTS(SELECT 1 FROM unit_concepts uc JOIN communities c ON c.concept_id=uc.concept_id)`,
		`INSERT INTO unit_communities(community_id, unit_id, n)
	  SELECT c.community_id, uc.unit_id, COUNT(*) FROM unit_concepts uc
	  JOIN communities c ON c.concept_id=uc.concept_id GROUP BY 1, 2`},
	// An index of memory files from before units had branch and repo: read
	// every file once more (stats forgotten, journal position forgotten, so
	// the next pass walks) and the columns fill. Once: the meta row says so.
	{"units_branch", `SELECT NOT EXISTS(SELECT 1 FROM index_meta WHERE key='units_branch') AND EXISTS(SELECT 1 FROM sources WHERE kind='native' AND path LIKE '%.md')`,
		`UPDATE sources SET mtime_ns=-1, size=-1 WHERE kind='native' AND path LIKE '%.md';;
	  DELETE FROM index_meta WHERE key IN ('files_journal_gen','files_journal_off');;
	  INSERT OR REPLACE INTO index_meta(key,value) VALUES('units_branch','1')`},
}

// readMissing is missingSchema with no lock held. A read can still get
// SQLITE_BUSY while another first run switches a just-created file to WAL
// (the switch locks the file, and SQLite answers without its busy handler):
// it tries again, for at most MigrateWait.
func (d *DB) readMissing() ([]string, error) {
	start := time.Now()
	for {
		missing, err := d.missingSchema()
		if err == nil || !isBusy(err) || time.Since(start) >= MigrateWait {
			return missing, err
		}
		time.Sleep(migratePoll)
	}
}

// missingSchema lists what Open must still write: schema objects in each
// file, the guards in muninn.db, the view that names the fix to a hug from
// before v0.7.59, columns, backfills, short ids. It only reads. Empty means
// the store is current.
func (d *DB) missingSchema() ([]string, error) {
	var missing []string
	for _, f := range []struct {
		schema string
		names  []string
	}{{"mem", memObjects}, {"main", indexObjects}} {
		rows, err := d.Query(`SELECT name FROM ` + f.schema + `.sqlite_master`)
		if err != nil {
			return nil, err
		}
		have := map[string]bool{}
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				rows.Close()
				return nil, err
			}
			have[name] = true
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, err
		}
		for _, name := range f.names {
			if !have[name] {
				missing = append(missing, f.schema+"."+name)
			}
		}
	}
	for _, t := range IndexTables {
		if !isGuard(d, t) {
			missing = append(missing, "guard "+t)
		}
	}
	var typ, def string
	if d.QueryRow(`SELECT type, sql FROM mem.sqlite_master WHERE name='graph_state'`).Scan(&typ, &def) != nil ||
		(typ == "view" && def != OldHugView) {
		missing = append(missing, "graph_state view for old hugs")
	}
	if len(missing) > 0 {
		return missing, nil // the rest is checked under the write lock
	}
	for _, c := range columnMigrations {
		var n int
		if err := d.QueryRow(`SELECT count(*) FROM pragma_table_info(?, ?) WHERE name=?`, c.table, c.schema(), c.col).Scan(&n); err != nil {
			return nil, err
		}
		if n == 0 {
			missing = append(missing, c.table+"."+c.col)
		}
	}
	for _, b := range backfills {
		var need bool
		if err := d.QueryRow(b.need).Scan(&need); err != nil {
			return nil, err
		}
		if need {
			missing = append(missing, "backfill "+b.name)
		}
	}
	if d.GetMeta("shortids_schema") != "2" {
		missing = append(missing, "short ids")
	}
	return missing, nil
}

// ErrBusy is wrapped by an Open that gave up because another hug process
// held the database or the schema update while this one had schema to add:
// it opens later (hug mcp tries again by itself).
var ErrBusy = errors.New("memory store busy")

// MigrateWait is how long Open tries to add missing schema while another
// process holds the database (or the init lock) before it gives up with
// ErrBusy. Long enough to pass a short write (a remember or forget takes
// about 1.5 s, turn.go), short enough for the recall hook's 8 s budget
// and the 15 s Claude and Codex give a hook. An index pass that holds the
// lock for minutes is not waited out: the old open waited busy_timeout,
// 30 s, holding the init lock, so openers queued 30, 60, 90 and 121 s
// (vrx1ja).
var MigrateWait = 5 * time.Second

// migratePoll is the pause between tries, with no lock held.
var migratePoll = 50 * time.Millisecond

// migrate adds what missingSchema found, in one IMMEDIATE transaction under
// the init lock (older hugs take it for their schema exec). Neither lock is
// waited on while the other is held: the init lock is only tried, the
// transaction begins with busy_timeout 0, and on SQLITE_BUSY both are let go
// before the pause.
func (d *DB) migrate() error {
	start := time.Now()
	var busyErr error
	for {
		release, ok, err := flock.TryAcquire(d.Path + ".init.lock")
		if err != nil {
			return err
		}
		if ok {
			err = d.migrateOnce()
			release()
			if err == nil || !isBusy(err) {
				return err
			}
			busyErr = err
		}
		if waited := time.Since(start); waited >= MigrateWait {
			return d.schemaBusy(waited, busyErr)
		}
		time.Sleep(migratePoll)
	}
}

func isBusy(err error) bool {
	s := err.Error()
	return strings.Contains(s, "SQLITE_BUSY") || strings.Contains(s, "database is locked")
}

// schemaBusy is the error of an Open that gave up on a busy store.
func (d *DB) schemaBusy(waited time.Duration, cause error) error {
	if cause == nil {
		cause = errors.New("another hug process holds " + filepath.Base(d.Path) + ".init.lock (it is updating the schema)")
	}
	held := "held by: another hug process (a write outside the queue, or an older hug updating the schema)"
	fix := "fix: retry in a minute (hug mem stats); hug mcp opens memory again by itself"
	if h, ok := TurnHolder(d.Path); ok {
		held = "held by: " + h.String()
		fix = fmt.Sprintf("fix: wait for pid %d to finish, then retry (hug mem stats)", h.PID)
	}
	return fmt.Errorf("schema: %w: this hug has schema to add and gave up after %v: %w\n%s\n%s",
		ErrBusy, waited.Round(time.Millisecond), cause, held, fix)
}

// migrateOnce takes the write lock without waiting and adds what is missing.
func (d *DB) migrateOnce() (err error) {
	if _, err := d.Exec(`PRAGMA busy_timeout=0`); err != nil {
		return err
	}
	defer d.Exec(`PRAGMA busy_timeout=` + strconv.Itoa(BusyTimeout))
	if _, err := d.Exec(`BEGIN IMMEDIATE`); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			d.Exec(`ROLLBACK`)
		}
	}()
	// Another opener may have added it all while this one waited.
	missing, err := d.missingSchema()
	if err != nil {
		return err
	}
	if len(missing) == 0 {
		_, err = d.Exec(`COMMIT`)
		return err
	}
	if _, err := d.Exec(memSchema); err != nil {
		return fmt.Errorf("schema: %w", err)
	}
	// graph_state: a store from before 4vd1mz still has the gob table; its
	// graph is in the generation the move copied it to (as graph_state was
	// never copied, a gob is moved by the next pass from here: it stays).
	var typ string
	if d.QueryRow(`SELECT type FROM mem.sqlite_master WHERE name='graph_state'`).Scan(&typ) != nil {
		if _, err := d.Exec(`CREATE VIEW mem.graph_state(id, state) AS SELECT 1, NULL WHERE 0`); err != nil {
			return fmt.Errorf("schema: %w", err)
		}
	}
	if err := oldHugView(d.DB); err != nil {
		return fmt.Errorf("schema: %w", err)
	}
	if _, err := d.Exec(indexSchema); err != nil {
		return fmt.Errorf("index schema: %w", err)
	}
	if err := d.installGuards(); err != nil {
		return fmt.Errorf("schema: %w", err)
	}
	for _, b := range backfills {
		var need bool
		if err := d.QueryRow(b.need).Scan(&need); err != nil {
			return fmt.Errorf("backfill %s: %w", b.name, err)
		}
		if need {
			for _, q := range strings.Split(b.fill, ";;") {
				if _, err := d.Exec(q); err != nil {
					return fmt.Errorf("backfill %s: %w", b.name, err)
				}
			}
		}
	}
	for _, c := range columnMigrations {
		if err := d.addTypedColumn(c.schema()+"."+c.table, c.col, c.decl); err != nil {
			return err
		}
	}
	if err := d.migrateShortIDs(); err != nil {
		return fmt.Errorf("short ids: %w", err)
	}
	_, err = d.Exec(`COMMIT`)
	return err
}

// Source looks up or creates a source row and returns its id and stat.
func (d *DB) Source(kind, path string) (id int64, mtime, size int64, err error) {
	err = d.QueryRow(`SELECT id, mtime_ns, size FROM sources WHERE path=?`, path).Scan(&id, &mtime, &size)
	if err == sql.ErrNoRows {
		res, e := d.Exec(`INSERT INTO sources(kind, path) VALUES(?, ?)`, kind, path)
		if e != nil {
			return 0, 0, 0, e
		}
		id, err = res.LastInsertId()
		return id, -1, -1, err
	}
	return id, mtime, size, err
}

// SetSourceStat records the stat seen at the last successful scan.
func (d *DB) SetSourceStat(id, mtime, size int64) error {
	_, err := d.Exec(`UPDATE sources SET mtime_ns=?, size=? WHERE id=?`, mtime, size, id)
	return err
}

// UnitHashes returns key -> (unit id, ident) for a source.
func (d *DB) UnitHashes(sourceID int64) (map[string][2]string, error) {
	rows, err := d.Query(`SELECT key, id, ident FROM units WHERE source_id=?`, sourceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	m := map[string][2]string{}
	for rows.Next() {
		var k, h string
		var id int64
		if err := rows.Scan(&k, &id, &h); err != nil {
			return nil, err
		}
		m[k] = [2]string{fmt.Sprint(id), h}
	}
	return m, rows.Err()
}

// UpsertUnit inserts or replaces a unit identified by (source, key); returns its id.
func (d *DB) UpsertUnit(u Unit) (int64, error) {
	if err := d.prepareSID(&u); err != nil {
		return 0, err
	}
	active := 0
	if u.Active {
		active = 1
	}
	_, err := d.Exec(`INSERT INTO units(sid, origin, source_id, key, content_hash, ident, kind, title, body, category, mtype, holds, mtrigger, branch, repo, tags, scope, active, updated_ns)
	  VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
	  ON CONFLICT(source_id, key) DO UPDATE SET sid=excluded.sid, origin=excluded.origin, content_hash=excluded.content_hash, ident=excluded.ident, kind=excluded.kind,
	    title=excluded.title, body=excluded.body, category=excluded.category, mtype=excluded.mtype, holds=excluded.holds, mtrigger=excluded.mtrigger, branch=excluded.branch, repo=excluded.repo, tags=excluded.tags,
	    scope=excluded.scope, active=excluded.active, updated_ns=excluded.updated_ns`,
		u.SID, u.Origin, u.SourceID, u.Key, u.ContentHash, u.Ident, u.Kind, u.Title, u.Body, u.Category, u.Type, u.Holds, u.Trigger, u.Branch, u.Repo,
		strings.Join(u.Tags, " "), u.Scope, active, u.Updated.UnixNano())
	if err != nil {
		return 0, err
	}
	var id int64
	err = d.QueryRow(`SELECT id FROM units WHERE source_id=? AND key=?`, u.SourceID, u.Key).Scan(&id)
	return id, err
}

// DeleteUnit removes a unit and its concept membership. Neighbour edges are
// left for Indexer.UpdateNeighbors, which needs them to know which other
// lists referenced the unit and must be refilled.
func (d *DB) DeleteUnit(id int64) error {
	for _, q := range []string{
		`DELETE FROM unit_concepts WHERE unit_id=?`,
		`DELETE FROM unit_communities WHERE unit_id=?`,
		`DELETE FROM unit_anchors WHERE unit_id=?`,
		`DELETE FROM units WHERE id=?`,
	} {
		if _, err := d.Exec(q, id); err != nil {
			return err
		}
	}
	return nil
}

// SetUnitAnchors replaces a unit's anchors (nil clears them).
func (d *DB) SetUnitAnchors(id int64, anchors []string) error {
	if _, err := d.Exec(`DELETE FROM unit_anchors WHERE unit_id=?`, id); err != nil {
		return err
	}
	for _, a := range anchors {
		if _, err := d.Exec(`INSERT OR IGNORE INTO unit_anchors(unit_id, anchor) VALUES(?,?)`, id, a); err != nil {
			return err
		}
	}
	return nil
}

// GetUnit loads one unit.
func (d *DB) GetUnit(id int64) (Unit, error) {
	var u Unit
	var tags string
	var active int
	var upd int64
	err := d.QueryRow(`SELECT id, sid, origin, source_id, key, content_hash, kind, title, body, category,
	  COALESCE(NULLIF(mtype,''), (SELECT t.mtype FROM inferred_types t WHERE t.content_hash=units.content_hash), ''), holds, mtrigger, tags, scope, active, updated_ns
	  FROM units WHERE id=?`, id).Scan(&u.ID, &u.SID, &u.Origin, &u.SourceID, &u.Key, &u.ContentHash, &u.Kind, &u.Title, &u.Body,
		&u.Category, &u.Type, &u.Holds, &u.Trigger, &tags, &u.Scope, &active, &upd)
	u.Tags = strings.Fields(tags)
	u.Active = active == 1 && !d.IsSuppressed(u.SID)
	u.Updated = time.Unix(0, upd)
	return u, err
}

// HasEmbedding reports whether a vector exists for (hash, pipeline).
func (d *DB) HasEmbedding(hash, pipeline string) bool {
	var one int
	return d.QueryRow(`SELECT 1 FROM embeddings WHERE content_hash=? AND pipeline_hash=?`, hash, pipeline).Scan(&one) == nil
}

// PutEmbedding stores a vector with its compressed forms.
func (d *DB) PutEmbedding(hash, pipeline string, dim int, vec, qvec, sketch []byte) error {
	_, err := d.Exec(`INSERT OR REPLACE INTO embeddings(content_hash, pipeline_hash, dim, vec, qvec, sketch) VALUES(?,?,?,?,?,?)`,
		hash, pipeline, dim, vec, qvec, sketch)
	if err != nil {
		return err
	}
	_, err = d.Exec(`INSERT OR REPLACE INTO sketches(content_hash, pipeline_hash, sketch) VALUES(?,?,?)`, hash, pipeline, sketch)
	if err != nil {
		return err
	}
	_, err = d.Exec(`INSERT OR REPLACE INTO qvecs(content_hash, pipeline_hash, qvec) VALUES(?,?,?)`, hash, pipeline, qvec)
	return err
}

// GC removes vectors that belong to other pipelines or to no current unit.
func (d *DB) GC(pipeline string) (int64, error) {
	res, err := d.Exec(`DELETE FROM embeddings WHERE pipeline_hash<>? OR content_hash NOT IN (SELECT content_hash FROM units)`, pipeline)
	if err != nil {
		return 0, err
	}
	if _, err := d.Exec(`DELETE FROM sketches WHERE pipeline_hash<>? OR content_hash NOT IN (SELECT content_hash FROM units)`, pipeline); err != nil {
		return 0, err
	}
	if _, err := d.Exec(`DELETE FROM qvecs WHERE pipeline_hash<>? OR content_hash NOT IN (SELECT content_hash FROM units)`, pipeline); err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// Meta helpers.
// The keys that describe the index live in its index_meta, the rest in
// muninn.db's meta (layout.go indexMetaKeys).
func metaTable(k string) string {
	if indexMetaKeys[k] {
		return "main.index_meta"
	}
	return "mem.meta"
}

func (d *DB) GetMeta(k string) string {
	var v string
	_ = d.QueryRow(`SELECT value FROM `+metaTable(k)+` WHERE key=?`, k).Scan(&v)
	return v
}

func (d *DB) SetMeta(k, v string) error {
	_, err := d.Exec(`INSERT INTO `+metaTable(k)+`(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, k, v)
	return err
}

// SetInferredType records a model-inferred memory type for a text.
func (d *DB) SetInferredType(contentHash, mtype, model string) error {
	_, err := d.Exec(`INSERT INTO inferred_types(content_hash, mtype, model, at_ns) VALUES(?,?,?,?)
	  ON CONFLICT(content_hash) DO UPDATE SET mtype=excluded.mtype, model=excluded.model, at_ns=excluded.at_ns`,
		contentHash, mtype, model, time.Now().UnixNano())
	return err
}

// UntypedUnits lists active units with neither a stated nor an inferred
// type, oldest id first, at most limit (0 = all).
func (d *DB) UntypedUnits(limit int) ([]Unit, error) {
	q := `SELECT id FROM units WHERE active=1 AND mtype='' AND content_hash NOT IN (SELECT content_hash FROM inferred_types) ORDER BY id`
	if limit > 0 {
		q += fmt.Sprintf(" LIMIT %d", limit)
	}
	rows, err := d.Query(q)
	if err != nil {
		return nil, err
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	out := make([]Unit, 0, len(ids))
	for _, id := range ids {
		u, err := d.GetUnit(id)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, nil
}

// addTypedColumn adds a column to table when a database created before it
// lacks it (columnMigrations). table, col and decl are constants. Open runs
// it inside its write transaction.
func (d *DB) addTypedColumn(table, col, decl string) error {
	schema, name, _ := strings.Cut(table, ".")
	rows, err := d.Query(`PRAGMA ` + schema + `.table_info(` + name + `)`)
	if err != nil {
		return err
	}
	has := false
	for rows.Next() {
		var cid, nn, pk int
		var name, typ string
		var def any
		if err := rows.Scan(&cid, &name, &typ, &nn, &def, &pk); err != nil {
			rows.Close()
			return err
		}
		has = has || name == col
	}
	rows.Close()
	if has {
		return nil
	}
	_, err = d.Exec(`ALTER TABLE ` + table + ` ADD COLUMN ` + col + ` ` + decl)
	if err != nil && strings.Contains(err.Error(), "duplicate column") {
		return nil // another process added it first
	}
	return err
}

// MarkDelivered records that the memories units, recalled for session, have
// reached the agent at time at. Only the first delivery counts.
func (d *DB) MarkDelivered(session string, units []int64, at time.Time) error {
	for _, u := range units {
		if _, err := d.Exec(`UPDATE injections SET delivered_ns=? WHERE session=? AND unit_id=? AND delivered_ns=0`, at.UnixNano(), session, u); err != nil {
			return err
		}
	}
	return nil
}
