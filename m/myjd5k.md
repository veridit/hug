---
id: myjd5k
title: "CI fetches Go modules with retries before go list"
state: "done"
type: feature
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzzn"
created: 2026-12-19
updated: 2026-12-19
parent: "ezjqqz"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab"]
done_at: "2026-12-19T13:43"
done_release: "v2612.0.0"
---

## Goal
A Go proxy blip during module download is retried in CI, so it never fails a shard

## Purpose
Run 50519761838 (agwrct), test (windows 6/8): go list failed on 'Get https://storage.googleapis.com/proxy-golang...' for segmentio/encoding; test-shards failed after it. No test ran. A rerun by hand costs a CI cycle and a judgment call each time.

## Principle
Tool, not doctrine: one 'go mod download' step with bounded retries before ci-shard.sh plan; never retry go test itself

## Details
ci.yml test job runs scripts/ci-shard.sh plan K N, which calls go list ./... and go test -list. Log: /Users/jhf/.jcode/scratch/crab-agwrct-win6.log line 241. Related: dn8m1e (runner queueing).

## Depends on

## Acceptance
- [x] ci.yml runs go mod download with up to 3 tries before ci-shard.sh plan, on every OS
- [x] A failing go test is still not retried (the step covers downloads only)

## Notes


crab: 2b4e5b09 (land merge), commit on branch myjd5k: ci.yml step 'Fetch modules (up to 3 tries)' after setup-go, before Vet and the shard plan; retries go mod download only. CI 50523760695.
check 1: main 2b4e5b09 ci.yml:57-65 'Fetch modules (up to 3 tries)' loops go mod download x3, before the shard plan; CI run 50523760695: the step concluded success:15 (every job of every OS that has it)
check 2: The loop wraps only 'go mod download' (ci.yml:63-65); go test steps unchanged, no retry around them; scripts/land still says never rerun a red job
landed 9b1c077 on main 2026-12-19: ci: fetch Go modules with up to 3 tries before a shard plans (myjd5k)
shipped in v2612.0.0 (9b1c077)
## History
- 2026-12-19T13:30 todo -> doing/active (take with a4zj2d)
- 2026-12-19T13:43 doing/active -> done (done); was doing_since: 2026-12-19T13:30; doing_with: a4zj2d
