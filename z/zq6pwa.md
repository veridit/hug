---
id: zq6pwa
title: "In a task, focus follows the screen: h/l pick what is in view"
state: "doing"
type: "bug"
priority: ""
assignee: ["ladybug"]
labels: ["plan","tui"]
rank: "000000001q"
created: 2026-11-20
updated: 2026-11-20
parent: "z4azhr"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab","ladybug"]
doing_since: "2026-12-22T20:38"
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
- [ ] j and k scroll the page through ## Questions and Acceptance; they step item by item only inside a list you entered with l or Enter (tmux test)
- [ ] Focusable items in view carry one subtle gutter marker; the focused one carries the cursor (golden 100x30)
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
