---
id: 2qbtmw
title: "Overview: the first ├/└ group in a section has no epic line above it"
state: "doing"
type: "bug"
priority: "high"
assignee: ["bear"]
labels: ["plan"]
rank: "0000000001"
created: 2026-12-21
updated: 2026-12-21
parent: "z4azhr"
doing_since: "2026-12-21T17:21"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["bear"]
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
- [ ] Fail-first golden/test reproducing the capture: RECENTLY CLOSED's first group and ASKED's p277bp group each get their epic line
- [ ] Every ├/└ row in any overview section has its epic line above its group, at any scroll position and row budget (test over all sections)
- [ ] Jørgen sees every tree mark hang from an epic line after release
- [ ] ~~1. [ ] Verify Missing task to group under below recently closed.=~~ (not relevant: added by mistake (crab tried to remove check 1 with --accept), crab, 2026-12-21)

## Requests
- 2026-12-21T12:59 request 1 by jhf:
  I would expect it to be an artificial kind of heading that the other that the arrows go down from. It seems they're also on the next ones in the list but not on the first entries.
  resolved 2026-12-21T13:00 by crab:
    Rewritten as a bug under z4azhr (high): the first ├/└ group in a section has no epic line above it (RECENTLY CLOSED z5v6fs…fg2ngt, ASKED p277bp); fix gives every group its dim epic line, all sections, any scroll; checks 2-4.

## Notes

file:screen-1258.ans (10639 bytes, sha256:50ae766a) screen capture from hug tui


crab 18:34Z: jhf saw it again on 2xz3cp's check (answer 1, 13:33 local): RECENTLY CLOSED's first group lacks its epic line. Same bug, also on the statbus board.
crab: second capture .hug/tasks/2/2xz3cp/paste-1332.png: RECENTLY CLOSED first group vm3vm8 ├ … yyf4kn ├ (all z4azhr children) with no z4azhr line above. Use it as a second fixture.
crab rulings 22:21Z, for bear: take it. Branch from origin/main; vhn8rt (heading lines, same goldens) is landing, rebase after it. Find why the first ├/└ group in a section loses its epic line (both captures in notes); fix the family; fail-first golden from screen-1258 and paste-1332. changelog.d/2qbtmw.md.
## History
- 2026-12-21T12:59 request 1 by jhf
- 2026-12-21T12:59 request 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-21T12:59 request 1 acknowledged by crab
- 2026-12-21T13:00 request 1 in progress by crab: hug task set 2qbtmw
- 2026-12-21T13:00 resolved request 1 by crab
- 2026-12-21T17:21 todo -> doing/active (take)
