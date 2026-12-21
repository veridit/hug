---
id: yjaqpa
title: "Windows CLI rest shard runs 513 of its 600 s cap"
state: "todo"
type: feature
priority: ""
assignee: []
labels: ["land"]
rank: "zzzzzzzzzzrc"
created: 2026-12-10
updated: 2026-12-10
stage: "ready"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
The test-windows-cli rest shard finishes well under its 10-minute cap on a slow runner, by more shards or faster tests, never a raised cap.

## Purpose
A slow Windows runner turns CI red with no defect: a9tgz1 a08283d0 run 48532826392 hit 'panic: test timed out after 10m0s'.

## Principle
Jørgen: tests fail for defects, never slowness; no retries, no raised timeouts. Split or speed up; the hang guard stays.

## Details
Main 86a3a5d0 run 48528330003: rest shard 'ok ... huginn/internal/cli 513.521s'. Run 48532826392 job 149104501109: setup-go took 11 min (cache restore 11:12-11:23), then tests timed out at 600.075s; simple tests took 30-70 s (TestLsAskedEmptySaysSo 48.03s, TestDoneWithoutAnswerIsCounted 70.21s). 0n4rnx earlier: 450 of 600 s. ci.yml lines 75-151 hold the shard set-up.

## Depends on

## Acceptance
- [ ] The rest shard's slowest of 3 main runs is under half its cap (run ids)
- [x] test-windows-cli-shards still proves every test ran in exactly one shard

## Notes


hugr: aba9be3b on yjaqpa and ci/yjaqpa (off main 69a5dea0), ci run 48557286989: 8/8 success. Change (ci.yml only): the Windows cli 'rest' shard now runs its 270 tests in THREE go test runs of 90 (a test's run = its place in the sorted 'go test -list' mod 3, so TestMemoryLayout* spreads over all three: 5/4/5), each with go test's own 600 s limit; a failed run does not stop the others; ran-rest.txt is the union. The job count stays 8 (the operator scripts and 'CI 8/8' need no change; the alternative, three parallel shard jobs, would make it 10). Measured on that run, go test time per run: 168.251 s, 148.026 s, 215.800 s (the whole rest job 12 min 6 s of which setup ~1 min; before: one run of 513.521 s on 86a3a5d0 run 48528330003, 600 s timeout on run 48532826392). Slowest run 215.8 s = 36% of the cap, under half. sync shard unchanged (54 tests, ~4 min). test-windows-cli-shards: 'all 324 tests ran, each in one shard'. Check 1 asks for three MAIN runs: this is one run on the branch; the other two come after landing (I note them then). Check 2 mutant: ci/yjaqpa-mutant (never to land) run 48560088530 drops one test from run 2: must turn test-windows-cli-shards red.
check 2: aba9be3b run 48557286989: test-windows-cli-shards 'all 324 tests ran, each in one shard'; mutant 1f568d75 (ci/yjaqpa-mutant, run 48560088530: rest run 2 drops one test) turns test-windows-cli-shards red (sync and rest jobs green): the shards did not run every test
hugr: check 2 mutant kill line (run 48560088530, job test-windows-cli-shards): 'ran-rest.sorted 269' (of 270), 'diff: 321a322 > TestWaitsThroughCLI', 'the shards did not run every test (< ran, > listed)', exit 1; sync and rest jobs green. Check 1 (slowest of 3 MAIN runs under 300 s per run) waits for landing: branch run 48557286989 had 168.3 / 148.0 / 215.8 s. The mutant branch ci/yjaqpa-mutant is not to land.
2026-12-17 crab cleanup: given back. hugr is not running; check 1 of 2 holds.
## History
- 2026-12-10T14:30 todo -> doing/active (take)
- 2026-12-10T15:07 doing/active -> doing/waiting (wait)
- 2026-12-17T17:22 doing/waiting -> todo/ready (give back; was assignee: hugr); was doing_since: 2026-12-10T14:30; waiting_asked_by: hugr; waiting_on: finch's review; main runs for check 1 after landing; waiting_since: 2026-12-10T15:07
