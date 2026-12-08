-- v0.7.136 (4d5d1a25): the DDL its store.Open runs: store.go const schema, then
-- shortids.go migrateShortIDs, verbatim.

CREATE TABLE IF NOT EXISTS capture_backlog (session TEXT NOT NULL, message TEXT NOT NULL, PRIMARY KEY(session,message));
-- A hook chunk whose reply was still cut at max_tokens after the retry
-- (nmn6wf): seen, so capture goes on, and drained by a later hook at the
-- full cap. harness/home/harness_session say which transcript to read.
CREATE TABLE IF NOT EXISTS capture_deferred (session TEXT NOT NULL, message TEXT NOT NULL, original TEXT NOT NULL DEFAULT '', harness TEXT NOT NULL, home TEXT NOT NULL, harness_session TEXT NOT NULL, at_ns INTEGER NOT NULL, PRIMARY KEY(session,message));
-- Memories whose stated condition (units.holds) has ended: recall skips
-- them, a dream item asks an agent to retire or keep them (ez50rb).
CREATE TABLE IF NOT EXISTS holds_ended (sid TEXT PRIMARY KEY, holds TEXT NOT NULL, reason TEXT NOT NULL, at_ns INTEGER NOT NULL);
-- Memory fixes (rjk44w): one row per forget, and per remember that names
-- an old memory (reinforce, supersedes), with who, whether recall showed
-- it to that session first, and an optional reason. Recall never reads it.
-- A rescope (j13xs0) also fills old_scope, new_scope and mode (single|batch).
CREATE TABLE IF NOT EXISTS memory_fixes (
  at_ns INTEGER NOT NULL, action TEXT NOT NULL, sid TEXT NOT NULL,
  new_sid TEXT NOT NULL DEFAULT '', session TEXT NOT NULL DEFAULT '',
  harness TEXT NOT NULL DEFAULT '', instance TEXT NOT NULL DEFAULT '',
  surface TEXT NOT NULL DEFAULT '', reason TEXT NOT NULL DEFAULT '',
  shown INTEGER NOT NULL DEFAULT 0, shown_ago_ns INTEGER NOT NULL DEFAULT 0,
  content_hash TEXT NOT NULL DEFAULT '',
  old_scope TEXT NOT NULL DEFAULT '', new_scope TEXT NOT NULL DEFAULT '',
  mode TEXT NOT NULL DEFAULT '');
CREATE INDEX IF NOT EXISTS memory_fixes_at ON memory_fixes(at_ns);
CREATE INDEX IF NOT EXISTS memory_fixes_sid ON memory_fixes(sid, at_ns);
CREATE TABLE IF NOT EXISTS capture_bindings (session TEXT PRIMARY KEY, scope TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS capture_seen (
 session TEXT NOT NULL, message TEXT NOT NULL, PRIMARY KEY(session,message)
);
CREATE TABLE IF NOT EXISTS capture_state (
 session TEXT PRIMARY KEY, high_water INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS capture_lock (id INTEGER PRIMARY KEY, token TEXT NOT NULL, expires_ns INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS capture_reinforcements (
 event TEXT PRIMARY KEY, sid TEXT NOT NULL, at_ns INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS meta (key TEXT PRIMARY KEY, value TEXT NOT NULL);
-- Judgement items queued by "hug mem dream" for the driving agent (2026-11-12).
-- kind: dupes (keep which), place (where it belongs), ...; sids are space
-- separated; scope is the effective scope a session must see to get the item.
CREATE TABLE IF NOT EXISTS dream_items (
  id INTEGER PRIMARY KEY, kind TEXT NOT NULL, key TEXT NOT NULL UNIQUE,
  sids TEXT NOT NULL, scope TEXT NOT NULL, instruction TEXT NOT NULL,
  created_ns INTEGER NOT NULL, handed_ns INTEGER NOT NULL DEFAULT 0,
  handed_to TEXT NOT NULL DEFAULT '', resolved_ns INTEGER NOT NULL DEFAULT 0,
  resolution TEXT NOT NULL DEFAULT '');
-- Last user turn per harness session, to notice breaks (start, return after
-- an absence, wrap-up) for handing out dream items.
CREATE TABLE IF NOT EXISTS session_turns (
  session TEXT PRIMARY KEY, last_ns INTEGER NOT NULL, turns INTEGER NOT NULL,
  dream_cued_ns INTEGER NOT NULL DEFAULT 0);
-- The person's turns per clock hour (hour = unix seconds / 3600), for the
-- hour-of-week histogram that places the dream pass (vk9td0). Kept 8 weeks.
CREATE TABLE IF NOT EXISTS activity_hours (hour INTEGER PRIMARY KEY, turns INTEGER NOT NULL);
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
  UNIQUE(source_id, key)
);
CREATE INDEX IF NOT EXISTS units_hash ON units(content_hash);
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
-- On a new store this is the plain view; Open then makes it the one that
-- tells a hug older than v0.7.59 to restart (OldHugView, mbdfzs).
CREATE VIEW IF NOT EXISTS graph_state(id, state) AS SELECT 1, NULL WHERE 0;
-- Memory types inferred for memories whose source has no type field (jcode
-- memory files, untyped native memories): keyed by content hash, so a type
-- follows the text and survives re-indexing. A type stated on the memory
-- itself always wins. Written by "hug mem types".
CREATE TABLE IF NOT EXISTS inferred_types (
  content_hash TEXT PRIMARY KEY, mtype TEXT NOT NULL, model TEXT NOT NULL, at_ns INTEGER NOT NULL
) WITHOUT ROWID;
-- Anchors a memory names (n7jbmx, package anchor): "path:a/b.go",
-- "file:b.go", "cmd:go test". Tool-call recall matches a call's anchors
-- here exactly. Written at index time, active units only.
CREATE TABLE IF NOT EXISTS unit_anchors (
  unit_id INTEGER NOT NULL, anchor TEXT NOT NULL, PRIMARY KEY (unit_id, anchor)
) WITHOUT ROWID;
CREATE INDEX IF NOT EXISTS unit_anchors_anchor ON unit_anchors(anchor, unit_id);
-- Recall injections, for per-session dedupe and the web/TUI log. at_ns is
-- when recall chose the memory; delivered_ns when hug handed it to the agent
-- (jcode: the tool result that carried its block, x8zzzn), 0 until then and
-- for a block dropped with no tool call.
CREATE TABLE IF NOT EXISTS injections (
  session TEXT NOT NULL, unit_id INTEGER NOT NULL, content_hash TEXT NOT NULL,
  harness TEXT NOT NULL, at_ns INTEGER NOT NULL, delivered_ns INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (session, content_hash)
);

CREATE INDEX IF NOT EXISTS units_sid ON units(sid);
 CREATE INDEX IF NOT EXISTS units_origin ON units(origin);
 CREATE TABLE IF NOT EXISTS memory_ids (sid TEXT PRIMARY KEY, identity TEXT NOT NULL UNIQUE);
 CREATE TABLE IF NOT EXISTS suppressed (sid TEXT PRIMARY KEY);
 CREATE TABLE IF NOT EXISTS unit_aliases (alias TEXT NOT NULL,source_id INTEGER NOT NULL,key TEXT NOT NULL,PRIMARY KEY(alias,source_id,key));
