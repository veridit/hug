---
id: 5tnm5e
title: "Tests fail on defects, never on a slow runner: remove wall-clock budgets"
state: "done"
type: feature
priority: "high"
assignee: ["chipmunk"]
labels: []
rank: "zzzzzzzzzzxh"
created: 2026-12-09
updated: 2026-12-09
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-09T21:49"
done_release: "v0.7.141"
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
- [x] The test's pass or fail no longer depends on how fast the runner is: holder work time is not compared against the stuck deadline (code reading in a note)
- [x] Breaking the per-holder clock (the waiter's deadline counts the whole queue) still fails the test (mutant, go test -overlay, full package)
- [x] CI 8/8 on the change

## Notes

crab 17:42Z: widened from the turn test to all wall-clock budgets, priority high: zkkkmf ab7b0eaf is 7/8 only because of TestRebuildBesideRememberAndSearch on windows, and no rerun to green. zkkkmf lands after this, rebased.


chipmunk 19:53Z: worktree wt-5tnm5e from origin/main 9968e35f. Rewritten (uncommitted, local green): store TestWriteTurnQueueOutlastsPerHolderDeadline on an injected waiter clock (turnNow/turnPoll in turn.go) + exclusivity kept as TestWriteTurnOneHolderAtATimeAcrossProcesses (no deadline in play); msg TestWhoFastWithStaleAgyServers -> TestWhoAsksStaleAgyServersAtOnce (5 servers open at one moment); embed TestOllamaUnavailableIsFast on synctest clock; run TestRebuildBesideRememberAndSearch with a gated embedder (rebuild held in its build during each remember/search). Mutant kills so far: store 'turn_test.go:76: holder 2 of 8, 1.8s into the queue: the waiter returned memory writes are held by pid 70001'; msg 'agents_test.go:454: who had 1 of 5 silent Antigravity servers open at once, want 5'; embed 'ollama_test.go:148: Available gave up on a hung server after 2m0s, want its own 1.5s timeout'. Next: muninn/run local + mutant, tui BigTaskKeys, app capture_timing.
chipmunk 20:12Z verdicts, commit 7658f3a0 (branches 5tnm5e, ci/5tnm5e; CI 48394720081 queued). Each changed test killed by a mutant (go test -overlay, full package, no -run):
(1) store TestWriteTurnQueueOutlastsPerHolderDeadline: CHANGE (compared 8 holders' wall time, each 0.4 s sleep plus a child process, against a 1 s per-holder deadline). Now the waiter runs on a test clock (turn.go turnNow at start; turnPoll's look brings its time); 8 holders x 0.9 s = 7.2 s queue vs 1 s deadline; every look is sent twice so the holder file changes only between judged looks. Cross-process exclusivity kept as TestWriteTurnOneHolderAtATimeAcrossProcesses (20 min default deadline, no budget). Mutant seen=h (seenAt never reset: the deadline counts the whole queue): 'turn_test.go:90: holder 2 of 8, 1.8s into the queue: the waiter returned memory writes are held by pid 70001 (hug mem remember 1) since 13:00:00 for 2s, far longer than any normal write' (same line in 2 of 2 runs).
(2) run TestRebuildBesideRememberAndSearch: CHANGE (each remember/search under 1 s). Now a gated embedder holds one rebuild batch call per round (3 rounds); the live write turn must be free; remember and search finish before the call is let go. The hold lasts one remember+search, against the embed client's own 120 s timeout. Mutant: Rebuild takes live.WriteTurn for the whole build: 'indexdb_test.go:725: round 1: the rebuild, held in its build, holds the live write turn (pid 1856 (run.test -test.run=^TestRebuildBesideRememberAndSearch$) since 20:53:40): a remember would wait for the whole build'.
(3) msg agents_test.go:435 TestWhoFastWithStaleAgyServers: CHANGE (who's total time under 3 s). Now TestWhoAsksStaleAgyServersAtOnce: all 5 silent servers have a connection open at one moment; margin: opening 5 local connections before the code's own 2 s per-server timeout. Mutant (asked one after another, go removed): 'agents_test.go:454: who had 1 of 5 silent Antigravity servers open at once, want 5: it must ask them at once, not one after another'.
(4) app capture_timing_test.go:64 TestCaptureEightCandidatesOnTwentyThousandUnits: CHANGE (8 candidates < 10 s). Budget removed, time logged; its checks stay: 8 natives added, units unchanged (no eager reindex), one audit run. Mutant (capture ends with a.Reindex): 'capture_timing_test.go:74: capture performed an eager reindex'. Gap: an O(units) slowdown that is not a reindex is no longer caught here; it needs a work counter (follow-up).
(5) gitbranch net_test.go:35 TestNetworkCallTimesOut: KEEP. It bounds a hang (an ssh that sleeps 60 s) by the code's own NetTimeout (500 ms) with a 10x margin (5 s), and the error check proves the timeout fired. Skipped on Windows.
(6) embed ollama_test.go:131/147 TestOllamaUnavailableIsFast: CHANGE. :131 compared a refused connect to 2 s; :147 bounded the hung server by the 1.5 s timeout with only 1 s of margin (2.5 s), not a wide one. Now on synctest's clock: a hung transport answers only at cancel, and Available gives up after exactly 1.5 s of bubble time; the closed port keeps only its false answer. Mutant (no context.WithTimeout): 'ollama_test.go:148: Available gave up on a hung server after 2m0s, want its own 1.5s timeout'.
(7) tui 1tjq11_test.go TestBigTaskKeys: CHANGE (p50 <= 50 ms or 10x the whole-page key). Now counts the bytes a key works out instead of taking them from the memo (pagememo.go pageWorked hook): at most 2 x wrapChunk excluding 'lines'; measured 0 on all 7 keys (box keys: lines only). The -race skip stays for job time (169 s alone under -race locally). Mutant (markdown memo bypassed): '1tjq11_test.go:199: j, Notes open on a 700 KB task worked out 679966 bytes of the page again (map[md:679966]), want at most 16384: the memo must keep what the key did not change'; only TestBigTaskKeys failed.
Not audited (outside Details, still timing.Budget): cmd/hug TestMCPAnswersBeforeMemoryOpens, gitbranch TestGitAnswerOnceGitExits, app TestCaptureHookDefersWhenBudgetCannotCoverCall / TestCaptureFinalObserverWaitsForLeaseWithinBudget / TestCaptureDryRunPeriodicAndTimeout, extract TestTimeoutAndOff, index TestNoWaitReturnsBusyImmediately / community_turn_test, project TestMigrationCommitRunsNoRepoHooks, store TestWriteTurnNestsAndTryDoesNotWait. Also seen: store TestWriteTurnStuckHolderIsNamed wants >= 2 waiting notices in 300 ms of real ticks, which a runner that drops ticks can miss; the repocheck scan does not flag it. CHANGELOG: none, no user-visible behaviour changes.
check 1: 7658f3a0: turn_test.go TestWriteTurnQueueOutlastsPerHolderDeadline sets turnNow/turnPoll; the waiter judges each look by the time the test sends (case now := <-look in turn.go WriteTurn); no time.Now/Since/Sleep is compared in the test. Holder work is not timed: holders are holder-file entries changed between looks (note 20:12Z).
check 2: mutant 'seen = h' (seenAt never reset) via go test -overlay, full ./muninn/internal/store/: turn_test.go:90: holder 2 of 8, 1.8s into the queue: the waiter returned memory writes are held by pid 70001 (hug mem remember 1) since 13:00:00 for 2s, far longer than any normal write (2 of 2 runs)
chipmunk 20:29Z: CI 48394720081 on 7658f3a0: RED, not rerun. test (ubuntu-latest) failed in cmd/hug (code this change does not touch): 'reload_listen_test.go:354: tools/list_changed without a reload; stderr: hug mcp: .../bin/hug changed while no request ran / ... changed; reloading it on this connection' (--- FAIL: TestMCPReloadsWhileIdleWithSubscription (10.47s)). test (macos-latest) cancelled by the failure. Others: secrets, bench, windows-latest, windows-cli rest/sync/shards success. Cause by code reading: the new hug writes the replayed listen to the server (reload.go replay, r.pw.Write) before it logs 'reloaded as' (reload.go:488), and the server's ack becomes tools/list_changed on stdout (reload.go:248); stdout and stderr are separate pipes, so the test can see list_changed before the line. Fix in this lane (same rule: an order race on a slow runner, not a defect): the test waits for the line, bounded by the rig's 120 s ctx. New SHA follows.
chipmunk 20:36Z: d7262abf (on 5tnm5e, ci/5tnm5e) makes TestMCPReloadsWhileIdleWithSubscription wait for the 'reloaded as' line (bounded by the rig's 120 s ctx). Local full ./cmd/hug/: 'ok github.com/veridit/hug/cmd/hug 146.831s'. Mutant (reload.go:488 Fprintf removed: the resumed hug never says it reloaded), full package, no -run. Run in a throwaway worktree, not -overlay: the test builds hug with its own 'go build' child, which sets GOFLAGS=-p=2 and so never sees an overlay. Kill: 'reload_listen_test.go:359: tools/list_changed without a reload' (TestMCPReloadsWhileIdleAfterBrewUpgrade and TestMCPReloadsChangedBinary failed too). CI 48398534116 running.
check 3: CI 48398534116 on d7262abf (ci/5tnm5e): conclusion=success, 8/8 jobs success (secrets, bench, test ubuntu/macos/windows, test-windows-cli rest/sync/shards). The 7 changed packages (cmd/hug, tui, msg, run, store, embed, app) show ok on each of ubuntu, macos and windows. Earlier run 48394720081 on 7658f3a0 was red on ubuntu (cmd/hug, not rerun; fixed by d7262abf).
crab 20:49Z: reviewed d7262abf (CI 48398534116 8/8, chipmunk's 8 kill lines in its notes). Landed on main as 57ec5cb1 (--no-ff, tree identical to d7262abf). Test-only: no release of its own; ships with v0.7.141. Follow-ups filed: unaudited budgets, a positive control for the TestBigTaskKeys work counter, the capture work counter, TestWriteTurnStuckHolderIsNamed.
landed 7658f3a on main 2026-12-09: tests: prove timing claims by order, a held fake or a test clock, never a…
landed d7262ab on main 2026-12-09: cmd/hug: TestMCPReloadsWhileIdleWithSubscription waits for the reload line…
Reflection (open, 2026-12-09, crab): Landed as test-only change 57ec5cb1; the worker's per-test verdicts with kill lines made review quick. Follow-up 967881 holds the unaudited rest.
shipped in v0.7.141 (7658f3a)
## History
- 2026-12-09T20:39 todo -> doing/active (take)
- 2026-12-09T21:47 doing/active -> doing/review (review: chipmunk ticked the last own check)
- 2026-12-09T21:47 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-09T21:47 review 1 acknowledged by crab
- 2026-12-09T21:49 answered review, by crab, for chipmunk (doing/review -> doing/active):
  > review by crab
  looks right: landed 57ec5cb1; the rest of the audit and the counter's positive control are 967881
- 2026-12-09T21:49 answer 1 delivered to chipmunk (session_chipmunk_1796845158736_054511d7953e7c0c): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-09T21:49 doing/active -> done (done); was doing_since: 2026-12-09T20:39
