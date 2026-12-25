---
id: hptg9a
title: "The cli tests take 14 minutes on this Mac: find what costs the time and halve it"
state: "doing"
type: chore
priority: ""
assignee: ["sheep"]
labels: ["land", "cost"]
rank: "zzzzzzzzzzzv"
created: 2026-12-25
updated: 2026-12-25
parent: "ezjqqz"
doing_since: "2026-12-25T04:06"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["sheep"]
---

## Goal
go test ./huginn/internal/cli takes at most half of today's time on this Mac, with every test still there.

## Purpose
On 2026-12-25 one run took 810-850 s (GOMAXPROCS=2, nice 19). Every engineer runs it before a review, I run it on each batch, and the land runs it again, so it is most of the wait in each round and keeps the CPU busy enough to skip the screen tests.

## Principle
Measure first: per test and per git call. Cut repeated setup (git init, commits, builds of hug), never a check. No test loses its assertions; a test that is slow because the command is slow is a finding about hug, noted and filed.

## Details
Look at: go test -json times per test, how many git processes one test starts and what each costs, a template repository copied per test instead of git init + commit, t.Parallel where GOMAXPROCS=2 leaves the CPU idle waiting on git. The same setup is likely in msg, team and tui.

## Depends on

## Acceptance
- [x] Note: the 20 slowest tests and the share of time spent in git processes, before
- [ ] Two runs before and two after on this Mac in a note, after at most half; the list of tests is the same (go test -list compared)

## Notes


BEFORE (origin/main 8230a5bea, worktree sheep-hptg9a, GOMAXPROCS=2 nice 19, real git first on PATH): run 1 go test -json -count=1: ok 846.4 s (/tmp/sheep/before1.json). 660 top-level tests (list in /tmp/sheep/list-before.txt, 663 names), sum of elapsed 1028 s, 89 over 3 s. 20 slowest: LandJudgesAFailFirstCommitByItsExactContent 17.8, LandKeepsWhatWouldLoseWork 10.3, SettledWaitsForSlowChild 9.3, LandOtherRedRunsAreNeverRerun 8.4, SetupReadsNoBacklogFileAfterImport 7.8, BackgroundSyncBurstIsBatched 7.6, LandPushRetriesNetworkErrorsForThirtyMinutes 6.8, LandEmptiedReplayFolderIsRebuiltAndLands 6.7, DeliveryInstructionsMatchCode 6.7, OrdinarySyncScalarFieldsKeepBoardAndReportLocal 6.7, DoneRefusedForUnlandedSecondRound 6.7, CoordinatorApprovalStillSaysHugLand 6.4, BackgroundSyncSameTaskAppendsConvergeAfterUpgrade 6.3, DoneRefusedBeforeLand 5.9, LandAuthErrorsAreNeverRetried 5.7, RequestReachesPigSession 5.7, LandWaitsOnReleaseForPersonChecks 5.5, OrdinarySyncDisjointScalarLinesNeverFormHybrid 5.5, MemoryLayoutUnbornRefusesNameWithCommits 5.5, CatchUpWhenBothClonesMoved 5.1 (flat tail). GIT SHARE: run 2 with a Go shim first on PATH (/tmp/sheep/shim, logs wall and CPU of every git): 63,037 git processes, 661 s git CPU of 1112 s total (user 461 + sys 652, wall 1111 s, shim overhead included so an upper bound) = at most 59%; avg 10.5 ms CPU per git, median 7.7. Average use is about 1 core. Not yet: per-subcommand split (shim logged -c values, not subcommands) and clean second before run.
check 1: note above: 20 slowest from /tmp/sheep/before1.json (846.4 s run); git 63,037 processes, <=59% of CPU (shim run)
## History
- 2026-12-25T04:06 todo -> doing/active (take)
