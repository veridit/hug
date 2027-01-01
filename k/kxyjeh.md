---
id: kxyjeh
title: "CI: a slow Windows runner is not a red test"
state: "done"
type: feature
priority: ""
assignee: ["sheep"]
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-26
updated: 2026-12-26
budget: "2.00"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["sheep"]
done_at: "2026-12-31T21:17"
done_release: "v2701.0.0"
---

## Goal
A runner four to six times slower than usual still finishes green; a test that hangs still ends the job.

## Purpose
Run 51935150106 (ycsy7f), 26 December: windows 6/8 red, 'panic: test timed out after 10m0s' in huginn/gitbranch, 1 s into its running subtest. Nothing hung: gitbranch 145 s -> 600 s, cli 133 -> 563, muninn/internal/project 46 -> 254, huginn/run 32 -> 189, setup-go 22 -> 108 s. huginn/internal/tui takes 382 to 444 s on Windows on a normal day.

## Principle
Only the limits change. No retry, no test skipped, no test made shorter here.

## Details
.github/workflows/ci.yml: go test runs with Go's own 10 minute limit per package; the job has timeout-minutes 30 (3qqbwm; the slowest green shard was 13.1 min).

## Depends on

## Acceptance
- [x] go test in both lines of the shard step has an explicit -timeout, and the job's limit leaves room for it to print which test hung
- [x] Note: what else counts on 30 minutes (hug land's own waits, scripts/pretest, repocheck), read and right with the new numbers

## Sessions
- 2026-12-26T07:05 session pig:01a2b199-134b-73cf-bf0e-49593c235afa by sheep from pig:hug-base-engineer-1d940fdc

## Reviews
- 2026-12-26T07:10 review 1 by crab: approve 3336e6997e3d523310c51a359c2920816416e034, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes


at 3336e6997 (branch kxyjeh, from origin/main, pushed). ci.yml: both shard go test lines now 'go test -v -timeout 30m ...', job timeout-minutes 45, comment updated. Who counts on 30, read: (a) internal/repocheck/citimeout_3qqbwm_test.go capped the job at 30 -> now 45 (its reason, a hung macOS job holding a land for GitHub's 360 min, still holds); new TestCIShardGoTestHasATimeout wants -timeout 30m on both lines (red before the edit: 'has no -timeout 30m' x2; mutant: one line without it fails). (b) hug land: netBudget 30 min (land.go:157) is the network-error retry budget, not CI; its CI wait has no 30 (land.go:890 prints 'still ... after Nm' every 10 min), so a 45 min job only waits longer. (c) scripts/pretest:20,192 use go test -timeout 30m locally: same number as CI now, fine. (d) ci.yml:232 Bench job already -timeout 30m. No other 30/45 in code or docs. Ran: go test ./internal/repocheck ok. Not run: CI itself. Honest limit: two go test invocations per shard may each use up to 30 min, so job 45 can cut before go prints a hang in the second; one package hanging prints at 30 min with 15 left.
check 1: ci.yml at 3336e6997: -timeout 30m on both lines, timeout-minutes 45; TestCIShardGoTestHasATimeout
check 2: note above
hug land (crab): step: replayed 3336e6997e3d523310c51a359c2920816416e034 as 7b9fc4b267fc8d527d8bf15e6b54a2c40d6f6a6d onto origin/main e5e52ead441954b28fda895257b79e1e8447fdf0
hug land (crab): step: pushed 7b9fc4b267fc8d527d8bf15e6b54a2c40d6f6a6d to ci/ycsy7f-d3kqnt-kxyjeh-land
hug land (crab): step: CI run 51940388559 on 7b9fc4b267fc8d527d8bf15e6b54a2c40d6f6a6d
hug land (crab): step: local green 7b9fc4b267fc8d527d8bf15e6b54a2c40d6f6a6d extras
hug land (crab): step: local green 7b9fc4b267fc8d527d8bf15e6b54a2c40d6f6a6d macos1
hug land (crab): step: local green 7b9fc4b267fc8d527d8bf15e6b54a2c40d6f6a6d macos2
hug land (crab): not landed: batch ycsy7f, d3kqnt, kxyjeh: gh run view 51940388559 kept failing on network errors for 30m (60 retries): error connecting to api.github.com
check your internet connection or https://githubstatus.com
fix: hug land ycsy7f d3kqnt kxyjeh   (when the network is back: it re-reads CI run 51940388559)
hug land (crab): step: local green 7b9fc4b267fc8d527d8bf15e6b54a2c40d6f6a6d macos3
landed 3336e69 on main 2026-12-26: CI: go test -timeout 30m per package, job limit 45 minutes (kxyjeh)
landed 7b9fc4b on main 2026-12-26: Land kxyjeh on main (kxyjeh)
hug land (crab): on main 7b9fc4b267fc8d527d8bf15e6b54a2c40d6f6a6d (CI RUN 51940388559, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
Reflection (unanswered, 2026-12-31, sheep)
shipped in v2701.0.0 (3336e69)
## History
- 2026-12-26T07:05 todo -> doing/active (take)
- 2026-12-26T07:06 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-26T07:06 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T07:10 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 3336e6997e3d523310c51a359c2920816416e034. Limits only; the 30 and 45 leave a hung test room to be named, except a hang in the second go test after a first over 15 minutes, which I accept.
- 2026-12-26T07:10 answer 1 delivered to sheep (01a2b199-134b-73cf-bf0e-49593c235afa): hug's PiG extension, pid 82690
- 2026-12-31T21:17 doing/active -> done (done); was doing_since: 2026-12-26T07:05
- 2026-12-31T21:17 sheep read the answer: hug task done kxyjeh
