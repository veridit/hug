# 1qe1xk design: the index in its own database, rebuilt beside and swapped in

piglet, 2026-12-08 13:50Z. Base: main 4d5d1a25 (v0.7.136). Every number is from the store copy taken
11:45Z (`sqlite3 -readonly muninn.db .backup` into `$JCODE_SCRATCH_DIR/1qe1xk/store-copy/data`), or from the
experiments under `$JCODE_SCRATCH_DIR/1qe1xk/att`. The real store was read once by `.backup`, never written.

## Verdict first

1. **index.db holds 18 tables** (units, FTS, vectors, concept graph, neighbour lists, the queues).
   **muninn.db keeps everything that cannot be rebuilt from the files**: short ids, suppressions,
   inferred types (paid model calls), injections, fix trail, dream items **and capture bookkeeping**.
   No third file.
2. **One rename over a live `index.db` corrupts silently** (reproduced below, and SQLite documents it
   as undefined). So the swap renames a **pointer file**, not the database. Databases get generation
   names (`index-000002.db`); a file is never renamed or deleted while open, on any OS.
3. **Migration copies, never re-embeds**: 5.3 s on the copy, vectors byte-for-byte, FTS shadow tables
   verbatim, integrity ok, counts equal.
4. **Crash mid-rebuild**: the pointer still names the old generation; the half-built `.new` is never
   opened and the next run deletes it.

I need a ruling on point 2 (it changes the check's wording "index.db.new, then one rename") and on
the capture question (a).

## a. Which tables move

Sizes on the copy (dbstat, MB, tables plus their indexes):

| moves to index.db (derived from the files) | MB | stays in muninn.db (not derivable) | MB |
|---|---|---|---|
| embeddings 198+7, qvecs 52, sketches 11 | 268 | capture_runs 169, capture_actions 10 | 179 |
| units 31 + 4 indexes ~12, units_fts ~14 | 57 | capture_seen 103+113 (920,960 rows) | 216 |
| neighbors 28+11+9 (712,704 rows) | 48 | capture_backlog 51+56 (461,467 rows) | 107 |
| unit_concepts 14+16+12, graph_vertex 16 | 58 | memory_ids 3+4 (48,490), unit_aliases (111) | 7 |
| concepts, communities, unit_communities, graph_community, graph_save_units, unit_anchors | ~6 | suppressed (927), inferred_types (27,840) | 3 |
| sources, index_pending, index_deltas, index_gen | <1 | injections (12,328), memory_fixes, holds_ended, dream_items, session_turns, activity_hours, capture_state/_deferred/_bindings/_lock/_reinforcements, board_* | ~2 |
| **index.db after copy: 448 MB** | | **muninn.db after VACUUM: 530 MB** | |

Rules behind the split:
- A table moves only if a full pass over the source files recreates it. `units` and `sources` are
  rebuilt from memories.json and the jcode/markdown files.
- `memory_ids` stays: the short id is the memory's link, and the allocation (a collision extends a sid
  to 7+ chars, store/shortids.go:31-55) depends on order, so a rebuild must reuse it, not redo it.
- `inferred_types` stays: `hug mem types` fills it with model calls (paid at write time).
- `injections.unit_id` points at `units.id` (dream.go:341, fixes.go:147, binding.go:1119), and MCP still
  takes a legacy `unit_id` (mcpserver/mcp.go:103). So **a rebuild keeps unit ids** (below).
- Meta splits by key: `pipeline_hash`, `pipeline_query_prefix`, `source_recipe`, `anchor_recipe`,
  `graph_m`, `graph_moved` go to `index_meta` in index.db; `GetMeta/SetMeta` route by key. The other
  keys (dream_*, agent_scan_ns, activity_seeded, shortids_schema) stay in `meta`.

**Capture bookkeeping: with the memories, in muninn.db.** Why:
- It is the record of what capture already read (capture_seen, the backlog, the audit trail). A rebuild
  cannot recreate it, so it cannot go into the disposable file.
- A third file would not let capture and remember run at once: both already queue on hug's write
  turn (`muninn.db.write.lock`; capture.go:578 and :249 take it). A third SQLite file adds a third
  -wal/-shm and lock set and a cross-file step for capture_batch.save, for no gain in waiting.
- Its size (500 MB, 47% of today's file) is a retention question, not a placement one. capture_runs
  already has a retention (capture_audit.go:109); capture_seen/backlog have none. I propose a
  separate ticket, not this one.

## b. Rebuild beside, swap with one rename

### Why not rename `index.db.new` over `index.db`

Reproduced on this Mac (att/walswap.py and the 12:33Z run): process A has `y.db` open in WAL with
12,392 bytes in `y.db-wal`; B builds `ynew.db` (table `new_u`) and `os.rename("ynew.db","y.db")`. A
fresh opener of `y.db` then lists table **`old_t`**, not `new_u`, and `integrity_check` says `ok`.
The -wal and -shm are found by name, so the new file was read through the old file's WAL. Nothing
errors. SQLite's howtocorrupt.html §2.5: "renaming an open database file results in behavior that is
undefined". On Windows the rename fails outright: SQLite opens the database without
FILE_SHARE_DELETE (modernc lib/sqlite_windows.go:126867, `dwShareMode = FILE_SHARE_READ|FILE_SHARE_WRITE`).
hug mcp servers keep the database open for hours, so "rename when nobody has it open" never happens.

### The scheme

Files in the data dir:

```
index.current          one line: "index-000002.db"        <- the swap renames this
index-000002.db (-wal, -shm)   the live index
index-000003.db.new    a rebuild in progress (never opened by a reader)
index-000002.db.use    shared flock held by every process that has gen 2 open
index.rebuild.lock     held by the one process building
```

Rebuild (`hug mem index --rebuild`, and automatically on a pipeline or recipe switch, which today does
`DELETE FROM neighbors` in place: dt02yw's embedder switch becomes a side rebuild):
1. Take `index.rebuild.lock` (try; busy: "a rebuild is running", fix line). No write turn, no pass lock.
2. Create `index-<g+1>.db.new`, schema. Seed it from the live generation (attached read-only):
   `sources` with stat reset (every file is read again), `units` with `ident=''` (every unit rewritten,
   **ids kept** through the ON CONFLICT(source_id,key) upsert, new units numbered above the old max),
   and `embeddings/qvecs/sketches` of the current pipeline (content-addressed, so only new text is
   embedded; on a pipeline switch nothing is copied and the local embedder runs).
3. Run the existing pass (`Indexer.Run`) against the `.new` file: concepts, DF-Louvain from empty,
   neighbour lists. Its steps take only the new file's SQLite lock, never the write turn, so remember,
   forget, capture and search on the live generation never wait on it.
4. Catch up: memories.json and the source files are the truth, so another incremental pass on the new
   file picks up whatever was written meanwhile. Repeat until a pass changes nothing (max 3).
5. Close the new file (modernc removes -wal/-shm on close: verified 13:26Z, only `x.db` left), rename
   `index-<g+1>.db.new` to `index-<g+1>.db` (nobody has it open).
6. **Swap, under the write turn (short)**: one last incremental sources step on the new generation
   (the writes since step 4), then write `index.current.tmp` and `sharefile.Rename` it over
   `index.current`. That rename is atomic on macOS and Linux, and on Windows sharefile uses
   FILE_RENAME_POSIX_SEMANTICS (internal/sharefile/sharefile_windows.go), which hug already relies on.

Readers and writers:
- `store.Open` reads `index.current`, opens that generation and takes a shared flock on its `.use`.
- Every index write step already runs under the write turn (index/steps.go `step`). Under the turn it
  compares `index.current` with the generation it has open; if they differ it reopens first. The swap
  also runs under the turn, so no index write lands on an old generation after the swap.
- A search or recall checks the pointer (one stat, cached by mtime) at the start of a call and reopens
  on a change. A search in flight finishes on the old file: that is what "readers keep the old file"
  means here.
- An old generation is deleted (db, -wal, -shm, .use) once an exclusive try-lock on its `.use`
  succeeds, i.e. no process has it open. Checked at each pass start. On Windows the delete of a still
  open file also fails by itself; it is retried by the next pass.
- **-wal and -shm** are never renamed: they belong to one generation's name for its whole life, so
  the name-reuse hazard above cannot occur on any OS.

### One connection, two files

248 non-test call sites use `a.DB` with unqualified table names, and several join across the split
(stats.go:46, dream.go:341, tidy.go:156). So the pools ATTACH rather than rewrite those queries:
- **memory pool** (all `a.DB` callers): `main` = `:memory:`, then `ATTACH index-<g>.db AS ix` read-only,
  then `ATTACH muninn.db AS mem` read-write. Unqualified names resolve in attach order: verified 13:13Z,
  `units` came from ix and `suppressed` from mem. Its `BEGIN IMMEDIATE` locks muninn.db only: verified
  12:02Z, with index.db write-locked by another process, BEGIN IMMEDIATE plus an insert on the
  read-write attached file committed at once (with both attached read-write it failed "database is
  locked").
- **index pool** (Indexer): `main` = index-<g>.db read-write, `ATTACH muninn.db AS mem` read-only.
- The runtime `CREATE TABLE IF NOT EXISTS` in capture_audit.go:57 and recall/boardcue.go:157-162 would
  land in `:memory:`; they move into the store schema (qualified `mem.`).
- The two writes that today touch both sides in one transaction are split: forget
  (memories.go:110-128) and capture_batch.save (capture_batch.go:225-250) write `suppressed` and
  `capture_reinforcements` in muninn.db first, then `UPDATE units SET active=0` as an index step. A
  crash between them leaves the memory suppressed, the unit active; the next pass reads the retired
  memory from the file and deactivates it. SQLite only guarantees per-file atomicity in WAL anyway
  (lang_attach.html), so a single cross-file transaction would not have been atomic either.
- Risk found: a read-only attach of a WAL file fails "unable to open database file" when its -shm
  does not exist (13:37Z), and modernc deletes -shm on last close. So each process opens its
  read-write pool on a file before attaching that file read-only elsewhere. If that proves fragile
  in tests, the fallback is attaching read-write and opening memory transactions DEFERRED; I will
  report which one holds.

## c. Migration from today's muninn.db, in place, no re-embedding

muninn.db keeps its name and becomes the memory database. Under the init lock and the write turn:
1. `ATTACH muninn.db` read-only from a new `index-000001.db.new` and copy the 18 tables by
   `INSERT ... SELECT` with their columns, FTS shadow tables verbatim (no re-tokenising), then indexes
   and triggers. **Measured on the copy: 5.3 s, 448 MB, integrity ok, units 45,752 = 45,752,
   embeddings 45,253 = 45,253, FTS `MATCH 'sqlite'` 187 = 187.** No embed call: vectors are copied.
2. Rename to `index-000001.db`, write `index.current`.
3. In muninn.db, one transaction: rename each moved table out of the way and leave the **old-hug
   guard** in its place (as OldHugView does today, mbdfzs): a view with the same name and columns
   whose read fails with the fix, plus a stub table carrying the old index and trigger names, so an old
   hug's `CREATE ... IF NOT EXISTS` is a no-op instead of making an empty index in muninn.db.
   Verified 12:58Z: `CREATE INDEX IF NOT EXISTS units_hash`, `CREATE TRIGGER IF NOT EXISTS units_ai`,
   `CREATE TABLE IF NOT EXISTS units` are no-ops; `SELECT id FROM units` fails
   "bad JSON path: '$hug: too old; fix: restart'"; an INSERT fails "cannot modify units because it is
   a view". Renaming the 18 tables took 0.06 s on the copy.
4. The renamed old tables are dropped (2.8 s); the 0.5 GB of free pages is given back by a VACUUM
   (4.8 s, 1.05 GB to 530 MB) at the next `hug mem dream`, not inside the migration.
Order makes it crash-safe: until step 2 the pointer does not exist and hug reads muninn.db as today;
after it, the copy is complete. A crash in 1 leaves a `.new` that the next Open deletes and redoes.

## d. Crash mid-rebuild

- The pointer changes only in step 6, after the new file is complete, closed and renamed. A crash
  before that leaves `index.current` naming the old generation, which stayed in use the whole time.
- Next run: any `index-*.db.new` whose `index.rebuild.lock` can be taken is deleted with its -wal and
  -shm, before any work. A rebuild always starts from a fresh `.new`; it never resumes or opens a
  leftover. No reader ever opens a `*.new` name.
- A crash during step 6 (between the temp pointer write and its rename) leaves the old pointer: a
  complete `index-<g+1>.db` that is not current, deleted by the cleanup like any old generation.

## Tests and mutants (plan)

- Check 1: child processes remember and search in a loop while a rebuild runs with a stall hook in
  step 3; every remember and search returns in under 1 s, and the remembered memories are in the
  new generation after the swap.
- Check 2: a child rebuild killed (SIGKILL, not a timeout) in step 3; the parent searches the old
  generation unchanged; the next run removes the `.new` and rebuilds clean.
- Check 3: a store built by today's code, migrated; search (top 10 per query), related and tidy's graph
  equal before and after. Then the same on the real-store copy with numbers.
- Mutants: (a) swap before the build finishes, (b) the next run opens the leftover `.new`, (c) a reader
  opens `*.new`, (d) search reads muninn.db after migration, (e) migration calls the embedder
  (a counting fake embedder must see 0 calls).

## Asked of crab

1. Pointer file plus generation names instead of renaming `index.db.new` over `index.db` (evidence above).
   If yes, check 2's "the next run starts clean" stays; the check wording keeps "one rename".
2. Capture bookkeeping stays in muninn.db, retention for capture_seen/backlog as a new ticket.
3. Automatic side rebuild on a pipeline/recipe switch in this ticket, or only `hug mem index --rebuild`
   here and the switch in dt02yw.
