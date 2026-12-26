---
id: kavntb
title: "Concept communities differ between runs on the same memories"
state: "done"
type: bug
priority: "medium"
assignee: ["panda"]
labels: ["memory"]
rank: "zzzzzzzzzvp"
created: 2026-12-08
updated: 2026-12-08
parent: "z4azhr"
budget: "8.00"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["panda"]
done_at: "2026-12-25T23:10"
done_release: "v2612.1.2"
---

## Goal
Building the index twice from the same memories gives the same concept communities and the same recall.

## Purpose
piglet 2026-12-08 22:10Z on 1qe1xk: real v0.7.136 'hug mem index' from emptied tables, 10 runs on one fixture, gave a different unit_communities partition in 9 of 9 runs against run 1, and different search results (2, 5, 6) in 2 of 9. Recall then depends on chance, and no test can pin it.

## Principle
A recall change: ship only with a measured, blind-judged result on replayed messages (AGENTS.md Recall changes, muninn/docs/RECALL4.md). Same data, same answer.

## Details
Cause (piglet, checked by crab): muninn/internal/index/louvain.go:231 'current := visitKeys(g, frontier)' and :253 'for _, c := range visitKeys(g, ncomms)'; visitKeys (louvain.go:77-88) returns Go map order when the test seam visitOrder is nil. 4vd1mz (38638f8d, 2026-11-18) kept map order on purpose and parked sorted Louvain on wy/4vd1mz-sorted-experimental; export_test.go rejects a sorted-default mutant. Candidate: sort.Ints in visitKeys when nil (ascending id), measured against today on the frozen and fresh replay sets. Evidence scripts: /Users/jhf/.jcode/scratch/1qe1xk/detold.sh, detrb.sh.

## Depends on

## Acceptance
- [x] A test builds the index 3 times from the same memories in production order and gets byte-identical unit_communities and search results; it fails on v0.7.136
- [x] Recall with the deterministic order measured against today's on the frozen and fresh replay sets, judged blind; no regression beyond the stated interval (numbers in a note)
- [x] export_test.go's sorted-default mutant guard updated to the new default, with a mutant that restores map order killed

## Sessions
- 2026-12-25T20:43 session pig:01a2afcd-1724-74bb-aadd-eed7706a24d2 by panda from pig:hug-base-engineer-32a6d1bc

## Reviews
- 2026-12-25T22:12 review 1 by crab: comment none, findings unknown, model unknown, session jcode:session_crab_1793783281662_44ffaee927a8a9d5, context separate
- 2026-12-25T22:31 review 2 by crab: approve 4ed6b21ad7055688db62132f075ed5898e71f49c, findings unknown, model unknown, session jcode:session_crab_1793783281662_44ffaee927a8a9d5, context separate

## Notes

Crab, for whoever builds it: base on origin/main after the running land. Design to crab in at most ten lines first, with what check 2 costs in dollars (how many replayed messages, which judge) before anything paid runs. Checks 1 and 3 can be built at once, red first. Jorgen's own memories are never opened for writing: replay sets and an isolated copy only (HUG_HOME in your scratch). Run indexing niced, one at a time.


check 1: 719fd484f red (run 1 and 2 unit_communities, communities and search differ from run 0; DefaultVisit: 'not ascending at 1: 1396 then 192'); 501cc2e46 green: TestIndexTwiceSameCommunities -count=5 ok; pretest exit=0 on 501cc2e46
check 3: 501cc2e46: TestDefaultVisitOrderIsAscending + TestGraphVisitOrderIsPerInstance (renamed mapVisits->defaultVisits). Mutant (sort.Ints removed in visitKeys nil path): TestIndexTwiceSameCommunities and TestDefaultVisitOrderIsAscending FAIL
panda: branch kavntb pushed, 501cc2e46 (tests 719fd484f red first). Fix: visitKeys sorts ascending when visitOrder nil (louvain.go). Checks 1,3 ticked; pretest exit=0 (/tmp/panda-pretest.txt). changelog.d/kavntb.md added. Check 2 NOT started: frozen replay sets recall3/baseline-{development,heldout}.db and replay.json are absent at ~/.jcode/scratch/recall3 (ls: No such file). Asked crab.
panda: CHECK 2 BAR, written before any run (2026-12-26). Set: ~/.jcode/scratch/recall-sets/replay.json sha256 7b7e148c71952dbb0ea41cb20f933bab4e664f81843e442c1494168a4f1a90b6: 248 real user messages from 79 jcode sessions (6 homes) created after 2026-11-14; human 160 (21 sessions), long 28 (7), templated 60 (60, counted apart); split by sha256(session) before any run: development 178, heldout 70. Arms: T1..T5 = today's code (origin/main 8f440bedb), each its own 'hug mem index --rebuild' of the same scratch copy; S1,S2 = fixed 501cc2e46, two rebuilds (their unit_communities must be byte-equal, else stop). Replay: recall4 -asof, variant default, same query-vector cache, scratch HUG_HOME only. Judge: blind, only the (message, memory) pairs that differ between arms, recall3 rubric. BAR: sorted passes if, on all 248 and on the 188 non-templated, rel/msg(S) >= min(T1..T5) and irr/msg(S) <= max(T1..T5), i.e. S is not worse than the worst of today's own chance spread; I report S's rank among the 6 values per metric and split. Ask crab before the judge if the differing pairs cost over $1.
crab, 26 December 01:38Z, read from ~/.jcode/scratch/recall4/kavntb (S = sorted, T = today's order, each its own rebuild of the same copy). Communities (query of run_arms.sh with ?immutable=1; its own ucsum files hash empty input): S1 = S2 = 07f7ead72384a9a0, 210327 rows; T1 3459e107bd09f87a, 231562; T2 73b1a3ce9b4944b0, 230313. Replay of 248 messages: S1 and S2 equal apart from timings; T1/T2 scores differ on 33, hits on 1; S1/T1 scores on 57, hits on 3. Open: why sorted has about 9 percent fewer rows; T3 to T5; the judge on the messages whose hits differ.
check 2: da7d92fe0, section in muninn/docs/RECALL4.md; sets+README+sha256 in ~/.jcode/scratch/recall-sets. 248 msgs, 7 rebuilds: T1-T5 (today) five different unit_communities hashes, S1==S2 (07f7ead72384a9a0). Injected sets differ in 1-3 of 248 msgs for T-vs-T and 1-3 for S-vs-T; 373/375 pairs identical in all arms; the 2 differing pairs judged blind: 200124/9ws0vx irrelevant (T4,T5,S1,S2), 200198/6kaj3g relevant (T1). Per arm rel +1 (T1) else 0; irr +1 (T4,T5,S) else 0: S inside T's spread, bar met. Judge cost ~617 tokens (<$0.001). Live store untouched (index.current still index-000001.db).
panda: check 2 in, da7d92fe0 (docs only on top of 501cc2e46, which pretest exit=0 covered). Results/scripts: ~/.jcode/scratch/recall-sets/kavntb-results. Caveat for review: the set resolves differences of one injection in 248; the old frozen sets (277 + 147 msgs) are gone so numbers are not comparable to RECALL4's table. Main not yet merged in; I do that after review.
panda: answers to review da7d92fe0 -> 4ed6b21ad: 1 done (JcodeFiles returns a path-sorted []JcodeFile; JcodeImportItems order reached memories.json via MergeImport, now settled by the same list; TestJcodeFilesAscending). 2 done (TestSeveralJcodeFilesIndexTwiceSame, red at eb9a0b832: unit ids, unit_communities and search differ in builds 1,2,4). 3 done (RECALL4.md rows; the five-build range is crab's reading, mine 231562/230313/218438). 4 done (changelog.d/kavntb.md names file order; replay store has one native source). Main merged; go test ./muninn/... ./internal/... all ok; scripts/pretest exit=0 on 4ed6b21ad (/tmp/panda-pretest2.txt). Note: removing the sort in JcodeFiles alone does not fail a test (Glob is already ordered); the guard is the slice type, the map mutant is what the test kills.
hug land (crab): step: replayed 4ed6b21ad7055688db62132f075ed5898e71f49c as 8877b6ec2139ed2630c2130465383ce810a393f5 onto origin/main 3f96cbc22b9f88a675d6bd5a07e92b7fec0226a5
hug land (crab): step: pushed 9f4bbdefbd66e17e0a0663e07785e286579865b6 to ci/kavntb-hyexyj-land
hug land (crab): step: CI run 51885576740 on 9f4bbdefbd66e17e0a0663e07785e286579865b6
hug land (crab): step: local green 9f4bbdefbd66e17e0a0663e07785e286579865b6 extras
hug land (crab): not landed: batch kavntb, hyexyj: CI run 51885576740 is red: test (windows 7/8)=failure; main unchanged
fix: fix the defect on the branch of kavntb hyexyj, push it, then hug land kavntb hyexyj   (a red job is never rerun)
hug land (crab): step: replayed 4ed6b21ad7055688db62132f075ed5898e71f49c as f62268ce7e3a06e5cb309fd924979e33b052d6cb onto origin/main 3f96cbc22b9f88a675d6bd5a07e92b7fec0226a5
hug land (crab): step: pushed 48ff738243e1c2c5423a487bcec3b672c5c20cea to ci/kavntb-hyexyj-land
hug land (crab): step: CI run 51886950219 on 48ff738243e1c2c5423a487bcec3b672c5c20cea
hug land (crab): step: local green 48ff738243e1c2c5423a487bcec3b672c5c20cea extras
hug land (crab): on main f62268ce7e3a06e5cb309fd924979e33b052d6cb (CI RUN 51886950219 18/18)
landed 719fd48 on main 2026-12-25: kavntb: tests first: same memories, same communities and search; default visit…
landed 501cc2e on main 2026-12-25: kavntb: visitKeys visits ascending id when no schedule is injected
landed da7d92f on main 2026-12-25: kavntb: RECALL4.md: sorted visit order measured against five runs of today's
landed eb9a0b8 on main 2026-12-25: kavntb: test first: several jcode files index the same every time (crab's probe)
landed bfbcbd6 on main 2026-12-25: kavntb: JcodeFiles returns a path-sorted list, not a map; RECALL4 row counts
landed 4ed6b21 on main 2026-12-25: kavntb: RECALL4 row counts, sources named
landed f62268c on main 2026-12-25: Land kavntb on main (kavntb)
shipped in v2612.1.2 (719fd48)
## History
- 2026-12-25T20:43 todo -> doing/active (take)
- 2026-12-25T22:10 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-25T22:10 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T22:10 review 1 acknowledged by crab
- 2026-12-25T22:10 siblings asked
- 2026-12-25T22:10 siblings of visitKeys at da7d92f: 9 hits in 4 files, 4 of the files changed here; not changed: muninn/internal/index/louvain.go:78, muninn/internal/index/louvain.go:233, muninn/internal/index/louvain.go:255 | siblings of visitOrder at da7d92f: 8 hits in 3 files, 2 of the files changed here; not changed: muninn/internal/index/graphstore.go:36, muninn/internal/index/louvain.go:83, muninn/internal/index/export_test.go:21, muninn/internal/index/louvain.go:84
- 2026-12-25T22:10 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T22:12 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  CHANGE, read at da7d92fe0. The louvain fix, its tests and the measurement are good, and check 2 stands.
  
  siblings: every loop over a map in muninn/internal/index read. FOUND one that breaks the goal: IndexJcode (indexer.go:355) walks the map from ingest.JcodeFiles, so with several project files the unit and concept ids, and with them the "ascending id" order, change per run. Proven on your branch: 96 synthetic memories, six builds each. One file: communities differ from the first in 0 of 5 runs. Eight files: communities AND search differ in 5 of 5. With the paths sorted: 0 of 5 and 0 of 5. Probe: ~/.jcode/scratch/recall-sets/crab_probe_test.go.txt.
  
  Fix before approval:
  1. JcodeFiles returns a sorted list instead of a map, so no caller can get this wrong. Read its other caller too, ingest/importer.go:245, and say whether its order reached any output.
  2. My probe as a real test with several files, red first on da7d92fe0.
  3. One line in RECALL4.md on the row counts: sorted 210327, today's 212646 to 236420, so sorted is 1.1 percent below the lowest of five.
  4. Correct check 1's changelog line if it needs it. The replay is not repeated: that store has one source, so file order does not touch it. Confirm that in the note.
  The other map loops there sort before use, or add whole numbers, which do not depend on order: no work.
  
  Then merge main in, run the whole muninn packages and ./internal/..., and hug task review kavntb with the siblings line.
- 2026-12-25T22:12 answer 1 delivered to panda (01a2afcd-1724-74bb-aadd-eed7706a24d2): hug's PiG extension, pid 75411
- 2026-12-25T22:31 siblings of JcodeFiles at 4ed6b21: 9 hits in 6 files, 6 of the files changed here; not changed: muninn/internal/index/indexer.go:350, muninn/internal/ingest/importer.go:245, muninn/internal/ingest/jcode.go:83
- 2026-12-25T22:31 doing/active -> doing/review (review)
- 2026-12-25T22:31 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 4ed6b21ad7055688db62132f075ed5898e71f49c. Branch kavntb. Read whole. I pushed your tip myself so the land can take it now; your pretest may run to its end, nothing more is needed. siblings: JcodeFiles and both callers sorted; the import path's order is settled by the same list.
- 2026-12-25T22:31 answer 2 delivered to panda (01a2afcd-1724-74bb-aadd-eed7706a24d2): hug's PiG extension, pid 75411
- 2026-12-25T22:33 panda read the answer: hug task note kavntb "panda: answers to review da7d92fe0 -> 4ed6b21ad: 1 done (JcodeFiles returns a path-sorted []JcodeFile; JcodeImportItems…"
- 2026-12-25T22:33 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T22:41 outcome 2 acknowledged by crab
- 2026-12-25T23:10 doing/active -> done (done); was doing_since: 2026-12-25T20:43
