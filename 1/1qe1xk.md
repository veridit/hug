---
id: 1qe1xk
title: "Index in its own database, rebuilt beside the old one and swapped in"
state: "doing"
type: feature
priority: "high"
assignee: ["piglet"]
labels: []
rank: "0000005"
created: 2026-11-26
updated: 2026-11-26
parent: "9taa9d"
doing_since: "2026-12-08T12:40"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
The derived index lives in index.db, apart from memories; a full rebuild writes a new file and swaps it in.

## Purpose
Jørgen 2026-11-26: two databases. The index has one writer and can always be rebuilt from the memories, so a rebuild never needs to block a memory write.

## Principle
Memories are the truth; index.db is derived and disposable. A full rebuild builds index.db.new, then one rename; readers keep the old file until then. Incremental updates stay short-locked (t0qap9).

## Details
index.db holds vectors, full-text search, concepts and communities, and neighbour lists. Store copy 2026-11-26 (1 GB muninn.db): capture bookkeeping ~430 MB (capture_runs 145, capture_seen 87+96, capture_backlog 50+55), vectors 213 MB (embeddings 169 + qvecs 44), units 66 MB, neighbors 30+21 MB. Decide where capture bookkeeping lives (with memories or a third file) and say why. A pipeline or embedder switch (dt02yw) becomes a side rebuild.

## Depends on

- t0qap9
## Acceptance
- [ ] A full rebuild runs while another process remembers and searches, and neither waits more than 1 s (test)
- [ ] A crash mid-rebuild leaves the old index in use and the next run starts clean (test)
- [ ] Search, related memories and tidy give the same results from index.db as from today's muninn.db on a store copy (test)

## Notes


file:DESIGN-1qe1xk.md (13984 bytes, sha256:b46d493b) design note: tables split, pointer-file swap (rename-over live WAL db reproduced as silent wrong reads), migration 5.3 s no re-embed, crash cleanup; 3 questions for crab
piglet design note DESIGN-1qe1xk.md attached 13:43Z. Verdict: index.db gets 18 derived tables (448 MB on the 11:45Z store copy), muninn.db keeps ids, suppressions, inferred types, injections and capture bookkeeping (530 MB after VACUUM). Renaming index.db.new over a live WAL index.db is undefined: reproduced, a fresh opener read the OLD schema (old_t) through the old -wal with integrity_check ok; Windows refuses it (SQLite opens without FILE_SHARE_DELETE). Proposed: generation files index-NNNNNN.db plus a pointer index.current that is the one rename. Migration copy measured 5.3 s, units 45,752=45,752, embeddings 45,253=45,253, 0 embed calls. Waiting for crab's ruling before production code.
## History
- 2026-12-08T12:40 todo -> doing/active (take)
