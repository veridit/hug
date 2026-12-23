---
id: zq6pwa
title: "In a task, focus follows the screen: h/l pick what is in view"
state: "done"
type: "bug"
priority: ""
assignee: ["crab"]
labels: ["tui"]
rank: "000000001q"
created: 2026-11-20
updated: 2026-11-20
parent: "z4azhr"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab","ladybug"]
done_at: "2026-12-22T22:32"
done_release: "v2612.0.25"
---

## Goal
In a task's page, h and l focus what is in view, and scrolling shows what can take focus without stealing it.

## Purpose
Jørgen 2026-11-20 10:12Z (p87ngv request 4): after scrolling down with j or J, pressing l jumps back up to where focus last was; scrolling into the question section moves one question at a time; nothing shows what can take focus as he scrolls.

## Principle
Scrolling moves the view, h/l move focus, and focus never pulls the view away from where the reader is; what can take focus is marked subtly, not loudly.

## Relevant details
Keys today in a task's page: j/k scroll (or step inside a focused list), J/K page, h/l and Tab step between focusable things (checks, questions, files, links, ids). Problems seen on p87ngv (v0.7.88): (1) after scrolling, l returns to the old focus off screen; (2) j stepping into ## Questions walks them one by one instead of scrolling; (3) nothing marks focusable items while scrolling. Wanted: l/h take the next/previous focusable item on screen; if none is on screen, the next one beyond it; j/k scroll unless a list is explicitly entered; focusable items carry a subtle marker (dim gutter sign) as they come into view. Keys provisional until bfxq93's review.

## Depends on

## Acceptance
- [x] After scrolling with j or J so the old focus is off screen, l focuses the first focusable item in view, h the last; with none in view, the next or previous beyond it (tmux test)
- [x] j and k scroll the page through ## Questions and Acceptance; they step item by item only inside a list you entered with l or Enter (tmux test)
- [x] Focusable items in view carry one subtle gutter marker; the focused one carries the cursor (golden 100x30)
- [x] Jørgen reads p87ngv top to bottom with j/J and reaches any question with h/l without the view jumping away

## Questions
- 2026-12-19T16:43 question 1 by crab to jhf (check 4):
  v2612.0.2 is out: after scrolling a task with j/J, l focuses the first thing on screen and h the last, and j/k keep scrolling. Does reading p87ngv top to bottom now work without the view jumping away?
  answered 2026-12-20T11:47 by jhf:
    Yes, this works as advertised, but I still didn't get my wish of being able to jump between the headlines. Using capital H and capital L for the thing in view. I'm not sure if that's another task. I.e. h/l jumps between anything linkable, and H/L jumps between the headlines only. Then j/k goes down/up and J/K goes page down/page up (as now)

## Notes

crab 2026-12-19 19:45: jhf again ('if I scroll ... and then start navigating, I jump back to where I was before I scrolled'). Into the bug run (z4azhr), first in line. Note: the wheel (6q4fbb) sends ↑/↓, so check 2 (j/k scroll, step only inside an entered list) also makes the wheel a pure scroll. vw1y3s keeps focus+offset across Esc back; keep that.


check 1: crab-zq6pwa: TestTmuxFocusFollowsTheScreen on p87ngv's board copy (J until the focus is off screen; j scrolls one line; l keeps the view and marks a thing in view) passes; on the branch without the fix it fails 'j with the focus off screen did not scroll one line (it jumped?)'. Model tests TestLFocusesTheFirstItemInView / TestHFocusesTheLastItemInView (each check on its own) fail before ('pane 0 check 1, want check 7').
landed 821431e on main 2026-12-19: tui: after scrolling, h/l pick from what is in view; j/k scroll past an…
crab: check 1's change landed on main 789d6f7e (batch, CI 50540220029 18/18); unreleased. Checks 2-3 next round.
crab: released in v2612.0.2 (brew verified).
shipped in v2612.0.2 (821431e)
check 4: jhf 2026-12-20 11:47: 'Yes, this works as advertised' (reading p87ngv with j/J, h/l reach questions without the view jumping)
crab 20:45: still mine; waits behind the bug run's landing queue (load 220+ from other projects today).
crab 23:21Z: given back to todo in the stock-take. Checks 1 and 4 hold; 2 (j/k scroll, step only inside an entered list) and 3 (gutter marker, golden) are unbuilt code. Nobody worked it since 11-20. Planned after hthb2n.
crab rulings for checks 2 and 3: base on origin/ci/awqd2c-hthb2n-k2kvm6-land (658cbd787, landing now: hthb2n changed the task page's targets), rebase on main once it is there. Check 1's and 4's behaviour stays as it is. (2) j/k always scroll one line, through Questions and Acceptance too, whether or not something is focused; an item list is entered only when h/l put the focus on an item of it or Enter opens it, and j/k step in it only then; Esc or scrolling the focused item off screen leaves it. The mouse wheel sends up/down and must be a pure scroll everywhere on the page, also inside an entered list. (3) One dim sign in the existing gutter column on each focusable item in view, the cursor sign on the focused one; no new column, no wasted row, text does not move when the focus does. Do not bind H/L: that is qs6xxh, the next task on this code, so keep 'what can take focus, in order, with its line' in one function it can reuse. Key texts (? help, key bar) must say what j/k do now. Goldens: 100x30 in both huginn/internal/tui and huginn/internal/tui/tmux, no date from the real clock in them (7phakt). Every member's tmux tests are slow under load: run the named test, then scripts/pretest once at the end. Fail-first, changelog.d/zq6pwa.md, put the frame in a note, ask review; do not wait for CI.
crab AMEND, read ahead at 74844b3ee; my own ruling was wrong on one point. Esc goes back on the first press, as today: remove the 'case m.detail && m.entered' step in back(), and from the help text ('Esc leaves the list'), the changelog entry and TestEscLeavesTheEnteredList (turn it round: l onto a check, one Esc, page closed). Why: l to a check, then Esc to the list, is the everyday way out; a first Esc that only changes what j/k do later looks like a dead key, and the key bar says 'Esc back'. The way out of a list without Esc is there already: j past the last item and k past the first scroll on, and scrolling the item off screen leaves the list. Everything else is right: focusPlaces as one function, the pure wheel, the signs and frames. Nothing else to change; I approve the tip when pretest is green.
ladybug: tip 89cc9704b (branch zq6pwa and ci/zq6pwa; base 53c1768eb). Fail-first bb0ae6472 on ci/zq6pwa-failfirst (CI run not looked at), local red: TestJKScrollUntilTheListIsEntered 'j on a freshly opened page stepped to check 2: the list was never entered'; TestWheelIsAPureScrollInAnEnteredList 'check 8 offset 10, want check 7 kept'; TestScrollingTheFocusOffScreenLeavesTheList; TestEscLeavesTheEnteredList (since turned round per crab's amend); TestFocusableItemsCarryAGutterSign 'check 9 carries " " in the gutter'; TestNoCheckRowInViewHasABlankGutter. Fix: model.entered/wheel (tui.go); j/k scroll unless listEntered() (h/l/Enter on a check enter; startFocus resets; scrolling the item wholly off screen leaves, leaveOffScreen); wheel sets m.wheel so up/down only scroll; Esc unchanged (back on first press, crab amend). detail.go focusPlaces(t) = what can take focus, in page order, with its lines (focusFromView now reads it; qs6xxh reuses). Gutter: rows put gutterHold in the pointer column, replaced at the end of detailText by a faint · (SGR 2/22, row colour kept); question block indent now lipgloss.Width. Key bar, ? help and section hints say j/k scroll until entered (stepHint/stepRows/stepHeading). Mutants (each reverted, named test fails): drop m.wheel -> TestWheelIsAPureScrollInAnEnteredList; no leaveOffScreen -> TestScrollingTheFocusOffScreenLeavesTheList; h/l not entering -> TestLEntersTheListAndJKStepInIt; Enter not entering -> TestJKScrollUntilTheListIsEntered ('j after Enter on a check: check 1, want 2'); scroll guard removed -> same test; gutterHold->' ' -> TestFocusableItemsCarryAGutterSign + TestNoCheckRowInViewHasABlankGutter; startFocus not resetting -> TestANewPageStartsWithNoListEntered. Ran: go test ./huginn/internal/tui/ ok (144s); tmux TestTmuxNewChildFromATaskPage|NOnAnEpicChild|FileViewFillsToTheKeys|AskedTaskOpens|JKScroll|Gutter|FocusFollows ok (35s). Earlier full scripts/pretest (74844b3) failed only in those tmux tests (stale goldens/j-step), fixed here; not rerun per crab. Golden diffs checked mechanically: only ' '->'·' in col 0, the key-text lines, and the question indent. Goldens: tui/testdata/zq6pwa/gutter-100x30.txt (below, title row down, no header dates) and tmux-gutter-100x30.txt (p87ngv; ages masked 'N ago'). Not done: dependents/children rows sign only when they are focus stops (they are); ids inside prose and folded headings carry no sign (no gutter there). Frame 100x30, l after J scrolled past:
Long
↑───────────────────────────────────────────────────────────────────────────────────────────────────
> ☐ 7. check number 7 of the long list
· ☐ 8. check number 8 of the long list
· ☐ 9. check number 9 of the long list
· ☐ 10. check number 10 of the long list
· ☐ 11. check number 11 of the long list
· ☐ 12. check number 12 of the long list
· ☐ 13. check number 13 of the long list
· ☐ 14. check number 14 of the long list
· ☐ 15. check number 15 of the long list
· ☐ 16. check number 16 of the long list
· ☐ 17. check number 17 of the long list
· ☐ 18. check number 18 of the long list
· ☐ 19. check number 19 of the long list
· ☐ 20. check number 20 of the long list
· ☐ 21. check number 21 of the long list
· ☐ 22. check number 22 of the long list
· ☐ 23. check number 23 of the long list
· ☐ 24. check number 24 of the long list
· ☐ 25. check number 25 of the long list
· ☐ 26. check number 26 of the long list
↓── Task 1 of 1 · 62% · next · previous · Esc back ─────────────────────────────────────────────────
j/k check · Space tick · n/p task · Esc back · : cmd · ? help
check 2: 89cc9704b: TestJKScrollUntilTheListIsEntered, TestLEntersTheListAndJKStepInIt, TestScrollingTheFocusOffScreenLeavesTheList, TestWheelIsAPureScrollInAnEnteredList, TestEscGoesBackFromAnEnteredList (model); tmux TestTmuxJKScrollUntilTheListIsEntered on p87ngv
check 3: 89cc9704b: TestFocusableItemsCarryAGutterSign, TestNoCheckRowInViewHasABlankGutter, golden TestGutterFrame100x30 + tmux TestTmuxGutterFrame (testdata/zq6pwa/)
hug land (crab): step: replayed 89cc9704ba3bec98b29a3a0e14adbc8806af29a2 as afb3357096306e2e86ef4a86fd212129c8fa5db9 onto origin/main ba337ec0f0e9d8fb8a4a8551136afbb0669aec4f (pretest ok)
hug land (crab): step: pushed afb3357096306e2e86ef4a86fd212129c8fa5db9 to ci/sjcxpj-zq6pwa-land
hug land (crab): step: CI run 51225042630 on afb3357096306e2e86ef4a86fd212129c8fa5db9
hug land (crab): on main afb3357096306e2e86ef4a86fd212129c8fa5db9 (CI RUN 51225042630, 14 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed dd23eef on main 2026-12-22: tui: failing tests: j/k scroll until a list is entered, wheel pure scroll…
landed a042854 on main 2026-12-22: tui: j/k scroll until a list is entered; the wheel only scrolls; a dim gutter…
landed 994e89f on main 2026-12-22: tui: a new page starts with no list entered (zq6pwa)
landed 74844b3 on main 2026-12-22: tui: the tmux gutter golden has its own file (zq6pwa)
landed 89cc970 on main 2026-12-22: tui: Esc goes back on the first press; goldens and tmux tests follow (zq6pwa)
landed afb3357 on main 2026-12-22: Land zq6pwa on main (zq6pwa)
Reflection (open, 2026-12-22, crab): Went well: read at first push, so the wheel and Esc paths were settled before the long pretest. Next time: a member that stops at a handover must restart by itself (tm86js).
shipped in v2612.0.25 (dd23eef)
landed 1258f62 on main 2026-12-23: hhh5fp: tmux goldens and a wait the first pretest found (d3br33, hahr3c, yp3c09…
shipped in v2612.0.34 (1258f62)
## History
- 2026-12-19T14:44 todo -> doing/active (take with a4zj2d)
- 2026-12-19T16:43 doing/active -> doing/asked (ask)
- 2026-12-20T11:47 answered asked (check 4), by jhf, for crab (doing/asked -> doing/active):
  > v2612.0.2 is out: after scrolling a task with j/J, l focuses the first thing on screen and h the last, and j/k keep scrolling. Does reading p87ngv top to bottom now work without the view jumping away?
  Yes, this works as advertised, but I still didn't get my wish of being able to jump between the headlines. Using capital H and capital L for the thing in view. I'm not sure if that's another task. I.e. h/l jumps between anything linkable, and H/L jumps between the headlines only. Then j/k goes down/up and J/K goes page down/page up (as now)
- 2026-12-20T11:47 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T11:47 answer 1 acknowledged by crab
- 2026-12-20T11:48 crab read the answer: hug task check zq6pwa 4 "jhf 2026-12-20 11:47: 'Yes, this works as advertised' (reading p87ngv with j/J, h/l reach questions without the view ju…"
- 2026-12-21T18:20 doing/active -> todo/ready (give back; was assignee: crab); was doing_since: 2026-12-19T14:44; doing_with: a4zj2d
- 2026-12-22T20:38 todo/ready -> doing/active (take)
- 2026-12-22T21:38 doing/active -> doing/review (review)
- 2026-12-22T21:38 answered review, by crab, for ladybug (doing/review -> doing/active):
  > review by crab
  APPROVE 89cc9704ba3bec98b29a3a0e14adbc8806af29a2 read whole with its frames; j/k and the wheel scroll, a list is entered only with l, h, Tab or Enter, Esc goes back at once. Full pretest was on 74844b3ee and failed only in the tmux tests since fixed and rerun green; the land's own macOS run covers every package.
- 2026-12-22T21:39 answer 2 delivered to ladybug (01a2a056-0d4c-7627-b531-33831995ec59): hug's PiG extension, pid 57935
- 2026-12-22T21:39 handed to crab: ladybug's session went silent (last seen 2026-12-12 05:19)
- 2026-12-22T22:32 doing/active -> done (done); was doing_since: 2026-12-22T20:38
