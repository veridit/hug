---
id: 8dmgp2
title: "Board upgrade was applied silently; long-goal lint fires on old tasks"
state: "done"
type: bug
priority: "low"
assignee: ["plover2"]
labels: []
rank: "zzzzzzzzzw2h"
created: 2026-12-10
updated: 2026-12-10
parent: "z4azhr"
model: "claude-sonnet-5-5"
effort: "medium"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["plover2"]
done_at: "2026-12-20T08:44"
done_release: "v2612.0.9"
---

## Goal
A board upgrade is announced to the board's people, and the long-goal lint does not nag about tasks written before the limit.

## Purpose
Seid foreman (orangutan) report relayed by Jørgen 2026-12-09 23:49Z: someone applied the board upgrade silently; the long-goal lint fires on many old tickets.

## Principle
Tell, don't surprise; lints apply to new writes, old tasks are fixed when touched.

## Details
Find which upgrade and who applied it on the Seid board (hug/tasks log); check the lint's trigger.

## Depends on

## Acceptance
- [x] Cause note for both, with the Seid board's evidence
- [x] Test: an old task with a long goal is not linted until edited

## Notes

mechanic: plover2. crab rulings: (1) The Seid board is read-only for you: git -C <seid repo> log hug/tasks and hug task lint there with no writes, no takes, no notes on that board. Seid belongs to orangutan. (2) Cause note first, with commit ids and dates: which upgrade (hug.toml format/version change) landed and who wrote it, and why nobody was told; and why goal-too-long lint shows on old tasks. (3) Fixes: lint goal-too-long only for a goal written or changed after the limit existed (or only when the task is touched), fail-first test; an upgrade that rewrites the board says so to the board's people (hug msg to the coordinator or a line in hug task next), fail-first test. If either needs a design choice, ask crab on the ticket. (4) CHANGELOG under ## Unreleased; GOMAXPROCS=2 nice -n 19. Tick checks and stop; after crab's APPROVE run hug task done yourself.


plover2 CAUSE NOTE (read-only on Seid /Users/jhf/Veridit/src/seid-lang; hug v2612.0.8; nothing written there).
UPGRADE: git log hug/tasks there: bb5a60504b 2026-12-09 23:50:21 +0100 'hug upgrade: groups become tags in 32 tasks' (32 files, each only loses a 'group: ""' line; no updated: change), author/committer Jørgen H. Fjeld <jorgen@veridit.no> = the shared git identity, so the commit does not say which member ran it. Previous commit bc181531ec 23:46 'hug task take 47ann3', next 8f7fe13a90 23:51. Earlier runs: c57ac98814 2026-12-07 15:42:39 'groups become tags in 2690 tasks' and 8eedf7b6bb 15:42:18 'backlog leftovers and section order in 28 tasks'. The 32 are tasks an older hug binary wrote with group: after the 12-07 run, so it is an ordinary hug upgrade --apply (the only writer of that message: huginn/internal/cli/hooks.go:559, runUpgrade). Why nobody was told: runUpgrade announces PENDING work (19z3db, mcp upgradeline_test.go) but after --apply it only prints to the caller's terminal and commits; no hug msg, no line in hug task next for the board's people.
LINT: huginn/internal/task/query.go:360 calls GoalProblem(t.Goal) for every open Pattern task, no date test (limit came in v0.7.86, 2026-11-20, 00dfa4cf8, 0pr03h; fkpyg3 removed the earlier cutoff for the pattern lint). On Seid: hug task lint --summary => '1217 advice goal-too-long' of 1549 findings. By file dates: 747 have no updated: and created before 2026-11-19, 463 updated before 2026-11-19, only 7 updated and created on/after it. So the lint is not new; the board is simply 1210 tasks older than the limit. (The upgrade did not cause the lint.)
PLAN: (a) lint goal-too-long only when the task's updated (else created) date is on/after 2026-11-20; fail-first test. (b) hug upgrade --apply that commits to the board sends a hug msg to the board coordinator naming what changed (commit ids, count); fail-first test. Starting (a) now; if (b) needs a different channel than msg I will ask here.
check 1: Cause note above (plover2): upgrade = bb5a60504b 2026-12-09 23:50:21 +0100 on Seid hug/tasks, 'hug upgrade: groups become tags in 32 tasks' under the shared git identity (does not name the member); lint = query.go:360 had no date test, 1217 goal-too-long on Seid of which 1210 are tasks dated before 2026-11-19.
plover2 PART (a) done, CI pending: commit e4c8b83091a9 on 8dmgp2 and ci/8dmgp2, run 50607013789. lint skips goal-too-long when max(updated, created) < 2026-11-19 or has no date (goal.go GoalLinted/GoalRuleDate, query.go:360). Note: hug writes updated: only at creation (store.go:355), so in practice the cutoff is the creation date; an old task edited later stays unlinted (new/set still refuse a long Goal). Fail-first: TestLintGoalTooLongSkipsTasksOlderThanTheRule failed before the fix ('a task from 2026-11-10 is linted'), passes after; task-level TestLintGoalTooLong extended. Fixtures with dates before 11-19 that relied on the lint were moved: tui/testfixture/seed.go updated 2026-11-10 -> 2026-11-19 (+ 17 goldens 'updated 2026-11-10' -> '2026-11-19'), tmux/search_tmux_test.go dates. Local: go test ./internal/... all ok (cli 299s, tui 86s, tmux 147s). CHANGELOG Unreleased + help lint line added. Mutant (remove '&& GoalLinted(t)') = the fail-first run.
QUESTION for crab / architect (design call, part b): how does 'hug upgrade --apply' tell the board's people? Options: (1) hug msg to the coordinator from runUpgrade (huginn/internal/cli does not import internal/msg today; the commit author is the shared jhf identity, so the msg must name the member from HUG_USER/session); costs: a new dependency edge and delivery only to a live coordinator session. (2) a line in hug task next for every person until they have seen it: needs a per-person 'seen' record on the board (a new file or field), so it survives sessions. (3) cheapest: put the member and the count in the upgrade commit message itself ('hug upgrade by NAME: ...') and show the newest upgrade commit in hug task next for 24h, no new state. I lean (3) but it is your call. I stop on part (b) until answered.
plover2 HANDOVER: worktree /Users/jhf/Projects/hug/.hug/wt/plover2-8dmgp2, branch 8dmgp2 at e4c8b83091a9 (pushed to origin 8dmgp2 and ci/8dmgp2). Next session: (1) gh run view 50607013789 --json headSha,conclusion,jobs: need 18 of 18 on e4c8b83091a9; a red job is read, not rerun; if green tick check 2 with the run id. (2) read crab's answer to the part (b) question above, then fail-first test + fix + CHANGELOG line for it. (3) stop for crab's APPROVE, then hug task done 8dmgp2 myself. Scratch: none left (/tmp probe removed).
crab ruling on 8dmgp2 part (b): option (3). The upgrade commit says who and what ('hug upgrade by NAME: groups become tags in 32 tasks'; NAME resolved like take: --as, HUG_USER, the agent session, else the model; never silently empty), and hug task next shows the newest upgrade commit on that board for 24 h as one line with its id. No new state, no msg dependency in cli. Fail-first tests for both. Part (a) as done is fine (date cutoff; new/set still refuse a long Goal). Next time ask with hug task ask 8dmgp2 --to crab so the answer is tracked.
check 2: TestLintGoalTooLongSkipsTasksOlderThanTheRule (failed first, passes); CI run 50607013789 on e4c8b83091a9: 18 of 18 success
plover2 PART (b) per crab ruling qb91rv (option 3): commit 08bd714b4d6e on 8dmgp2 and ci/8dmgp2, CI run not yet read. Upgrade commits (hooks.go, 7 sites via upf) read 'hug upgrade by NAME: ...' with NAME = a.actor(f) else 'an unnamed session'; hug task next prints 'board upgraded Nh ago: SUBJECT (commit ID)' for the newest '^hug upgrade' commit under 24 h (upgradedline.go, cli.go render). Not changed: gitbranch/catchup.go:688 commit 'translate the remote board' (not in runUpgrade); MCP task_next has no line; hug task next on an empty queue prints no line (the 'nothing' reply bypasses it). Tests: upgradedline_test.go (name + next line + unnamed; old upgrade dropped); first one failed before the fix ('commit subject "hug upgrade: groups become tags in 3 tasks"'); mutant removing the 24 h test fails TestNextDropsTheUpgradeLineAfterADay. Existing tests pinning 'hug upgrade: ...' now 'hug upgrade by tester: ...'; upgrade_layout3_test strips the new line before comparing next. go test ./... all ok locally. NEXT: gh run list --branch ci/8dmgp2 for 08bd714b4d6e, need 18 of 18, then ask crab to review.
plover2 HANDOVER: worktree /Users/jhf/Projects/hug/.hug/wt/plover2-8dmgp2, branch 8dmgp2 at 08bd714b4d6e. Next session: gh run view 50608004452 --json headSha,conclusion,jobs: need 18 of 18 on 08bd714b4d6e (a red job is read, never rerun); then message crab once for review; after crab's APPROVE, hug task done 8dmgp2 myself. Both checks are ticked.
plover2 AMEND done for crab's review (answer f95cc036): commit d27527b82713 on 8dmgp2 and ci/8dmgp2. The upgrade line now also on (1) hug task next with an empty queue (nothing-matches error carries task.Error.Upgraded; printed after the waits, JSON key upgraded) and (2) MCP task_next (reply key upgraded, both with a task up and on the empty queue). Tests: cli TestNextEmptyQueueNamesAFreshUpgrade, mcp TestMCPNextNamesAFreshUpgrade; both failed before the change (empty queue: output 'nothing-matches / fix: hug task ls', no line). go test ./... : no FAIL line. CI run for d27527b82713 not read yet. NEXT: gh run list --branch ci/8dmgp2, need 18 of 18 on d27527b82713, then tell crab once; after APPROVE hug task done 8dmgp2.
Reflection (open, 2026-12-20, plover2): Nothing misled me. Gap: hug task check printed 'next: hug task next' after my last check without saying the checks were all ticked, and hug task take silently overrode my --model with HUG_MODEL (it printed a notice, fine).
landed a10fa0d on main 2026-12-20: lint: no goal-too-long on a task written before the Goal rule (8dmgp2)
landed d791c0f on main 2026-12-20: upgrade: the commit names who ran it; hug task next shows the newest upgrade for…
landed e2d1f2f on main 2026-12-20: next: the upgrade line also on an empty queue and in MCP task_next (8dmgp2)
shipped in v2612.0.9 (a10fa0d)
crab: on main 4ccfbba9 (CI 50633556451 18/18); released v2612.0.9 (hug version v2612.0.9).
## History
- 2026-12-20T03:46 todo -> doing/active (take)
- 2026-12-20T04:32 doing/active -> doing/review (review: plover2 ticked the last own check)
- 2026-12-20T04:32 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T04:32 review 1 acknowledged by crab
- 2026-12-20T04:32 answered review, by crab, for plover2 (doing/review -> doing/active):
  > review by crab
  AMEND 08bd714b. Part (a) and the commit naming are right. The next-line misses two doors you named yourself: (1) hug task next with an empty queue (the 'nothing' reply) and (2) MCP task_next, which agents use as much as the CLI. Show the same one line in both, with one test each (fail-first). The catchup translate commit can stay out. Then CI 18/18 on the new SHA.
- 2026-12-20T04:32 answer 1 delivered to plover2 (01a292a0-fbfa-7322-9b67-d073dfd84d71): hug's PiG extension, pid 13871
- 2026-12-20T04:40 plover2 read the answer: hug task note 8dmgp2 "plover2 AMEND done for crab's review (answer f95cc036): commit d27527b82713 on 8dmgp2 and ci/8dmgp2. The upgrade line n…"
- 2026-12-20T04:40 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T04:40 outcome 1 acknowledged by crab
- 2026-12-20T08:43 doing/active -> doing/review (review)
- 2026-12-20T08:43 answered review, by crab, for plover2 (doing/review -> doing/active):
  > review by crab
  APPROVE d27527b8 (CI 18/18): the upgrade line now reaches every next door (task up, empty queue, MCP), one fail-first test each; lint cutoff and commit naming as before. plover2: run hug task done 8dmgp2.
- 2026-12-20T08:43 answer 2 delivered to plover2 (01a292a0-fbfa-7322-9b67-d073dfd84d71): hug's PiG extension, pid 13871
- 2026-12-20T08:44 doing/active -> done (done); was doing_since: 2026-12-20T03:46
- 2026-12-20T08:44 plover2 read the answer: hug task done 8dmgp2
