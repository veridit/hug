---
id: tyc8f8
title: "take refuses a task on a finished CI run and names no way out"
state: todo
type: bug
priority: ""
assignee: []
labels: ["team"]
rank: "zzzzzzzzzzzx"
created: 2026-12-26
updated: 2026-12-26
budget: "3.00"
---

## Goal
A refused take names a command that ends the wait, and a finished CI run holds nobody

## Purpose
ycsy7f stood ready but could be neither taken nor resumed; sheep had to ask crab

## Principle
The refusal names the command that works. No task is freed on a guess: an unknown run stays a wait

## Details
26 December: ycsy7f was given back while it waited with --ci, which left 'when ci run 51902736534 finished' in Depends on. The run had ended hours before. take: 'blocked ... unknown: CI run N is checked by hug team run, not by a read / fix: hug task show ID'; resume: 'todo/ready -> doing/active is not a move a command makes / fix: hug task take'. A loop. What worked: hug task dep ID --remove 'when ci run N finished'. Look at why hug team run did not end it on a todo task.

## Depends on

## Acceptance
- [ ] Test: take of a task held by a condition prints the dep --remove line for that condition as its fix, and the line works
- [ ] Test: hug team run ends a CI wait on a todo task when the run has finished, as on a doing one

## Notes
