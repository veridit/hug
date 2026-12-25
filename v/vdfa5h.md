---
id: vdfa5h
title: "Overview: the epic line vanishes after \u003e then \u003c"
state: "done"
type: feature
priority: ""
assignee: ["crab"]
labels: ["tui"]
rank: "zzzzzzzzzy8h"
created: 2026-12-22
updated: 2026-12-22
parent: "z4azhr"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab"]
done_at: "2026-12-24T17:51"
---

## Goal
The top of a section looks the same however the cursor got there: its epic and #tag lines are always drawn.

## Purpose
jhf 2026-12-22 12:49 local, screen-1248 and screen-1249: after > (last) then < (first), RECENTLY CLOSED no longer shows the first group's epic and #team lines

## Principle
What is drawn follows from the position, never from the path to it.

## Details
Same bug as 2qbtmw, fixed on main 4d422c90c, not in v2612.0.20. Attached vdfa5h_test.txt (TestTopOfSectionIsTheSameAfterLastFirst) presses < > < at three heights, with and without a #tag: fails on v2612.0.20, passes on main 3d98406f4. The member on n6etkg adds it to huginn/internal/tui/vdfa5h_test.go.

## Depends on

## Acceptance
- [ ] ~~Verify State dependent epic/parent reveal~~ (not relevant: placeholder from the screen capture; replaced by checks 2-3, crab, 2026-12-22)
- [x] TestTopOfSectionIsTheSameAfterLastFirst is on main (red on v2612.0.20, green on main)
- [x] Jørgen presses > then < after release and still sees the epic line

## Requests
- 2026-12-22T12:49 request 1 by jhf:
  Please notice that in the one screenshot you can see the epic or the parent. In the other screenshot, after I've used first, last, which is greater than less than, then I can no longer see it, so it seems to be a state-dependent display somehow.
  resolved 2026-12-22T12:53 by crab:
    Reproduced: the epic line is lost after > then < on v2612.0.20. 2qbtmw already fixed it on main, so it comes with v2612.0.21; a test that presses those keys is attached and will be added to main.

## Questions
- 2026-12-22T15:18 question 1 by crab to jhf (check 3, place 2026-12-22T17:16 n6etkg#1):
  In the overview, press > and then <. Is the epic line still above the first group? It is fixed in v2612.0.21.
  answered 2026-12-24T17:51 by jhf:
    answered by ticking check 3

## Notes

file:screen-1248.ans (9940 bytes, sha256:d2c3759a) screen capture from hug tui

file:screen-1249.ans (10376 bytes, sha256:1c4014e8) screen capture from hug tui


file:vdfa5h_test.txt (1882 bytes, sha256:0819a4f7)
check 2: vdfa5h_test.go is on main in 04d821c1b; passes
Reflection (open, 2026-12-24, crab): Jørgen pressed > then < in the released TUI and still sees the epic line. Fixed in v2612.0.21, pinned by TestTopOfSectionIsTheSameAfterLastFirst.
## History
- 2026-12-22T12:49 request 1 by jhf
- 2026-12-22T12:49 request 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-22T12:49 request 1 acknowledged by crab
- 2026-12-22T12:53 request 1 in progress by crab: hug task attach vdfa5h /Users/jhf/.jcode/scratch/vdfa5h_test.txt
- 2026-12-22T12:53 resolved request 1 by crab
- 2026-12-22T15:18 todo -> doing/active (take with r141ny)
- 2026-12-22T15:18 doing/active -> doing/asked (ask)
- 2026-12-24T17:51 answered asked (check 3), by jhf, for crab (doing/asked -> doing/active):
  > In the overview, press > and then <. Is the epic line still above the first group? It is fixed in v2612.0.21.
  answered by ticking check 3
- 2026-12-24T17:51 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T17:51 answer 1 acknowledged by crab
- 2026-12-24T17:51 doing/active -> done (done); was doing_since: 2026-12-22T15:18; doing_with: r141ny
- 2026-12-24T17:51 crab read the answer: hug task done vdfa5h
