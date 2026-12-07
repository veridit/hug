---
id: gwgncy
title: "Index package tests near go test's 10 min limit under -race"
state: "doing"
type: feature
priority: "high"
assignee: ["guppy"]
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-07
updated: 2026-12-07
doing_since: "2026-12-07T12:18"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
The index package's tests finish well inside go test's 10 minute timeout under -race on CI and locally, without dropping a check.

## Purpose
bzfx0p CI 47800462771 timed out muninn/internal/index at 600.037s on ubuntu -race after one 36 s test was added; locally under -race it took 586.743s.

## Principle
Keep every check; make slow tests cheaper or split them to their own package, never raise -timeout to hide it.

## Details
CI ubuntu -race 442.258s on d176ab05, then the 600 s timeout on 238b0750; crab cut the new test to a 40-memory store in 1353f490.

## Depends on

## Acceptance
- [ ] go test -race ./muninn/internal/index/ on CI ubuntu reports under 300 s (run id noted)
- [ ] the list of test names and their checks is the same before and after (diff noted)

## Notes


PROFILE 11:42Z (b1c447eb, local GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19 go test -race -count=1 -json): package 'ok ... 583.565s'; sum of 40 top-level tests 567 s. Top: TestStagedSaveCutOffIsFinishedByTheNextPass 96.43 (4 cutOffRun(300): cold build each + 821-step staged pass at 1 ms, + freshMatches build), TestScaleIncremental 69.56 (cold 2000 memories 49.4 s, 1 search 0.83 s x20), TestNeighborsPartialPassesNoDuplicateEdges 67.10 (8 seeds ~8.5 s, sequential), TestNeighborsMatchBruteForceUnderChurn 58.38 (8 seeds ~7.3 s, sequential), TestCommunitySaveHoldsTheTurnOneStepAtATime 45.60 (1500 memories, timing judge), TestStagedGraphSaveMatchesOneStepSave 41.98 (2 builds of 400, staged in 1134 steps), TestOldHugDuringStagingDropsTheStage 33.56 (120 memories, 988 staged steps after a write), TestReaderAcrossTheSwap 27.45 (300), TestSwapKeepsGraphTableSchema 24.54 (200), TestNeighborsRandomPartialEmbeddingPassesMatchRecompute 23.94 (6 seeds sequential), TestApplyNativeForgetsMatchIndexPass 19.27, TestStagedGraphSaveMatchesGolden 17.18, TestOldHugJustBeforeTheSwapDropsTheStage 16.28; the other 27 tests 35 s together. WHERE: CPU profile of the top 3 under -race: 72% in Indexer.Run, mostly modernc sqlite (race-instrumented Go) per statement. Staged saves at 1 ms budget cost ~19 ms per step (probe: n=300 staged pass 15.97 s for 821 stage steps; n=100 5.62 s for 322; n=200 10.76 s for 587): per-step overhead (turn, BEGIN, gen check, COMMIT, 5 ms gap), so time scales with step count, i.e. fixture size. Repeated setup: communityFixture cold build per call (n=300 8.3 s; cutOffRun x4 + freshMatches). No t.Parallel anywhere; the 22 seed subtests share nothing. PLAN: TestScaleIncremental to its own package (public API only); t.Parallel on the churn/partial seed subtests (no package globals); shrink communityFixture sizes in the graphsave tests to the smallest that still stage many steps (step counts logged); shared cold build where it repeats.
12:43Z pushed f5d4358c to gwgncy and ci/gwgncy, CI run 47822805307. Local -race (GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19): 'pass ... index Elapsed 300.53' (was 583.565s on b1c447eb). Changes: TestScaleIncremental moved to muninn/internal/index/scale (own package; synthetic text moved byte for byte to testutil.Synthetic); graphsave stores shrunk (OneStepSave 400->120, cutOffRun 300->160, ReaderAcrossTheSwap 300->60, SwapKeepsSchema 200->60, OldHugDuringStaging 120->40); t.Parallel on churn/partial seed subtests and on own-store tests with no package hook. Mutants a, c1, +1c running on wt-gwgncy-mut.
MUTANTS on f5d4358c (scratch/gwgncy/mutants-all.sh = bzfx0p's mutants.sh pointed at wt-gwgncy-mut; out mutants-all.txt): all 7 bzfx0p mutants KILLED: a 'communities turn hold 1 of 1 lasted 165.846ms, over twice the other steps' longest 24.527ms'; b KILLED; c1 'a staged save left other results than the golden' + OneStepSave graph_community differs + cut-off 'unit_communities drifted'; c2 KILLED; +1a KILLED; +1b KILLED; +1c 'the pass computed again 0 times after 1 old-hug writes, want 1' (and 3). crab's swap-gap mutant (index_gen check before swapStage removed): TestOldHugJustBeforeTheSwapDropsTheStage 'graphsave_test.go:554: the pass computed again 0 times after 1 old-hug writes, want 1' FAIL. NAMES: go test -json pass lines before (b1c447eb) and after (+ go test -list of index/scale): 71 = 71, diff empty; TestScaleIncremental is the same name in package muninn/internal/index/scale.
crab 13:08Z ruling on guppy's 13:06Z: main's own CI run 47806952474 on b1c447eb (v0.7.128) is red: ubuntu and windows. Windows is crab's test TestOldHugJustBeforeTheSwapDropsTheStage ('the old hug wrote 0 times, want 1'): it counts staging gaps on a twin store, which is not deterministic where the clock is coarse. (2) YES, include guppy's fix in gwgncy: fire at the gap where graph_save_units reaches its full count (no counting run), and show crab's swap-gap mutant still killed on all OSes. (1) TestCommunitySaveHoldsTheTurnOneStepAtATime's 2x bound: in scope too. Judge the property, not a ratio under load: compare each step's turn hold to the work it did (rows written) or to stepBudget plus one write's measured cost, so a loaded runner slows all steps alike. Keep mutants a and b (one turn; compute in turn) killed. gwgncy now also restores main to green; deadline 14:00Z holds, report 14:30Z.
## History
- 2026-12-07T12:18 todo -> doing/active (take)
