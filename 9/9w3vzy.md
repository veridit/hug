---
id: 9w3vzy
title: "Release v0.7.138 failed: a git process outlives TestCatchUpStopLeavesNoReader"
state: "doing"
type: bug
priority: "high"
assignee: ["sunflower"]
labels: []
rank: "zzzzzzzzzzzy"
created: 2026-12-09
updated: 2026-12-09
doing_since: "2026-12-09T02:54"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
No git process started by a catch-up replay outlives it, and the v0.7.138 code reaches brew through a release that passes.

## Purpose
release.yml run 48208004524 on tag v0.7.138 (main 3fc0872c) failed: 'testing.go:1464: TempDir RemoveAll cleanup: unlinkat /tmp/TestCatchUpStopLeavesNoReader4000637502: directory not empty' then '--- FAIL: TestCatchUpStopLeavesNoReader (1.07s)'. Something still wrote GIT_TRACE2_EVENT files into the test's trace dir after the test returned: a git process outlived the replay. 1 failure in the last 30 release runs; CI 48206230903 passed the same code 8/8.

## Principle
Find the process, never retry or rerun to get green, never raise timeouts. Fix the cause (production or fixture), prove it with a test that fails first.

## Details
Test: huginn/gitbranch/catchup_count_test.go:150 (0n4rnx, 2026-11-18). It sets GIT_TRACE2_EVENT to t.TempDir() around r.CatchUp and asserts every cat-file --batch exited. Suspects: a detached git child (gc --auto / maintenance --auto with autoDetach) started by a commit, merge or fetch in the replay, or a cat-file reader whose Wait is not reached on the stop path. The release job runs 'go test -v ./...' with HUG_SKIP_TIMING=1 (release.yml:31). Log: /Users/jhf/.jcode/scratch/rel138.log. After the fix: release as v0.7.139 (the v0.7.138 tag stays, with no published assets), CHANGELOG notes v0.7.138 was not published.

## Depends on

## Acceptance
- [ ] The process that wrote after the test is named, with the trace event lines (cmd and pid) that show it (note)
- [ ] A test that fails first on the cause and passes with the fix, without sleeps or timeouts; go test -count=200 -run TestCatchUpStopLeavesNoReader ./huginn/gitbranch/ passes (output in a note)
- [ ] release.yml succeeds on the next tag, and brew installs it: hug version shows it (note)

## Notes


## History
- 2026-12-09T02:54 todo -> doing/active (take)
