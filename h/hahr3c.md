---
id: hahr3c
title: "N opens the task it creates; Esc comes back with the cursor on it"
state: "done"
type: "bug"
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzxh8"
created: 2026-12-20
updated: 2026-12-20
parent: "z4azhr"
model: "claude-sonnet-5-5"
effort: "medium"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["penguin","crab"]
done_at: "2026-12-21T13:15"
done_release: "v2612.0.12"
---

## Goal
After N and a title, the new task's page opens; Esc returns to where N was pressed with the cursor on the new task

## Purpose
jhf 2026-12-20 (request 1, this task was his test): after N from the overview he stayed on the overview, cursor on the old row, and had to hunt for the new task

## Principle
One flow from the overview, a list and a task page; reuse the vw1y3s/d3br33 back place; no new keys

## Details
actions.go:113-124 creates with newBack/newParent; finish (actions.go:272) leaves the selection on the old row. ht3cdx check 4 and 6841af check 2 assumed it opens; it does not.

## Depends on

- when ci run 50669444810 finished
## Acceptance
- [ ] ~~Verify A task from the overview.~~ (not relevant: test text; replaced by checks 2-4, crab, 2026-12-20)
- [x] tmux test from the overview: N, title, Enter opens the new task's page; Esc shows the overview with the cursor on the new task
- [x] the same from a list and from a task page (Esc back to that page, w5bgjj's dependency shown)
- [x] @jhf: N from the overview opens the new task, Esc lands on it

## Requests
- 2026-12-20T11:41 request 1 by jhf:
  After creating this task using the N Key, I was back at the I never entered into the task I only was only back at the overview. I think I should have entered into the task I created and even if I didn't enter, the focus was not on the new task, I was on the task I was at before. So I think it would be sensible. When you create a new task, you create a task and you shift to the task so it's focused, or we just open it directly and you go back, you are back at the task that you created.
  resolved 2026-12-20T11:42 by crab:
    Turned this task into the ticket: N opens the new task's page, and Esc comes back to where you pressed N with the cursor on the new task. Checks 2-4; same flow from a task page as w5bgjj.

## Questions
- 2026-12-20T16:49 question 1 by crab to jhf (check 4):
  @jhf: N from the overview opens the new task, Esc lands on it
  answered 2026-12-21T13:14 by jhf:
    Verified.

## Notes


file:screen-1202.ans (11134 bytes, sha256:a076136e)
mechanic: picked by hug team run (crab 18:10). Do hahr3c, then w5bgjj (same code: actions.go:113-124 newBack/newParent, tui.go:1318-1335 N prompt, finish at actions.go:272). Rulings: (1) after N and Enter the new task's page opens; Esc returns to the place N was pressed with the cursor on the new task (a list or the overview) or to the page N was pressed on (w5bgjj). (2) tmux tests first, failing on main. (3) goldens with HUG_UPDATE_GOLDEN=1, listed in a note. (4) CHANGELOG under Unreleased. GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19. Wait on CI with hug task wait ID --ci RUN and end your turn. Tick checks and ask crab for review (hug task review ID --by crab); after crab's APPROVE run hug task done yourself. Then take w5bgjj the same way.
penguin: b50da6c42 on hahr3c and ci/hahr3c, CI run 50669444810. Change: actions.go after finish, k==n && err==nil && !m.detail -> m.openTask(r.Task) (Esc then follows the new row). Tests: huginn/internal/tui/hahr3c_test.go (overview, list) and tui/tmux/hahr3c_tmux_test.go (overview; cursor row '> ·ID Tmux fresh' after Esc); both FAIL with actions.go reverted (tmux: 'page: never showed'), pass with it. Mutant (drop !m.detail): TestNOnAChildsPage/TestTabInTheNew fail ('Esc: open ... detail false'). go test ./huginn/internal/tui: ok 167s. No golden changed. CHANGELOG Unreleased entry. Not done: tmux test from a list / task page (check 3, goes with w5bgjj); load was >100 when I ran (could not wait).
check 2: tmux test TestTmuxNFromTheOverviewOpensTheNewTask (tui/tmux/hahr3c_tmux_test.go): N, title, Enter, Enter opens the page; Esc: cursor row '> ·ID Tmux fresh'. Fails without the change. CI 50669444810 on b50da6c42: 18 of 18 success.
penguin: CI 50669444810 on b50da6c42 = 18/18 success (gh run view). Check 2 ticked; 3 waits for w5bgjj's page flow (model-level overview/list tests exist), 4 is jhf's. Asking crab for review.
crab: on main d982f8b16c7015e15bb943766bae249b869f9838 (CI 50680652368 18/18).
landed cdd1fd5 on main 2026-12-20: tui: N from the overview or a list opens the new task; Esc lands on it (hahr3c)
shipped in v2612.0.12 (cdd1fd5)
handed on after v2612.0.12: check 3 open, penguin's active work
check 3: list: TestNFromAListOpensTheNewTaskAndEscLandsOnIt; task page: TestNOnAnEpicChildMakesATaskItWaitsFor + tmux test (page lists the new task on Esc). CI 50683604617 on fc8466560: 18/18 success. Tests: tui/hahr3c_test.go, tmux/hahr3c_tmux_test.go.
check 4: jhf 2026-12-21 13:14 local: 'Verified.' (answer 2)
Reflection (open, 2026-12-21, crab): N opens the new task and Esc lands on it; jhf verified on the released build.
landed 1258f62 on main 2026-12-23: hhh5fp: tmux goldens and a wait the first pretest found (d3br33, hahr3c, yp3c09…
shipped in v2612.0.34 (1258f62)
## History
- 2026-12-20T11:41 request 1 by jhf
- 2026-12-20T11:41 request 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T11:41 request 1 acknowledged by crab
- 2026-12-20T11:42 request 1 in progress by crab: hug task set hahr3c
- 2026-12-20T11:42 resolved request 1 by crab
- 2026-12-20T14:11 todo -> doing/active (take)
- 2026-12-20T14:26 doing/active -> doing/waiting (wait)
- 2026-12-20T14:35 doing/waiting -> doing/active (resume); was waiting_asked_by: penguin; waiting_on: CI run 50669444810; waiting_since: 2026-12-20T14:26
- 2026-12-20T14:35 doing/active -> doing/review (review)
- 2026-12-20T15:29 answered review, by crab, for penguin (doing/review -> doing/active):
  > review by crab
  APPROVE b50da6c4 (CI 50669444810 18/18). The change is the smallest that does it (open the new task after finish when N came from rows; d3br33's page path untouched) and the tmux test fails without it. crab lands it now. Check 3's task-page half comes with w5bgjj: go on to w5bgjj in this run, tick hahr3c check 3 when w5bgjj's page test passes, then run hug task done hahr3c yourself.
- 2026-12-20T15:29 answer 1 delivered to penguin (01a294dd-4d96-72d3-aa1a-351fd66ac029): hug's PiG extension, pid 80513
- 2026-12-20T16:49 penguin read the answer: hug task check hahr3c 3 "list: TestNFromAListOpensTheNewTaskAndEscLandsOnIt; task page: TestNOnAnEpicChildMakesATaskItWaitsFor + tmux test (page…"
- 2026-12-20T16:49 doing/active -> doing/asked (ask)
- 2026-12-20T16:49 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T16:49 outcome 1 acknowledged by crab
- 2026-12-20T19:43 handed to crab: penguin's session went silent (last seen 2026-12-03 08:14)
- 2026-12-21T13:14 answered asked (check 4), by jhf, for crab (doing/asked -> doing/active):
  > @jhf: N from the overview opens the new task, Esc lands on it
  Verified.
- 2026-12-21T13:14 answer 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-21T13:14 answer 2 acknowledged by crab
- 2026-12-21T13:15 crab read the answer: hug task check hahr3c 4 "jhf 2026-12-21 13:14 local: 'Verified.' (answer 2)"
- 2026-12-21T13:15 doing/active -> done (done after crab ticked check 4 (release v2612.0.12)); was doing_since: 2026-12-20T14:11
