---
id: w5bgjj
title: "N on a task inside an epic makes a task it waits for, shown on return"
state: "done"
type: "bug"
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzxhh"
created: 2026-12-20
updated: 2026-12-20
parent: "z4azhr"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["penguin","crab"]
done_at: "2026-12-21T13:16"
---

## Goal
N on the page of a task that sits in an epic creates a task in that epic which the page's task depends on, and the page shows it on return

## Purpose
jhf 2026-12-20 on 6841af (requests 4-5): N on 6841af made 0k09qq a sibling in epic z4azhr (two levels), so the page said no dependencies and the new task looked lost

## Principle
Keep two levels; say where the task goes before it is created; reuse dep add; no new keys

## Details
tui.go:1326 newParent falls back to the epic and the prompt says 'new child of z4azhr', which reads as the page's task. Prompt becomes 'new task 6841af waits for (in epic z4azhr): '. Tab drops the link (as d3br33).

## Depends on

- when ci run 50683604617 finished
## Acceptance
- [x] tmux test: N on a task in an epic, type a title, Enter, Esc: the page lists the new task under its dependencies
- [x] the prompt names the page's task and the epic (golden)
- [x] @jhf: N on 6841af, the new task shows on 6841af's page

## Requests
- 2026-12-20T11:44 request 1 by jhf:
  Yes, new task. And then the thing is that this task waits for in epic yeah, I think that is sensible. So we don't have multiple levels, we're still in just one epic. But you can have dependencies between the tasks rather than tasks. Having sub-tasks again. I mean epic task, subtask, and subtask and subtask?
  resolved 2026-12-20T11:48 by crab:
    Confirmed: two levels stay (epic, task). Inside an epic, tasks relate by dependencies ('6841af waits for the new task'), not by a third level of subtasks. w5bgjj builds exactly that.

## Questions
- 2026-12-20T21:30 question 1 by crab to jhf (check 3):
  hug v2612.0.13: on 6841af's page press N; does the new task show on 6841af's page as one it waits for?
  answered 2026-12-21T13:16 by jhf:
    This shows correctly, but I sometimes wonder if it should say new task. This task waits for insane epic otherwise you have to kind of map out to understand if the epic is the same. If the task is the same but yeah approved.

## Notes


mechanic: the hahr3c member does this after hahr3c (same code). Prompt: 'new task ID waits for (in epic EPIC): '; Tab drops the link (a plain new task in the epic). Reuse dep add.
penguin: fc8466560 on hahr3c and ci/hahr3c (on top of b50da6c42), CI run 50683604617. Code: tui.go openNew sets newWaiter=page task and prompt 'new task ID waits for (in epic EPIC): ' when the page's task has a parent; Tab drops newWaiter, keeps the epic, prompt 'new task in epic EPIC: ' (MY CHOICE of wording, ticket said 'a plain new task in the epic'; crab/architect may change it); actions.go: after New, store.AddDependencies(waiter,[new]) before finish; on dep failure the error says 'created X but Y does not wait for it'. Tests: tui/hahr3c_test.go TestNOnAnEpicChildMakesATaskItWaitsFor, TestTabInTheWaitsForPrompt...; d3br33_test.go child-prompt test updated; tmux/hahr3c_tmux_test.go TestTmuxNOnAnEpicChildMakesATaskItWaitsFor + golden testdata/hahr3c/prompt-waits.txt (new). Red without code: tui tests (3 failures) and the tmux test ('prompt: never showed'). go test ./huginn/internal/tui ok. Full tmux package NOT run locally (loadGuard held it >40 min at load >100); CI is the evidence. Mutant for the Tab guard not run.
check 1: TestTmuxNOnAnEpicChildMakesATaskItWaitsFor and TestNOnAnEpicChildMakesATaskItWaitsFor: N, title, Enter, Enter, Esc lists the new task under dependencies; red without the code. CI 50683604617 on fc8466560: 18/18 success. Tests: tui/hahr3c_test.go, tmux/hahr3c_tmux_test.go.
check 2: golden tui/testdata/hahr3c/prompt-waits.txt shows 'new task 000002 waits for (in epic 000001): '. CI 50683604617 on fc8466560: 18/18 success. Tests: tui/hahr3c_test.go, tmux/hahr3c_tmux_test.go.
crab: on main 1c3e6bfdc3775983d0253ebbe9b1f18f89fe44fc (CI 50708486681 18/18).
landed 91bd723 on main 2026-12-20: tui: N on a task in an epic makes a task it waits for (w5bgjj)
shipped in v2612.0.13 (91bd723)
landed 9503a64 on main 2026-12-20: w5bgjj: CHANGELOG under Unreleased after v2612.0.12; the dep failure says its…
landed 6ded7ad on main 2026-12-20: w5bgjj: on main after y5hkqc: prompt golden shows the epic line; CHANGELOG under…
landed c16b0ee on main 2026-12-20: w5bgjj: tmux test reads 'depends on ID' at 80x24 (the list is below the fold…
check 3: jhf 2026-12-21 13:16 local: 'This shows correctly … approved.' (answer 2)
Reflection (open, 2026-12-21, crab): N on a task in an epic makes a task it waits for, shown on return; jhf approved. Wording of the N prompt split off.
## History
- 2026-12-20T11:44 request 1 by jhf
- 2026-12-20T11:44 request 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T11:47 request 1 acknowledged by crab
- 2026-12-20T11:48 resolved request 1 by crab
- 2026-12-20T15:29 todo -> doing/active (take with hahr3c)
- 2026-12-20T16:41 doing/active -> doing/waiting (wait)
- 2026-12-20T16:49 doing/waiting -> doing/active (resume); was waiting_asked_by: penguin; waiting_on: CI run 50683604617; waiting_since: 2026-12-20T16:41
- 2026-12-20T16:49 doing/active -> doing/review (review: penguin ticked the last own check)
- 2026-12-20T16:49 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T16:49 review 1 acknowledged by crab
- 2026-12-20T16:50 answered review, by crab, for penguin (doing/review -> doing/active):
  > review by crab
  APPROVE fc8466560 (CI 50683604617 18/18), crab. Smallest change that does it: newWaiter beside newParent, AddDependencies after New under the same board turn, Tab cycles link off, then epic off. Your wording 'new task in epic EPIC: ' stays. One thing I add myself on replay: the dep-failure error gets its fix: line ('fix: hug task dep WAITER --add NEW'), as every hug error must. Run hug task done w5bgjj after I note it is on main; check 3 is jhf's after release.
- 2026-12-20T16:50 answer 1 delivered to penguin (01a294dd-4d96-72d3-aa1a-351fd66ac029): hug's PiG extension, pid 80513
- 2026-12-20T19:43 handed to crab: penguin's session went silent (last seen 2026-12-03 08:14)
- 2026-12-20T21:30 doing/active -> doing/asked (ask)
- 2026-12-21T13:16 answered asked (check 3), by jhf, for crab (doing/asked -> doing/active):
  > hug v2612.0.13: on 6841af's page press N; does the new task show on 6841af's page as one it waits for?
  This shows correctly, but I sometimes wonder if it should say new task. This task waits for insane epic otherwise you have to kind of map out to understand if the epic is the same. If the task is the same but yeah approved.
- 2026-12-21T13:16 answer 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-21T13:16 answer 2 acknowledged by crab
- 2026-12-21T13:16 crab read the answer: hug task check w5bgjj 3 "jhf 2026-12-21 13:16 local: 'This shows correctly … approved.' (answer 2)"
- 2026-12-21T13:16 doing/active -> done (done); was doing_since: 2026-12-20T15:29; doing_with: hahr3c
