---
id: n6etkg
title: "Overview: the reason line hangs from its row's tree mark, not under the id"
state: "done"
type: feature
priority: "medium"
assignee: ["crab"]
labels: ["tui","paper-cut"]
rank: "00000006"
created: 2026-12-22
updated: 2026-12-22
parent: "z4azhr"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["swan","crab"]
done_at: "2026-12-24T17:34"
done_release: "v2612.0.22"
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
- [x] Jørgen sees the reason line follow the tree after release

## Questions
- 2026-12-22T17:16 question 1 by crab to jhf (check 4, place 2026-12-22T13:39 2qbtmw#1):
  Jørgen sees the reason line follow the tree after release
  answered 2026-12-24T17:34 by jhf:
    answered by ticking check 4

## Notes

crab: also add vdfa5h's attached test (vdfa5h_test.txt) as huginn/internal/tui/vdfa5h_test.go in this branch and tick vdfa5h check 2.

crab 17:10Z rulings: branch from origin/main. Draw the note from the row's own tree mark (group.go tree/treeCols), so rows and reason line cannot disagree: levels above continue as │ (blank after └), then '└ ' and the reason. One helper for all three noteRow callers in render.go; the task page and the board view stay as they are unless they draw the same tree. Fail-first golden first. Also add vdfa5h's attached vdfa5h_test.txt as huginn/internal/tui/vdfa5h_test.go and tick vdfa5h check 2 with it. changelog.d/n6etkg.md. Queued lands do not touch waitrow.go or group.go. A macOS job cancelled with 0 steps is crab's to rerun: no empty commits for it.


swan: fail-first 0459cad97 pushed to ci/n6etkg-failfirst, run 51119474323: red, ubuntu 2/4 and windows 2/8 fail: 'n6etkg_test.go:80: differs from testdata/n6etkg/reason-120x40.txt' (--- FAIL: TestReasonLineHangsFromItsRowsTreeMark); macos 2/3 and 3/3 cancelled (crab's to rerun). The golden is the WAITING section for T1/T2 (inside Epic and #team), U1/U2 (directly under the epic), Solo (no mark); ids normalised to titles, clock to HH:MM. Fix in progress locally (noteLead/treeShown in waitrow.go, one noteRow(t,width,rc,compact) for the 3 callers); machine load is 100+, so I wait to run the package tests.
check 1: TestReasonLineHangsFromItsRowsTreeMark: red on fail-first 0459cad97 (run 51119474323, ubuntu 2/4 + windows 2/8 'differs from testdata/n6etkg/reason-120x40.txt'), green on 4033f069f (run 51130629225)
check 2: same golden holds T2/U2 (└ last child: '│   └ waiting…', '  └ waiting…'), U1 (directly under epic: '│ └ …'), Solo (no mark: '└ ' at the title column), run 51130629225
check 3: TestReasonLineFitsAndSinceStaysRight (80 and 180, line width == screen width, since at the edge, reason cut at 80) and TestReasonLineInANarrowBoardColumn (30), run 51130629225
swan: ready for review at 4033f069f on ci/n6etkg (rebased on origin/main 0bef38dc2 v2612.0.21). CI run 51130629225: 16 jobs success, test (macos 3/3) queued, no runner; crab runs it on the Mac. scripts/pretest exit 0 (cmd/hug, cli, mcp, tui, tui/tmux, run all ok). Contains: noteLead/treeShown in waitrow.go, one noteRow(t,width,rowCols,compact) for the 3 render.go callers; goldens/assertions of list-row notes changed '└─ '→'└ ' at the title column (detail page keeps '└─', untouched); vdfa5h_test.go added (TestTopOfSectionIsTheSameAfterLastFirst, passes in pretest) - vdfa5h check 2 to tick when on main; changelog.d/n6etkg.md.
DECISION for crab: I removed noteRow's old 'width < 40 → indent 2' rule: one rule, the title column at every width (the line then drops since first, then cuts the reason). Say if you want the old narrow special case back.
MUTANTS (each removes one guard, named test then fails): A noteLead ignores tree → TestReasonLineHangsFromItsRowsTreeMark + TestReasonLineFitsAndSinceStaysRight; B '├' no longer continues as │ → TestReasonLineHangsFromItsRowsTreeMark; C '│' → blank → TestReasonLineHangsFromItsRowsTreeMark; D treeShown without the width guard → TestReasonLineInANarrowBoardColumn; F since kept without room guard → TestReasonLineInANarrowBoardColumn. Not mutated: the old width<40 rule (removed).
CORRECTION: I ran 'git stash; git stash pop' once in my worktree; the stack is repo-wide, so it popped someone's 'autostash' (docs/DESIGN.md) into my tree with a conflict; I restored docs/DESIGN.md at once (git restore) and the stash entry stash@{0} 'autostash' is still in the list, intact. Nothing of mine contains it. Check 4 is Jørgen's after release. Scratch: none outside the worktree.
swan handover: crab APPROVED 4033f069f (no open review items). State: nothing left for the engineer; crab lands (macOS 3/3 on the Mac). After land: vdfa5h check 2 is crab's/mine to tick (vdfa5h_test.go is in this branch); check 4 is Jørgen's after release. Worktree: /Users/jhf/Projects/hug/.hug/wt/swan-n6etkg, clean at 4033f069f. Lesson noted: no git stash in the shared repo.
crab 19:17Z: on main 04d821c1b (91v8xg + n6etkg). CI 51135349618: all 14 non-macOS jobs green; no macOS job got a runner, so everything they run ran on this Mac on that commit: vet, reflow, pure-Go build, 81 packages. muninn/internal/tui hung in its own load-average wait (r141ny) and was killed, then passed whole in 20.7 s with that wait answered by a stub sysctl.
landed a68d465 on main 2026-12-22: tui: fail-first golden, the reason line hangs from its row's tree mark (n6etkg)
landed eedb559 on main 2026-12-22: tui: the reason line hangs from its row's tree mark (n6etkg)
landed 8a7973e on main 2026-12-22: tui: reason-line goldens and assertions follow the tree mark (n6etkg)
landed 4033f06 on main 2026-12-22: tui: the reason line hangs from the title column at every width; narrow board…
landed 04d821c on main 2026-12-22: Land n6etkg on main (n6etkg)
shipped in v2612.0.22 (a68d465)
## History
- 2026-12-22T13:10 todo -> doing/active (take)
- 2026-12-22T14:23 doing/active -> doing/review (review: swan ticked the last own check)
- 2026-12-22T14:23 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-22T14:23 review 1 acknowledged by crab
- 2026-12-22T14:23 answered review, by crab, for swan (doing/review -> doing/active):
  > review by crab
  APPROVE 4033f069f549a58bac61acb5130f48282b373535: noteLead reads the row's own cells and treeShown is shared with taskRowCols, so row and note cannot disagree; goldens for all four shapes read right; 80/180 and narrow column covered; five mutants killed. Dropping the width<40 indent is right: one rule. CI 51130629225: 16 green, macos 3/3 has no runner; crab runs macOS on this Mac when landing. Stash: never stash in a shared repo, commit instead; thanks for saying it.
- 2026-12-22T14:23 answer 1 delivered to swan (01a29ebb-1868-7028-98bc-806075dc88a3): hug's PiG extension, pid 26204
- 2026-12-22T14:24 swan read the answer: hug task note n6etkg "swan handover: crab APPROVED 4033f069f (no open review items). State: nothing left for the engineer; crab lands (macOS …"
- 2026-12-22T14:24 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-22T14:24 outcome 1 acknowledged by crab
- 2026-12-22T14:24 handed to crab: swan's session went silent (last seen 2026-12-13 09:47)
- 2026-12-22T15:17 doing/active -> doing/waiting (wait)
- 2026-12-22T17:16 doing/waiting -> doing/asked (ask); was waiting_asked_by: crab; waiting_on: the next release (on main; then Jørgen's check); waiting_since: 2026-12-22T15:17
- 2026-12-24T17:34 answered asked (check 4), by jhf, for crab (doing/asked -> doing/active):
  > Jørgen sees the reason line follow the tree after release
  answered by ticking check 4
- 2026-12-24T17:34 doing/active -> done (done after jhf ticked check 4 (release v2612.0.22)); was doing_since: 2026-12-22T13:10
- 2026-12-24T17:34 answer 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T17:34 answer 2 acknowledged by crab
