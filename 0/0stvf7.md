---
id: 0stvf7
title: "A pig started by hand shows hug's widget too"
state: todo
type: bug
priority: ""
assignee: ["sheep"]
labels: ["team"]
rank: "zzzzzzzzzzzr"
created: 2026-12-25
updated: 2026-12-25
budget: "5.00"
---

## Goal
Every pig session in a hug project shows its name, task and context at the bottom, also one started with plain pig.

## Purpose
Jørgen 2026-12-25 23:06Z, with a picture of his own pig in this project: 'I don't see any hug information i.e. header/footer? Didn't you write that?' The extension is loaded, and hug calls the session kite, but pig/hug/extension.go draws only when HUG_USER is set (piginbox.TeamMember), which hug team run does and plain pig does not. r7pveh's goal says each PiG session.

## Principle
Drawing only: the name hug already gave the session is used for the title, status line and widget. The rules for team members (compaction at 256k, pokes, handover) stay with HUG_USER. With no task: one line, name and project. Nothing outside a folder with a hug board. His usage-pace extension draws its own status line and /usage: do not draw usage, and do not touch its line.

## Depends on

## Acceptance
- [ ] Test: a session without HUG_USER, named by hug, gets title, status and widget; one without a name or a board gets none
- [ ] Test: that session is not compacted, poked or restarted as a team member
- [ ] Live: plain pig in this project with usage-pace loaded shows both lines (capture in a note)

## Notes
