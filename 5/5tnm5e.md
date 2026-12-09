---
id: 5tnm5e
title: "Tests fail on defects, never on a slow runner: remove wall-clock budgets"
state: "doing"
type: feature
priority: "high"
assignee: ["chipmunk"]
labels: []
rank: "zzzzzzzzzzzw"
created: 2026-12-09
updated: 2026-12-09
doing_since: "2026-12-09T20:39"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
No hug test fails because a runner is slow: every timing claim is proven by order or a controlled clock, not a wall-clock budget.

## Purpose
Jørgen: tests fail for defects, never for slowness. Two such tests went red on windows-latest today on code they do not cover, and the no-rerun rule now blocks landing zkkkmf.

## Principle
Prove what the timing stood for (it does not wait for X, the clock runs per holder) by order, a blocked fake or an injected clock; no raised timeouts, retries or reruns. A hang is still caught by go test's own timeout.

## Details
Red today: (1) muninn/internal/store turn_test.go TestWriteTurnQueueOutlastsPerHolderDeadline (CI 48349536250 windows: 'memory writes are held by pid 2844 ... for 1s'); (2) muninn/run indexdb_test.go:673 TestRebuildBesideRememberAndSearch (CI 48338697820 'remember 9 took 7.98s', CI 48358068565 'remember 14 took 1.592s and search 112ms: want each under 1 s'). Audit the rest (git grep on main 17:41Z): msg agents_test.go:435 'want under 3s', app capture_timing_test.go:64 'require <10s', gitbranch net_test.go:35, embed ollama_test.go:131/147, tui 1tjq11_test.go budget. List each with its verdict (keep: it proves a hang is bounded by the code's own timeout with a wide margin; change: it compares work time against a budget).

## Depends on

## Acceptance
- [ ] The test's pass or fail no longer depends on how fast the runner is: holder work time is not compared against the stuck deadline (code reading in a note)
- [ ] Breaking the per-holder clock (the waiter's deadline counts the whole queue) still fails the test (mutant, go test -overlay, full package)
- [ ] CI 8/8 on the change

## Notes

crab 17:42Z: widened from the turn test to all wall-clock budgets, priority high: zkkkmf ab7b0eaf is 7/8 only because of TestRebuildBesideRememberAndSearch on windows, and no rerun to green. zkkkmf lands after this, rebased.


chipmunk 19:53Z: worktree wt-5tnm5e from origin/main 9968e35f. Rewritten (uncommitted, local green): store TestWriteTurnQueueOutlastsPerHolderDeadline on an injected waiter clock (turnNow/turnPoll in turn.go) + exclusivity kept as TestWriteTurnOneHolderAtATimeAcrossProcesses (no deadline in play); msg TestWhoFastWithStaleAgyServers -> TestWhoAsksStaleAgyServersAtOnce (5 servers open at one moment); embed TestOllamaUnavailableIsFast on synctest clock; run TestRebuildBesideRememberAndSearch with a gated embedder (rebuild held in its build during each remember/search). Mutant kills so far: store 'turn_test.go:76: holder 2 of 8, 1.8s into the queue: the waiter returned memory writes are held by pid 70001'; msg 'agents_test.go:454: who had 1 of 5 silent Antigravity servers open at once, want 5'; embed 'ollama_test.go:148: Available gave up on a hung server after 2m0s, want its own 1.5s timeout'. Next: muninn/run local + mutant, tui BigTaskKeys, app capture_timing.
## History
- 2026-12-09T20:39 todo -> doing/active (take)
