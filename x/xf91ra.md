---
id: xf91ra
title: "Picture viewer: the image stays in view while you write a request"
state: "done"
type: bug
priority: ""
assignee: ["crab"]
labels: ["tui"]
rank: "zzzzzzzzzxl"
created: 2026-12-20
updated: 2026-12-20
parent: "z4azhr"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda","crab"]
done_at: "2026-12-26T01:32"
---

## Goal
With a picture open in the file viewer, r opens the request box and the picture stays drawn above it, shrunk to fit if needed

## Purpose
jhf 2026-12-20 17:00Z: pressing r on an image in the inline viewer hides the image, so he cannot see what he comments on

## Principle
Fit the picture into the rows left above the box (picCrop already fits a frame); text files keep today's layout; no new keys

## Details
huginn/internal/tui/picview.go (picCrop, glancePicture), picture.go (terminal graphics); the request box opens under the file (r prefills the path). Likely cause: the graphics are cleared or not redrawn when the input box takes rows.

## Depends on

## Acceptance
- [x] tmux test with a picture in a kitty-graphics capable mode or the fallback: after r the frame still draws the picture, fitted to the rows above the box
- [x] Esc or Enter on the box redraws the picture at its old size and zoom (test)
- [x] @jhf: r on a screenshot, the image stays visible while typing

## Questions
- 2026-12-25T02:10 question 1 by crab to jhf (check 3):
  Open a task with a screenshot in hug tui, open the picture, press r and type. The picture should stay visible above the box and shrink when the box grows. Does it look right?
  answered 2026-12-26T01:31 by jhf:
    It does.

## Sessions
- 2026-12-26T01:32 session pig:01a2b078-cd64-76d3-81e0-d96516a06d88 by crab from pig:hug-base-foreman-b7d5f012

## Notes


file:panda-xf91ra-before-after-100x24.txt (5890 bytes, sha256:2a690d77) real frames of a 400x200 picture in an iTerm2 terminal: BEFORE r (picture height=19 rows) and AFTER r with the fix tried (box under the file, picture height=18); today AFTER r draws no picture at all
file:panda-xf91ra-before-after-80x24.txt (4809 bytes, sha256:25cf272a) real frames of a 400x200 picture in an iTerm2 terminal: BEFORE r (picture height=19 rows) and AFTER r with the fix tried (box under the file, picture height=18); today AFTER r draws no picture at all
check 1: red 878ea2b85 TestPictureStaysDrawnWhileTheRequestBoxIsOpen '80 cols: with the request box open no picture is sent'; green 2c57ca973: imageDrawn true for the request prompt (picture.go); the picture is sent in the rows above the box and the screen repaints when its size changes. Model-level test, no tmux test: tmux draws no iTerm2/kitty picture, so a capture would show only the blank rows
check 2: TestPictureComesBackAtItsSizeAfterTheBox (Esc and Enter, zoomed + scrolled: same rows, crop, zoom, recorded view); red 878ea2b85, green 2c57ca973
hug land (crab): step: replayed 2c57ca9736486df63c544926e37f7dcf02b49a92 as c7e2f0b68ac6d1581b6868b3ac1af3c56ff6f65e onto origin/main 2b6ff9639de60585bb086c8b03cd9bdf4ba08885
hug land (crab): step: pushed c7e2f0b68ac6d1581b6868b3ac1af3c56ff6f65e to ci/yyz3es-8jrwgc-ywbp42-tykdwy-xf91ra-land
hug land (crab): step: CI run 51731709463 on c7e2f0b68ac6d1581b6868b3ac1af3c56ff6f65e
hug land (crab): step: local green c7e2f0b68ac6d1581b6868b3ac1af3c56ff6f65e extras
hug land (crab): not landed: batch yyz3es, 8jrwgc, ywbp42, tykdwy, xf91ra: CI run 51731709463 is red: test (windows 5/8)=failure; main unchanged
fix: fix the defect on the branch of yyz3es 8jrwgc ywbp42 tykdwy xf91ra, push it, then hug land yyz3es 8jrwgc ywbp42 tykdwy xf91ra   (a red job is never rerun)
hug land (crab): step: replayed 2c57ca9736486df63c544926e37f7dcf02b49a92 as 3c88e3439dda5cc7d5686233f2b4240f8d3c9996 onto origin/main 83b89a0f762c3b8903bb71adb1ddbbb6a646b27b
hug land (crab): step: pushed 63cbca3ef686b4a1db912cc615917e8f12e344f1 to ci/yyz3es-8jrwgc-ywbp42-tykdwy-xf91ra-p3jy2y-9xy2pf-land
hug land (crab): step: CI run 51733204806 on 63cbca3ef686b4a1db912cc615917e8f12e344f1
hug land (crab): step: local green 63cbca3ef686b4a1db912cc615917e8f12e344f1 extras
hug land (crab): step: local green 63cbca3ef686b4a1db912cc615917e8f12e344f1 macos
landed 878ea2b on main 2026-12-25: Red tests: the picture stays drawn while the request box is open (xf91ra)
landed 6c7a0b9 on main 2026-12-25: The picture stays drawn, fitted to the rows above the request box (xf91ra)
landed 2c57ca9 on main 2026-12-25: Changelog fragment (xf91ra)
landed 3c88e34 on main 2026-12-25: Land xf91ra on main (xf91ra)
hug land (crab): on main 3c88e3439dda5cc7d5686233f2b4240f8d3c9996 (CI RUN 51733204806, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2612.0.44 (878ea2b)
landed 5c99cab on main 2026-12-25: Release v2612.0.44
file:paste-0131.png (54207 bytes, sha256:6758a3f7) pasted from the clipboard in hug tui
detached file:paste-0131.png (sha256:6758a3f7)
check 3: Jorgen, 26 December: 'It does.' (question 3)
Reflection (unanswered, 2026-12-26, crab)
## History
- 2026-12-25T00:55 todo -> doing/active (take)
- 2026-12-25T01:05 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-25T01:05 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T01:09 review 1 acknowledged by crab
- 2026-12-25T01:09 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 2c57ca9736486df63c544926e37f7dcf02b49a92. Small and right: requestPrompt only, the size changes drive the repaint.
- 2026-12-25T01:09 answer 1 delivered to panda (01a2ab48-f707-767e-bdd6-2649d7791aa6): hug's PiG extension, pid 34344
- 2026-12-25T02:04 doing/active -> doing/review (review)
- 2026-12-25T02:04 panda read the answer: hug task review xf91ra
- 2026-12-25T02:04 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T02:04 outcome 1 acknowledged by crab
- 2026-12-25T02:10 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 5c99cab4fa88054425a0f1bde4f2248c98dd8e5f. Landed and released in v2612.0.44.
- 2026-12-25T02:10 answer 2 delivered to panda (01a2ab48-f707-767e-bdd6-2649d7791aa6): hug's PiG extension, pid 34344
- 2026-12-25T02:10 doing/landing -> doing/asked (ask)
- 2026-12-25T03:17 handed to crab: panda's session went silent (last seen 2026-12-18 02:46)
- 2026-12-26T01:31 answered asked (check 3), by jhf, for crab (doing/asked -> doing/active):
  > Open a task with a screenshot in hug tui, open the picture, press r and type. The picture should stay visible above the box and shrink when the box grows. Does it look right?
  It does.
- 2026-12-26T01:31 answer 3 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T01:32 crab read the answer: hug task check xf91ra 3 "Jorgen, 26 December: 'It does.' (question 3)"
- 2026-12-26T01:32 doing/active -> done (done); was doing_since: 2026-12-25T00:55
