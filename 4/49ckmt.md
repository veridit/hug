---
id: 49ckmt
title: "hug team reads the board's hug.toml, not one in the project root"
state: "doing"
type: feature
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzzx"
created: 2026-12-25
updated: 2026-12-25
parent: "g681hf"
doing_since: "2026-12-25T14:35"
doing_with: "z64afg"
stage: "review"
model: "claude-opus-5-6"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab"]
review_by: "sheep"
review_since: "2026-12-25T14:36"
---

## Goal
The foreman takes the coordinator's name, and role texts name the coordinator and owner, in a real project.

## Purpose
Trial 2026-12-25, v2612.0.52: hug team run foreman on a board with coordinator magpie started as lion. team.go coordinator() and owner() read ROOT/hug.toml; the board's is ROOT/.hug/tasks/hug.toml. The tests wrote it in the root, so they passed.

## Principle
One function gives the board folder, used by every reader in the team package. Tests put hug.toml where hug puts it.

## Depends on

## Acceptance
- [x] Test: with hug.toml only in .hug/tasks, the foreman starts as the coordinator, and the texts name coordinator and owner
- [ ] Live: the trial project's foreman starts as magpie

## Notes


Fix at 574338b7e6e6ca908d558ffe27556cf3e5929052, branch crab-teamtoml. Red first: with the tests' hug.toml moved to .hug/tasks (writeBoardToml), 8 tests fail on the old code (team 50 s). Green: huginn/internal/team 50.8 s, huginn/run 4.2 s.
## History
- 2026-12-25T14:35 todo -> doing/active (take with z64afg)
- 2026-12-25T14:36 doing/active -> doing/review (review)
