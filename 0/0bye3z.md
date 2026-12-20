---
id: 0bye3z
title: "A check can name who does it, so review need not guess from prose"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzw"
created: 2026-12-19
updated: 2026-12-19
parent: "z4azhr"
---

## Goal
Each acceptance check can carry an explicit party, and review and after-release decide own from that mark first, prose second

## Purpose
2k8hqd fixed cahk58's case with a text rule (possessive or coordinator + verb); 'Seid hands over ...' still counts as own and 'Go's race detector passes' counts as another's

## Principle
Structure over heuristics; old tasks without marks keep today's rules; the mark is plain text in the task file

## Details
huginn/internal/task/autoreview.go onlyOthersOpen/namesOtherParty, personq.go AddressesPerson, afterrelease.go personChecks

## Depends on

## Acceptance
- [ ] Test: a check written with a party mark for crab is left open while a member ticking its last unmarked check sends review
- [ ] Test: a check marked for the member itself keeps review from starting until ticked
- [ ] hug task help new and the worker role text name the mark

## Notes
