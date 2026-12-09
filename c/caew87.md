---
id: caew87
title: "v0.7.121: rewrite old evidence paths inside evidence files too?"
state: "done"
type: feature
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzxk"
created: 2026-12-06
updated: 2026-12-06
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-07T16:48"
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
- [x] Jørgen answers: leave evidence files as written, or rewrite old paths inside them too

## Questions
- 2026-12-07T15:43 question 1 by crab to jhf (check 1):
  When hug task import files moves Backlog evidence into the task, should it also rewrite old .backlog/evidence/ paths written inside those evidence files, or leave the files exactly as written (only the task's own links change)?
  answered 2026-12-07T15:59 by jhf:
    I don't understand this question. If we're importing something and the path evidence is just an arbitrary path inside the backlog, but when we're importing something from backlog, then of course we have to copy the thing and modify the path to it. And I don't understand the question what else is there to do? And it shouldn't be only evidence files. Because evidence is just one way of using backlog assets.

## Notes


check 1: Jørgen 15:47Z: rewrite the paths inside the copied files too, for any Backlog asset folder, not only evidence (filed as a follow-up).
follow-up a7gwcr builds it.
Reflection (open, 2026-12-07, crab): I asked about a design choice in the old code's terms (evidence as a record); he saw it from the user's goal: imported means paths point to the copy. Ask from the outcome.
## History
- 2026-12-07T15:43 todo -> doing/active (take with n7jbmx)
- 2026-12-07T15:43 doing/active -> doing/asked (ask)
- 2026-12-07T15:59 answered asked (check 1), by jhf, for crab (doing/asked -> doing/active):
  > When hug task import files moves Backlog evidence into the task, should it also rewrite old .backlog/evidence/ paths written inside those evidence files, or leave the files exactly as written (only the task's own links change)?
  I don't understand this question. If we're importing something and the path evidence is just an arbitrary path inside the backlog, but when we're importing something from backlog, then of course we have to copy the thing and modify the path to it. And I don't understand the question what else is there to do? And it shouldn't be only evidence files. Because evidence is just one way of using backlog assets.
- 2026-12-07T15:59 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5)
- 2026-12-07T16:48 crab read the answer: hug task check caew87 1 "Jørgen 15:47Z: rewrite the paths inside the copied files too, for any Backlog asset folder, not only evidence (filed as…"
- 2026-12-07T16:48 doing/active -> done (done); was doing_since: 2026-12-07T15:43; doing_with: n7jbmx
- 2026-12-09T12:54 answer 1 acknowledged by crab
