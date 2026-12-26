# Recall4: BM25 keyword scoring (2026-11-14)

**Shipped:** `bm25_scale: 2.0` (config). Keyword matches are scored with SQLite
FTS5 BM25 (title weight 2) instead of flat points per word. `bm25_scale: 0`
restores the old scoring.

## Real memories (the shipping test)

277 frozen real messages from recall3 (200 development, 77 held-out; 124 short
typed, 153 long or machine-written), replayed through the production recall
engine against each split's frozen memory snapshot. Every injected memory was
judged blind with recall3's unchanged rubric (DeepSeek Flash, no tools,
credentials redacted). Deltas are per message against flat points, with 95%
paired session-cluster bootstrap intervals (2000 replicates).

| messages | relevant per message | irrelevant per message |
|---|---|---|
| long, all 153 | 0.52 -> 0.92, +0.39 [+0.25, +0.55] | 1.08 -> 1.02, -0.07 [-0.22, +0.10] |
| long, held-out 50 | 0.48 -> 0.74, +0.26 [+0.03, +0.48] | 1.54 -> 1.62, +0.08 [-0.19, +0.42] |
| short, all 124 | 0.49 -> 0.50, +0.01 [-0.04, +0.06] | 0.23 -> 0.21, -0.02 [-0.06, +0.02] |

Scale sweep (long, all): 0.25 +0.13, 0.5 +0.19, 1 +0.27, 1.5 +0.36, **2 +0.39**,
3 +0.41, 4 +0.41; short messages fall below baseline from 3 (-0.02, 4: -0.04).
Not shipped: keeping only the 12 rarest query words (+0.14, worse than all
words); dropping the all-words bonus (no change); lowering the relative floor to
0.50 (+0.10 short, but +0.17 irrelevant per long message); removing all gates
(+0.74 relevant but +1.49 irrelevant per short message).

The gain comes from rare names in long messages: ticket ids, branch and lane
names, extension names. Flat points count those the same as "test" or "review".

Latency, 277 messages: p50 356 -> 322 ms, p95 3381 -> 3308 ms.

## LongMemEval_S (context, not the shipping test)

`scripts/recall4.py`: plain FTS5 arms per question, round level, all evidence
rounds in the top 5. Held-out 379 questions: weighting the user's words 5x
+0.084 [+0.053, +0.119]; best-passage mix +0.045 [+0.016, +0.077]; stemming,
coverage-diversity and recency below +0.02 and not significant; spreading across
sessions -0.053. User weighting needs captured `source` on memories, which the
frozen snapshot lacks (0 of 11,885 memories), so it is not testable on real
memories yet.

## Reproduce

```sh
go build -o $JCODE_SCRATCH_DIR/recall4/recall4 ./muninn/cmd/recall4
python3 muninn/scripts/run_real.py baseline default   # needs recall3's frozen snapshots
python3 muninn/scripts/judge_real.py                  # blind judge + report.md
```

Where the files live. `recall4` writes to the database it is given (it
clears `injections` and may backfill anchors), so it refuses any `-db`
outside `$JCODE_SCRATCH_DIR/recall4`: `panic: database must be under
$JCODE_SCRATCH_DIR/recall4`. `run_real.py` reads the frozen snapshots
read-only from `$JCODE_SCRATCH_DIR/recall3/baseline-{development,heldout}.db`
and `recall3/replay.json`, copies each to
`$JCODE_SCRATCH_DIR/recall4/real/db-<variant>-<split>.db` for one run and
deletes the copy after. Query vectors are cached in `recall4/real/qvec`.

A copy of the live store under `HUG_HOME` (for a dry run of dream, tidy or
index) is not clean on its own. `muninn.db` records each source by absolute
path, so the copied index still points at the live
`~/Library/Application Support/muninn/memories.json` (macOS) and at the live
jcode memory files. The first `hug mem index` with `HUG_HOME` set adds the
copy's own `HUG_HOME/data/memories.json` as a second native source and keeps
the live one, because that file still exists. Every native memory is then
counted twice under one short id (2026-11-19: 14,293 rows in each, 14,293
shared ids). Drop the live native source in the copy before indexing it:

```sh
H=$JCODE_SCRATCH_DIR/home && mkdir -p $H/data $H/config
D="$HOME/Library/Application Support/muninn"
sqlite3 "file:$D/muninn.db?mode=ro" ".backup $H/data/muninn.db"
cp "$D/memories.json" $H/data/
sqlite3 $H/data/muninn.db "PRAGMA foreign_keys=ON; DELETE FROM sources WHERE kind='native' AND path='$D/memories.json'"
HUG_HOME=$H hug mem index   # native rows now come from $H/data/memories.json alone
```

The jcode sources stay: the copy reads the same jcode memory files, read
only, as the live store does.

## Best-passage scoring on real memories (c3hszg, 2026-11-18): not shipped

Best-passage scoring (branch `c3hszg`, d84ae1aa: option `passage_mix`, recall4
variant `passageNN`; not merged) scores a long memory's keyword match as
(1-mix) x whole + mix x best ~600-byte passage, both with FTS5 bm25().
Measured against shipped recall (`bm25_scale` 2.0; today's default
reproduces the 14 Nov run on 200/200 development messages), same binary,
blind judge (4 paid calls; every other pair was already judged).

| split / stratum | n | mix 0.35 rel [CI] | irr [CI] | mix 0.65 rel [CI] | irr [CI] |
|---|---:|---:|---:|---:|---:|
| development / long | 103 | +0.00 [-0.03, +0.03] | +0.02 [+0.00, +0.07] | -0.01 [-0.06, +0.03] | +0.01 [-0.04, +0.07] |
| held-out / long | 50 | -0.02 [-0.08, +0.00] | +0.02 [-0.05, +0.13] | +0.00 [-0.06, +0.06] | -0.02 [-0.15, +0.13] |
| fresh / long | 64 | +0.00 [+0.00, +0.00] | +0.05 [-0.03, +0.13] | +0.00 [+0.00, +0.00] | +0.08 [-0.02, +0.18] |
| short (all splits) | 124 + 83 | +0.00 | +0.00 | +0.00 | +0.00 |

It changes few injections (development 4 and 6 of 200 messages, held-out 8
and 16 of 77, fresh 31 and 43 of 147) and none for the better: real
memories are short (median 168 bytes; 3,663 of 20,185 active memories in the
development snapshot are over 600, and 48 of 253 injected on development are
longer). A likely reason, not tested: the long memories that match are found
by rare ids that whole-memory BM25 already ranks. The code stays on the
branch only: no option without a measured gain.

## Concept communities, deterministic (kavntb, 2026-12-26)

`visitKeys` (muninn/internal/index/louvain.go) visited Go map order, so every
`hug mem index` of the same memories gave another community partition. It now
visits ascending id. Replay sets: `~/.jcode/scratch/recall-sets` (README there:
how made, SHA-256; nothing of them is in git; the frozen recall3 sets are gone).

248 real messages (160 human, 28 long, 60 templated; 79 sessions; after
2026-11-14; development 178 / held-out 70, split before any run), replayed with
`-asof` against one scratch copy of the live store, indexed from scratch seven
times: T1..T5 today's order (8f440bedb), S1, S2 sorted (501cc2e46).

- Today's order: five different `unit_communities` (five different sha256);
  sorted: S1 and S2 byte-equal.
- Injections: messages whose injected set differs, T vs T 1-3 of 248, sorted vs
  T 1-3 of 248 (T1-T2 1, T1-T3 2, T1-T4 2, T1-T5 2, T2-T3 1, T2-T4 1, T2-T5 2,
  T3-T4 2, T3-T5 3, T4-T5 1; S vs T1 3, T2 2, T3 1, T4 1, T5 2). 373 of 375
  distinct (message, memory) pairs are injected in every arm; two differ, both
  judged blind (DeepSeek Flash, recall3's rubric): 200124/9ws0vx irrelevant
  (T4, T5, S1, S2), 200198/6kaj3g relevant (T1 only).
- Per arm against the shared 373: rel +1 (T1) or 0 (T2-T5, S); irr +1 (T4, T5,
  S) or 0 (T1-T3). Sorted is inside today's own chance spread on both
  (bar written before the first run: rel/msg(S) >= min(T), irr/msg(S) <= max(T)).
  The set is too small to see a difference smaller than one injection in 248
  messages; no regression beyond that.
- Rows: `unit_communities` had 210327 rows sorted, 212646 to 236420 over five
  of today's builds (crab's reading of the five; I measured 231562, 230313 and
  a repeat build of 218438 myself), so sorted is 1.1 percent below the lowest
  of five. A second build with the sorted order gave 210327 again; the number of
  communities is 47130 sorted, 47445 today's, 78449 concepts in both (the
  live-copy replay above has one native source, so jcode file order does not
  touch it; the same crab review found `IndexJcode` walking a map of files,
  fixed in the same branch: `JcodeFiles` returns a path-sorted list).
