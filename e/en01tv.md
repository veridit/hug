---
id: en01tv
title: "sync repeats two git calls in one pass"
state: "doing"
type: feature
priority: ""
assignee: ["sheep"]
labels: ["cli"]
rank: "zzzzzzzzzzzy"
created: 2026-12-25
updated: 2026-12-25
doing_since: "2026-12-25T12:19"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["sheep"]
---

## Goal
hug task sync asks rev-parse --show-toplevel twice and rev-parse refs/remotes/origin/main twice (verify, and verify --quiet) in one pass.

## Purpose
sync runs 291 times in the cli tests at 25 git each; two repeats are small but free.

## Principle
Ask once per command (gitbranch.WithPaths already does for paths); no behaviour change.

## Details
Seen with a git shim and full args in a scratch repo with a remote (hptg9a note, sheep 2026-12-25). Not built: filed only.

## Depends on

## Acceptance
- [ ] hug task sync in a repo with a remote starts one rev-parse --show-toplevel and one rev-parse of refs/remotes/origin/main (a test counts them)

## Notes


## History
- 2026-12-25T12:19 todo -> doing/active (take)
