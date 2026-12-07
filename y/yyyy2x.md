---
id: yyyy2x
title: "Release v0.7.125: groups are tags; run hug upgrade on the real boards?"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzw"
created: 2026-12-07
updated: 2026-12-07
design_since: "2026-12-07T04:28"
design_asked_by: "crab"
design_question: "Shall I run hug upgrade on your real hug and seid-lang boards now (groups become tags, one revertible commit each, as tested on copies)?"
design_for: "jhf"
stage: "design"
---

## Goal
Jørgen decides whether crab runs hug upgrade on the real hug and seid-lang boards, turning groups into tags as tested on copies.

## Purpose
0r39a5 shipped in v0.7.125 (main 7ba06a01); the copies migrated cleanly, the real boards still have group: lines and lint will flag them as old-layout.

## Principle
Never change live data without Jørgen's yes; the copy is the rehearsal.

## Details
Copies (0r39a5 check 5): hug 16 grouped tasks in 9 groups -> 16 tags, files 697 = 697, a second run nothing to do; seid-lang 33 in 5 groups -> 33 tags. Each upgrade is one commit on the board's hug/tasks branch, so it can be reverted.

## Depends on

## Acceptance
- [ ] Jørgen answers yes (crab runs hug upgrade on both boards and notes the commits) or no

## Questions
- 2026-12-07T04:28 question 1 by crab to jhf (check 1):
  Shall I run hug upgrade on your real hug and seid-lang boards now (groups become tags, one revertible commit each, as tested on copies)?

## Notes


## History
- 2026-12-07T04:28 todo -> todo/design (ask)
