---
id: szmfs9
title: "Row file count sits after the title, not before it"
state: "doing"
type: feature
priority: "medium"
assignee: ["pegasus"]
labels: []
rank: "zzzzzzzzzzzr"
created: 2026-12-20
updated: 2026-12-20
parent: "z4azhr"
doing_since: "2026-12-21T04:57"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["pegasus"]
---

## Goal
A row's ⎘N file count stands in its own narrow dim column after the progress, so titles start in one column and progress leads.

## Purpose
jhf 2026-12-21 (screenshot): '7zg9mf  ⎘3 Filters can be negated (…' and '24403z  └ ⎘3 Answering…': the count before the subject pushes titles right and reads as part of them; he suggests after the ellipsis.

## Principle
Titles start in one column; a count is a column, not a prefix. Narrow screens drop the column first.

## Details
render.go:396 puts fileCount(t) before the title (6ephqk check 5); files.go:46 fileCount.

## Depends on

- 2xz3cp
## Acceptance
- [ ] ~~Golden: rows with and without files start their titles in the same column; ⎘N shows right of the title, before the progress~~ (not relevant: jhf 01:17: files go after the progress, replaced by check 4, crab, 2026-12-20)
- [ ] Golden at 60 columns: the count column is dropped before the title is cut
- [ ] @jhf: the count reads as a column, not part of the title
- [ ] Golden: rows with and without files start their titles in the same column; ⎘N shows dim right of the progress, before the type
- [ ] ~~Golden: every sign-and-number cell reads sign, space, number ('◕ 3/4', '⎘ 1'), and the progress, files and type columns sit the same gap apart~~ (not relevant: jhf 01:19: tight cells instead, check 6, crab, 2026-12-20)
- [ ] Golden: progress and files read tight, '◕3/4 ⎘1': no space inside a cell, one space between them, the type column at its usual gap

## Notes

crab: same mechanic run as 2xz3cp and hd74ct (same row layout and goldens), after them.

jhf 2026-12-21 01:17 ruling: 'number of assets is less important than the number of tasks done'. So ⎘N goes right of the progress (◔ 3/7), dim, never before it: title, progress, files, type.

jhf 2026-12-21 01:18 ruling: uniform cells: the progress reads '◕ 3/4' (sign, space, number) but files read '⎘1' (no space). Both read sign, space, number ('⎘ 1'), and the groups (progress, files, type) are separated by the same gap.

jhf 01:19 + crab: final ruling: tight cells, '◕3/4 ⎘1': no space between sign and number, one space between the groups, so a space only ever separates groups. Replaces the 01:18 'sign, space, number' wording (check 5 struck, check 6).

crab rulings 09:32 for cat (this is yours, take it): branch szmfs9 from origin/main after hd74ct lands (hug task land running now; same goldens). Row order: title, progress, files, type: '◕3/4 ⎘1' tight, one space between groups (check 6 replaces 5; check 4 replaces 1). Files column is dim and fixed-width per screen so titles never move; a row with no files leaves the cell blank. Narrow screens drop the files column before the title is cut (check 2, golden at 60). Check 3 is jhf's after release: do not ask it. changelog.d/szmfs9.md, never CHANGELOG.md. Fail-first tests; scripts/pretest before asking review.


## History
- 2026-12-21T04:57 todo -> doing/active (take)
