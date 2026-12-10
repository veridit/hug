---
id: 5kzcvf
title: "TestPigHookTellsUnnamedSession fails on a slow Windows runner"
state: "doing"
type: feature
priority: ""
assignee: ["hugr"]
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-10
updated: 2026-12-10
doing_since: "2026-12-10T13:48"
stage: "active"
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
- [ ] Cause named in a note: what the hook spends its seconds on under the test
- [ ] Test no longer depends on the 10 s limit; a mutant breaking the name message still fails it

## Notes

hugr: on macOS the whole pig hook takes ~50 ms here (first call: app.Open 36 ms, ensureFresh 2 ms, recall 5-40 ms, upgradeOnce 8 ms; 3 calls, test 0.08 s), so on Windows one call sat until runHook's 10 s deadline: a block, not slowness of work. I cannot reproduce Windows here. Diagnostic run: ffa29426 on ci/5kzcvf-diag only (per-stage timings printed to stderr + hook.log dumped at the end of the test, which fails on purpose), run 48549343006. Never to land.


hugr: on macOS the whole pig hook takes ~50 ms here (first call: app.Open 36 ms, ensureFresh 2 ms, recall 5-40 ms, upgradeOnce 8 ms; 3 calls, test 0.08 s), so on Windows one call sat until runHook's 10 s deadline: a block, not slow work. Cannot reproduce Windows here. Diagnostic: ffa29426 on ci/5kzcvf-diag only (per-stage timings to stderr, hook.log dumped at the end of the test which fails on purpose), run 48549343006. Never to land.
## History
- 2026-12-10T13:48 todo -> doing/active (take)
