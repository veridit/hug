---
id: pyb4x1
title: "Short ordered up-next list on top of coarse priority"
state: "doing"
type: feature
priority: "high"
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzza"
created: 2026-12-17
updated: 2026-12-17
parent: "g681hf"
doing_since: "2026-12-18T07:35"
doing_with: "atbme8"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
The foreman sets the next N tasks in order with one command; next and the board follow it; the rest keeps coarse priority.

## Purpose
Ordering every task is busywork and goes stale; with no order the foreman drifts. Jørgen 2026-12-17 22:33Z.

## Principle
Only the up-next list is numbered. Everything else: priority (critical/high/normal/low) and age. No plan file.

## Details
Proposal: hug task up ID1 ID2 ... replaces the list (cap 10); hug task up --add ID / --drop ID; done tasks leave it. hug task next takes from it first. ls and the TUI show 1..N on top. MCP task_update action up. Source for hug team plan (3m16v3). Today's full order via move/--top stays but is no longer needed.

## Depends on

## Acceptance
- [ ] hug task up A B C, then hug task next returns A; after done A it returns B
- [ ] ls and the TUI show the up-next list numbered on top, then the rest by priority
- [ ] a new task never re-ranks the up-next list

## Questions
- 2026-12-18T07:36 question 1 by crab to jhf:
  Scope of the up-next list (hug task up A B C, at most 10). (1) One list per board: the foreman orders the team's next 10, members take from it. (2) One list per member: each keeps its own. I recommend (1): one place to steer, and members already pick by role. Answer 1 or 2.
  answered 2026-12-19T13:28 by jhf:
    So I think that if the foreman says what's up next and gives let's say 20 items or however many he chooses, which he's planning to do in this round. Then each role or each member would only get their own next from that list, right? So there's only one list, but you can filter on it to get your relevant pieces, and the foreman has the whole view. The only thing I question is the word up. Hug task next, hug task plan. Maybe plan is better?

## Requests
- 2026-12-19T13:28 request 1 by jhf:
  Or priority.

## Notes


## History
- 2026-12-18T07:35 todo -> doing/active (take with atbme8)
- 2026-12-18T07:36 doing/active -> doing/asked (ask)
- 2026-12-19T13:28 answered asked, by jhf, for crab (doing/asked -> doing/active):
  > Scope of the up-next list (hug task up A B C, at most 10). (1) One list per board: the foreman orders the team's next 10, members take from it. (2) One list per member: each keeps its own. I recommend (1): one place to steer, and members already pick by role. Answer 1 or 2.
  So I think that if the foreman says what's up next and gives let's say 20 items or however many he chooses, which he's planning to do in this round. Then each role or each member would only get their own next from that list, right? So there's only one list, but you can filter on it to get your relevant pieces, and the foreman has the whole view. The only thing I question is the word up. Hug task next, hug task plan. Maybe plan is better?
- 2026-12-19T13:28 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-19T13:28 request 1 by jhf
- 2026-12-19T13:28 request 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-19T13:29 answer 1 acknowledged by crab
- 2026-12-19T13:29 request 1 acknowledged by crab
