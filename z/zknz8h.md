---
id: zknz8h
title: "Every take records the taker in held_by, budgeted or not"
state: "doing"
type: feature
priority: "high"
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzzu"
created: 2026-12-18
updated: 2026-12-18
parent: "ezjqqz"
stage: "review"
model: "anthropic"
effort: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
doing_since: "2026-12-18T08:36"
review_by: "finch"
review_since: "2026-12-19T08:34"
---

## Goal
A name that ever held a task is in its held_by, so a budget set later cannot be raised by a past holder

## Purpose
vnn2f6 round-4 S4 probe (otter): X takes with no budget, gives back, jhf sets --budget 90 while todo, X runs 'set ID --budget 500' and gets code 0, because held_by is written only at a budgeted take or a set on a doing task (store.go:419, :746).

## Principle
One rule for 'held': written at take, never inferred from history. Nothing reads held_by as 'is budgeted'; budget presence is its own check.

## Details
crab ruling on vnn2f6 (2026-12-18). Watch: unbudgeted task files gain a held_by line; cache SchemaVersion/fingerprint if the field's write path changes; stoppedTasks must still skip tasks with no budget. Needs a finch review: it changes who may set a budget.

## Depends on

## Acceptance
- [x] Test: X takes with no budget, gives back, a person sets a budget while todo, X's set --budget is refused with a fix: line
- [x] Test: a task with held_by but no budget is never stopped

## Notes


check 1: TestBudgetUnbudgetedTakeRecordsHolder (huginn/internal/cli/budget_heldby_test.go): failed before the fix (code 0, 'budget: 90.00 -> 500.00'), passes after; store.go holdBy at every take
check 2: TestBudgetHeldByWithoutBudgetNeverStops passes; mutant removing the Budget==''&&Estimate=='' skip in stoppedTasks survives: equivalent, budgetReport returns nil with no budget/estimate (budget.go:37)
09ee1137 branch zknz8h-otter, CI 50296588219 18/18 on that headSha. go test ./cli ./task ok. SchemaVersion not bumped: Parse unchanged, only the take write path. CHANGELOG under Unreleased. Open: finch review.
mechanic: otter (fresh session). crab rulings on finch answer 1: do MUST 1 (held_by written wherever a doing task's assignee is set or leaves: the give-back that clears the assignee (moves.go:642), Set assignee, HandOver; B1-B3 from /Users/jhf/.jcode/scratch/finch-zknz8h/b_test.go.txt as fail-first tests; kill M1, M2 (B4 as a test), M3). SHOULD 1 comments: fix. SHOULD 2: yes, wanted: a past holder may not set even the first budget; say so in the CHANGELOG. M5: add the scan-count test if cheap, else note it. No backfill of old boards. Base on origin/main, CHANGELOG under ## Unreleased.
crab 14:53Z handover (Jørgen travelling, team paused): otter's amend is at 6fc17ab9 on zknz8h-otter and ci/zknz8h-otter (pushed, worktree /Users/jhf/.jcode/scratch/wt-otter-zknz8h clean). otter was waiting on its CI when stopped; he did not put it in review. Next: check CI on 6fc17ab9 is 18/18, read otter's notes, then fresh finch re-review (B1-B3, M1-M3).
## History
- 2026-12-18T07:27 todo -> doing/active (take)
- 2026-12-18T07:54 doing/active -> doing/review (review: otter ticked the last own check)
- 2026-12-18T07:54 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-18T07:54 review 1 acknowledged by crab
- 2026-12-18T07:55 handed to crab: otter's session went silent (last seen 2026-12-02 09:16)
- 2026-12-18T08:35 answered review, by finch, for crab (doing/review -> doing/active):
  > review by finch
  AMEND 09ee1137 (zknz8h-otter): the take path is right, but three other ways to become a holder still leave held_by empty, and one of them the agent can do alone, so the hole the task closes is still open.
  
  FACTS. Diff origin/main 7b1e13a9...09ee1137: one commit, 3 files (CHANGELOG.md +4, cli/budget_heldby_test.go +38, task/store.go 9 lines: the budget condition dropped at store.go:745). main is an ancestor (git merge-base --is-ancestor). CI: gh run view 50296588219 -> headSha 09ee1137ecec, success, 18 of 18 jobs success. CHANGELOG entry under ## Unreleased (line 7, above v0.7.151), no conflict-marker line. Model trailer present.
  
  MUST 1 (the goal: 'a name that ever held a task is in its held_by'). held_by is written only in transitionFull with a user (store.go:745) and at set --budget on a doing task (:419). Not written: Set assignee (store.go:410), HandOver (handover.go:101), set --state doing (store.go:382 passes user ""). My tests, /Users/jhf/.jcode/scratch/finch-zknz8h/b_test.go.txt (copy into huginn/internal/cli/ as a _test.go; go test -run TestFinchB -v), each: become holder, give back, 'third' sets --budget 90, tester sets --budget 500:
   B1 tester alone: set ID --assignee tester; set ID --state doing (show: 'doing ... taken by: tester'), no take at all -> held_by lines: [] ; 'past holder raised the budget: code 0 ... budget: 90.00 -> 500.00'. FAIL.
   B2 other takes, set ID --assignee tester -> held_by: ["other"] ; code 0, 'budget: 90.00 -> 500.00'. FAIL.
   B3 other takes, store.HandOver to tester (what deduce.go:257 does for a gone session) -> held_by: ["other"] ; code 0, 'budget: 90.00 -> 500.00'. FAIL.
   B4 take --with: PASS (recorded).
  B1 is the serious one: an agent skips 'take' and the rule never applies to it. Rule to build (engineer's choice of place, I do not write it): held_by is written wherever the assignee of a doing task is set or leaves, not only in take; the one place every route passes is the give-back that clears the assignee (moves.go:642), plus Set assignee and HandOver. B1-B3 as fail-first tests. hug task edit setting 'state: doing' and 'assignee:' by hand is the same family (editGuard compares budgetLines only, budget.go:299); not run by me, the give-back place would cover it.
  
  SHOULD 1. Stale comments now say the opposite of the code: document.go:231 'held this task while it had an estimate or a budget'; cache.go:26 'the names that held a budgeted task'.
  SHOULD 2. A consequence to state in the CHANGELOG, for crab to confirm it is wanted: a past holder of a task that never had a budget can now not set its FIRST budget either. Seen in my first B2 run: 'set ID --budget 90' by the earlier taker -> 'other holds or held this task, so it cannot change its own budget; nothing changed' + fix: hug task ask. It follows from the ruling; before this commit it was allowed.
  
  MUTANTS (mine; go test -overlay over ./huginn/internal/task/ and ./huginn/internal/cli/, full packages, ~7 min each; log /Users/jhf/.jcode/scratch/finch-zknz8h/mut.log, script mut.py), all at store.go:745 unless said:
   M1 'user != "" && len(d.Task.HeldBy) == 0' (only the first holder recorded): SURVIVES (ok task 14.6s, ok cli 465.0s). Kill: X takes, gives back, Y takes, gives back, budget set by a third, Y's set --budget refused.
   M2 '&& with == ""' (take --with not recorded): SURVIVES (ok, ok 435.3s). Kill: my B4 as a test.
   M3 '&& d.Task.Stage != "review"' (a take of a task in review not recorded): SURVIVES (ok, ok 410.2s). Kill: review asked, given back/taken by X in stage review, give back, budget, X refused.
   M5 budget.go:199 drop '&& (t.Budget != "" || t.Estimate != "")' in budgetGate: SURVIVES (ok, ok 412.7s). Same answers, only an extra PiG-log scan on boards with no budget; equivalent in behaviour, but since nearly every todo task now has held_by this condition is the only thing keeping 'never scans PiG logs without a budgeted task' true, and nothing pins it. A test that counts the scan would kill it; SHOULD, not MUST.
   M4 ('from != "doing"') did not build (from is declared later): not a mutant, not replaced; M1 covers the second-holder case.
  The author's two tests pass on the SHA (TestBudgetUnbudgetedTakeRecordsHolder 1.02s, TestBudgetHeldByWithoutBudgetNeverStops 1.04s).
  
  NOT CHECKED: tui and mcp packages under the mutants (they call the same store.Take/Set); Windows locally; tasks already on real boards, whose earlier unbudgeted takers are in History only and stay out of held_by (no backfill in this commit; crab's call whether that matters); hug task edit route by a run.
  Re-review: the amend's diff from 09ee1137, B1-B3 and M1-M3 again.
- 2026-12-18T08:35 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-18T08:35 answer 1 acknowledged by crab
- 2026-12-18T08:35 crab read the answer: hug task note zknz8h "mechanic: otter (fresh session). crab rulings on finch answer 1: do MUST 1 (held_by written wherever a doing task's ass…"
- 2026-12-18T08:36 doing/active -> todo/ready (give back; was assignee: crab); was doing_since: 2026-12-18T07:27
- 2026-12-18T08:36 todo/ready -> doing/active (take)
- 2026-12-18T09:53 handed to crab: otter's session went silent (last seen 2026-12-02 09:16)
- 2026-12-19T08:34 doing/active -> doing/review (review)
