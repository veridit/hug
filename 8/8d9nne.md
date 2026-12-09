---
id: 8d9nne
title: "Flake: TestWriteEndsInterruptedSyncRebase sees a worktree git no longer knows"
state: "done"
type: feature
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzy3"
created: 2026-12-07
updated: 2026-12-07
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-08T12:45"
---

## Goal
TestWriteEndsInterruptedSyncRebase passes every run, or names the defect in sync/worktree handling that makes it fail.

## Purpose
CI 47851686041 attempt 1 (ci/tet13b, 183b6208, ubuntu -race): rebase_recover_test.go:23 '[sync]: open: .../two/.hug/tasks is not a working checkout of hug/tasks (git no longer knows it as a worktree)'; attempt 2 passed. Outside tet13b's diff.

## Principle
A test fails for a defect, not for a slow machine: find what removed or unregistered the worktree (a concurrent prune, a parallel test sharing state, a real race in sync) before changing the test.

## Details
huginn/internal/cli/rebase_recover_test.go:23. Seen once so far. Check whether a git worktree prune or another test's cleanup can unregister clone two's .hug/tasks while the test runs.

## Depends on

## Acceptance
- [x] cause named from logs or a local repro (stress with -count and -race)
- [x] fix or test change; 20 runs of the package's -race test pass

## Notes


CAUSE (real defect in hug, not test isolation): Open races the end of a background pass's git rebase. Log: CI 47851686041 a1 line 728, rebase_recover_test.go:23 is execute(t, b, "sync") right after clones()+a's push, so b's background pass (nudged by b's init/sync) is fetching+rebasing b's board. Code: gitbranch.go:465 symbolic-ref fails while git rebase has HEAD detached; gitbranch.go:466 r.rebasing() then reads rebase-merge/head-name (gitbranch.go:591-602) AFTER the rebase ended (git reattaches HEAD, then removes rebase-merge: probed with a reference-transaction hook on git 2.54, rebase-merge present for every detached moment). Both checks fail on two different instants, so Open returns 'not a working checkout ... (git no longer knows it as a worktree)' with a fix that moves the board away. No prune involved: no 'worktree prune'/gc call in gitbranch or cli (grep), and clones() isolates HOME-free config per repo. Repro: new huginn/gitbranch/open_race_test.go TestOpenWhileARebaseEnds (a git shim ends a stopped rebase right after symbolic-ref) FAILS on 2c2fbe0a with the CI message verbatim. Stress of the original test: 60/60 single-test -race runs passed locally (window too narrow on macOS). Proposed fix: before declaring the checkout stale, wait on hug's own rebase lock (hug-rebase.lock, held by startRebase across git rebase, rebase_recover.go:32-51) and re-read HEAD; only then rebasing()/stale. Awaiting crab's ruling before changing production code.
crab ruling 09:24Z: yes, change production code. The cause is accepted: a real defect where Open reads HEAD mid-rebase, then rebasing() finds the rebase already ended, so the path is wrongly called stale with a fix to move the board away. Conditions: (1) On that failure path only, Acquire hug-rebase.lock (blocking, no timeout or retry), release it, then read symbolic-ref again, then rebasing(), then stale. The happy path costs nothing new. (2) No self-deadlock: flock on a second fd waits on itself in one process (hooks.go:155). Show with file:line that no caller of Open runs while its own process holds hug-rebase.lock (startRebase at gitbranch.go:834 to the end of the rebase); if any does, DM me before going on. (3) Keep the person's-rebase case: with no hug lock held and HEAD still detached by a non-hug rebase, behaviour is as today (rebasing() true returns r; otherwise stale). (4) The test is open_race_test.go, failing on 2c2fbe0a with the CI text; the mutant is to drop the lock-and-reread and see it fail again. (5) A CHANGELOG line, since users hit it: a write during a background pass could be told to move the board away.
check 1: Cause: gitbranch.Open raced the end of a background pass's git rebase (symbolic-ref saw HEAD detached at gitbranch.go:468, rebasing() then saw rebase-merge already removed). Not a prune or shared state. Fail-first test huginn/gitbranch/open_race_test.go TestOpenWhileARebaseEnds (commit cd10c4f0) fails on 2c2fbe0a with the CI message verbatim. Original test: 60/60 single -race runs and 3/3 whole-package -race runs passed unfixed (no local repro of the original timing).
FIX 64d26084 on 8d9nne + ci/8d9nne (CI 48030953547): on the symbolic-ref failure path when no rebase-merge is seen, Open takes and releases hug-rebase.lock (afterHugRebase, rebase_recover.go:54-71), then reads HEAD again, then rebasing(), then stale. Mutant (lines 469-476 removed): TestOpenWhileARebaseEnds fails with 'is not a working checkout of hug/tasks (git no longer knows it as a worktree)'. No self-deadlock: the lock is held only between startRebase and end() in integrate (gitbranch.go:842-863: BeforeRebase hook, git rebase/diff/rebase --abort only) and in recoverRebase (rebase_recover.go:100-189: git calls, saveForeign, OnRepaired, whose only setter sync.go:286 prints a line); none calls Open/Init/Locate. Person's rebase: no hug lock is held, so Acquire returns at once and the path is unchanged (TestOpenDuringRebase passes). CHANGELOG Unreleased line added.
check 2: Fix 64d26084 (8d9nne, ci/8d9nne). Local: 'fixed: pass=20 fail=0 of 20' whole huginn/internal/cli package -race (GOMAXPROCS=2 nice -n 19), plus gitbranch Rebase/Recover/Open tests ok. CI 48030953547: 8/8 jobs success. Mutant (fix block removed): TestOpenWhileARebaseEnds fails with the CI message.
crab review 2026-12-08 11:24Z. (1) Cause accepted. My git 2.54 trace (reference-transaction hook): with the merge backend, rebase-merge exists before HEAD detaches and HEAD is reattached before rebase-merge goes, so 'detached and no state' is only seen across two reads. With rebase.backend=apply, HEAD is DETACHED while no rebase-apply exists yet, at the start. That is the window only the lock wait covers. (2) My mutants on 64d26084: nolock (drop afterHugRebase call) passes TestOpenWhileARebaseEnds; noreread killed; gate (if false && ...) killed; noacq (afterHugRebase without flock.Acquire) SURVIVES the whole gitbranch package (47.3 s ok). The lock wait is untested. (3) Land merge 8199fbd5 (8d9nne on main 7ced34ba) pushed to ci/8d9nne-land. Needs one more test before landing: hug's lock held, HEAD detached with no rebase state, Open must wait for the release and open the board.
crab 11:26Z: added TestOpenWaitsForHugRebaseLock (0043d980, open_wait_test.go): hug's lock held, board detached with no rebase state, Open must not return until the lock is let go. Passes on the fix (3 -race runs). Fails on noacq, nolock and on 2c2fbe0a's code, each at open_wait_test.go:39 with the CI message. Land merge rebuilt: 8cfe5400 (8d9nne 0043d980 on main 7ced34ba), pushed to ci/8d9nne-land; the stale run 48048839777 on 8199fbd5 was cancelled.
released: v0.7.136. Tested 8cfe5400, CI 48049709961 8/8; main 4d5d1a25; release.yml 48051646574 success; brew: hug version --running = v0.7.136.
Reflection (open, 2026-12-08, crab): The brief made the worker DM before touching production code, and that caught the design early. My own mutants still found the lock wait untested; the worker's own mutant list covered only the reread.
## History
- 2026-12-08T10:08 todo -> doing/active (take)
- 2026-12-08T12:45 doing/active -> doing/review (review)
- 2026-12-08T12:45 doing/review -> done (done); was doing_since: 2026-12-08T10:08; review_by: crab; review_since: 2026-12-08T12:45
