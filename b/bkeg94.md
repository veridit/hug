---
id: bkeg94
title: "The prompt hook takes half a second on a filled store"
state: "doing"
type: bug
priority: ""
assignee: ["panda"]
labels: ["memory"]
rank: "zzzzzzzzzzzy"
created: 2026-12-25
updated: 2026-12-25
doing_since: "2026-12-25T06:14"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["panda"]
---

## Goal
The recall hook answers in at most half of today's time on a store of 30,000 memories, with the same recall.

## Purpose
Every prompt of every agent waits for it. Panda measured .49 s wall on 30,001 synthetic memories (5dvty2, 2026-12-25): git is 40 ms of it, about 450 ms is inside hug.

## Principle
Profile before any change. The recalled memories and their order stay the same; no daemon, no cache that can be stale. Never Jørgen's store: synthetic data only.

## Details
Numbers and fixture in the notes of 5dvty2. Not known yet: how much is reading the store, embedding the prompt, searching; and whether it differs between memories.json and one file per memory. Wall was .491 with user+sys .436. Start cost of hug itself is 5479y5.

## Depends on

## Acceptance
- [x] A note splits the hook's time by step on 30,000 synthetic memories, for memories.json and for one file per memory
- [ ] 40 interleaved runs before and after: median at most half
- [ ] The same prompts recall the same memories in the same order before and after

## Notes


handover: panda state: bkeg94 taken, nothing changed. Next step (crab ruling 7x1gg6): ONLY a note to crab with the hook's time split by step, for memories.json AND for one file per memory (hug mem store --migrate --yes in the scratch HOME), before any change. Start = phase timers measured in 5dvty2 (filled 30,001 store, memories.json): app.Open 49-61 ms, Bound 18-20, NudgeIfStale 30, ensureFresh/Reindex 42, Recall.Recall ~265 (hookRecallWith minus ensureFresh), Refresh 0.2. Need to split Recall (muninn/internal/recall, search) by step: store read, embed the prompt, search/rank. Fixtures (all mine, scratch only, never Jørgen's store): /tmp/panda-5dvty2/repo (clone of hug + hug/tasks), HOME=/tmp/panda-5dvty2/home holds 30,001 memories (memories.json, indexed once; hug mem index took 7m45, DO NOT rebuild; copy the home before --migrate: cp -R to /tmp/panda-5dvty2/home-files). Hook input: /tmp/panda-5dvty2/in.json; runner /tmp/panda-5dvty2/hook.sh (git count+wall) and ab.pl (40 interleaved A/B: perl ab.pl 40 hook, binaries /tmp/panda-5dvty2-hug = main 7498e8918, -hug2 = 5dvty2 tip). Env needed to run hug in this shell: unset JCODE_SESSION_ID PI_SESSION_ID etc (see run.sh). Temporary timers: add fmt.Fprintln(os.Stderr,...) in muninn/run/main.go hookRecallBoard/hookRecallWith in a NEW worktree from origin/main (git worktree add /Users/jhf/Projects/hug/.hug/wt/panda-bkeg94 -b bkeg94 origin/main), never commit them. 5dvty2 itself is in review with crab (tip f456ef82e, crab lands it).
SPLIT BY STEP (check 1). Hook = `hug mem hook claude` on 30,001 synthetic memories, binary built from origin/main 7498e8918 plus temporary stderr timers (uncommitted, in worktree panda-bkeg94: muninn/internal/search/tp.go, TP() calls in search.go and run/main.go). Medians of 9 runs, ms, same prompt, scratch HOME /tmp/panda-5dvty2/home (memories.json) and home-files (same store after `hug mem store --migrate --yes`, one file per memory, index not rebuilt). CAVEAT: the Mac was busy (top: 11% idle, I did not wait the 3 minutes), so absolute numbers are ~20% above the quiet 0.49 s; the proportions are what counts. Process start (hug version) is 20 ms.

step                                 memories.json   one file each
app.Open                                   64             58
a.Bound (git)                              39             55
NudgeIfStale (git)                         71             68
ensureFresh (reindex check)                43            171
Refresh (binding)                           0.3            20
Search: concept lookups                    16             15
Search: direct hits + communities          75             82   (unit_concepts GROUP BY, unit_communities)
Search: FTS5 / bm25                        45             43
Search: embed the query                    39             53   (call to the local embedder, Ollama on 127.0.0.1)
Search: semantic sketch scan (30k rows)    98            101   (SELECT units JOIN sketches, Hamming per row)
Search: rescore 1024 + final rank + load   13+43          16+51
(files only) gap before Search starts       0             28

Reading: inside hug the Search is ~330 of ~600 (json), and its three big parts are the sketch scan (98), the direct/community SQL (75) and the FTS/bm25 (45). The git-bearing steps (Bound + Nudge) are 110 and were measured as 6 git processes / ~40 ms CPU in 5dvty2; the rest of their time is hug. One file per memory costs MORE, not less: ensureFresh 43 -> 171 (stats 30k files), Refresh 0.3 -> 20, +28 ms before Search; total 964 vs 600 in the same session, so any fix of ensureFresh helps that layout most.
Candidates for the half (not built, no design yet): (1) sketch scan: it reads all 30k sketch blobs from SQLite each prompt; (2) direct+community SQL; (3) ensureFresh/Refresh on files; (4) Bound+Nudge overlap. To reach half of 490 ms we need about 245 ms off; (1)+(2) together are ~170, so (3)+(4) or the FTS also have to move. Not checked: how much of app.Open is SQLite open vs config; whether query embedding is cached by Ollama. Also: the embed step called Jørgen's local Ollama (about 40 short prompts, query embeddings only; nothing written).
check 1: split by step in the note above, both layouts, medians of 9 runs (scripts /tmp/panda-bkeg94-med.sh)
handover: panda state: check 1 ticked, message sent to crab asking which candidate first. Worktree /Users/jhf/Projects/hug/.hug/wt/panda-bkeg94 (branch bkeg94, origin/main 7498e8918) holds only UNCOMMITTED temp timers (muninn/internal/search/tp.go + TP calls); git checkout them away before real work. Scripts: /tmp/panda-bkeg94-med.sh HOME N (median per step), binary /tmp/panda-bkeg94-hug (with timers). Fixtures /tmp/panda-5dvty2/home (json) and home-files (migrated). Next: crab's answer, then red test that pins recall result order (check 3), then the change, then 40 interleaved runs (perl /tmp/panda-5dvty2/ab.pl 40 hook with a clean main binary vs new).
## History
- 2026-12-25T06:14 todo -> doing/active (take)
