---
id: 0stvf7
title: "A pig started by hand shows hug's widget too"
state: "doing"
type: bug
priority: ""
assignee: ["sheep"]
labels: ["team"]
rank: "zzzzzzzzzzzr"
created: 2026-12-25
updated: 2026-12-25
budget: "5.00"
doing_since: "2026-12-25T19:11"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["sheep"]
---

## Goal
Every pig session in a hug project shows its name, task and context at the bottom, also one started with plain pig.

## Purpose
Jørgen 2026-12-25 23:06Z, with a picture of his own pig in this project: 'I don't see any hug information i.e. header/footer? Didn't you write that?' The extension is loaded, and hug calls the session kite, but pig/hug/extension.go draws only when HUG_USER is set (piginbox.TeamMember), which hug team run does and plain pig does not. r7pveh's goal says each PiG session.

## Principle
Drawing only: the name hug already gave the session is used for the title, status line and widget. The rules for team members (compaction at 256k, pokes, handover) stay with HUG_USER. With no task: one line, name and project. Nothing outside a folder with a hug board. His usage-pace extension draws its own status line and /usage: do not draw usage, and do not touch its line.

## Depends on

## Acceptance
- [x] Test: a session without HUG_USER, named by hug, gets title, status and widget; one without a name or a board gets none
- [x] Test: that session is not compacted, poked or restarted as a team member
- [ ] Live: plain pig in this project with usage-pace loaded shows both lines (capture in a note)

## Sessions
- 2026-12-25T19:11 session pig:01a2af71-74b9-7765-b592-19a7652d3592 by sheep from pig:hug-base-engineer-975b6a9b

## Notes


check 1: 1029bd2d3: TestShownNameOfAPlainSession, TestBoardRootIsFoundFromAFolderBelow, TestPlainSessionWidgetIsOneLineWithoutATask (huginn/piginbox/shown_test.go), red first at 8670ee683 (undefined Shown/BoardRoot/Project). Mutants killed: no board guard -> 'named, but no board: Shown = kite'; plain treated as member -> 'Shown = kite, true; want false'; no one-line gate -> 'got [kite, no task taken]'.
check 2: Gates untouched: compaction, restart, idle, poke (agent_end after showWho, turn_start) still follow piginbox.TeamMember/HUG_USER; a session shown by hand only reaches redraw() at agent_end then returns. TestShownNameOfAPlainSession asserts TeamMember is false for it and Shown's member=false. Not an extension-level test: pig/hug has no test harness (sdk not available here).
## History
- 2026-12-25T19:11 todo -> doing/active (take)
