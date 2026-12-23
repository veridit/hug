---
id: hbk29d
title: "Learn how jcode keeps an agent going, and give pig the same probe"
state: todo
type: spike
priority: "high"
assignee: []
labels: ["team"]
rank: "zzzzzzzzzzr8"
created: 2026-12-17
updated: 2026-12-17
parent: "g681hf"
---

## Goal
Find how jcode probes an idle agent (open todos, elapsed tasks, goal checks) and propose the same for pig through hug.

## Purpose
Jørgen 2026-12-17 20:43Z: jcode keeps its agent going with probes like 'you have 1 incomplete todo, continue or update'; a pig foreman needs that too, or it stops when a turn ends.

## Principle
Read jcode's source (github.com/1jehuang/jcode) and crab's own session for the real triggers and texts; do not guess. Propose the smallest hug version: which source of truth it checks (tasks, team plan, wake-ups), when it fires, and how it avoids nagging or paid loops.

## Details
Probes seen in crab's session: 'You have N incomplete todo(s). Continue working, or update the todo tool.' after a turn ends with open todos; 'Background task elapsed review' after 300 s; goal assessments in the todo tool; scheduled tasks resuming the session. Each probe costs a turn; count what they cost crab.

## Depends on

## Acceptance
- [ ] A note lists jcode's probes with trigger, text and source file, and what each cost crab in a sample day
- [ ] A proposal for pig via hug: what it checks, when it fires, how it stays cheap, approved by Jørgen

## Notes
