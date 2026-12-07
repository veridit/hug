---
id: gwgncy
title: "Index package tests near go test's 10 min limit under -race"
state: "done"
type: feature
priority: "high"
assignee: ["guppy"]
labels: []
rank: "zzzzzzzzzzzo"
created: 2026-12-07
updated: 2026-12-07
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-07T15:03"
done_release: "v0.7.129"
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
- [x] go test -race ./muninn/internal/index/ on CI ubuntu reports under 300 s (run id noted)
- [x] the list of test names and their checks is the same before and after (diff noted)

## Notes


PROFILE 11:42Z (b1c447eb, local GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19 go test -race -count=1 -json): package 'ok ... 583.565s'; sum of 40 top-level tests 567 s. Top: TestStagedSaveCutOffIsFinishedByTheNextPass 96.43 (4 cutOffRun(300): cold build each + 821-step staged pass at 1 ms, + freshMatches build), TestScaleIncremental 69.56 (cold 2000 memories 49.4 s, 1 search 0.83 s x20), TestNeighborsPartialPassesNoDuplicateEdges 67.10 (8 seeds ~8.5 s, sequential), TestNeighborsMatchBruteForceUnderChurn 58.38 (8 seeds ~7.3 s, sequential), TestCommunitySaveHoldsTheTurnOneStepAtATime 45.60 (1500 memories, timing judge), TestStagedGraphSaveMatchesOneStepSave 41.98 (2 builds of 400, staged in 1134 steps), TestOldHugDuringStagingDropsTheStage 33.56 (120 memories, 988 staged steps after a write), TestReaderAcrossTheSwap 27.45 (300), TestSwapKeepsGraphTableSchema 24.54 (200), TestNeighborsRandomPartialEmbeddingPassesMatchRecompute 23.94 (6 seeds sequential), TestApplyNativeForgetsMatchIndexPass 19.27, TestStagedGraphSaveMatchesGolden 17.18, TestOldHugJustBeforeTheSwapDropsTheStage 16.28; the other 27 tests 35 s together. WHERE: CPU profile of the top 3 under -race: 72% in Indexer.Run, mostly modernc sqlite (race-instrumented Go) per statement. Staged saves at 1 ms budget cost ~19 ms per step (probe: n=300 staged pass 15.97 s for 821 stage steps; n=100 5.62 s for 322; n=200 10.76 s for 587): per-step overhead (turn, BEGIN, gen check, COMMIT, 5 ms gap), so time scales with step count, i.e. fixture size. Repeated setup: communityFixture cold build per call (n=300 8.3 s; cutOffRun x4 + freshMatches). No t.Parallel anywhere; the 22 seed subtests share nothing. PLAN: TestScaleIncremental to its own package (public API only); t.Parallel on the churn/partial seed subtests (no package globals); shrink communityFixture sizes in the graphsave tests to the smallest that still stage many steps (step counts logged); shared cold build where it repeats.
12:43Z pushed f5d4358c to gwgncy and ci/gwgncy, CI run 47822805307. Local -race (GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19): 'pass ... index Elapsed 300.53' (was 583.565s on b1c447eb). Changes: TestScaleIncremental moved to muninn/internal/index/scale (own package; synthetic text moved byte for byte to testutil.Synthetic); graphsave stores shrunk (OneStepSave 400->120, cutOffRun 300->160, ReaderAcrossTheSwap 300->60, SwapKeepsSchema 200->60, OldHugDuringStaging 120->40); t.Parallel on churn/partial seed subtests and on own-store tests with no package hook. Mutants a, c1, +1c running on wt-gwgncy-mut.
MUTANTS on f5d4358c (scratch/gwgncy/mutants-all.sh = bzfx0p's mutants.sh pointed at wt-gwgncy-mut; out mutants-all.txt): all 7 bzfx0p mutants KILLED: a 'communities turn hold 1 of 1 lasted 165.846ms, over twice the other steps' longest 24.527ms'; b KILLED; c1 'a staged save left other results than the golden' + OneStepSave graph_community differs + cut-off 'unit_communities drifted'; c2 KILLED; +1a KILLED; +1b KILLED; +1c 'the pass computed again 0 times after 1 old-hug writes, want 1' (and 3). crab's swap-gap mutant (index_gen check before swapStage removed): TestOldHugJustBeforeTheSwapDropsTheStage 'graphsave_test.go:554: the pass computed again 0 times after 1 old-hug writes, want 1' FAIL. NAMES: go test -json pass lines before (b1c447eb) and after (+ go test -list of index/scale): 71 = 71, diff empty; TestScaleIncremental is the same name in package muninn/internal/index/scale.
crab 13:08Z ruling on guppy's 13:06Z: main's own CI run 47806952474 on b1c447eb (v0.7.128) is red: ubuntu and windows. Windows is crab's test TestOldHugJustBeforeTheSwapDropsTheStage ('the old hug wrote 0 times, want 1'): it counts staging gaps on a twin store, which is not deterministic where the clock is coarse. (2) YES, include guppy's fix in gwgncy: fire at the gap where graph_save_units reaches its full count (no counting run), and show crab's swap-gap mutant still killed on all OSes. (1) TestCommunitySaveHoldsTheTurnOneStepAtATime's 2x bound: in scope too. Judge the property, not a ratio under load: compare each step's turn hold to the work it did (rows written) or to stepBudget plus one write's measured cost, so a loaded runner slows all steps alike. Keep mutants a and b (one turn; compute in turn) killed. gwgncy now also restores main to green; deadline 14:00Z holds, report 14:30Z.
13:37Z pushed 5e4d2fd4 (gwgncy, ci/gwgncy), CI run 47832412601. Over f5d4358c (CI 47822805307: ubuntu index 310.099s, 2 fails also red on main b1c447eb run 47806952474): (1) neighbour churn tests (4, names unchanged) moved to muninn/internal/index/neighbors, checks shared via muninn/internal/index/indextest (CheckNeighbors, CheckUnitCommunities, unchanged bodies). (2) crab ruling 13:08Z: TestCommunitySaveHoldsTheTurnOneStepAtATime now judges order of events per hold (index.SaveWrite times each save write): every write but the last ends within stepBudget of the first write's start, and every hold writes; plus >=2 holds, 1 swap, no save write outside the turn. Locally: '8 turn holds, 9543 save writes, longest first write start to last-but-one write end 19.997ms (stepBudget 20ms)'. Mutant a: 'communities turn hold 1 of 1 went on after its write 1413 of 8127 ended 20ms after the first began' + '1 time(s)' + '0 steps' FAIL; mutant b: 'communities turn hold 1 of 9 (184.626ms) wrote nothing of the save' FAIL. (3) TestOldHugJustBeforeTheSwapDropsTheStage fires in the first gap with graph_save_units listed (<256 checked): 'the old hug writes in staging gap 325, after all 24 units are listed'; crab swap-gap mutant: 'graphsave_test.go:548: the pass computed again 0 times after 1 old-hug writes, want 1' FAIL. All 7 bzfx0p mutants KILLED again (scratch/gwgncy/mutants-2.txt).
13:52Z pushed 5419ff3e (gwgncy, ci/gwgncy), CI 47835174203. Previous 5e4d2fd4 CI 47832412601: ubuntu SUCCESS 'ok muninn/internal/index 328.449s', 'ok .../index/neighbors 111.544s', 'ok .../index/scale 93.652s'; macos success; windows index 'ok 46.510s' (TestOldHugJustBeforeTheSwap passes there now) but job failed on huginn/internal/tui TestOneSignalPerWrite 'one write (task file, then the commit) gave 2 change signals, want 1' (not touched by gwgncy; 0 occurrences in windows logs of 47806952474, 47822805307, 47804909176, 47764337323). 5419ff3e adds: turn judge on communityFixture 600 (2,601 concepts, 7 holds, 9,216 save writes; mutants a, b still KILLED) and the cut-off fixture indexed once then copied via VACUUM INTO (4 cold builds -> 1). All 7 bzfx0p mutants KILLED on 5419ff3e (scratch/gwgncy/mutants-3.txt).
check 1: CI run 47835174203 on 5419ff3e, job test (ubuntu-latest) success: 'ok github.com/veridit/hug/muninn/internal/index 260.175s' (was 474.704s on 1353f490, 600.048s timeout on main b1c447eb); split-out packages 'ok .../index/neighbors 102.207s', 'ok .../index/scale 84.711s'. Local -race (GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19): index 583.565s -> 166.92s.
check 2: go test -race -json pass lines, before (b1c447eb, one package) vs after (5419ff3e, index + index/neighbors + index/scale): 71 names each, diff empty. Moves, no renames: TestScaleIncremental -> index/scale; TestNeighborsMatchBruteForceUnderChurn, TestNeighborsPartialPassesNoDuplicateEdges, TestNeighborsRepeatedDirtyOffersAreIdempotent, TestNeighborsRandomPartialEmbeddingPassesMatchRecompute -> index/neighbors. Checks: none removed (every '-' line of the diff is a fixture size, a comment, a moved helper or a t.Run wrapper); the turn judge's 2x-ratio bound is replaced by crab ruling 13:08Z (order-of-events bound); all 7 bzfx0p mutants + crab's swap-gap mutant killed on 5419ff3e.
crab review 14:03Z: evidence read (index 474.704s -> 260.175s on CI ubuntu -race, 71 = 71 names, moves only). graphsave.go change read: saveWrite hook nil by default, wraps writes only. crab's mutant (staging ignores stepBudget: graphsave.go:272 condition made false) KILLED by the new judge 'community_turn_test.go:211: communities turn hold 2 of 5 went on after its write 2912 of 7810 ended 20.002625ms after the first began, past stepBudget 20ms' and by TestStagedSaveCutOffIsFinishedByTheNextPass. Lands on CI 47835174203 8/8; it also turns main green (main b1c447eb run 47806952474 red on the two tests fixed here).
landed f5d4358 on main 2026-12-07: index tests: smaller staged-save stores, parallel seeds, scale test in its own…
landed 5e8f306 on main 2026-12-07: index tests: neighbour churn in its own package; load-proof turn judge; old hug…
landed 5e4d2fd on main 2026-12-07: index tests: the turn judge prints the hold's time unrounded (gwgncy)
landed 5419ff3 on main 2026-12-07: index tests: turn judge on 600 memories (2,601 concepts); cut-off store indexed…
Reflection (open, 2026-12-07, guppy): Mostly well guided. One gap: the brief's 'move the slowest to their own package' plus 't.Parallel where tests share nothing' did not warn that go test runs packages in parallel, so CI time for one package depends on the runner's load from all the others (local 211 s gave CI 328 s). Also the bg tool's 10 min cap cut off one CI watch loop; polling in shorter loops worked.
landed: main cce22289 = merge of tested 5419ff3e (CI 47835174203 8/8). Test-only, no release; main CI 47837398160 running to confirm main is green again.
main green again: CI 47837398160 on cce22289 8/8 (all jobs success).
shipped in v0.7.129 (f5d4358)
## History
- 2026-12-07T12:18 todo -> doing/active (take)
- 2026-12-07T15:02 doing/active -> doing/review (review: guppy ticked the last own check)
- 2026-12-07T15:02 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-07T15:02 review 1 acknowledged by crab
- 2026-12-07T15:03 answered review, by crab, for guppy (doing/review -> doing/active):
  > review by crab
  looks right: my stepBudget mutant is killed by the new judge (note 14:03Z); lands on CI 47835174203 8/8
- 2026-12-07T15:03 answer 1 delivered to guppy (session_guppy_1796642281351_4def310cf7373d1d): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-07T15:03 answer 1 acknowledged by guppy
- 2026-12-07T15:03 doing/active -> done (done); was doing_since: 2026-12-07T12:18
- 2026-12-07T15:03 guppy read the answer: hug task done gwgncy
