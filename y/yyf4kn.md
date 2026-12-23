---
id: yyf4kn
title: "Overview: a dropped task does not show as done"
state: "done"
type: bug
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzxh"
created: 2026-12-20
updated: 2026-12-20
parent: "z4azhr"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab"]
done_at: "2026-12-21T13:10"
---

## Goal
The overview's RECENTLY DONE section is named for what it holds and marks a dropped task as dropped, with its reason, not as done

## Purpose
jhf 2026-12-20 on 0k09qq: he dropped a test task with a reason and it showed under RECENTLY DONE, which reads as done

## Principle
The word on screen matches the state; one section is fine if it says closed and each row shows done or dropped

## Details
huginn/internal/tui/closed.go (RECENTLY DONE, zaec08); 0k09qq's file says state dropped, dropped_reason 'This was a test task.'

## Depends on

- j9y4w2
## Acceptance
- [x] golden: the section reads RECENTLY CLOSED (or similar) and a dropped row shows 'dropped' and its reason, dimmed
- [x] @jhf: a dropped task no longer reads as done

## Questions
- 2026-12-20T16:22 question 1 by crab to jhf (check 2):
  @jhf: a dropped task no longer reads as done
  answered 2026-12-21T13:09 by jhf:
    Verified.

## Notes

crab: on main d8e53fce8463e1f48df46fd6ccd59aef1bdeafcd (CI 50676100529 18/18).

landed b3c6b3b on main 2026-12-20: tui: RECENTLY CLOSED · done or dropped, not RECENTLY DONE (yyf4kn)

check 1: on main d8e53fce (CI 50676100529 18/18): section reads 'RECENTLY CLOSED · done or dropped' in every overview golden (e.g. testdata/rows/stages.txt); a dropped row keeps its 'dropped' stage cell where the width shows it

crab: half of check 1 is on main d8e53fce (CI 50676100529 18/18): the section reads 'RECENTLY CLOSED · done or dropped' (51 files, goldens refreshed). Not done yet: a dropped row showing its reason, dimmed; the stage cell says 'dropped' only at widths that draw it. That half stays open.


crab: half of check 1 is on main d8e53fce (CI 50676100529 18/18): the section reads 'RECENTLY CLOSED · done or dropped'. Not done yet: a dropped row showing its reason, dimmed; the stage cell says 'dropped' only at widths that draw it. That half stays open.
shipped in v2612.0.12 (b3c6b3b)
check 2: jhf 2026-12-21 13:09 local: 'Verified.' (answer 1)
Reflection (open, 2026-12-21, crab): Section renamed RECENTLY CLOSED · done or dropped (d8e53fce); jhf verified a dropped task no longer reads as done. The leftover half (reason shown, dimmed) moved to its own task z93kec.
## History
- 2026-12-20T15:45 todo -> doing/active (take with zq6pwa)
- 2026-12-20T16:22 doing/active -> doing/asked (ask)
- 2026-12-21T13:09 answered asked (check 2), by jhf, for crab (doing/asked -> doing/active):
  > @jhf: a dropped task no longer reads as done
  Verified.
- 2026-12-21T13:09 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-21T13:09 answer 1 acknowledged by crab
- 2026-12-21T13:10 crab read the answer: hug task check yyf4kn 2 "jhf 2026-12-21 13:09 local: 'Verified.' (answer 1)"
- 2026-12-21T13:10 doing/active -> done (done); was doing_since: 2026-12-20T15:45; doing_with: zq6pwa
