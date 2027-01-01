---
id: r6ksdf
title: "Enter in the palette runs the marked row, not the letters typed"
state: "doing"
type: bug
priority: "high"
assignee: ["sheep"]
labels: []
rank: "000000000001"
created: 2027-01-01
updated: 2027-01-01
doing_since: "2027-01-01T02:06"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "1.50"
budget: "3.00"
held_by: ["sheep"]
---

## Goal
Enter in the palette runs the row it marks, so a part of an id links the task the list offers.

## Purpose
Jorgen, 1 January, ysct15 request 3: 'When I run the dependenyc link, nothing happens? I.e. nothing shows up in the task?' His screen says 'not-found: 4e7'.

## Principle
What is marked is what runs, and the confirm line names the whole id. Free text is never changed.

## Details
Seen on v2701.0.0 (crab, trial board; Jorgen's own screen: ysct15/screen-0203.ans):

- `:link dependency 7e6z` offers one row, s7e6z3, marked `>`. Enter asks "Run hug task dep mx7txq --add 7e6z?", yes gives "not-found: 7e6z", and nothing is linked.
- `:goto 7dmw` offers d7dmww; Enter gives "not-found: 7dmw".
- Tab first, then Enter, works: dep eb0yck --add gwk6a9 was saved.
- Arrow down to a row with nothing typed, then Enter: completes the row; a second Enter asks. Right.

Cause: on Enter, tui.go (prompt ":") calls contextReady(typed text) before it looks at the rows; linkArgs takes any text as an id, so the letters run as typed. commandReady does the same for goto. Since ysct15 the rows match any part of an id, the command does not.

Fix: where the last word names a row (link, unlink, goto, dep, parent, epic), Enter runs the marked row's value. Typed whole ids as now. Free text (note, set goal, wait, a check) is never replaced by a row. No row: say "no open task matches 7e6z", ask nothing.

2vjb3c (titles and / in the link step) builds on this; keep its door open, don't build it here.

## Depends on

## Acceptance
- [ ] Test: link dependency, dependent and parent with four middle letters, Enter, yes: the link to the marked task is saved and the page shows it
- [ ] Test: goto, unlink and the epic filter with a part of an id, Enter: the marked task
- [ ] Test: two rows match, arrow to the second, Enter: the second runs, not the first and not the letters
- [ ] Test: no row matches: it says so, no confirm line; free text rows run as typed
- [ ] Live: the first check in the built hug tui, with the capture

## Sessions
- 2027-01-01T02:06 session pig:01a2ced2-9fd2-70c2-a7bf-b51f8b4d8620 by sheep from pig:hug-base-engineer-99440819

## Notes


## History
- 2027-01-01T02:06 todo -> doing/active (take)
