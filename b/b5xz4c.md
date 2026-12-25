---
id: b5xz4c
title: "A running hug team run takes over the newly installed hug between sessions"
state: "doing"
type: bug
priority: ""
assignee: ["sheep"]
labels: ["team"]
rank: "zzzzzzzzzzz"
created: 2026-12-25
updated: 2026-12-25
parent: "ezjqqz"
doing_since: "2026-12-25T03:17"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["sheep"]
---

## Goal
After brew upgrade, a running hug team run uses the new hug from the member's next session on, without anyone restarting it.

## Purpose
2026-12-25 05:56Z: sheep and panda, started before v2612.0.44, were poked by their old run to ask for a review of nine approved tasks. They did, during the land, and none of the nine closed itself. Released fixes for the team reach members only when someone restarts them by hand.

## Principle
Exec the installed hug at a session boundary, never in the middle of a turn; same name, role, model and arguments. A failed exec keeps the old one running and says so.

## Details
huginn/internal/team/exec_unix.go execs pig; the supervising loop stays in the old process. 1szqpb handled the extension only. Windows: say what happens there.

## Depends on

## Acceptance
- [ ] Test: the binary at the hug path changes while a session runs; the next session is started by the new one with the same name, role, model and arguments
- [ ] Test: a missing or broken new binary leaves the member running on the old one, with one line that says so

## Notes


## History
- 2026-12-25T03:17 todo -> doing/active (take)
