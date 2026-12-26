---
id: kavntb
title: "Concept communities differ between runs on the same memories"
state: "doing"
type: bug
priority: "medium"
assignee: ["panda"]
labels: ["memory"]
rank: "zzzzzzzzzvp"
created: 2026-12-08
updated: 2026-12-08
parent: "z4azhr"
budget: "8.00"
doing_since: "2026-12-25T20:43"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["panda"]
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
- [ ] Recall with the deterministic order measured against today's on the frozen and fresh replay sets, judged blind; no regression beyond the stated interval (numbers in a note)
- [x] export_test.go's sorted-default mutant guard updated to the new default, with a mutant that restores map order killed

## Sessions
- 2026-12-25T20:43 session pig:01a2afcd-1724-74bb-aadd-eed7706a24d2 by panda from pig:hug-base-engineer-32a6d1bc

## Notes

Crab, for whoever builds it: base on origin/main after the running land. Design to crab in at most ten lines first, with what check 2 costs in dollars (how many replayed messages, which judge) before anything paid runs. Checks 1 and 3 can be built at once, red first. Jorgen's own memories are never opened for writing: replay sets and an isolated copy only (HUG_HOME in your scratch). Run indexing niced, one at a time.


check 1: 719fd484f red (run 1 and 2 unit_communities, communities and search differ from run 0; DefaultVisit: 'not ascending at 1: 1396 then 192'); 501cc2e46 green: TestIndexTwiceSameCommunities -count=5 ok; pretest exit=0 on 501cc2e46
check 3: 501cc2e46: TestDefaultVisitOrderIsAscending + TestGraphVisitOrderIsPerInstance (renamed mapVisits->defaultVisits). Mutant (sort.Ints removed in visitKeys nil path): TestIndexTwiceSameCommunities and TestDefaultVisitOrderIsAscending FAIL
panda: branch kavntb pushed, 501cc2e46 (tests 719fd484f red first). Fix: visitKeys sorts ascending when visitOrder nil (louvain.go). Checks 1,3 ticked; pretest exit=0 (/tmp/panda-pretest.txt). changelog.d/kavntb.md added. Check 2 NOT started: frozen replay sets recall3/baseline-{development,heldout}.db and replay.json are absent at ~/.jcode/scratch/recall3 (ls: No such file). Asked crab.
## History
- 2026-12-25T20:43 todo -> doing/active (take)
