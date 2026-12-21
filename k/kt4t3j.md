---
id: kt4t3j
title: "Two forks of one role and model at once build into the same session id"
state: todo
type: feature
priority: ""
assignee: ["hugr"]
labels: ["cost","team"]
rank: "zzzzzzzzzzs8"
created: 2026-12-11
updated: 2026-12-11
parent: "ezjqqz"
---

## Goal
Concurrent hug team fork builds of one role+model each get their own base session; the base record is the only pointer.

## Purpose
finch's APPROVE of 2sc95z (k26kb5, 00:35Z): with a fake pig, two forks at once both build into one session id.

## Principle
Smallest fix: a per-build part in the session id, the record is the only pointer; this also gives --rebuild.

## Details
Not blocking 2sc95z. For: mechanic.

## Depends on

## Acceptance
- [ ] A test: two concurrent builds of one role and model end with two distinct session ids and one record pointing at the winner
- [ ] hug team fork --rebuild ROLE builds a fresh base and moves the record

## Notes
