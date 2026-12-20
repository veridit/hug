---
id: 9dks0z
title: "hug team run's message to the coordinator names the wrong sender"
state: todo
type: "bug"
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzy"
created: 2026-12-19
updated: 2026-12-19
parent: "g681hf"
---

## Goal
A message hug team run sends for a member (start failed, session ended) shows that member as its sender

## Purpose
g3j22b live check 2026-12-20: wren2's 'session ended' message arrived as 'hug msg from jhf (terminal)', so the coordinator cannot tell which member's run it is from the sender line

## Principle
The sender is who the message is about and from; set it the way hug msg reads it, not by guess

## Details
huginn/internal/team/run.go notifyCoordinator sets HUG_USER=NAME on top of os.Environ(); hug msg send still named jhf (terminal): find what it reads (harness, terminal detection).

## Depends on

## Acceptance
- [ ] Test (fail-first): notifyCoordinator's hug msg send is recorded with the member as sender
- [ ] Live: the next member run end shows 'hug msg from NAME'

## Notes
