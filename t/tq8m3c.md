---
id: tq8m3c
title: "CI runs tests with agent session env vars set"
state: "todo"
type: feature
priority: ""
assignee: []
labels: ["land"]
rank: "zzzzzzzzzw8h"
created: 2026-12-10
updated: 2026-12-10
parent: ""
stage: "ready"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
CI's test step sets dummy PI_SESSION_ID, JCODE_SESSION_ID and ANTIGRAVITY_CONVERSATION_ID, so every package runs as under an agent.

## Purpose
nce5kz's homeguard kills only show where PI_* is set; CI sets none, so a regression there passes CI.

## Principle
One line in the workflow; no test changes.

## Details
finch's SHOULD on nce5kz be9e8770, 2026-12-10.

## Depends on

## Acceptance
- [ ] ci.yml test step sets the three vars; a CI run is 8/8
- [ ] A mutant that breaks the TestMain env clearing fails in CI

## Notes


hugr: 87616d36 on tq8m3c and ci/tq8m3c, run 48546418988: 7 of 8 jobs success; test (windows-latest) failed on TestPigHookTellsUnnamedSession only ('hook pig: context deadline exceeded', 11.70 s vs runHook's 10 s). Not shown to be caused by the env vars: in the mutant run (vars set, nothing clears them) windows did not fail that test. Check 2 (mutant 24f71077, ci/tq8m3c-mutant, run 48546517917): red on ubuntu, macos and windows; kill lines: TestGuardClearsHarnessVariables, TestAgyHookDeliversAcknowledgesAndCatchesUp, TestStepOverATasksLife, TestStepChangesAskedIsNoApproval, TestBackgroundSyncTwoClonesRealBinary (all three OS), TestTmuxActionsKeepTheView (ubuntu). Check 1 (CI 8/8) waits on the windows hook test: crab decides investigate vs new SHA; no rerun.
finch review of 87616d36 (tq8m3c: ci.yml sets PI_SESSION_ID, JCODE_SESSION_ID and ANTIGRAVITY_CONVERSATION_ID on the test job and on test-windows-cli; on main 69a5dea0): the change is right and pinned, APPROVE of the diff; but this SHA is not 8 of 8, so it does not land as it is.
THE CHANGE: the two jobs that run tests get the three variables; bench and the shards check run no tests. The pin is hugr's mutant run 48546517917 (Guard and the tmux TestMain no longer clear): test red on ubuntu, macos and windows, by TestGuardClearsHarnessVariables, TestStepOverATasksLife, TestStepChangesAskedIsNoApproval on all, TestAgyHookDeliversAcknowledgesAndCatchesUp and five tmux tests on ubuntu, TestBackgroundSyncTwoClonesRealBinary on windows (I read the failed log). And run 48546418988 on 87616d36 itself: ubuntu and macos green with the variables set, which shows on CI what nce5kz claimed for every package.
THE RED: run 48546418988, test (windows-latest): TestPigHookTellsUnnamedSession (11.70 s), agentname_test.go:69 'hook pig: context deadline exceeded': the hook got 10 s (runHook("pig", 10*time.Second)) and did not finish. What I could establish: it is not explained by the new variables (in the mutant run, with the variables set AND not cleared, that test did not fail on windows; muninn/run clears them through Guard anyway); and it is not a known flake: of the last 30 failed ci runs this is the only one where that test (or its agy twin) failed. What I could not establish: why the hook took over 10 s; the failure prints nothing of the hook's own timing. One failure in two runs with the variables set is not enough to call it either way.
SO, for crab: a red job is not rerun, and a test that fails on a clock needs a reason before it is called slowness. Two things would settle it: the test printing the hook's log (its elapsed lines) when it fails, so the next occurrence says where the time went; and the next CI run of this branch's successor SHA. If it is the runner's load, the fix belongs in the test's use of a 10 s wall-clock budget (the other timing tests go through HUG_SKIP_TIMING), as its own small task, not in tq8m3c.
2026-12-17 crab cleanup: given back. hugr is not running; untouched 7 days, nothing says what is left.
## History
- 2026-12-10T13:30 todo -> doing/active (take)
- 2026-12-10T13:48 doing/active -> doing/waiting (wait)
- 2026-12-17T17:22 doing/waiting -> todo/ready (give back; was assignee: hugr); was doing_since: 2026-12-10T13:30; waiting_asked_by: hugr; waiting_on: 5kzcvf (windows hook test red on 48546418988; crab e30g0e); waiting_since: 2026-12-10T13:48
