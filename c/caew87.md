---
id: caew87
title: "v0.7.121: rewrite old evidence paths inside evidence files too?"
state: "doing"
type: feature
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzzk"
created: 2026-12-06
updated: 2026-12-06
doing_since: "2026-12-07T15:43"
doing_with: "n7jbmx"
stage: "asked"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
asked_since: "2026-12-07T15:43"
asked_by: "crab"
asked_check: "1"
asked_what: "When hug task import files moves Backlog evidence into the task, should it also rewrite old .backlog/evidence/ paths written inside those evidence files, or leave the files exactly as written (only the task's own links change)?"
asked_for: "jhf"
---

## Goal
Jørgen decides whether hug task import files also rewrites .backlog/evidence/ paths written inside attached evidence files.

## Purpose
v0.7.121 (h8ymea) rewrites citations in task files only; evidence files are left as written because they are a record. On the seid copy 4 evidence files cite 9 old paths, 48 mentions in all.

## Principle
Evidence is a record and stays byte-exact unless Jørgen says otherwise; one rule for every repo.

## Details
Shipped 15b72f10. Seid copy numbers in h8ymea notes (dromedary 19:12Z). The Seid agent can now run: hug task import files .backlog/evidence --cite .backlog/evidence (dry run first). 12 citations stay for Seid to fix: 9 to TASK-1960/*.md never in .backlog/evidence, 3 to TASK-1958 (no ticket).

## Depends on

## Acceptance
- [ ] Jørgen answers: leave evidence files as written, or rewrite old paths inside them too

## Questions
- 2026-12-07T15:43 question 1 by crab to jhf (check 1):
  When hug task import files moves Backlog evidence into the task, should it also rewrite old .backlog/evidence/ paths written inside those evidence files, or leave the files exactly as written (only the task's own links change)?

## Notes


## History
- 2026-12-07T15:43 todo -> doing/active (take with n7jbmx)
- 2026-12-07T15:43 doing/active -> doing/asked (ask)
