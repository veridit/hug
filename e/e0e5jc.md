---
id: e0e5jc
title: "A CI wake on a red run names the failed jobs"
state: todo
type: feature
priority: ""
assignee: []
labels: ["land","team"]
rank: "zzzzzzzzzzv1"
created: 2026-12-20
updated: 2026-12-20
parent: "g681hf"
---

## Goal
When hug wakes a member on a finished CI run that failed, the message names the failed jobs and the log command

## Purpose
vffcwm: Herder's CI follow-up names the failing checks; h31csj's wake says only 'completed: failure on SHA', so the member reads CI itself

## Principle
One gh call for the jobs, only on a failure; the message ends with a fix: line

## Details
huginn/internal/team/ci.go ci() and ciStep text.

## Depends on

- h31csj
## Acceptance
- [ ] fake gh: a failed run's wake lists the failed job names and 'fix: gh run view RUN --log-failed' (test)

## Notes
