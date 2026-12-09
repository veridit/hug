---
id: edevmf
title: "Stale step: an acted-on answer or a parent's answer is not asked again"
state: "doing"
type: feature
priority: ""
assignee: ["crocodile"]
labels: []
rank: "zzzzzzzzzzzw"
created: 2026-12-09
updated: 2026-12-09
doing_since: "2026-12-09T22:43"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
A stale task's step never asks for what is already done: an answer the holder noted after, or a confirmation given on its parent.

## Purpose
fxd9xd live check 9 (2026-12-09): ta6fy6 said 'jhf answered 11-25; act on it' though crab noted after it (13:02 vs 10:23); hya1st and 32ym01 said 'ask jhf check 3' though Jørgen said yes to the same on parent a2k4r5 check 1. Jørgen: don't ask the same question in two tickets.

## Principle
Use what the board already records: the holder's own write after an answer means it was acted on; a person's tick on a release parent whose check names the child's confirmation counts. No new fields.

## Details
huginn/internal/task/stale.go staleStep: personAnswer takes the newest answer regardless of the holder's later writes; the ask step reads only the task's own checks. Evidence: scratch/fxd9xd-live9.txt lines for ta6fy6, hya1st, 32ym01.

## Depends on

## Acceptance
- [ ] A task whose holder noted after a person's answer gets 'say where it stands', not 'act on it' (test)
- [ ] A child whose person-check is confirmed on its parent's ticked check is not asked again (test, and the rule for which parent checks count written in Details)
- [ ] CI 8/8; mutants of both rules killed

## Notes


## History
- 2026-12-09T22:43 todo -> doing/active (take)
