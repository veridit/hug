---
id: bgkfat
title: "hug task uncheck ID N, and check refuses text that says not done"
state: todo
type: feature
priority: ""
assignee: []
labels: ["board"]
rank: "zzzzzzzzzwch"
created: 2026-12-10
updated: 2026-12-10
---

## Goal
A wrongly ticked check is unticked with one command, and 'check ID N "not yet ..."' refuses with a fix: line naming note.

## Purpose
2026-12-10: hugr ran 'hug task check atbme8 2' with a 'not yet' note, which ticked it; undoing needed hug task edit with a sed EDITOR.

## Principle
uncheck keeps the history (who, when, why) like strike; the refusal is a cheap word check, no model.

## Details
Evidence: atbme8 note 'CORRECTION' by hugr, 14:21Z.

## Depends on

## Acceptance
- [ ] Test: uncheck clears the tick and records who and why; show lists it
- [ ] Test: check with text starting 'not yet' or 'not done' refuses, fix: hug task note ID "..."

## Notes
