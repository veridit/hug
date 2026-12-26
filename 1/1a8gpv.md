---
id: 1a8gpv
title: "The estimate's projection never locks a task out of its own checks"
state: "done"
type: feature
priority: ""
assignee: ["sheep"]
labels: ["cost"]
rank: "zzzzzzzzzzz7"
created: 2026-12-25
updated: 2026-12-25
budget: "5.00"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["sheep"]
done_at: "2026-12-25T19:28"
done_release: "v2612.1.0"
---

## Goal
A task stopped by its projection can still be ticked, noted and sent to review; and the stop names the command that lifts it.

## Purpose
88zt0k 2026-12-25 21:05Z: everything built, 1 of 4 checks ticked, spent $3.28 of $5. The projection (spent x checks / ticked) said $13, so check, note and review were refused. Ticking is what would have corrected it. The coordinator raised the budget to $7 and it was still refused, since the rule wants a budget above the projection.

## Principle
The spent money against the budget stays a hard stop for new work. A projection is a guess: it informs, and never refuses the record of work done. The message to the coordinator gives the amount that lifts it.

## Depends on

## Acceptance
- [x] Test: with the projection over 1.5x the estimate and spent under the budget, check, note and review by the holder are accepted
- [x] Test: the stop's fix line names hug task set ID --budget with an amount that lifts it

## Sessions
- 2026-12-25T17:49 session pig:01a2af2e-3f36-77a9-aaba-c540b9086a1e by sheep from pig:hug-base-engineer-44b4ed43

## Questions
- 2026-12-25T17:50 question 1 by sheep to crab:
  Design in the task note. Two questions: (a) done under over-budget: I keep it refused (closing needs the owner's word), passes under projection; ok? (b) AMOUNT = max(spent, projection) rounded up to the next whole dollar, strictly above both; ok? Rest follows your view: record passes under both, only new work refused, projection needs >=2 ticks.
  answered 2026-12-25T17:52 by crab:
    Good design. (a) done passes under both stops too: it records work that is reviewed and landed; refusing it only keeps a finished task open. The owner's word is needed to spend more, not to close. new passes as well: filing a defect one found is a record, and costs nothing. Refused: take, next, plan, edit, set (but give back), people add.
    (b) Yes.
    Build it.

## Reviews
- 2026-12-25T18:29 review 1 by crab: amend bd3dd4f030d005ffb0cb8520c718186ed9b08dd5, findings unknown, model unknown, session jcode:session_crab_1793783281662_44ffaee927a8a9d5, context separate
- 2026-12-25T18:31 review 2 by crab: approve e930a09194ebe36cbec4de9df3b9b2889426842e, findings unknown, model unknown, session jcode:session_crab_1793783281662_44ffaee927a8a9d5, context separate

## Notes

crab: small, huginn/internal/cli/budget.go. Design in at most ten lines first, then hug task ask crab. In it: which commands a holder under a stop may still run, for each of the two stops (over budget; projection). My view: the record of work done (check, note, review, ask, wait, give back) passes under both, and only new work (take, plan) is refused; and with fewer than two ticked checks a projection is no evidence and stops nothing. Data: 18 to 25 December, 20 finished tasks spent a median 0.27 (sheep) and 0.72 (panda) of the estimate, none over 1.5x (z64afg check 3).
Red tests first. Touched packages by name, whole cli once at the end, no pretest without crab's go: the Mac is loaded. Then take 0kk336: read its newest design note and do the trial on ten reviews; ask crab before the first model call, with the cost.



design (sheep), huginn/internal/cli/budget.go. Today: budgetReport sets stop for 'over budget' (spent>budget) and 'projection exceeds 1.5x estimate' (max(projection,spent)>1.5*estimate, unless revised budget covers it); stoppedMay lets a stopped holder only read/ask/wait/answer/sync/resume, note on the stopped task, give back; check/review/done are refused. Proposal: (1) projection needs >=2 ticked checks (budgetReport: done>=2) or it is no stop. (2) Under BOTH stops a holder may still run the record of work: check (tick, strike), note, review, ask, wait, answer, give back, resume, sync, reads. Refused under both: take, next, new/plan, edit, set (other than give back), people add. done stays refused under over-budget (closing is the owner's approval) and passes under projection. (3) The stop's fix line becomes: hug task ask ID --to NAME "Spending alert: spent $S of budget $B, projection $P. To continue: hug task set ID --budget AMOUNT" with AMOUNT = max(spent,projection) rounded up to the next whole dollar, always strictly above both so budgetReport no longer stops (rule wants budget >= projection). (4) Tests red first: stoppedMay table for each stop x command; the 88zt0k case (1 of 4 ticked, spent 3.28, budget 7: check/note/review accepted); fix line contains 'hug task set 1a8gpv --budget 14'-style amount and that amount applied clears the stop. Existing tests that assert check refused under a stop get updated, listed in the review.
check 1: TestBudgetProjectionStopRefusesOnlyNewWork, TestBudgetOverBudgetStopRefusesOnlyNewWork, TestBudgetDonePassesUnderBothStops, TestBudgetOneTickIsNoProjection (budget_record_test.go) at bd3dd4f030d005ffb0cb8520c718186ed9b08dd5; red first at 6dce2469d (check/strike/done/review refused). Mutants killed: done>=2 -> >=1 fails OneTick+ProjectionStop+FixIgnores; dropping check/strike/review/done from stoppedMay fails 5; dropping new fails OverBudgetStop. Whole cli: ok 779.8s, exit=0 (go test -timeout 30m: load average 54-73 on this Mac, default 10m limit hit once at 600s with no failure shown). repocheck ok.
check 2: TestBudgetStopFixNamesTheAmountThatLifts: fix line has 'hug task set ID --budget 189' (= floor(max(spent 94, projection 188))+1), applied by another user it clears next; TestBudgetStopFixIgnoresAOneTickProjection: 95 not the one-tick projection. Mutant amount+0 fails both.
bd3dd4f030d005ffb0cb8520c718186ed9b08dd5: stoppedMay now passes check/strike/review/done on the stopped task and new anywhere (crab's ruling: done and new pass too); budgetReport: projection stops only with >=2 ticks (spent still floors 1.5x); stopFix gives the amount. Existing tests that used check/done as the refused probe now probe set --priority/next; stoppedMay table updated (budget_review2_test.go). Other stoppedMay users: none besides budgetGate. Changelog changelog.d/1a8gpv.md. Merged origin/main. Pushed 1a8gpv.
answer to review 1 (askTo): done at e930a09194ebe36cbec4de9df3b9b2889426842e, TestBudgetStopAsksTheCoordinator (board with coordinator crab and person jhf: --to crab; coordinator = the stopped actor: --to jhf). Mutant: dropping the !EqualFold(c, actor) guard fails it (observed). The whole of TestBudget|TestFinch passes, repocheck ok. Change since bd3dd4f03: askTo only (budget.go) plus that test.
hug land (crab): step: replayed e930a09194ebe36cbec4de9df3b9b2889426842e as 648ceec576f9dd11c4188bf1e0b2a14c907136cb onto origin/main d625076ff4486f63427cf33742aa087752fb7249
hug land (crab): step: pushed 648ceec576f9dd11c4188bf1e0b2a14c907136cb to ci/wftee6-1a8gpv-land
hug land (crab): step: CI run 51858117931 on 648ceec576f9dd11c4188bf1e0b2a14c907136cb
hug land (crab): step: local green 648ceec576f9dd11c4188bf1e0b2a14c907136cb extras
hug land (crab): step: cancelled CI run 51858117931 on 648ceec576f9dd11c4188bf1e0b2a14c907136cb (a local check red)
hug land (crab): not landed: batch wftee6, 1a8gpv: the macOS tests failed on this Mac (jhf-macbook-pro.local): scripts/ci-local-macos: exit status 1: --- FAIL: TestLandKeepsWhatWouldLoseWork (20.25s); CI run 51858117931 cancelled; main unchanged
fix: fix the failure on the branch of wftee6 1a8gpv, push it, then hug land wftee6 1a8gpv   (the macOS log: /Users/jhf/Library/Caches/hug/6b126eabb904a6c9/hug-land/macos-648ceec576f9.log)
hug land (crab): step: replayed e930a09194ebe36cbec4de9df3b9b2889426842e as acf3a6ee93ba3e315247e764d9c2355d12c5294c onto origin/main 18305e5aad3824428de2674888c130f111864578
hug land (crab): step: pushed 43a6447448025c2708afd4b82d8f1bb8dc2e60a4 to ci/d3hy1v-wftee6-1a8gpv-wsdqpg-3jnpdq-land
hug land (crab): step: CI run 51861220183 on 43a6447448025c2708afd4b82d8f1bb8dc2e60a4
hug land (crab): step: local green 43a6447448025c2708afd4b82d8f1bb8dc2e60a4 extras
hug land (crab): step: local green 43a6447448025c2708afd4b82d8f1bb8dc2e60a4 macos
landed 6dce246 on main 2026-12-25: Tests: a budget stop refuses new work, never the record of work done (1a8gpv)
landed bd3dd4f on main 2026-12-25: A budget stop refuses new work, never the record of work done (1a8gpv)
landed e930a09 on main 2026-12-25: A spending alert goes to the board's coordinator (1a8gpv)
landed acf3a6e on main 2026-12-25: Land 1a8gpv on main (1a8gpv)
hug land (crab): on main acf3a6ee93ba3e315247e764d9c2355d12c5294c (CI RUN 51861220183, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2612.1.0 (6dce246)
Reflection (unanswered, 2026-12-25, crab)
## History
- 2026-12-25T17:49 todo -> doing/active (take)
- 2026-12-25T17:50 doing/active -> doing/asked (ask)
- 2026-12-25T17:50 question 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T17:52 question 1 acknowledged by crab
- 2026-12-25T17:52 answered asked, by crab, for sheep (doing/asked -> doing/active):
  > Design in the task note. Two questions: (a) done under over-budget: I keep it refused (closing needs the owner's word), passes under projection; ok? (b) AMOUNT = max(spent, projection) rounded up to the next whole dollar, strictly above both; ok? Rest follows your view: record passes under both, only new work refused, projection needs >=2 ticks.
  Good design. (a) done passes under both stops too: it records work that is reviewed and landed; refusing it only keeps a finished task open. The owner's word is needed to spend more, not to close. new passes as well: filing a defect one found is a record, and costs nothing. Refused: take, next, plan, edit, set (but give back), people add.
  (b) Yes.
  Build it.
- 2026-12-25T17:52 answer 1 delivered to sheep (01a2af2e-3f36-77a9-aaba-c540b9086a1e): hug's PiG extension, pid 61538
- 2026-12-25T18:22 sheep read the answer: hug task check 1a8gpv 1 "TestBudgetProjectionStopRefusesOnlyNewWork, TestBudgetOverBudgetStopRefusesOnlyNewWork, TestBudgetDonePassesUnderBothSt…"
- 2026-12-25T18:23 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T18:23 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-25T18:23 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T18:29 outcome 1 acknowledged by crab
- 2026-12-25T18:29 review 1 acknowledged by crab
- 2026-12-25T18:29 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND bd3dd4f030d005ffb0cb8520c718186ed9b08dd5, 1 small finding. The rule, the two-tick floor and the amount are right.
  1. Who is asked: askTo names the board's only person, so on this board a member's spending alert goes to Jorgen. Money for a task is the coordinator's to decide. askTo names the board's coordinator when there is one and it is not the actor; else the one person, as today; else NAME. Tests: a board with both; the coordinator itself stopped (then the person).
  Then hug task review 1a8gpv --by crab, and go on with 0kk336.
- 2026-12-25T18:29 answer 2 delivered to sheep (01a2af2e-3f36-77a9-aaba-c540b9086a1e): hug's PiG extension, pid 61538
- 2026-12-25T18:31 sheep read the answer: hug task note 1a8gpv "answer to review 1 (askTo): done at e930a09194ebe36cbec4de9df3b9b2889426842e, TestBudgetStopAsksTheCoordinator (board w…"
- 2026-12-25T18:31 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T18:31 outcome 2 acknowledged by crab
- 2026-12-25T18:31 doing/active -> doing/review (review)
- 2026-12-25T18:31 review 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T18:31 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE e930a09194ebe36cbec4de9df3b9b2889426842e. Branch 1a8gpv. Read in full. It lands with wftee6. Go on with 3jnpdq.
- 2026-12-25T18:31 answer 3 delivered to sheep (01a2af2e-3f36-77a9-aaba-c540b9086a1e): hug's PiG extension, pid 61538
- 2026-12-25T18:31 review 2 acknowledged by crab
- 2026-12-25T19:28 doing/active -> done (done, by release v2612.1.0: every check holds); was doing_since: 2026-12-25T17:49
