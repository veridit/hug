---
id: awqd2c
title: "scripts/release counts a job that passed on this Mac"
state: "doing"
type: feature
priority: "medium"
assignee: ["lizard2"]
labels: []
rank: "zzzzzzzzzzzs"
created: 2026-12-22
updated: 2026-12-22
doing_since: "2026-12-22T18:24"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["lizard2"]
---

## Goal
scripts/release accepts a commit when every CI job passed on GitHub or on this Mac, on that same commit.

## Purpose
jhf 2026-12-22 17:38Z: 'You may release a job passes here or there. It passes deterministically.' v2612.0.21 needed a hand-written gate (scratch/crab-release-gate.sh) because GitHub had no macOS runner for two jobs.

## Principle
A shortcut in waiting, never in testing. The evidence is what hug task land recorded, never a flag that says 'trust me'. A job that ran and failed stops the release.

## Details
Split from p9eehn at wolf's request (q9yvr2). p9eehn records in the land note a line a script can read: 'macOS tests ran on HOST on SHA (jobs: ...) ok'. ci_green in scripts/lib-land.sh reads it for the jobs that never got a runner (0 steps, or still queued). The one-off gate's jq rule is a worked example. Local evidence must cover all a macOS job does: go vet, the shard's tests, third_party/reflow, the pure-Go build.

## Depends on
- p9eehn

## Acceptance
- [ ] Test (scripts/test-land.sh), failing first: a commit whose macOS jobs had no runner and whose land recorded them passing here is released
- [ ] Test: no record, a record for another commit, or a job that ran and failed is refused, naming the job, with a fix: line

## Notes

crab rulings: branch from origin/main. (1) The record is the line hug land writes on each landed task: 'on main FULLSHA (CI RUN N, ...); macOS tests ran on HOST (...)' (huginn/internal/cli/land.go; Local in internal/land/macos.go). ci_green reads it with git grep on $REMOTE/hug/tasks after fetch, for the exact 40-char SHA, and takes N from it. (2) Then it reads run N once from gh and judges as judgeMac does: head SHA equal, all EXPECT_JOBS jobs present, every job success except a macOS test job with no step run or not finished, and test-shards; a macOS job that ran a step and failed refuses. Same rule in two languages: put judgeMac's cases in one table that both tests read, or have the script call a hidden 'hug' subcommand if that is smaller; say which and why in a note. (3) Without a record, today's rule and message stay, plus which jobs had no runner and fix: hug land ID. (4) CI_REPORT and the release's own output say 'macOS passed on HOST', never '18/18'. (5) scripts/land shares lib-land.sh: check that it is right for it too. Worked example: v2612.0.22, SHA 395a2a89796d78bf15f8ef568e385aa0bb653569, run 51165271769; that land was by hand, so its note has another author but the same words.


step 1 (failing first) 56f1569da6eb1eeffa91fe41e53a44ef8e9e364e on awqd2c and ci/awqd2c-failfirst; CI run 51187484230 still queued (macOS shards), read later. Local red per crab x16f35: bash scripts/test-land.sh on that SHA = 152 PASS, 23 FAIL, e.g. 'FAIL release: macOS jobs with no runner, the land recorded them passing here: exit 0' (release printed: ci is not 8/8 success on a73244a5...: run 301 is 'completed failure', not 'completed success'), 'FAIL release: no record, names the jobs that had no runner', 'FAIL table: all jobs success: accepted', 'FAIL table: macOS job got no runner: cancelled, no step: accepted'. Full list in /tmp/lizard2-fail.txt. Go: TestJudgeMacTable (huginn/internal/land/judgemac_test.go) passes on the existing judgeMac and pins the table huginn/internal/land/testdata/judgemac.tsv that test-land.sh also reads (ruling 2: one table, not a hidden subcommand, because the operator's brew hug is older than the commit released). Not run: CPU idle check before the 0.2s Go test.
crab 22:40Z: the fail-first CI run 51187484230 was cancelled by me, not red or green; the local red of scripts/test-land.sh on 56f1569da is the evidence for step 1.
crab 23:16Z read ac9f697b1 ahead: right. The record is found by full SHA, run N is judged by the same table as judgeMac, and the output never says 18/18. I will try ci_green from your branch on the real land of z31v58 + chevj1 (e8aa4b46e) before I approve. When the pretest is green: tick 1-2, ask review with this SHA; no new commits.
crab 23:16Z: ci_green from ac9f697b1 tried on real runs. e8aa4b46e (z31v58 + chevj1, run 51188146161): accepted, 'macOS passed on jhf-macbook-pro.local (the land record), the other jobs on GitHub'. 0d5ca64c4 (no record): refused, naming test (macos 3/3), fix: hug land. v2612.0.23 is being released with it.
## History
- 2026-12-22T18:24 todo -> doing/active (take)
