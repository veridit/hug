---
id: 8svjjp
title: "The board line offers done on an approved task that has not landed"
state: "doing"
type: bug
priority: ""
assignee: ["panda"]
labels: ["team"]
rank: "zzzzzzzzzzzh"
created: 2026-12-25
updated: 2026-12-25
doing_since: "2026-12-25T03:55"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda"]
---

## Goal
A task in stage landing is never offered hug task done; the one who lands it is told to land it, others hear nothing.

## Purpose
2026-12-25 07:18Z crab's hook line said 'every check of sm4px7 holds ... Close it: hug task done sm4px7'. It was approved and not on main, so done would refuse.

## Principle
Same decision as task.Stage and MemberLanding; no second rule in the hook.

## Details
muninn/internal/recall/boardcue.go, the line 'every check of ID holds'. Stage landing came with ywbp42.

## Depends on

## Acceptance
- [ ] Test: with a task in landing, the coordinator hears hug land ID (once), a member hears nothing about done

## Notes


## History
- 2026-12-25T03:55 todo -> doing/active (take)
