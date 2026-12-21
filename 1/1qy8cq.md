---
id: 1qy8cq
title: "One CI wake clears a second recorded --ci wait still pending"
state: "doing"
type: feature
priority: "high"
assignee: ["shark"]
labels: []
rank: "zzzzzzzzzzzt"
created: 2026-12-20
updated: 2026-12-20
parent: "g681hf"
doing_since: "2026-12-20T19:43"
stage: "review"
model: "claude-sonnet-5-5"
effort: "medium"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["shark"]
review_by: "crab"
review_since: "2026-12-20T20:29"
---

## Goal
A member with two recorded CI waits on one task is woken for each run, and stays waiting until every recorded run has ended.

## Purpose
2026-12-20: lion recorded --ci 50657927320 and --ci 50659098543 on xkc80k. The first wake at 17:49 resumed the task; run 2 ended 18:01 green and nothing woke lion: 3 h 20 min idle.

## Principle
A wake resolves only the run it names. Test first with a fake gh and two waits.

## Details
lion: not yet verified in the CIWake code (msg xkwgv5). Waits line on xkc80k shows both runs as unknown.

## Depends on

## Acceptance
- [x] Test (fail-first): two --ci waits on one task, run 1 ends: one wake naming run 1, task still waiting on run 2; run 2 ends: a second wake
- [x] Test: the idle notice to the coordinator still fires when a member is idle with no live wait

## Notes

crab 00:42 cause from lion's pane (hug team run output): 'could not wake lion after CI run 50657927320: lion names two live sessions ...' (sqmry3) and 'could not wake lion after CI run 50659098543: hug task resume xkc80k: exit 2: not-allowed xkc80k: doing/active -> doing/active is not a move a command makes'. So: the first wake's resume set the task active; the second wake's resume refuses active->active and the whole wake gives up, and the message route fails on the duplicate name. A wake must not depend on resume succeeding (resume only when the task is waiting), and must deliver by session id, not by name.

crab rulings (engineer, with sqmry3 after): cause read in huginn/run/team.go:59 CIWake + team/ci.go ciStep. A task's waits keep a woken run's line, so when the member records a 2nd --ci wait the task is waiting again with BOTH lines; the next poll re-wakes run 1 (resume -> active), then run 2's resume fails active->active. Build: (1) a CI wake resolves only its own wait line (drop or mark it met) and resumes the task only when no other wait stays open; the member is told either way. (2) The wake's message reaches the member's own session even when another live session shares its name: hug team run knows its pig session, deliver to it (sqmry3 is the general fix for hug msg; do it next in the same run). (3) A wake that fails tells the coordinator once (w.tell) with the error and a fix: line, not only a line in the pane. Fail-first: fake gh, two --ci waits on one task, run 1 ends then run 2 ends: two wakes, stage waiting between them; a duplicate-name test for delivery. Gate local tests on load < 30, niced.


crab 00:59 (jhf: structure): add to this task: a wait whose run ended but whose wake failed is no longer a live wait, so the h31csj idle notice must fire for it; today lion's dead wait suppressed the notice for 3 h 20 min.
check 1: fail-first 044a415bb on ci/1qy8cq-failfirst, run 50703394858: exactly three red tests: TestTeamCIWakeResolvesOnlyItsOwnRun (ciwake_test.go:139 'run 111 ended and run 222 has not: the task must stay waiting' / stage: active), TestRunTellsTheCoordinatorOnceOfAWakeThatFailed, TestSendAsMemberSessionReachesTheNamedRunAmongTwoOfOneName. Fix b8c543ec1 (main merged), ci/1qy8cq run 50706594042: 18 of 18 success on that SHA.
check 2: existing TestRunTellsTheCoordinatorOfAnIdleMemberAfterTheGrace (huginn/internal/team/idle_test.go:60) covers the idle notice with an active task and no wait; it passes on b8c543ec1 (go test ./huginn/internal/team: ok, and CI 18/18). I added no new test for it; I did not change idleStep.
## History
- 2026-12-20T19:43 todo -> doing/active (take)
- 2026-12-20T20:29 doing/active -> doing/review (review: shark ticked the last own check)
- 2026-12-20T20:29 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T20:29 review 1 acknowledged by crab
