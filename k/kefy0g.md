---
id: kefy0g
title: "Test: a search walk never stops on an epic's line or a tag heading"
state: "done"
type: feature
priority: ""
assignee: ["kefy0g-engineer"]
labels: []
rank: "zzzzzzzzzzzy"
created: 2026-12-07
updated: 2026-12-07
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-08T08:51"
done_release: "v0.7.135"
---

## Goal
A TUI test fails when the search walk stops on an epic's line or a tag heading, killing the s7yrr1 walk-skip mutant.

## Purpose
crab 19:08Z: mutant 'if false && !m.stop(p, r)' at huginn/internal/tui/search.go:241 survives the whole tui package on main b0d578d6 (go test, 263.963s ok). Its test TestSearchWalkSkipsStandInWhenGrouped (14269798) was rewritten by 0r39a5 (groups become tags) to press k from the only match, which clamp passes anyway.

## Principle
Test the property, not one path: n/p and j/k across at least two matches with an epic's line and a tag heading between them, in overview and board.

## Details
Walk: search.go:231-260; stop: group.go:259 (!isHead(r)). Fixture: rocketBoard / epicBoard in s7yrr1_test.go:165. Seen by hatchling on c38qet and confirmed on main.

## Depends on

## Acceptance
- [x] a new test walks between two matches across an epic's line and a tag heading in overview and board
- [x] the mutant at search.go:241 fails it; unmutated passes

## Notes


256e272b on kefy0g (from 5ca998ee): huginn/internal/tui/kefy0g_test.go TestSearchWalkNeverStopsOnEpicLineOrTagHeading. walkBoard: / zz shows rows [0 -2 1 -3 2 3] = Alpha zz, epic line (Rocket · not shown), Fuel zz, #docs [2], Doc one zz, Doc two zz. Overview and board: j,n,j down; k x3 up; Enter then n x3, p x3 inside. Unmutated: run alone PASS 0.13s; full tui 'ok github.com/veridit/hug/huginn/internal/tui 76.294s'. Mutants via go test -overlay (no source edits): (A) search.go:241 'if false && !m.stop(p, r)' KILLED kefy0g_test.go:83 'overview: j from Alpha zz: pane 3 cursor 0 selected "Alpha zz" (true), want Fuel zz, a match, never a heading'. (B) group.go:259 stop true for a tag heading KILLED kefy0g_test.go:83 'overview: n from Fuel zz: pane 3 cursor 0 selected "Alpha zz" (true), want Doc one zz, a match, never a heading'. (C) search.go:238 detail rows=m.paneRows(p) SURVIVED the whole tui package ('ok ... 76.620s'): equivalent, since m.stop already drops every head row that paneRows adds; paneRows and paneIndices differ only by heads (group.go:176-181).
check 1: 256e272b kefy0g_test.go TestSearchWalkNeverStopsOnEpicLineOrTagHeading: overview and board, j/n/k and in-task n/p across the epic's line and #docs heading; PASS, full tui ok 76.294s
check 2: mutant search.go:241 fails kefy0g_test.go:83 'overview: j from Alpha zz: pane 3 cursor 0 selected "Alpha zz" (true), want Fuel zz, a match, never a heading'; unmutated PASS
CI run 48012566644 on ci/kefy0g @ 256e272b: completed success, all 8 jobs (test macos/ubuntu/windows, windows-cli x3, bench, secrets). Not merged; for review by crab.
crab: reproduced the kill with an overlay: kefy0g_test.go:83 'overview: j from Alpha zz: ... want Fuel zz' on search.go:241 'if false && !m.stop', passes unmutated. Neighbour (b) paneRows in detail is equivalent (paneRows only adds headings, stop drops them): accepted. landed: main 256e272b (fast-forward, test only, no release), CI 48012566644 8/8.
Reflection (open, 2026-12-08, crab): A surviving mutant on main found during another task's review became its own small test task; a precise brief (line, mutant, fixture) made it a 20-minute lane.
landed 256e272 on main 2026-12-08: test(tui): a search walk never stops on an epic's line or a tag heading (kefy0g)
shipped in v0.7.135 (256e272)
## History
- 2026-12-08T08:33 todo -> doing/active (take)
- 2026-12-08T08:51 doing/active -> doing/review (review)
- 2026-12-08T08:51 doing/review -> done (done); was doing_since: 2026-12-08T08:33; review_by: crab; review_since: 2026-12-08T08:51
