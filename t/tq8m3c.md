---
id: tq8m3c
title: "CI runs tests with agent session env vars set"
state: "doing"
type: feature
priority: ""
assignee: ["hugr"]
labels: []
rank: "zzzzzzzzzzzw"
created: 2026-12-10
updated: 2026-12-10
parent: ""
doing_since: "2026-12-10T13:30"
stage: "waiting"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
waiting_on: "5kzcvf (windows hook test red on 48546418988; crab e30g0e)"
waiting_since: "2026-12-10T13:48"
waiting_asked_by: "hugr"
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
## History
- 2026-12-10T13:30 todo -> doing/active (take)
- 2026-12-10T13:48 doing/active -> doing/waiting (wait)
