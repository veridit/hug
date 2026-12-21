---
id: mm2pq4
title: "Task page: the section you are in shows on the rule above the page"
state: todo
type: "feature"
priority: ""
assignee: []
labels: ["tui"]
rank: "zzzzzzzzzzoa"
created: 2026-12-08
updated: 2026-12-08
---

## Goal
On a task's page, the rule under the title names the section on screen while that section's heading is scrolled away.

## Purpose
Jørgen 2026-12-08 (request 1): in a long section (acceptance, files, notes, details) scrolled down, the heading is gone and he cannot tell which section he is in.

## Principle
No new row: the name goes into the existing top rule (pageTopRule, render.go:1346), beside its ↑. It shows only while the heading itself is off screen; with the heading on screen, the rule is as today.

## Details
Today (v0.7.136): the page's top rule shows only ↑ when scrolled (huginn/internal/tui/render.go:1344-1351, frame from 4ddcwa). Jørgen's screen-2231.ans is v68n82 scrolled: '↑────' above ACCEPTANCE; further down, a NOTES block 14 notes long has no heading on screen once scrolled into. Proposal: the current section is the last heading at or above the first visible row; while that heading is above the screen, the rule reads '↑── NOTES (14) ─────' (dim, as the ↑), with the name and count the heading shows. Every heading on the page: ACCEPTANCE, FILES, REQUESTS, QUESTIONS, NOTES, HISTORY and the goal..details block. A folded section has no body to scroll into. The file viewer is not in scope.

## Depends on

## Acceptance
- [ ] ~~Verify Make current SECTION go into the line above~~ (not relevant: placeholder from the request; replaced by checks 2-5, crab, 2026-12-08)
- [ ] Jørgen picks from two frames at 100x30 on v68n82's page scrolled into NOTES: '↑── NOTES (14) ──' on the top rule, or today's rule (frames attached)
- [ ] With a section's heading above the screen, the top rule names that section with its count; with the heading on screen the rule is unchanged (goldens at 100x30 and 160x45)
- [ ] j/k and PgUp/PgDn across a section boundary switch the name on the rule as the next heading leaves the screen (test)
- [ ] Jørgen scrolls a long task after release and always sees which section he is in

## Requests
- 2026-12-08T22:32 request 1 by jhf:
  When I scroll down and for instance I have a very long section such as acceptance or files or notes or details or something. When I scroll down I would like for the section header to stay somehow to kind of go up into the line above. As long as I'm as long as what I'm seeing or as long as what is on the screen is part of that section. So I kind of understand which section I'm inside at all times. Maybe you would like to make a screenshot to understand what I mean so I can improve that.
  resolved 2026-12-08T22:33 by crab:
    Turned into a ticket: on a task's page, the rule under the title names the section you are in, e.g. '↑── NOTES (14) ──', while that section's heading is scrolled off the top. With the heading on screen, the rule is as today. No new row: it uses the rule that already carries the ↑. Check 2 is your pick from two 100x30 frames of v68n82's page scrolled into NOTES, before it is built; then goldens, a scroll test, and your look after release. Your screenshot is kept on the ticket.

## Notes

file:screen-2231.ans (31180 bytes, sha256:55dd8a32) screen capture from hug tui


## History
- 2026-12-08T22:32 request 1 by jhf
- 2026-12-08T22:32 request 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-08T22:32 request 1 acknowledged by crab
- 2026-12-08T22:33 request 1 in progress by crab: hug task set mm2pq4
- 2026-12-08T22:33 resolved request 1 by crab
