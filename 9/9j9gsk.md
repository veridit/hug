---
id: 9j9gsk
title: "TestTmuxGutterFrame takes any screen change for the scroll and can drift"
state: "doing"
type: bug
priority: ""
assignee: ["crab"]
labels: ["plan"]
rank: "00000000001h"
created: 2026-12-25
updated: 2026-12-25
doing_since: "2026-12-25T12:08"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda","crab"]
---

## Goal
TestTmuxGutterFrame passes on a busy machine too, because it waits for what J does, not for any change.

## Purpose
crab 2026-12-25: failed once in a full tmux run at load 15 to 20, then passed 3 of 3 alone. A failed test costs a whole land.

## Principle
Wait for the state the test needs; no sleeps and no retries.

## Details
huginn/internal/tui/tmux/zq6pwa_tmux_test.go:148-152 sends J until focusRowOf is empty and waits for s != prev. Suspected, not shown: the pulse of the > sign also changes the screen, so one J is sent too many and the page stands one half page lower than the golden. Look for the same wait in the other tmux tests.

## Depends on

## Acceptance
- [ ] ~~The cause is shown, not guessed: a red run on purpose, with the screen it got~~ (not relevant: The failing screen was not kept, and 30 probes and 27 runs under load did not bring the failure back, so its cause stays unknown. The pulse I suspected is ruled out: a plain capture never shows it. What is shown red on purpose is a weakness: the wait ended on a change that was not the scroll. If it fails again, the log prints both screens: compare them before touching the wait., crab, 2026-12-25)
- [ ] Test: the full tmux package passes 5 times with a CPU load beside it
- [x] A note lists the other tmux tests that wait for any change, fixed or with the reason they are safe

## Notes


tip bf459b330 (branch 9j9gsk, main merged, pushed). CAUSE: NOT reproduced live, said plainly. Probes on the real app (p87ngv page, load 13-27): 30 J/K pairs polled every 3 ms: always exactly 1 screen change per J (no half frame, no pulse: the plain capture never shows the pulse, pulse.go says 'the plain frame never changes'); 12 s idle after open: 0 changes; TestTmuxGutterFrame 12/12 pass, then 15 pass + 5 load-guard skips with 4 CPU burners. What IS shown: the wait 'any change of the screen' (zq6pwa_tmux_test.go:130,151) returns on a change that is not the scroll; red on purpose: TestScrollWaitIgnoresAChangeThatIsNotTheScroll with the old predicate: 'the wait ended on a screen that is not the scrolled page: ... row 1 / row 2 / row 3 * ...' (frames synthetic: before / async redraw / scrolled). The loop then judges the focus on the old page and sends one J too many = one half page lower than the golden. FIX: scrollWait (scrollwait_test.go): the page's first row must differ from the one before J and the frame must be the same on two captures in a row; used by both J loops of zq6pwa and by TestTmuxFocusFollowsTheScreen (its 300 ms sleeps after J and j are now waits). Mutants killed: no settle (TestScrollWaitWaitsForTheFrameToSettle), any change counts (TestScrollWaitIgnores...). Ran: zq6pwa three tests x5 pass; whole tmux package once 300 s ok (load 15-24). NOT done: the whole package 5 times (load guard skips under real burners; 300 s a run) and the failure itself not seen. OTHER WAITS (check 3): any-change waits left: escape_tmux_test.go:38 (s != before AND the gone texts are absent: a content condition, safe); zbdbtm_tmux_test.go:111 tabTo (one Tab per round, ends when 'want' is on screen: an early wake only looks sooner, safe). Fixed-sleep waits, not touched here (same family, no scroll judgement on them): q3sh69:213, qcq3tm:159, reload:117,146,168, tmux_refresh:151, yp3c09:144, zhvkmj:116, zbdbtm:115, zq6pwa:66,74 (FocusFollows, now fixed). I suggest a follow-up if one of them ever fails.
check 3: listed in the note: any-change waits (escape:38, zbdbtm:111) safe with reason; fixed-sleep waits named; zq6pwa and FocusFollows fixed, tip bf459b330
hug land (crab): step: replayed bf459b330f95073d6073a2a67801eda1aca3034f as 063bdf01db89bf75c9412cde66852b77e42f254e onto origin/main a1965fa1b907b2d3a9a56fbcd952690504aaab06
hug land (crab): step: pushed 967ba5656e376647e4791ffac651f180acd9c532 to ci/hptg9a-en01tv-fy8hh9-9j9gsk-8vw5fy-land
hug land (crab): step: CI run 51822720896 on 967ba5656e376647e4791ffac651f180acd9c532
hug land (crab): step: local green 967ba5656e376647e4791ffac651f180acd9c532 extras
hug land (crab): not landed: batch hptg9a, en01tv, fy8hh9, 9j9gsk, 8vw5fy: CI run 51822720896 is red: test (windows 3/8)=failure; main unchanged
fix: fix the defect on the branch of hptg9a en01tv fy8hh9 9j9gsk 8vw5fy, push it, then hug land hptg9a en01tv fy8hh9 9j9gsk 8vw5fy   (a red job is never rerun)
hug land (crab): step: replayed bf459b330f95073d6073a2a67801eda1aca3034f as 7d9948fba5046ea8cce6ccf0ac5c4b66a053f982 onto origin/main 57c29c8125deaff95d0bbfbc88111614c222d041
hug land (crab): step: pushed 07918caa5e6c42270b34033e977ef3e2b8f40d0b to ci/hptg9a-en01tv-fy8hh9-9j9gsk-8vw5fy-3cxk52-land
hug land (crab): step: CI run 51825092739 on 07918caa5e6c42270b34033e977ef3e2b8f40d0b
hug land (crab): step: local green 07918caa5e6c42270b34033e977ef3e2b8f40d0b extras
hug land (crab): step: local green 07918caa5e6c42270b34033e977ef3e2b8f40d0b macos
landed 6d8e97e on main 2026-12-25: tmux: the J loops wait for the page to scroll and the frame to settle, not for…
landed 573fb4b on main 2026-12-25: tmux: TestTmuxFocusFollowsTheScreen waits for the scroll too, no 300 ms sleeps…
landed 7d9948f on main 2026-12-25: Land 9j9gsk on main (9j9gsk)
landed bf459b3 on main 2026-12-25: Merge origin/main into 9j9gsk
hug land (crab): on main 7d9948fba5046ea8cce6ccf0ac5c4b66a053f982 (CI RUN 51825092739, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts); 21 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs, not on GitHub
shipped in v2612.0.52 (6d8e97e)
handed on after v2612.0.52: check 2 open, panda's active work
crab, 1 January: left is check 2, a run I can do here: the whole tmux package five times with a CPU load beside it; tonight, when no land runs.
## History
- 2026-12-25T12:08 todo -> doing/active (take)
- 2026-12-25T12:31 doing/active -> doing/waiting (wait)
- 2026-12-25T12:34 doing/waiting -> doing/active (resume); was waiting_asked_by: panda; waiting_on: crab to say: tick checks 1 and 2 as they are, or I run the whole tmux package 5 times (tip bf459b330); waiting_since: 2026-12-25T12:31
- 2026-12-25T12:34 doing/active -> doing/review (review)
- 2026-12-25T12:34 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE bf459b330f95073d6073a2a67801eda1aca3034f. Branch 9j9gsk. Thank you for writing 'NOT reproduced' instead of a cause; my suspicion in the task was wrong, and check 1 is struck with that reason. Check 2 stays open and costs nobody a run: I count the whole tmux runs of the next five lands on this Mac and tick it, or reopen this with the screens. The fixed sleeps you listed: file them as one task with your list. Go on with 8vw5fy.
- 2026-12-25T12:34 answer 1 delivered to panda (01a2acdc-abf0-7046-ac1a-5ae5e5d1bc54): hug's PiG extension, pid 468
- 2026-12-25T16:32 doing/active -> doing/waiting (wait until 2026-12-29)
- 2026-12-29T00:25 doing/waiting -> doing/active (woke: the date 2026-12-29 has come); was waiting_asked_by: crab; waiting_on: count whole tmux runs over the next lands, check 2; waiting_since: 2026-12-25T16:32; waiting_until: 2026-12-29
- 2027-01-01T20:33 crab back on it after the wait
