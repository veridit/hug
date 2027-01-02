---
id: 2vjb3c
title: "Link finds the task by title too, and / opens the task search"
state: "doing"
type: feature
priority: "high"
assignee: ["badger"]
labels: ["tui"]
rank: "00000000000h"
created: 2026-12-20
updated: 2026-12-20
parent: "z4azhr"
budget: "6.00"
doing_since: "2027-01-02T02:18"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "4.00"
held_by: ["badger"]
---

## Goal
When link asks for a task, typing matches ids and titles, and / opens the same free-text task search used elsewhere to pick one

## Purpose
jhf 2026-12-20 on e8x1vv: link only finds a task by its id, and / does nothing there; he must be able to search by title

## Principle
Reuse the board's / search and its ranking; ids first, then title words; no second search engine

## Details
palette id completion palette.go:365 (HasPrefix on id); ysct15 makes ids match anywhere; this adds titles and /.

## Depends on

- r6ksdf
## Acceptance
- [ ] test: 'link dependency cost est' offers z64afg (title 'Tasks carry a cost estimate…')
- [ ] test: / in the link step opens the task search; Enter on a hit fills the id
- [ ] @jhf: links a task found by its title
- [ ] Test: an id that matches only a closed task says so in the no-choices line: 'hd74ct is done: a dependency is an open task', and a typed id that matches nothing says 'no task has xyz in its id'

## Sessions
- 2027-01-02T02:18 session pig:01a2d392-f642-75ca-857b-83f2be175617 by badger from pig:hug-base-engineer-a0e09786

## Notes

From ysct15 request 1 (Jorgen, 31 December, with a picture): he typed 'link dependency hd74' as crab's question told him and got 'no choices'. hd74ct has been done since 21 December and the list holds open tasks only (palettetree.go:784). The list is right, the silence is not. Check 1 here has the same fault: z64afg is done; the test needs an open task in its own board.

Jorgen, 31 December, ysct15 request 2: 'Still no / support for free text search'. He asked for it first on 20 December (e8x1vv). It no longer waits for ysct15, whose code shipped in v2612.0.47; it goes first of the hug tui tasks when work starts again. In the link step today / is typed into the id and matches nothing.


## History
- 2027-01-02T02:18 todo -> doing/active (take)
