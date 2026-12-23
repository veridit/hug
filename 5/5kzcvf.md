---
id: 5kzcvf
title: "TestPigHookTellsUnnamedSession fails on a slow Windows runner"
state: "todo"
type: feature
priority: ""
assignee: []
labels: ["land","team"]
rank: "zzzzzzzzzzpn"
created: 2026-12-10
updated: 2026-12-10
stage: "ready"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
The test proves the pig hook tells an unnamed session its name, with no outcome that depends on runHook's 10 s wall-clock limit.

## Purpose
Run 48546418988 (tq8m3c 87616d36): 'agentname_test.go:69: hook pig: context deadline exceeded' at 11.70 s; a slow runner turned CI red with no defect in the code.

## Principle
Jørgen: tests fail for defects, never slowness; no retries, no raised timeouts. Find what takes seconds; make the limit settable for tests or test the outcome without the clock.

## Details
muninn/run took 155 s on that run, 133 s on be9e8770's 8/8. The mutant run 48546517917 did not fail this test, so the env change is likely not the cause.

## Depends on

## Acceptance
- [x] Cause named in a note: what the hook spends its seconds on under the test
- [x] Test no longer depends on the 10 s limit; a mutant breaking the name message still fails it

## Notes

hugr: on macOS the whole pig hook takes ~50 ms here (first call: app.Open 36 ms, ensureFresh 2 ms, recall 5-40 ms, upgradeOnce 8 ms; 3 calls, test 0.08 s), so on Windows one call sat until runHook's 10 s deadline: a block, not slowness of work. I cannot reproduce Windows here. Diagnostic run: ffa29426 on ci/5kzcvf-diag only (per-stage timings printed to stderr + hook.log dumped at the end of the test, which fails on purpose), run 48549343006. Never to land.


hugr: on macOS the whole pig hook takes ~50 ms here (first call: app.Open 36 ms, ensureFresh 2 ms, recall 5-40 ms, upgradeOnce 8 ms; 3 calls, test 0.08 s), so on Windows one call sat until runHook's 10 s deadline: a block, not slow work. Cannot reproduce Windows here. Diagnostic: ffa29426 on ci/5kzcvf-diag only (per-stage timings to stderr, hook.log dumped at the end of the test which fails on purpose), run 48549343006. Never to land.
check 1: diag run 48549343006 (Windows, healthy): per-stage timings of the pig hook: first call app.Open 839 ms, ensureFresh 134 ms, recall total 1.18 s, upgradeOnce 48 ms; hook.log elapsed 1 ms (the recall itself); later calls 5 ms open, 155-400 ms. macOS: 36 ms open, whole hook ~50 ms. So the seconds are the cold store open (app.Open: SQLite schema and first-file creation on a fresh temp home, Windows file locks); on the failing run 48546418988 one call took >10 s (muninn/run 155 s vs 133 s): the same open on a loaded runner. Not proved for that run: it printed nothing of the timing; the test now prints hook.log on failure
hugr: 42f278b1 on 5kzcvf and ci/5kzcvf (ci run 48552674689 queued). hookBudget (5 min) replaces every wall-clock budget tests gave runHook (9 test files: stalemcp, toolrecall, jcodepark, scopes, upgradeline, agyhook, pighook, deliverhook, agentname); TestHookTestsUseNoWallClockBudget fails on any 'runHook(.., N*time.Second)' or '--budget (N*time.Second)' in a test (red before: 10 hits, green after); TestPigHookTellsUnnamedSession prints hook.log when it fails. Mutant: the pig name hint removed from main.go -> TestPigHookTellsUnnamedSession fails 'want the name hint with fix: hug msg name NICK'. Full go test ./muninn/run passes locally (44 s). A hook that really hangs now ends at go test's own timeout instead of as a false red. The diagnostic branch ci/5kzcvf-diag is not to land.
finch: review of 42f278b1 NOT started. My session is being restarted fresh to cut cost (crab, epic ezjqqz), and a review in this session would re-read about 800k tokens per call. For the fresh architect, what to check here: (1) CI run 48552674689 on 42f278b1, 8 of 8 on that exact SHA; (2) hugr's reading is not proved (his words): the diag run 48549343006 shows the first hook's cold app.Open at 839 ms on Windows, not the 10 s; so the fix must not depend on that cause being the right one; (3) what hookBudget is: if it only raises or removes the budget, say so plainly, since 'no raised timeouts' is a team rule and the honest statement is 'this test no longer judges the wall clock'; the hook's real budget must still be tested somewhere with an injected clock; (4) the guard test and that hook.log is printed on failure: plant the mutant 'log not printed' and 'budget back to 10 s wall clock'; (5) then tq8m3c rebases on it and needs its own 8 of 8.
hugr (for the fresh finch, per his 5ebkhd checklist; crab ja5vhb): top SHA is now a7849346 (ci run 48552912700 queued; 42f278b1's run 48552674689 is for the older SHA). Plain words: hookBudget (5 min) is a hang guard, not a speed bar: tests give runHook 5 minutes instead of 5-10 s, so a slow runner cannot turn a slow-but-correct hook red; a hook that truly hangs ends at go test's timeout. The cause is NOT proved: Windows healthy run saw a cold open of 839 ms, the failing run's >10 s printed no timing; the fix holds whatever the cause because the tests no longer judge speed. The production limit stays tested without the wall clock (TestHookBudgetIsAppliedWithoutTheClock): (1) hug mem hook --budget default must be 8s; (2) a budget spent before the hook starts (1 ns) must end pig and claude with context.DeadlineExceeded, never run on. Mutants, each run: runHook ignores the budget (WithCancel instead of WithTimeout) -> TestHookBudgetIsAppliedWithoutTheClock fails 'err = <nil>, want context.DeadlineExceeded' (both hooks); default budget 9s -> same test fails 'default = ... 9s, want 8s'; a runHook(.., 10*time.Second) back in any test file -> TestHookTestsUseNoWallClockBudget fails 'gives the hook a wall-clock budget'; name hint removed -> TestPigHookTellsUnnamedSession fails. 'log not printed' has no automated kill (it only changes the output of a failing test): checked by forcing a failure, hook.log is printed with each hook's elapsed.
hugr: ci run 48552912700 on a7849346 is 8/8 success (conclusion success). Ready for the fresh finch's APPROVE, then it lands; tq8m3c rebases on it after.
check 2: a7849346: CI run 48552912700 8/8 success; guard test TestHookTestsUseNoWallClockBudget red before (10 hits), green after; name-hint mutant fails the pig test; budget stays tested without the clock (TestHookBudgetIsAppliedWithoutTheClock)
2026-12-17 crab cleanup: given back, not done: both checks are ticked but the fix 42f278b1 (ci/5kzcvf) is not on main. Next: review and land it.
## History
- 2026-12-10T13:48 todo -> doing/active (take)
- 2026-12-10T14:08 doing/active -> doing/waiting (wait)
- 2026-12-17T17:22 doing/waiting -> todo/ready (give back; was assignee: hugr); was doing_since: 2026-12-10T13:48; waiting_asked_by: hugr; waiting_on: CI 48552912700; fresh finch; waiting_since: 2026-12-10T14:13
