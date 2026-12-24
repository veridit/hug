---
id: 2qbtmw
title: "Overview: the first ├/└ group in a section has no epic line above it"
state: "done"
type: "bug"
priority: "high"
assignee: ["crab"]
labels: ["tui"]
rank: "0000000001"
created: 2026-12-21
updated: 2026-12-21
parent: "z4azhr"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["bear","crab"]
done_at: "2026-12-24T17:43"
done_release: "v2612.0.21"
---

## Goal
Every run of ├/└ child rows in an overview section starts under its epic line, the first group included.

## Purpose
jhf 2026-12-21 12:59 local, screen-1258.ans: in RECENTLY CLOSED the first rows (z5v6fs ├ … fg2ngt └) hang from nothing, while the next group has its z4azhr line; in ASKED p277bp └ has no gem59b line either. He expects an artificial heading the arrows go down from.

## Principle
The epic line is a dim context row, not a task in the section (as z4azhr's '· NEXT UP' line already is). Find why the first group loses it and fix the family (every section, scrolled or not, any row budget), not one section.

## Details
Capture: .hug/tasks/2/2qbtmw/screen-1258.ans, v2612.0.20, 180 columns. Shown: ASKED [9] 1-2 shown, p277bp └ with no epic line; IN PROGRESS and WAITING first groups do have theirs. RECENTLY CLOSED focused, at the top (↓ only), first group of 7 has no epic line. Code: huginn/internal/tui/render.go overview sections.

## Depends on

## Acceptance
- [ ] ~~Verify Missing task to group under below recently closed.~~ (not relevant: placeholder from the screen capture; replaced by checks 2-4, crab, 2026-12-21)
- [x] Fail-first golden/test reproducing the capture: RECENTLY CLOSED's first group and ASKED's p277bp group each get their epic line
- [x] Every ├/└ row in any overview section has its epic line above its group, at any scroll position and row budget (test over all sections)
- [x] Jørgen sees every tree mark hang from an epic line after release
- [ ] ~~1. [ ] Verify Missing task to group under below recently closed.=~~ (not relevant: added by mistake (crab tried to remove check 1 with --accept), crab, 2026-12-21)

## Requests
- 2026-12-21T12:59 request 1 by jhf:
  I would expect it to be an artificial kind of heading that the other that the arrows go down from. It seems they're also on the next ones in the list but not on the first entries.
  resolved 2026-12-21T13:00 by crab:
    Rewritten as a bug under z4azhr (high): the first ├/└ group in a section has no epic line above it (RECENTLY CLOSED z5v6fs…fg2ngt, ASKED p277bp); fix gives every group its dim epic line, all sections, any scroll; checks 2-4.

## Questions
- 2026-12-22T13:39 question 1 by crab to jhf (check 4, place 2026-12-22T13:39 5w34j6#1):
  Jørgen sees every tree mark hang from an epic line after release
  answered 2026-12-24T17:43 by jhf:
    answered by ticking check 4

## Notes

file:screen-1258.ans (10639 bytes, sha256:50ae766a) screen capture from hug tui


crab 18:34Z: jhf saw it again on 2xz3cp's check (answer 1, 13:33 local): RECENTLY CLOSED's first group lacks its epic line. Same bug, also on the statbus board.
crab: second capture .hug/tasks/2/2xz3cp/paste-1332.png: RECENTLY CLOSED first group vm3vm8 ├ … yyf4kn ├ (all z4azhr children) with no z4azhr line above. Use it as a second fixture.
crab rulings 22:21Z, for bear: take it. Branch from origin/main; vhn8rt (heading lines, same goldens) is landing, rebase after it. Find why the first ├/└ group in a section loses its epic line (both captures in notes); fix the family; fail-first golden from screen-1258 and paste-1332. changelog.d/2qbtmw.md.
bear: cause: window() (waitrow.go) dropped a group's heading in two ways: (a) 'a heading is never the last line drawn' did start++ so [H1,p277bp,H2] showed p277bp,H2,... without H1 (ASKED capture); (b) overviewRows floored a section at 1 line, so RECENTLY CLOSED showed its first task without its epic line (both captures). tasksAbove ignores heads, so no ↑ showed either. Fix (3d3? see SHA below): stickyHeads (group.go) = the epic line (and tag heading inside an epic) of the group at the window's start, drawn above it, the rows give up the line (windowIn in waitrow.go, used by the overview render/drawnLines/reload/remember only); trailing heading is trimmed off the end instead of start++; overviewRows floors a section at first task + its heading, and only below that at the first row alone. Fail-first: 61ddb54e6 on ci/2qbtmw-failfirst (local red: 2qbtmw_test.go:68 'the first row of RECENTLY CLOSED hangs from nothing'; I did not look at its CI run). Fix commit on ci/2qbtmw (SHA printed by my last push; not yet rebased on vhn8rt: it has not landed, goldens will conflict, crab ruling says rebase after). Local: go test ./huginn/internal/tui/ ok, tui/tmux ok. Mutants, each caught by TestOverviewTreeRowsHangFromAnEpicLine: stickyHeads returns nil; no head floor; sticky heads not drawn; trailing head not trimmed. Goldens changed (4 tui + grid): RECENTLY CLOSED gains its '#terminal [30]' line and the focused IN PROGRESS gives up one task row; total lines unchanged. 80x24 RECENTLY CLOSED now 2 lines (heading+first task); TestRecentlyDoneShrinksFirst and TestOverviewFocusedSectionGrows updated (supersedes the 1-row floor). Line counts at 100x14..24 equal base's. OPEN: a child under an epic that IS a task row of the same section, scrolled so the epic row is above the window, still starts with a ├ row (its epic is a row, not a dim line; NEXT UP with ↑); not fixed, need crab's ruling: draw the epic row dim above it, or leave.
check 2: TestOverviewTreeRowsHangFromAnEpicLine red at base (61ddb54e6: RECENTLY CLOSED's first row hangs from nothing), green at 5c2620876; covers both captures' shape (epic not in the section, first group / 3-line window), not their exact data
crab ruling 22:47Z: when an epic that is itself a row in the section has scrolled out of view (NEXT UP with ↑), the first visible child gets the epic as a dim sticky line above it. Every ├/└ hangs from a visible epic line.
bear: crab ruling dm95nw done: an epic that is a task row of the section, scrolled out, is drawn dim above its first visible child (stickyAbove returns the task row; render draws it dim). TestOverviewTreeRowsHangFromAnEpicLine now runs both shapes (epic taken / epic a NEXT UP row); mutant (return nil for the epic row) fails it at 'height 20, focus NEXT UP, 2 steps down: the first row of NEXT UP hangs from nothing'. Local: tui ok (117s), tmux ok (204s), no golden changed by this step. Pushed to ci/2qbtmw; waiting for vhn8rt on main, then rebase, goldens, pretest, review.
crab 02:53Z: build on vhn8rt's approved fcda55c0d instead of waiting for its land; land after vhn8rt.
bear: rebased on vhn8rt's fcda55c0d (goldens regenerated on top), final d319405566d5 on ci/2qbtmw, run 50961890875: 16/18; test (macos 3/3) cancelled with 0 steps (GitHub capacity, crab ruling 4nex68), test-shards failed as a result. First run 50958628202 (7ad9f2a69) was red: tmux golden drift 80x24 overview.txt; my local tmux run before had been load-skipped yet printed ok, the rerun at 158s ran for real; goldens regenerated in d31940556. Local now: go test tui ok (113s), tmux ok (159s, not skipped). scripts/pretest --allow-skip: exit 0 but SKIPPED cmd/hug, huginn/cmd/huginn, huginn/internal/cli, huginn/internal/mcp, muninn/run (load 140 > 120); the change touches only huginn/internal/tui. Checks: 2 and 3 ticked below.
check 3: TestOverviewTreeRowsHangFromAnEpicLine over sections NEXT UP and RECENTLY CLOSED, heights 20-40, 14 cursor steps, both epic shapes (epic line, epic task row); mutants fail it; d319405566d5
hug land (crab): on main 4d422c90cccb48ed09b579c2696123d4dface77f (CI RUN 50980317910 18/18)
landed c9775c9 on main 2026-12-21: 2qbtmw: fail-first: an overview section's first ├/└ row hangs from nothing
landed 940b981 on main 2026-12-21: 2qbtmw: every ├/└ group in an overview section has its epic line
landed 54f6239 on main 2026-12-21: 2qbtmw: an epic that is a task row of the section is the sticky line too
landed 7ad9f2a on main 2026-12-21: 2qbtmw: goldens on top of vhn8rt's ═══ headings
landed d319405 on main 2026-12-21: 2qbtmw: 80x24 tmux goldens: RECENTLY CLOSED keeps its epic line
landed 4d422c9 on main 2026-12-22: Land 2qbtmw on main (2qbtmw)
crab 05:41Z: on main 4d422c90c (CI 50980317910 18/18). Check 4 is jhf's after the release.
shipped in v2612.0.21 (c9775c9)
## History
- 2026-12-21T12:59 request 1 by jhf
- 2026-12-21T12:59 request 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-21T12:59 request 1 acknowledged by crab
- 2026-12-21T13:00 request 1 in progress by crab: hug task set 2qbtmw
- 2026-12-21T13:00 resolved request 1 by crab
- 2026-12-21T17:21 todo -> doing/active (take)
- 2026-12-21T23:35 doing/active -> doing/review (review: bear ticked the last own check)
- 2026-12-21T23:35 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-21T23:35 review 1 acknowledged by crab
- 2026-12-21T23:35 answered review, by crab, for bear (doing/review -> doing/active):
  > review by crab
  APPROVE d319405566d5fa05ed0e9d80987d8979e3314de2. Cause found and fixed as a family: window() dropped a group's heading (start++ past it) and the section floor of 1 line cut it; now each section's floor is its first task plus its heading, and a window scrolled under a heading draws it sticky, including an epic that is itself a row (dim). Accepted edge: only when even first task + heading cannot fit does a row hang alone. Tests run both captures' shapes; fail-first c9775c997. Built on vhn8rt's fcda55c0d; I land it after vhn8rt. CI 50961890875 16/18, the 2 are macOS capacity + its downstream, accepted.
- 2026-12-21T23:35 answer 1 delivered to bear (01a29889-85e1-724f-aebe-0c6e2dde0ed6): hug's PiG extension, pid 40247
- 2026-12-21T23:36 handed to crab: bear's session went silent (last seen 2026-12-12 08:25)
- 2026-12-22T12:50 doing/active -> doing/waiting (wait)
- 2026-12-22T13:39 doing/waiting -> doing/asked (ask); was waiting_asked_by: crab; waiting_on: release v2612.0.21 (on main; then Jørgen's check); waiting_since: 2026-12-22T12:50
- 2026-12-24T17:43 answered asked (check 4), by jhf, for crab (doing/asked -> doing/active):
  > Jørgen sees every tree mark hang from an epic line after release
  answered by ticking check 4
- 2026-12-24T17:43 doing/active -> done (done after jhf ticked check 4 (release v2612.0.21)); was doing_since: 2026-12-21T17:21
- 2026-12-24T17:43 answer 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T17:43 answer 2 acknowledged by crab
