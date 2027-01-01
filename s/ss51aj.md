---
id: ss51aj
title: "Times on the board mean the same moment in every time zone"
state: "doing"
type: bug
priority: ""
assignee: ["badger"]
labels: []
rank: "zzzzzzzzzzzx"
created: 2027-01-01
updated: 2027-01-01
budget: "8.00"
doing_since: "2027-01-01T22:14"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "4.00"
held_by: ["badger"]
---

## Goal
A time on a task is right after a trip, on another machine and in a program that ran on through the trip.

## Purpose
Jørgen came home from UTC-4 to UTC+1 on 1 January; the next poke said 'waiting since 00:34Z (-4h42m0s)' for a task taken 18 minutes before. The server he considers (3da8n0) would run in UTC.

## Principle
A stamp carries its zone. One reader for all. Old stamps stay readable; nobody's file is rewritten for it.

## Details
Seen 1 January 20:52 CET by crab, in a poke (8eermb) from hug team run foreman, pid 69717, started 26 December at UTC-4: "own review yd8wd1, waiting since 00:34Z (-4h42m0s)". The board says doing_since 2027-01-01T20:34, which is 19:34Z. The Mac went from UTC-4 to UTC+1 that day (git log hug/tasks --date=format:%z: -0400 until 1 January, +0100 since).

Cause: stamp() in huginn/internal/task/moves.go:23 writes Now().Format("2006-01-02T15:04"), local time without a zone; readers parse it with time.Local (ParseStamp askorder.go:38, stale.go:70 191 226, owner.go:463, reviewwait.go:54, lintdetail.go:79, aging.go:96, tui/stage.go:60, tui/waitrow.go:276, tui/closed.go:231, piginbox/widget.go:118, merge.go:582). Go reads the zone once, at the start of a process.

Two faults: (1) a stamp means another moment on another machine or after a trip; the server of 3da8n0 would run in UTC and merge its stamps with this Mac's; (2) a process that lives through a trip (hug team run, hug mcp, hug tui, the PiG extension) keeps the old zone, and writes its stamps in it.

Direction, to be argued with in a note first: write stamps with their zone (2026-...T20:34+01:00, or Z) and keep reading the old ones as today; one reader (ParseStamp) for all places; show times in the zone the Mac has now. An older hug on the same board must still read the file: check what it does with the new form before choosing it. Dates a person typed (--until 2027-01-08, --at 21:21) mean the person's day.

## Depends on

## Acceptance
- [ ] Note: the stamp's new form, what v2701.0.1 does with it, and every place that reads or writes one; approved by crab
- [ ] Test: a stamp written at UTC-4 and read at UTC+1 and at UTC is the same moment, for doing_since, review_since, questions, answers, waits and History
- [ ] Test: an old stamp without a zone reads as it does today
- [ ] Test: a process started in one zone shows and writes right times after the Mac's zone changes
- [ ] Test: a time still to come is never shown as waiting since, nor a negative age
- [ ] Test: merging a side from a UTC machine with one from here keeps the right order

## Sessions
- 2027-01-01T22:14 session pig:01a2d2f4-4e5d-76bf-afca-ec20e981fc96 by badger from pig:hug-base-engineer-a12621de

## Notes


## History
- 2027-01-01T22:14 todo -> doing/active (take)
