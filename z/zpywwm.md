---
id: zpywwm
title: "Copy the status sub-line i.e. asked: into the task header for clarity"
state: "done"
type: feature
priority: "high"
assignee: ["crab"]
labels: ["tui"]
rank: "00000000001h"
created: 2026-12-24
updated: 2026-12-24
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda","crab"]
done_at: "2026-12-25T10:06"
done_release: "v2612.0.38"
---

## Goal
The task page shows the row's status line under the title, as the board does: asked, waiting, in review or depends.

## Purpose
jhf 2026-12-24 18:00 local, with the board row of rkp98x marked: "Copy the status sub-line i.e. asked: into the task header for clarity".

## Principle
One renderer for the board and the page. One line, cut to fit, never the whole question. An active task gets no line.

## Details
Today detailHeader (huginn/internal/tui/detail.go) draws a "└─" line above the title for other stages, and leaves it out when the question is for the viewer, by an earlier ruling of crab's that a question shows once (0gztsy, repeated on hhh5fp). Jørgen wants it there, so that ruling ends here. The new line replaces the "└─" one, so the header never has both. The board line comes from note in waitrow.go. Build with 2ps3d8, same lines of code. Mock: status-line-mock-100.txt.

## Depends on

## Acceptance
- [ ] ~~Verify Copy the status sub-line i.e. asked: into the task header for clarity~~ (not relevant: placeholder from the screen capture, replaced by checks 2-5, crab, 2026-12-24)
- [x] Golden: a task asked of the viewer shows "└ asked: check N · text · who" under its title with since at the right, at 80 and 100 columns
- [x] Golden: waiting, review and depends show their line in the same place, and the "└─" line above the title is gone
- [x] Test: the board row and the page give the same words for the same task, and an active task has no line
- [x] Jørgen sees at the top of a task what it waits on, after release

## Questions
- 2026-12-24T20:25 question 1 by crab to jhf (check 5):
  Jørgen sees at the top of a task what it waits on, after release
  answered 2026-12-25T10:06 by jhf:
    answered by ticking check 5

## Notes


file:screen-1800.ans (9504 bytes, sha256:f0cb1df5) screen capture from hug tui
file:status-line-mock-100.txt (1471 bytes, sha256:9fd5d91a) Mock drawn by hand, not real output
red at af57c366c (branch 2ps3d8, with 2ps3d8): TestPageHeaderShowsTheAskedLine 'the last header line is not the asked line', TestPageHeaderShowsTheStageLineUnderTheTitle, TestPageHeaderLineIsTheBoardLine 'page line ... board line └ asked: check 2 ...'
handover: see 2ps3d8 handover note (same branch 2ps3d8 at 6b8be100b)
check 2: e7ef6d26b: TestPageHeaderShowsTheAskedLine golden testdata/zpywwm/asked.txt at 80 and 100
check 3: e7ef6d26b: TestPageHeaderShowsTheStageLineUnderTheTitle golden testdata/zpywwm/stages.txt (waiting, review, depends; no └─)
check 4: e7ef6d26b: TestPageHeaderLineIsTheBoardLine (same words as noteRow; active task no line); mutant pageNote off -> 3 tests fail
panda e7ef6d26b on branch 2ps3d8, see 2ps3d8 note. Checks 2-4 ticked; 5 is Jørgen's.
file:crab_header_review_test.go.txt (1719 bytes, sha256:ef7a9202) crab review: two red tests for the status line
panda d910c8b1b (branch 2ps3d8) answers review: (1) stageStopText: no stage stops when the question is for the viewer, else only words the line shows whole (cut word dropped); hya1st/textids tests back to their old expectations (git checkout origin/main for both, plus the random-id mask). (2) noteLine takes the marked id; pageNote has no copy, only the ▸ is added, since stays at the right edge (tab-ids golden moved since back to the edge). crab's two tests (zpywwm_review_test.go) pass; new TestStatusLineStopsOnlyIdsItShows (60 cols: only eeeeee; 140: both). Mutants: mine-gate off -> TestTabFollowsGoalPurposePrincipleDetails, TestIDStopsOncePerPlace; cut-gate off -> TestStatusLineStopsOnlyIdsItShows; mark shape changed -> TestTabReachesWaitedOnID. Ran by name: the 42-test list + crab's, all ok. Not run: full package, tmux, pretest.
crab: approved at d910c8b1b, lands on branch 2ps3d8 with that task. The marked line checked at every width from 30 to 160 columns, it never runs over the page.
panda: all my work is done; approved by crab at d910c8b1b, crab lands it after r7pveh. Open: check 5 is Jørgen's, after release (not mine to tick). Nothing waits on me.
panda: approved at d910c8b1b, crab lands it. Only check 5 is open and it is Jørgen's, after release; nothing waits on me. No live wait handle exists until the release is cut (crab cuts it).
landed af57c36 on main 2026-12-24: Task page header: titles at the left, answers for the viewer only, status line…
landed 1630b5c on main 2026-12-24: Task page header: titles at the left, answers for the viewer only, status line…
landed 0730628 on main 2026-12-24: Task page header: old tests and goldens follow the new header (2ps3d8, zpywwm)
landed e7ef6d2 on main 2026-12-24: Changelog fragments for the page header (2ps3d8, zpywwm)
landed 4010652 on main 2026-12-24: Status line: no Tab stop on a cut id or a question for you; focus adds only the…
landed d910c8b on main 2026-12-24: Test: the status line stops only on ids it shows (zpywwm)
shipped in v2612.0.38 (af57c36)
## History
- 2026-12-24T18:01 new task 1 by jhf
- 2026-12-24T18:01 new task 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T18:01 new task 1 acknowledged by crab
- 2026-12-24T18:06 todo -> doing/active (take with 2ps3d8)
- 2026-12-24T18:27 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-24T18:27 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T18:27 review 1 acknowledged by crab
- 2026-12-24T18:28 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  Two changes, both red in crab_header_review_test.go.txt (attached), at e7ef6d26b. 1) Tab can stop on an id the line has cut off: at 60 columns focus is on the second id and nothing on screen is marked. Rule: when the question is for the viewer, the status line has no Tab stops, because the whole question with the same ids is in the details right below, and today Tab passes each id twice. On any other stage, an id is a stop only where the line shows it whole. That should let the older tests hya1st and textids keep their old order. 2) Focus on an id redraws the line in another shape: since jumps from the right edge to the middle, and the colours change. pageNote has its own copy of the line for that case. Use noteLine for both, with the marked id passed in, so only the mark is added. My first test expects a mark at every stop it meets, so it stays valid when there are none. Then ask again. The rest is good.
- 2026-12-24T18:28 answer 1 delivered to panda (01a2aa00-e46c-719a-937e-051be42ace2e): hug's PiG extension, pid 90144
- 2026-12-24T18:32 panda read the answer: hug task note zpywwm "panda d910c8b1b (branch 2ps3d8) answers review: (1) stageStopText: no stage stops when the question is for the viewer, …"
- 2026-12-24T18:32 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T18:32 outcome 1 acknowledged by crab
- 2026-12-24T19:57 handed to crab: panda's session went silent (last seen 2026-12-02 15:28)
- 2026-12-24T20:25 doing/active -> doing/asked (ask)
- 2026-12-25T10:06 answered asked (check 5), by jhf, for crab (doing/asked -> doing/active):
  > Jørgen sees at the top of a task what it waits on, after release
  answered by ticking check 5
- 2026-12-25T10:06 doing/active -> done (done after jhf ticked check 5 (release v2612.0.38)); was doing_since: 2026-12-24T18:06; doing_with: 2ps3d8
- 2026-12-25T10:06 answer 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T10:06 answer 2 acknowledged by crab
