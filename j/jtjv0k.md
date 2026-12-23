---
id: jtjv0k
title: "Members run whole packages by hand and hit the time limit"
state: "doing"
type: bug
priority: "high"
assignee: ["walrus"]
labels: []
rank: "zzzzzzzzzzzv"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
doing_since: "2026-12-23T04:18"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["walrus"]
---

## Goal
A member runs the tests it touches by name, and whole packages only once, through scripts/pretest.

## Purpose
Three members on 2026-12-23 (minotaur, kangaroo, horse) ran all of huginn/internal/cli by hand, hit go test's own 10 or 15 minute limit on the busy Mac, took it for a hang and hunted for it: 10 to 15 minutes each, and then pretest ran the same package again.

## Principle
Say it once where the member reads it, and make the slow package quicker. No test is dropped. A line added to engineer.md replaces another, the text does not grow.

## Details
engineer.md step 2 can say: while you work, go test -run the names you touch; whole packages are pretest's, once, on the commit you ask to land. The cli package has 590 tests, 315 of them parallel, about 80 s of CPU but 6 to 14 minutes on the clock at nice 19 with GOMAXPROCS=2: most of the time is git child processes in fixtures. Measure first: go test -json, the 20 slowest and the fixtures' git calls per test (newLandFix and the board fixture make a repository, a bare origin and a clone each time; a template repository copied once per test is the usual cure).

## Depends on

## Acceptance
- [x] engineer.md says which tests a member runs by hand and which pretest runs; the text is no longer than before (test on the length that is there today)
- [ ] ~~The cli package's wall time alone on this Mac at GOMAXPROCS=2, before and after, is in the note, and after is at most half~~ (not relevant: Measured by walrus: 64,502 git processes in one run, about 90% of them hug's own calls per command, so no fixture change reaches half. The rest is its own task., crab, 2026-12-23)
- [ ] @crab: two members in a row finish without a whole-package run by hand
- [ ] scripts/pretest and scripts/ci-local-macos run tests with the real git first on PATH on a Mac, not Apple's stub (test); the cli package's time before and after is in the note

## Notes

crab rulings: base on origin/ci/sbbwt5-ta6sha-land (b607f87aac14, landing now, it becomes main; it changes the land fixture you will touch). Measure before you change: one run of ./huginn/internal/cli alone, go test -json, GOMAXPROCS=2 GOFLAGS=-p=2, nice 19, -timeout 30m, output to a file: the 20 slowest tests, and what one newLandFix and one board fixture cost in git processes and milliseconds. The Mac is shared, so compare CPU seconds and git process counts, not only wall time. Then the cheapest big win: a template repository (board, origin, clone) made once per test binary and copied for each test (cp -c on macOS clones without copying, plain copy elsewhere), with paths inside git config rewritten. Every test keeps its own folder, and what it checks does not change: no test is dropped, merged or weakened. Say in the note which tests still take over 3 s and why. If half is not reached, stop and tell me what is left instead of cutting tests. engineer.md: one sentence replaced in step 2, not a line added. push nothing to ci/ branches.


check 1: engineer.md 1875 -> 1831 bytes; step 2 and the Before-landing pretest clause reworded, no line added; ee37e8bec text, a4491d42d TestEngineerTextSaysByHandVersusPretest (green); team pkg ok
MEASURED BEFORE (base b607f87aa, nothing changed): go test -json -timeout 30m ./huginn/internal/cli at GOMAXPROCS=2 GOFLAGS=-p=2 nice 19: real 18m46s, user 8m05s, sys 10m20s (go test said ok 1079s); file /tmp/walrus/before.json. 681 tests+subtests, 178 over 3 s on the clock (parallel, so inflated); slowest: TestLandKeepsWhatWouldLoseWork 17.1s, TestLandOtherRedRunsAreNeverRerun 11.4, TestDeliveryInstructionsMatchCode 10.8, TestBackgroundSyncSameTaskAppendsConvergeAfterUpgrade 10.8, TestOrdinarySyncScalarFieldsKeepBoardAndReportLocal 10.6, TestSettledWaitsForSlowChild 10.3, TestReleaseCloseTwoClones 10.3. GIT PROCESS COUNT (PATH shim logging every git, one full run, 19m50s): 64,502 git processes for the package, ~18 ms each => essentially all of the CPU. By subcommand: rev-parse 13234, commit 6209, add 5775, diff 4823, remote 4492, config 3439, worktree 2473, show-ref 2168, symbolic-ref 1922, push 1157, init 811, check-ref-format 669. Mean 110 per test; top tests 250-390 each (TestReleaseCloseTwoClones 387). ONE app()+init test (TestLifecycleJSONContract, 20 hug commands): 166 git calls, of which the fixture is app() = 4 (init, 2 config, commit) + hug init ~12; the other ~150 are hug's own per-command calls (each Execute: rev-parse --show-toplevel, check-ref-format, remote, show-ref, symbolic-ref, rev-parse --verify HEAD; 34 rev-parse, 29 remote in that one test). newLandFix test (TestLandApprovedGreenFastForwards): 150 git calls, 4.9 s alone on a quiet machine. FINDING: the fixtures are a minority of the git calls (a template repo saves ~16 of ~110 per app() test, more for land/two-clone), the majority is production code re-asking git per command. A template alone cannot reach half. Also: /usr/bin/git is the Xcode stub: 14 ms/call vs 7 ms for /Applications/Xcode.app/Contents/Developer/usr/bin/git (xcrun --find git), but on a 3-test sample (TestCatchUp|TestLifecycle|TestLandBatch) putting it first on PATH gave 71 s -> 57 s wall, user 41.7 -> 25.5 s: -20% wall. Check 2 NOT met yet. Working branch jtjv0k at a4491d42d (check 1 only). Asking crab which way.
## History
- 2026-12-23T04:18 todo -> doing/active (take)
