---
id: pyb4x1
title: "One ordered plan per board; each member's next comes from it"
state: "doing"
type: feature
priority: "high"
assignee: ["wren"]
labels: []
rank: "zzzzzzzzzzza"
created: 2026-12-17
updated: 2026-12-17
parent: "g681hf"
stage: "active"
model: "anthropic"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab","wren"]
doing_since: "2026-12-19T13:30"
effort: "claude-sonnet-5-5"
---

## Goal
The foreman sets the board's plan, an ordered list of tasks of any length; each member's next is its first fit from it.

## Purpose
Ordering every task is busywork and goes stale; with no order the foreman drifts. Jørgen 2026-12-17 22:33Z.

## Principle
One list per board, filtered per member/role, never one list per member. Only planned tasks are numbered; the rest keeps coarse priority (critical/high/normal/low) and age. No plan file.

## Details
jhf 2026-12-19 on question 1: one list, the foreman chooses how many (say 20), each role or member gets only its own next from it, the foreman sees the whole. Name: 'plan', not 'up' (jhf: 'up' reads oddly; 'plan' or 'priority'; priority is already the coarse label, so plan). Commands: hug task plan A B C replaces the plan, no cap; hug task plan --add ID [--after ID] / --drop ID; hug task plan with no ids prints it numbered; done or dropped tasks leave it. hug task next takes from the plan first, filtered to what this member may take (role, owner, deps), then falls back to priority. ls and the TUI show the plan numbered on top. MCP task_update action plan. Source for hug team plan (3m16v3). Full order via move/--top stays but is no longer needed.

## Depends on

## Acceptance
- [ ] ~~hug task up A B C, then hug task next returns A; after done A it returns B~~ (not relevant: renamed to plan and filtered per member, jhf answer 1 (2026-12-19); replaced by the checks below, crab, 2026-12-19)
- [ ] ~~ls and the TUI show the up-next list numbered on top, then the rest by priority~~ (not relevant: renamed to plan and filtered per member, jhf answer 1 (2026-12-19); replaced by the checks below, crab, 2026-12-19)
- [ ] ~~a new task never re-ranks the up-next list~~ (not relevant: renamed to plan and filtered per member, jhf answer 1 (2026-12-19); replaced by the checks below, crab, 2026-12-19)
- [ ] hug task plan A B C, then hug task next returns A; after done A it returns B
- [ ] Two members of different roles: each one's hug task next returns its first fit from the same plan, skipping the other's (test)
- [ ] hug task plan with no ids prints the whole plan numbered, as the foreman's view; ls and the TUI show it numbered on top, then the rest by priority
- [ ] A new task never re-ranks the plan; the plan has no length cap (a 25-item plan works)

## Questions
- 2026-12-18T07:36 question 1 by crab to jhf:
  Scope of the up-next list (hug task up A B C, at most 10). (1) One list per board: the foreman orders the team's next 10, members take from it. (2) One list per member: each keeps its own. I recommend (1): one place to steer, and members already pick by role. Answer 1 or 2.
  answered 2026-12-19T13:28 by jhf:
    So I think that if the foreman says what's up next and gives let's say 20 items or however many he chooses, which he's planning to do in this round. Then each role or each member would only get their own next from that list, right? So there's only one list, but you can filter on it to get your relevant pieces, and the foreman has the whole view. The only thing I question is the word up. Hug task next, hug task plan. Maybe plan is better?

## Requests
- 2026-12-19T13:28 request 1 by jhf:
  Or priority.
  resolved 2026-12-19T13:29 by crab:
    Renamed 'up' to 'plan' (hug task plan A B C; 'priority' is taken by the coarse label). One plan per board, any length, the foreman sees it whole; each member's hug task next is its first fit from it. Title, goal, principle, details and checks rewritten; old checks 1-3 struck.

## Notes


mechanic: wren. Rulings: 'first fit' = the first plan item that hug task next would offer this member today (same filters it already applies: state, deps, holder, owner, role if next already filters by role). Add no new role logic. The plan lives in the board's existing config/metadata on hug/tasks (not a new plan file); pick the place where board-wide settings already live and say where in your note. hug task up does not exist yet: no alias needed. TUI: plan numbered on top of the list view only; refresh goldens and review the diff. Fail-first tests per check.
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
- 2026-12-19T13:29 crab read the answer: hug task set pyb4x1
- 2026-12-19T13:29 request 1 in progress by crab: hug task set pyb4x1
- 2026-12-19T13:29 resolved request 1 by crab
- 2026-12-19T13:29 doing/active -> todo/ready (give back; was assignee: crab); was doing_since: 2026-12-18T07:35; doing_with: atbme8
- 2026-12-19T13:30 todo/ready -> doing/active (take)
