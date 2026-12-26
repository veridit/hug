---
id: 9psaxv
title: "A finished task in todo cannot be closed while another task is stale"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzy"
created: 2026-12-25
updated: 2026-12-25
---

## Goal
Closing finished work is never blocked by the rule that holds back new work.

## Purpose
orangutan 2026-12-26 01:32Z (bnh2ae): a script closing finished tasks in Seid passed over the take refusal. hug task done on a todo task says 'todo -> done is not a move a command makes', fix: take it first (tried on a scratch board); take exits 3 while the taker holds a doing task untouched for 24 hours.

## Principle
The 24 hour rule stays for new work. Closing needs every check ticked, as today. No new flag.

## Details
Candidate: the 24 hour rule and the one-task-in-doing rule let take through when every check of the taken task is ticked, or done closes such a todo task itself with --model. Asked orangutan whether this was the script's case: read the answer before building.

## Depends on

## Acceptance
- [ ] Test: with a stale doing task, a todo task whose checks are all ticked can be closed with the commands its fix lines name
- [ ] Test: with a stale doing task, taking a todo task with an open check is refused as today, exit 3

## Notes
