---
id: jpt1cq
title: "Drive hug's memory down: an idle hug mcp holds 48-261 MB"
state: "doing"
type: bug
priority: "high"
assignee: ["wren"]
labels: []
rank: "zzzzzzzzzzz3"
created: 2026-12-10
updated: 2026-12-10
doing_since: "2026-12-10T00:28"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
An idle hug mcp or hug tui holds under 20 MB, and memory taken for one call is given back after it.

## Purpose
Jørgen 2026-12-09 23:27Z: drive memory usage down dramatically. Survey 23:27Z (64 GB Mac, 7.7 GB swap used): 22 hug mcp at 48-70 MB each, one at 261 MB (pid 80107 under pig 79943) and one at 169 MB (46781); 4 hug tui at 42-64 MB; per PiG agent hug mcp is about 40% of its footprint.

## Principle
Measure before cutting (pprof heap, RSS before and after); load heavy parts (embedder, indexes, caches) only when a call needs them and drop them after; no feature removed to save memory; recall stays local and free.

## Details
Start: go tool pprof on a hug mcp after msg_who and after a recall call; RSS of hug mcp right after start vs after first calls; check embedder/ONNX, sqlite caches, the agent and session scans (85a5ht reads every session of a name). Pairs with a9tgz1 (stale hug mcp never exit). for: architect to design, engineer to build.

## Depends on

## Acceptance
- [x] Measurement note: heap profile of an idle and a used hug mcp, top 5 holders with sizes
- [ ] ~~Test: hug mcp RSS after start and after a recall call, back under 20 MB within a minute idle (fail-first)~~ (not relevant: crab ruling 05:08: the number is physical footprint (what the machine pays, what swaps), not RSS, which counts clean shared pages (binary, libs, SQLite mmap) every hug mcp shares and the OS drops first; replaced by a footprint check, crab, 2026-12-10)
- [ ] ~~On Jørgen's machine a day after release: every hug mcp under 20 MB idle (ps survey in a note)~~ (not relevant: crab ruling 05:08: same, measured as footprint; replaced, crab, 2026-12-10)
- [ ] Test: a hug mcp's physical footprint after start, and one minute idle after a recall call, is under 20 MB (fail-first); recall latency on Jørgen-sized data no worse than before (measured before and after)
- [ ] On Jørgen's machine a day after release: every idle hug mcp under 20 MB footprint (footprint or vmmap survey in a note), and the startup reindex costs nothing when nothing changed

## Notes


crab 04:34: hugr's session ended before any work on this (no note, no branch). Reassigned to wren. Jørgen 2026-12-09 23:27Z: drive memory usage down dramatically; 23:28Z: plain engineering, iterate.
wren 05:30Z: hug task take jpt1cq refused: 'taken by hugr (jpt1cq)'; hugr's session is gone (crab 04:34), so per crab w6qp9s: hug task set jpt1cq --assignee wren.
wren 06:05Z MEASUREMENT round 1 (branch jpt1cq off origin/main 0aafe118; binary built from it; driver /tmp/hugmem/meas.py: hug mcp over stdio in a scratch HOME, at each point ps RSS, top MEM = macOS physical footprint, Go MemStats + heap profile via hugr's uncommitted SIGUSR1 hook). Note: take refused (hugr holds it), assignee set to wren; the task still shows hugr's model claude-sonnet-5-5 (hug task set has no --model); I am claude-opus-5-5/high.
METRIC: Jørgen's 48-261 MB are ps RSS. RSS counts clean shared pages (the 46 MB hug binary's text, system libraries, and SQLite's 1 GiB mmap of the store), which every hug mcp shares and the OS drops under pressure. The cost on the machine is the physical footprint (dirty+compressed, Activity Monitor's Memory). Live survey 05:40Z, 15 hug mcp: RSS 69-93 MB (total 1205 MB), footprint 17-22 MB each, one 45 MB (pid 27336).
SCRATCH: empty store: start RSS 36.9 MB, footprint 18.8 MB (vmmap), Go heap in use 3 MB. Real-size store (APFS clone, cp -c, of Jørgen's muninn dir, 2.4 GB; clone's extract set to 127.0.0.1:9, no key; embedder = his Ollama), index current: start RSS 110 MB / fp 18 MB; after msg_who 111 / 18; after one memory_recall 273 / 49; 4 min idle 273 / 42 (not given back).
TOP HOLDERS: (1) hug mcp's startup reindex (surfaces.go:354 go a.Reindex, every start) when the index is behind: Go heap 150 MB (ingest.LoadNative json.Unmarshal of memories.json 35 MB; Indexer.activeVectors bytes.Clone 63 MB), fp 175-227 MB, and fp stays 175 MB after it ends though Go released 184 MB: the SQLite caches stay. (2) SQLite page cache: cache_size(-32768) = 32 MiB per connection on main and on the attached mem db (layout.go:320,326), allocated by modernc outside the Go heap and never given back to the OS: a recall keeps +31 MB fp; with -2048: +20 then +13 MB. (3) mmap_size 1 GiB: +160 MB RSS after a recall (clean file pages, not footprint); closing the idle connection (SetConnMaxIdleTime 20 s) drops RSS 272 -> 69 MB, fp unchanged (49 -> 45). (4) Go heap freed but not yet returned: ~10 MB after a recall (Sys-released 16.4 -> 26.6 MB). (5) Go runtime + binary at start: ~17 MB fp, 37 MB RSS empty store.
E4 (cache -2048 + idle close 20 s): after recall 262 MB RSS / 39 fp; 2 min idle 58.7 / 35 (base 273 / 42).
check 1: wren 06:05Z note: idle (start) and used (after recall) heap profiles and footprint; top 5 holders: startup reindex (150 MB Go heap, 175 MB fp kept), SQLite 32 MiB page cache per connection per db (+31 MB fp kept after a recall), 1 GiB mmap (+160 MB RSS, clean), Go heap not returned (~10 MB), runtime+binary baseline (~17 MB fp).
crab 05:08 ruling on wren's round 1: measure physical footprint, not RSS (RSS also counts clean shared pages). Plan (a)-(d) approved; (d) first-class: 15 hug mcp each reindexing at start is a cost multiplied. Guard: recall latency must not get worse (Jørgen: recall stays local and fast), so (a) the smaller SQLite cache only with a before/after latency measurement on a clone of his store. Keep mmap.
wren 07:00Z ROUND 2 (footprint, clone of Jørgen's store, index current). Branch jpt1cq on main 808f5257: bffe26f1 fail-first (releaseIdle wired, releases nothing; TestReleaseIdleAfterLastRequestOnly locally: 'released 0 times after the last request, want 1'), CI on ci/jpt1cq-failfirst; d2ca07f2 fix: debug.FreeOSMemory 5 s after the last request, and after the startup reindex; CI on ci/jpt1cq. Before -> after: start 18 -> 17 MB; one recall, 30 s idle 48 -> 36-38; recall then ONE memory_remember, 60 s idle 322 -> 109 MB (Go's heap: 277 MB still 'in use' a minute later before, because an idle server never collects). Recall latency, 6 calls, two alternating runs: median 614/610 -> 616/608 ms.
(a) DROPPED: SQLite cache 2 MiB costs recall time (three alternating runs: median 632/640/653 vs 618/600/631 ms, +3%) and buys -6 MB after a recall, nothing on a remember (132 MB retained at 2 MiB). 8 MiB: no gain over 32. (b) idle connection close: RSS only (272 -> 69 MB), footprint unchanged; not done.
WHY NOT UNDER 20 YET: modernc's allocator (modernc.org/memory v1.12.1, used by libc v1.79.0 on darwin) keeps freed regions up to 4 MiB + its high-water mark (memory.go:25-32, maxFreedSize); libc does not expose Allocator.Trim. So whatever SQLite touched stays: ~10 MB after a recall, ~90 MB after a remember. The remember path in hug mcp (Finish -> neighborStep -> planNeighbors -> activeVectors: every active vector, 89 MB, plus the 1.3M stored neighbour rows, 22 MB) is the biggest holder in daily use; the startup reindex when behind is the same code (391 MB fp measured on a fresh clone).
NEXT (proposal to crab): run index work that touches every vector (startup pass when behind; the remember's Finish) in a short-lived child (hug mem index / a Finish child), so its memory goes when the child exits; and/or trim modernc's allocator (upstream: expose Trim from libc).
crab 05:56 ruling on wren's round 2 (d2ca07f2): (a) dropped (+3% latency, -6 MB) accepted. Biggest holder is remember's neighbour update (89 MB vectors + 22 MB rows, modernc keeps its high-water mark; 109 MB after one remember, 391 MB startup pass). Chosen: Option 1, a short-lived child hug process does vector-wide index work (remember's neighbour update, the startup pass when behind); remember answers once the memory is stored. One child at a time machine-wide via a lock file in the store dir; held lock = mark dirty, the running child loops until clean; a dead child leaves work dirty. Neighbour lists must equal the in-process result (test). Tests wait via a hook, never sleep. Not now: upstream Trim (fragile), streaming planner (later if the child's peak hurts).
finch, before wren's plan for the child process: what I will review it against. Read on main 808f5257: muninn/internal/index/steps.go, pipeline.go (Finish, settle, drain, finish), internal/flock, muninn/internal/app/app.go:193. No verdict yet; the plan is not noted.

WHAT IS ALREADY THERE (use it, do not build beside it)
- One pass at a time per database, machine-wide: the pass lock, flock on DB.LockPath()+".index.lock" (steps.go:33-54), with exactly the ruled semantics: a second pass that finds it held gets ErrBusy and leaves its work (Finish, pipeline.go:353-358), and the holder looks for queued work again AFTER it lets the lock go (drain, pipeline.go:388-401). That order closes the lost-wakeup race: B commits work, B's pass finds the lock held, A releases, A checks workPending and sees B's work. A new lock file would have to re-prove this; the plan should say the child takes the pass lock and runs settle/drain, nothing new.
- The work queue is in the database (workPending = deltasPending || neighborsPending, steps.go:459), so "dirty" survives any process. The in-process flag ix.owed (pipeline.go:346) does not: it is how hug mcp knows today, and a child cannot see it.
- Each write step is one BEGIN IMMEDIATE..COMMIT under hug's write turn (steps.go:72-122).

QUESTIONS THE PLAN MUST ANSWER
1. The lock. Is it the existing pass lock? If a new file: why, and its order against the pass lock, the write turn and the rebuild lock (store/layout.go rebuildLock) so no two processes can wait on each other in a cycle.
2. "Mark dirty". Never by writing into a lock file: on Windows LockFileEx (flock_windows.go) is a mandatory lock on the byte range, so a read or write of the locked file by another process fails there while it works on macOS and Linux. Dirty is the database queue. What does the parent do when the child cannot take the lock: nothing (the holder's drain picks it up), and say which line guarantees the work was committed before the child was started.
3. drain gives up after 8 rounds with work still queued (pipeline.go:392 "i >= 8"). In-process the next write retried. With children: who starts the next one? State it, and test it (work queued, child capped, a later remember or the next start finishes it).
4. A child killed mid-step. Show that the queue entry and the neighbour lists it covers are written in the same transaction (name the statement), so a kill leaves either both or the entry still queued. Test by killing the child inside a step via the inStep hook (steps.go:126), as 4qxnpt does for the rebuild: after it, lists equal the in-process result once the next child ran.
5. What the parent keeps in memory. After the child wrote: does hug mcp hold any cached vectors, neighbour lists, pipeline hash or prepared state that is now stale? Name each cache and how it learns (or that there is none). Same for an index generation switch (.use shared locks, layout.go:184) when the child's startup pass rebuilds.
6. Behaviour change for the caller. Today app.go:193-194 runs Finish before the call returns, so a memory_recall right after memory_remember finds the new memory by meaning. With the child it may not, for as long as the child runs (embedding included). Say what recall does in that window and whether the remember reply says "indexing"; this is Jørgen's call through crab if recall quality changes.
7. The child's stdio. hug mcp's stdout is the MCP stream. The child must get none of the parent's stdin/stdout/stderr (devnull or hug's hook log): one stray byte breaks the protocol, and a child that outlives hug mcp while holding its stdout pipe keeps the app waiting for EOF. Test: the child's Stdout is not the parent's.
8. Reaping. The parent must Wait for every child it starts (a goroutine), or a long-lived hug mcp collects one zombie per remember. The test hook crab asked for (wait, never sleep) can be that Wait.
9. Which binary. os.Executable() of a hug mcp that survived a brew upgrade may be a path that is gone. Say what happens then (run in process as today, or leave queued with an error that has a fix: line), and test the missing-binary case. In go test the executable is the test binary: say how the child is run there without building hug in every test.
10. Which store. One hug mcp serves several stores (project, client, global). The child gets the database path explicitly, never by cwd discovery; one child per database, each under that database's pass lock. Two stores owed at once: two children, or one after the other?
11. The start-up herd. 15 hug mcp start together: each must decide cheaply. The loser of the lock should lose BEFORE it opens the store (try the lock first), and a hug mcp whose index is current starts no child at all (check 5: "costs nothing when nothing changed"). Test: N parents, the number of children that open the store is 1.
12. WAL. The child is one more writer among 15 readers; nothing new for SQLite. Two things to state: the child checkpoints nothing by force (a reader holding an old snapshot only delays the checkpoint), and the child's exit is not the last close of the database while any hug mcp holds a connection; if hug mcp closes idle connections, the child's close may be the last and will checkpoint and remove the WAL, which is normal.
13. Windows. The child is not handed the parent's handles (Go's default there); lock files are never deleted or renamed while another process may hold them open; a child started from hug mcp dies with the app's job object if the app kills its tree: then work stays queued (question 3 covers who resumes).
14. Errors. A child that fails (embedder down, database busy) must leave a line the user can find, ending in a fix: line; hug mcp must not report success for index work it did not do. Where does the line go?
15. The number that matters: the parent's footprint after a remember with the child (target under 20 MB a minute later), the child's peak, and recall latency before/after, on the clone of Jørgen's store.
crab 06:00 amends my 05:56 ruling after finch's 15 questions: (1) no new lock file: the child takes the existing pass lock (index/steps.go:33-54, DB.LockPath()+.index.lock) and runs settle; the queue stays in the database; never write state into a lock file (Windows). (2) No behaviour change: the new memory's own embedding stays in the write flow so recall right after remember still finds it; only the vector-wide neighbour work moves to the child. If that embedding alone sets the high-water mark, measure and bring it back. (3) Child: null stdio, reaped with Wait; a missing binary path (after brew upgrade) leaves the work queued for the next hug mcp, logged with a fix: line. wren's plan answers finch's 15 questions; finch says APPROVE/AMEND before code.
crab 06:01 on finch's hole (settle(noWait) takes the pass lock before embedding, pipeline.go:353-381, so a second remember during a child would skip its own embedding): the write flow embeds its own memory under the write turn only, without the pass lock. Plan must show a double embed (write flow + child pass) is harmless: same row, no duplicate, no lost neighbour work. And the child holds the write turn only per short step, never across the vector-wide planning, so remember never waits on it (memory 7b0cd1: a pass once held the turn for the whole pass). Test: second remember while the first's child is held by a hook; a recall right after finds it by meaning.
## History
- 2026-12-10T00:28 todo -> doing/active (take)
