---
id: g7db6z
title: "hug records each successful task touch: time, session, task"
state: "doing"
type: feature
priority: ""
assignee: ["sheep"]
labels: ["cost"]
rank: "zzzzzzzzzzqj"
created: 2026-12-11
updated: 2026-12-11
parent: "ezjqqz"
doing_since: "2026-12-25T01:43"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["sheep"]
---

## Goal
Every successful hug task command writes a touch (time, harness session, task, command) so cost and activity read facts, not command text.

## Purpose
finch's fg2ngt AMEND (tb1bkj, 2026-12-11 08:12Z): cost per task guesses touches from bash text; words in a message read as a touch, refused takes count, ids that are not tasks get cost.

## Principle
hug states what happened; nothing is inferred from a command's text or exit status (same rule as the snn616 marker). Past logs keep fg2ngt's reading; new ones use touches.

## Details
For: wren after fg2ngt. Where: one append-only log per machine beside hug's data. fg2ngt reads touches when present.

## Depends on

## Acceptance
- [ ] A test: take, check, note, done each write one touch; a refused command writes none
- [ ] fg2ngt cost for a task touched after this lands comes from touches only (test)

## Notes


## History
- 2026-12-25T01:43 todo -> doing/active (take)
