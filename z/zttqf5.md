---
id: zttqf5
title: "CI installs go.mod's toolchain version, so no job downloads Go mid-run"
state: "done"
type: bug
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzxlh"
created: 2026-12-20
updated: 2026-12-20
parent: "z4azhr"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab"]
done_at: "2026-12-20T12:30"
---

## Goal
setup-go installs the toolchain line of go.mod (go1.26.11), so go never switches toolchains and fetches from proxy.golang.org during a job

## Purpose
run 50653073060 test (macos 3/3) failed in setup-go: go 1.26.4 switched to toolchain go1.26.11 and the sum.golang.org check timed out; test-shards failed after it. Infrastructure, not code, and it can recur on any job

## Principle
One source of truth (go.mod's toolchain line); fix every setup-go in ci.yml and release.yml; no blind reruns

## Details
ci.yml:79 and :189, release.yml:16 use go-version-file: go.mod, which reads the go line (1.26.4). Read the toolchain line in a step (shell: bash, Windows too) and pass go-version.

## Depends on

## Acceptance
- [x] every job's go version line prints go1.26.11 straight from setup-go, with no toolchain download (CI log)
- [x] a test or script check fails when a workflow uses setup-go without the toolchain version

## Notes

crab: on main 2d8882f0495d2c4bd8fbb7f42375678740dfc1b4 (CI 50655008902).

landed 4985d22 on main 2026-12-20: CI: setup-go installs go.mod's toolchain version, never a mid-job download…

shipped in v2612.0.11 (4985d22)

check 1: CI run on 2d8882f0 (ci/crab-zttqf5-land): all 16 test and bench jobs print go1.26.11 from setup-go, no toolchain@ download line in any log

check 2: scripts/test-ci-shard.sh: 'every setup-go installs go.mod's toolchain' and 'no workflow uses go-version-file' FAIL on the old workflows, PASS on 2d8882f0


check 1: CI run on 2d8882f0 (ci/crab-zttqf5-land): all 16 test and bench jobs print go1.26.11 from setup-go, no toolchain@ download line in any log
check 2: scripts/test-ci-shard.sh: 'every setup-go installs go.mod's toolchain' and 'no workflow uses go-version-file' FAIL on the old workflows, PASS on 2d8882f0
## History
- 2026-12-20T12:30 todo -> doing/active (take with a4zj2d)
- 2026-12-20T12:30 doing/active -> done (done); was doing_since: 2026-12-20T12:30; doing_with: a4zj2d
