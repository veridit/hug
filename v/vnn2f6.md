---
id: vnn2f6
title: "Budget gate follow-ups from finch's z64afg review"
state: "done"
type: feature
priority: "high"
assignee: ["otter"]
labels: []
rank: "zzzzzzzzzzzj"
created: 2026-12-17
updated: 2026-12-17
parent: "ezjqqz"
model: "anthropic"
effort: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-18T07:27"
done_release: "v0.7.151"
---

## Goal
Close finch's round-6 SHOULDs and survivors on the budget gate, each with a fail-first test.

## Purpose
z64afg landed with these open (finch APPROVE 57a20757); none changes who may spend, S1 misleads a stopped agent.

## Principle
One small commit per item; no new rules; tests pin what each line does.

## Details
From finch's verdict 6 on z64afg (files /Users/jhf/.jcode/scratch/finch-z64afg/r6/): S1 bare 'hug task people' (a read) refused to a stopped name; refuse only people add. S2 askFix names the stopped actor itself; skip the actor. S3 lib-land default job count pinned by no test (test-land exports 8): one promote case with LAND_CI_JOBS unset and ci.yml's count. S4 team texts (common.md:9, architect.md:7, engineer.md:4) and ci.yml:74-82 still say 8 jobs / two shards. S5 CHANGELOG z64afg line: a person on the board who held the task may revise too. Survivors N1 (verified agent on people list must stay stopped: finch's TestFinch6VerifiedAgentOnBoardStopped), N3 (board person exempt also in todo). Round-4 S4: held_by for a task budgeted while todo.

## Depends on

## Acceptance
- [x] Each item has a fail-first test or a doc change, landed with CI green
- [x] finch's r6 tests pass on main

## Notes


otter 2026-12-18: on branch vnn2f6-otter (worktree /Users/jhf/.jcode/scratch/wt-otter-vnn2f6, from main 3abed296). f73b77b0 S1 S2 (finch's TestFinch6StoppedListsPeople and a new TestFinch6AskFixSkipsActor fail before budget.go, pass after); next commit N1 N3 pins (mutants killed: N3 -> TestBudgetBoardPersonNotStoppedWhenTodo, N1 -> TestFinch6VerifiedAgentOnBoardStopped). Round-4 S4 is a DESIGN QUESTION, not done: probe shows X takes with no budget, gives back (assignee cleared), jhf sets --budget 90 while todo, X then runs 'set ID --budget 500' code 0 (held_by is only written at a budgeted take or a set on a doing task, store.go:419, :746). Options: (a) record the assignee in held_by on every doing->todo/other move (adds a held_by line to unbudgeted task files; gate would then also treat them as budgeted), (b) record it when a budget is set on a todo task whose history shows a past assignee, (c) leave it: X has no budget while it held it. Waiting for the architect; I do S3 S4 S5 meanwhile.
otter 2026-12-18: pushed ac254249 (branch vnn2f6-otter, ci/vnn2f6-otter), CI run 50286627307. Commits f73b77b0 S1 S2 (reverting budget.go makes TestFinch6StoppedListsPeople and TestFinch6AskFixSkipsActor fail), 0781cebb N1 N3 pins (mutants: personExempt agent->false fails TestFinch6VerifiedAgentOnBoardStopped; State==doing && personExempt fails TestBudgetBoardPersonNotStoppedWhenTodo), ac254249 S4 S5 (texts 8->18, land/release messages without a count, scripts/test-ci-shard.sh gained 2 checks that fail on the old texts: 'want [] got [... 8/8 ...]'; S3 was already pinned there: line 110 fails with default 9 vs 18, which kills finch's S3 survivor). Local: cli 391s ok, mcp ok, team ok, test-ci-shard.sh no FAIL, test-land.sh 111 PASS, niced. Open: round-4 S4 design question above (architect). Next: CI 18/18 on ac254249, then review by crab, message crab.
otter: CI 50286627307 on ac254249c3acc5b58681ecde1bf89d3230995dd0: completed success, 18 of 18 jobs success (gh run view --json headSha,conclusion,jobs). Handover: nothing pending but crab's review and the round-4 S4 question; files in worktree /Users/jhf/.jcode/scratch/wt-otter-vnn2f6.
check 1: ac254249 (CI 50286627307 18/18): S1 S2 N1 N3 S4 S5 each with a fail-first test or mutant, S3 already pinned by test-ci-shard.sh:110; round-4 S4 moved to its own task by crab's ruling
check 2: TestFinch6StoppedListsPeople and TestFinch6VerifiedAgentOnBoardStopped are in huginn/internal/cli/budget_finch6_test.go and pass on ac254249 (CI 18/18); on main once crab lands it
check 2: main 69dc901d (CI 50289027530 18/18, attempt 3 after no-runner requeues): go test -run Finch6 ./huginn/internal/cli/ -> PASS TestFinch6StoppedListsPeople, TestFinch6VerifiedAgentOnBoardStopped (both finch r6 tests in scratch/finch-z64afg/r6), TestFinch6AskFixSkipsActor; ok 3.8s
Reflection (open, 2026-12-18, crab): Round-4 S4 needed a ruling the mechanic could not make; the task listed it as an item instead of a question. Ruled and split to zknz8h.
landed f73b77b on main 2026-12-18: budget gate: a bare people passes to a stopped name; the ask fix skips the actor…
landed 0781ceb on main 2026-12-18: budget gate: pin board person exempt in todo and a verified agent on the board…
landed ac25424 on main 2026-12-18: team texts, land and release name ci.yml's job count; test pins them; CHANGELOG…
shipped in v0.7.151 (f73b77b)
## History
- 2026-12-18T06:22 todo -> doing/active (take)
- 2026-12-18T06:48 doing/active -> doing/review (review)
- 2026-12-18T06:48 answered review, by crab, for otter (doing/review -> doing/active):
  > review by crab
  crab review of ac254249: looks right (budget.go diff read: bare people passes, people with args refused, askFix skips the actor; CI 50286627307 18/18). Landing it. Round-4 S4 ruling: the family is 'held' known only for budgeted takes. Fix is not (a)/(b)/(c) but: every take writes the taker to held_by, budgeted or not, and nothing reads held_by as 'is budgeted'. Filed as its own task (needs finch, it changes who may set a budget); vnn2f6 closes without it.
- 2026-12-18T06:48 answer 1 delivered to otter (01a288e2-fed0-71e3-b3a1-e70af25a46cf): hug's PiG extension, pid 56263
- 2026-12-18T06:48 otter read the answer: hug task check vnn2f6 1 "ac254249 (CI 50286627307 18/18): S1 S2 N1 N3 S4 S5 each with a fail-first test or mutant, S3 already pinned by test-ci-…"
- 2026-12-18T06:48 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-18T06:48 doing/active -> doing/review (review: otter ticked the last own check)
- 2026-12-18T06:48 review 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-18T06:48 outcome 1 acknowledged by crab
- 2026-12-18T06:48 review 2 acknowledged by crab
- 2026-12-18T07:27 doing/review -> done (done); was doing_since: 2026-12-18T06:22; review_by: crab; review_since: 2026-12-18T06:48
