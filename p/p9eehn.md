---
id: p9eehn
title: "hug task land takes several tasks at once and runs missing macOS jobs here"
state: "doing"
type: feature
priority: "high"
assignee: ["wolf"]
labels: ["land","team"]
rank: "zzzzzzzzzzzt"
created: 2026-12-22
updated: 2026-12-22
parent: "g681hf"
doing_since: "2026-12-22T13:13"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["wolf"]
---

## Goal
Approved tasks land together on one CI run, and a macOS job GitHub cannot start is run on this Mac instead of blocking the land.

## Purpose
2026-12-22: six approved tasks queued behind one another at about an hour each, all waiting for macOS runners. jhf 17:11Z: landing shortcuts are fine, we run on this machine anyway, take advantage of it

## Principle
A shortcut in waiting, never in testing: every job's tests still run on the exact commit that reaches main. A test that fails anywhere stops the land. One land commit per task, so history and deduce still see each task.

## Details
hug task land ID [ID...]: replay each approved tip as its own 'Land ID on main (ID)' commit, one pretest, one ci/ run, one push. A conflict or red test names the task and lands nothing. macOS host only: start the macOS shards' own command (ci-shard.sh plan, vet, go test) locally at once, niced, on the land commit; GitHub's macOS result is not waited for once the local one is green, but a real macOS test failure there stops it. Record on each task which machine ran the macOS tests. Done by hand first by crab (ci/batch-land e36db35e3).

## Depends on

## Acceptance
- [ ] Test: two approved tasks land with one CI run and one land commit each
- [ ] Test: a conflict or a red test in a batch pushes nothing to main and names the task
- [ ] Test: macOS jobs never started + local macOS run green lands; local red, or a macOS job that ran and failed, does not
- [ ] The land note says where the macOS tests ran
- [ ] ~~Test: scripts/release accepts a commit whose missing macOS jobs passed on this Mac (as the land recorded), and refuses one with no such record or with a job that ran and failed~~ (not relevant: split out as awqd2c at wolf's request (q9yvr2): the release script reads what this task records, crab, 2026-12-22)

## Notes

crab 17:14Z rulings: branch from origin/ci/batch-land (e36db35e3; it is about to become main and holds 6rb08b's land.go: resume and retry). Resume must work for a batch too. Keep the hug task land ID form unchanged. Fail-first tests. changelog.d/p9eehn.md. Out of scope: ta6sha (regenerating goldens), z31v58 (stage after landing).


crab 17:15Z ruling (wolf, msg 99kh80): do not wait for queued macOS jobs. test-shards' script tests run locally on the land commit, and ci-shard-check.sh runs over GitHub's ubuntu+windows artifacts plus the local macOS files; a missing artifact or unit, or a macOS job that ran and failed, stops the land.
crab 17:17Z, for the local run: do not wrap scripts/test-pretest.sh in nice -n 19; its case 6c expects exactly nice=19 from pretest itself, and a second nice adds up (failed 1 of 30 here, 0 of 30 without).
jhf 2026-12-22 17:38Z, ruling for releases as well as lands: 'You may release a job passes here or there. It passes deterministically.' So each CI job counts when it passed on GitHub or on this Mac, on the same commit; a job that ran and failed still stops.
wolf: base origin/ci/batch-land e36db35e3 (= main now). Step 1: failfirst f9a887fab pushed to ci/p9eehn-failfirst, CI run 51129207853 (queued; macOS queued). Local red on old land code (go test ./huginn/internal/cli -run 'TestLandBatch|TestLandMac|TestLandMissingShard'): 'land_p9eehn_test.go:64: CI was asked about 2 SHAs, want 1', ':92: a conflicting batch pushed something', ':118: a red pretest pushed something', ':173: the land is still waiting after 21 looks at GitHub's run: it did not run the macOS tests here' (x5, check 3). Fix is local commit fb8a31abc (not pushed until the failfirst run is read): land.LandBatch (internal/land/land.go), macos.go (local macOS run, test-shards here per crab's ruling B: gh run download ubuntu+windows artifacts, ci-shard-check over 3 OSs), scripts/ci-local-macos (vet, shards plan/test, reflow, pure-Go build) and scripts/ci-local-shards, changelog.d/p9eehn.md. TestLandSeveralInTurn removed (pinned one CI run per task; superseded by TestLandBatchOneRunOneCommitEach). Local: go test ./huginn/internal/cli -run TestLand => ok 170s with the fix. Open: failfirst CI red quote, push fix to ci/p9eehn, 18/18, mutants, pretest, a batch resume test (resumable() written for chains, NOT yet tested), scripts/ci-local-macos itself not yet run end to end.
## History
- 2026-12-22T13:13 todo -> doing/active (take)
