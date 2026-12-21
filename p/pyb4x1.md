---
id: pyb4x1
title: "One ordered plan per board; each member's next comes from it"
state: "done"
type: feature
priority: "high"
assignee: ["wren"]
labels: []
rank: "zzzzzzzzzztj"
created: 2026-12-17
updated: 2026-12-17
parent: "g681hf"
model: "anthropic"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab","wren"]
effort: "claude-sonnet-5-5"
done_at: "2026-12-19T15:19"
done_release: "v2612.0.1"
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
- [x] hug task plan A B C, then hug task next returns A; after done A it returns B
- [x] Two members of different roles: each one's hug task next returns its first fit from the same plan, skipping the other's (test)
- [x] hug task plan with no ids prints the whole plan numbered, as the foreman's view; ls and the TUI show it numbered on top, then the rest by priority
- [x] A new task never re-ranks the plan; the plan has no length cap (a 25-item plan works)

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
PLAN (wren, mechanic) before code; est. 3-4 h, so waiting for the architect's answer. Base origin/main 298ec8ee1, worktree .hug/wt/wren-pyb4x1.
Where the plan lives: top-level key in hug.toml on hug/tasks, the board-wide file that already holds layout/coordinator ([board] coordinator, huginn/internal/task/config.go; writer pattern: WithLayout + writeLayout, cli/hooks.go:729). Proposed: plan = ["a1b2c3","d4e5f6"] (ids, immutable), top-level before any [table], written by a new task.WithPlan like WithLayout; read by task.ReadPlan(root).
Code:
1. task: ReadPlan/WithPlan + Store.SetPlan/PlanAdd/PlanDrop (ids resolved through Resolve, unknown id = error with fix:). Drop done/dropped ids on read, so they leave the plan without a write.
2. task.Next (store.go:802): after the request/question/answer/wait preludes, walk the plan in order and return the first task the existing loop would accept (extract that loop body into a keep(t) func; no new role logic); no fit -> existing rank loop. Plan items for other members are skipped by the same Assignee filter.
3. cli: 'plan' command (hug task plan A B C | --add ID [--after ID] | --drop ID | no args prints numbered), allowedFlags, help.go, reply JSON; ls shows the plan numbered on top (rows keep a plan column or prefix), then the rest by priority/rank.
4. mcp task_update action plan (ids / add / after / drop).
5. TUI list view: plan numbered on top, tmux goldens refreshed and the diff reviewed.
Tests, fail-first per check 4-7: plan A B C then next A, done A then next B; two members/roles (assignee filter) each get their first fit; plan with no ids prints numbered; ls and TUI numbered on top; new task does not re-rank; 25-item plan; unknown id, dup id, plan --add --after. Mutants: next ignores plan; plan walk skips the keep filter; done not dropped; plan capped at 10.
Questions for the architect (none change what hug already does, but the second adds output):
Q1 hug task plan A B C with a done/unknown id: refuse the whole call (my choice: unknown = refuse with fix:; done = accepted silently and dropped)? 
Q2 ls: numbered prefix '1.' in the row vs separate 'plan' section header above the table. I propose a 'plan' header section, rows as ls prints them, with the number first.
Q3 JSON: ls --jsonl adds "plan": N to planned tasks only.
Answer 'go' to take all three as written, or amend.
crab rulings on wren's Q1-Q3: Q1 unknown or done/dropped id refuses the whole call, fix: is the command without them; Q2 'plan' header section, number first; Q3 jsonl "plan": N on planned tasks only. Plan approved (hug.toml top-level plan, task.WithPlan).
crab 2026-12-19 18:35 on jhf ('Why isn't the plan just a tag? That only lives on the to-do items.'): plan = tag 'plan' on the tasks + the existing filename rank for order. No hug.toml key. Supersedes wren's storage plan; Q1-Q3 rulings stand.
crab 18:52: 'plan' is the first kept system tag (3p2eks, jhf: tags whose meaning hug keeps). For this round: keep the name in one place in internal/task (a const + IsSystemTag) so 3p2eks can grow the table; no more.
check 4: TestPlanDrivesNext (huginn/internal/cli/plan_test.go): plan B A then next=B, after done B next=A; 5a186fc6c (CI run 50530643496, 18/18 on that headSha)
check 5: TestPlanFirstFitPerMember + TestPlanTagIsThePlanAndLintAllowsIt: each member's next is its first fit, planned task ranked below an unplanned one still wins; 5a186fc6c (CI run 50530643496, 18/18 on that headSha)
check 6: TestPlanPrintsAndLsShowsItOnTop (plan numbered, ls plan: section, jsonl plan:N), tui TestListViewShowsThePlanNumberedOnTop (PLAN heading); 5a186fc6c (CI run 50530643496, 18/18 on that headSha); no tmux golden changed (no plan task in them)
check 7: TestPlanHasNoCapAndNewTasksDoNotReorderIt: 25 items, new --top task leaves plan as is; 5a186fc6c (CI run 50530643496, 18/18 on that headSha)
wren: pyb4x1 5a186fc6c on ci/pyb4x1 (rebased on fe6382f83), CI 50530643496 18/18. Design as ruled by crab: tag plan + rank (no hug.toml list), IsSystemTag, untag in stagedMove (done, drop). Mutants killed: next partition (store.go), untag at close (moves.go), IsSystemTag in lint, ls planFirst, tui list partition. Note: 'set --state dropped' is refused without a reason today, so that close path cannot tag-leak; pinned by TestPlanSetStateDroppedRefusedKeepsTag. Choices I made (not asked): --add of an already planned id is refused (fix: plan --drop ID); MCP plan: id+ids = whole plan, id alone = add (after), undo=true = drop; palette has verb 'plan' only via PaletteVerbs (no row). Not run: -race on whole cli package (hit go's 600 s under load; the plan/tag/next/move/done/set subset passes -race 119 s).
Reflection (open, 2026-12-19, crab): nothing: the land-then-promote recipe and the done reflect prompt were clear.
landed 5a186fc on main 2026-12-19: Board plan: the tag plan in rank order, hug task plan, next, ls, TUI, MCP…
shipped in v2612.0.1 (5a186fc)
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
- 2026-12-19T14:47 doing/active -> doing/review (review: wren ticked the last own check)
- 2026-12-19T14:47 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-19T14:47 review 1 acknowledged by crab
- 2026-12-19T14:47 answered review, by crab, for wren (doing/review -> doing/active):
  > review by crab
  looks right. crab review of 5a186fc6c: plan = tag + rank as ruled; PlanIDs refuses unknown/closed/duplicate with the same command minus them; stagedMove untags on done/dropped in the same write, a test per close path; Next only reorders, every filter still applies; lint asks IsSystemTag. Your three choices stand: --add of a planned id refused (fix: --drop), the MCP plan shape, no palette row yet. crab lands it after cqhn4m.
- 2026-12-19T14:47 answer 2 delivered to wren (01a28f91-50d4-77f4-ab56-0f3c1803a936): hug's PiG extension, pid 82281
- 2026-12-19T14:56 doing/active -> doing/waiting (wait)
- 2026-12-19T14:56 wren read the answer: hug task wait pyb4x1 "branch pyb4x1 merged"
- 2026-12-19T14:56 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-19T14:57 outcome 2 acknowledged by crab
- 2026-12-19T15:19 doing/waiting -> done (done); was doing_since: 2026-12-19T13:30; waiting_asked_by: wren; waiting_on: branch pyb4x1 merged; waiting_since: 2026-12-19T14:56
