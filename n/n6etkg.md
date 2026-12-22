---
id: n6etkg
title: "Overview: the reason line hangs from its row's tree mark, not under the id"
state: "doing"
type: feature
priority: "medium"
assignee: ["swan"]
labels: ["tui","paper-cut","plan"]
rank: "00000006"
created: 2026-12-22
updated: 2026-12-22
parent: "z4azhr"
doing_since: "2026-12-22T13:10"
stage: "review"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["swan"]
review_by: "crab"
review_since: "2026-12-22T14:23"
---

## Goal
The line under a focused waiting row sits in the title column's tree, and the epic and tag lines run through it unbroken.

## Purpose
jhf 2026-12-22 16:52Z, 2qbtmw's row in WAITING: '└─ waiting on release' starts under the id and cuts the │ lines of its epic and #tag, though it belongs to that row

## Principle
One tree, one alignment rule: sub-information is one level below its row. The marks of the levels above continue (│, or blank after └). No extra row, same words and colours.

## Details
Code: waitrow.go noteRow (indent = rowHead, '└─ '), called from render.go in three places; the row's marks come from group.go tree/treeCols. Wanted:
> 2qbtmw   │ ├ plan · Overview: the first ├/└ gro…
           │ │ └ waiting on release v2612.0.21 …
  apqx10   │ ├ plan · Progress counts skip …
A last child (└) leaves blank below itself: '│   └ waiting on …'. A row with no tree mark: '└ ' at the title column. Narrow widths: the reason is cut first, 'since' stays right.

## Depends on

## Acceptance
- [x] Fail-first golden: a focused waiting row inside epic and #tag shows │ │ └ reason, every │ above and below meeting it
- [x] Goldens: a last child (└), a row directly under an epic, and a row with no tree mark
- [x] Test: at 80 and 180 columns the reason line fits one row and 'since' stays at the right edge
- [ ] Jørgen sees the reason line follow the tree after release

## Notes

crab: also add vdfa5h's attached test (vdfa5h_test.txt) as huginn/internal/tui/vdfa5h_test.go in this branch and tick vdfa5h check 2.

crab 17:10Z rulings: branch from origin/main. Draw the note from the row's own tree mark (group.go tree/treeCols), so rows and reason line cannot disagree: levels above continue as │ (blank after └), then '└ ' and the reason. One helper for all three noteRow callers in render.go; the task page and the board view stay as they are unless they draw the same tree. Fail-first golden first. Also add vdfa5h's attached vdfa5h_test.txt as huginn/internal/tui/vdfa5h_test.go and tick vdfa5h check 2 with it. changelog.d/n6etkg.md. Queued lands do not touch waitrow.go or group.go. A macOS job cancelled with 0 steps is crab's to rerun: no empty commits for it.


swan: fail-first 0459cad97 pushed to ci/n6etkg-failfirst, run 51119474323: red, ubuntu 2/4 and windows 2/8 fail: 'n6etkg_test.go:80: differs from testdata/n6etkg/reason-120x40.txt' (--- FAIL: TestReasonLineHangsFromItsRowsTreeMark); macos 2/3 and 3/3 cancelled (crab's to rerun). The golden is the WAITING section for T1/T2 (inside Epic and #team), U1/U2 (directly under the epic), Solo (no mark); ids normalised to titles, clock to HH:MM. Fix in progress locally (noteLead/treeShown in waitrow.go, one noteRow(t,width,rc,compact) for the 3 callers); machine load is 100+, so I wait to run the package tests.
check 1: TestReasonLineHangsFromItsRowsTreeMark: red on fail-first 0459cad97 (run 51119474323, ubuntu 2/4 + windows 2/8 'differs from testdata/n6etkg/reason-120x40.txt'), green on 4033f069f (run 51130629225)
check 2: same golden holds T2/U2 (└ last child: '│   └ waiting…', '  └ waiting…'), U1 (directly under epic: '│ └ …'), Solo (no mark: '└ ' at the title column), run 51130629225
check 3: TestReasonLineFitsAndSinceStaysRight (80 and 180, line width == screen width, since at the edge, reason cut at 80) and TestReasonLineInANarrowBoardColumn (30), run 51130629225
## History
- 2026-12-22T13:10 todo -> doing/active (take)
- 2026-12-22T14:23 doing/active -> doing/review (review: swan ticked the last own check)
- 2026-12-22T14:23 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-22T14:23 review 1 acknowledged by crab
