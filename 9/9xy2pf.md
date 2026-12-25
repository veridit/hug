---
id: 9xy2pf
title: "The check before a review catches a stale embedded PiG extension copy"
state: "doing"
type: bug
priority: ""
assignee: ["sheep"]
labels: ["land"]
rank: "zzzzzzzzzzzz"
created: 2026-12-25
updated: 2026-12-25
parent: "ezjqqz"
doing_since: "2026-12-25T01:32"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "1.50"
held_by: ["sheep"]
---

## Goal
A changed extension file without its regenerated copy in cmd/hug fails ./internal/repocheck, which every review runs.

## Purpose
The land of five tasks on 2026-12-25 05:31Z went red on Windows after 5 minutes: TestPigExtensionCopy lives in cmd/hug, which nobody ran because no file there had changed.

## Principle
One copy check, not two: move it, or share it.

## Details
cmd/hug/apps_pigext_test.go:351 (copies huginn/piginbox, huginn/guard). Same question for other generated copies in the repo.

## Depends on

## Acceptance
- [ ] A changed huginn/piginbox/widget.go with no regenerated copy fails ./internal/repocheck, with its fix line (test or mutant noted)
- [ ] Every generated or copied file in the repo is listed in a note with the check that guards it; the unguarded ones are covered by repocheck too

## Notes


## History
- 2026-12-25T01:32 todo -> doing/active (take)
