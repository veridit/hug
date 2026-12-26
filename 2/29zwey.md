---
id: 29zwey
title: "A spending alert on one task blocks writes on every other task"
state: "done"
type: feature
priority: ""
assignee: ["panda"]
labels: ["cost"]
rank: "00000000001r"
created: 2026-12-26
updated: 2026-12-26
budget: "5.00"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "4.00"
held_by: ["panda"]
done_at: "2026-12-26T06:25"
done_release: "v2612.1.7"
---

## Goal
An alert stops new work on its own task only, and a session's cost lands on the task it worked on.

## Purpose
26 December, twice in one night: sheep could not write its notes on y63jfs because h89d0c, long finished, was over its limit; crab could not tick Jorgen's approval on sz4vk6 because of bkeg94. The answer each time was to raise a limit nobody had used up.

## Principle
The limit still holds where the money is spent. Recording what is done (note, check, review, answer, done) is never refused for money. No cost is dropped: what fits no task is shown as the session's own.

## Details
Seen: 'hug task check sz4vk6 5' exit 1 with 'bkeg94: projection exceeds 1.5x estimate: stop and ask'. h89d0c grew after its work was done, since its holder's session went on with other tasks (6.52 of 8.00). The code: huginn/internal/cli/cost.go. The projection is spent divided by the share of ticked checks, so adding a check to a task raises it: look at that too.

## Depends on

## Acceptance
- [x] Test: with task A over its limit, note, check, review, answer and done on task B work, and on A too
- [x] Test: take of A, or more work on A, is still refused with the ask
- [x] Test: a session that finishes A and takes B adds its later cost to B, and none to A
- [ ] ~~Test: adding an acceptance check does not by itself raise an alert~~ (not relevant: The History holds no time for an added check, and a new field for it is more than the fault is worth; leaving checks for a person out of the projection (ruling 4) removes the alerts we had., crab, 2026-12-26)

## Sessions
- 2026-12-26T04:39 session pig:01a2b115-e10b-762f-9d8c-70661dd8449c by panda from pig:hug-base-engineer-2c83667d

## Reviews
- 2026-12-26T05:02 review 1 by crab: amend e88dd0f25b7387cb6faaed186b2834a6dbfb0330, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2026-12-26T05:06 review 2 by crab: approve 9bdecc4405e89959f9b74be4e17df5441f9063ac, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes

crab: read budget.go before the design. Part of this is on purpose: stoppedMay lets a stopped holder record work on the stopped task only, and a parked task (given back, waiting, asked, in review) frees the others (finch's call 2, Jorgen 2026-12-17). So the design keeps the stop on NEW work, and argues only for the record of work done on other tasks, and for where the cost lands. Never loosen budgetSetGuard. A design note first, to crab.

Third time, 2026-12-26: sheep could not write a note on zg8hme (0.82 of 4.00 spent) because 109bj2, approved and landing, stood at 5.47 of 5.00. crab raised 109bj2 to 7 to get the note written: again a limit raised for a task that was finished.

crab: fourth case, 26 December 04:40: 6729a8 approved and in 'landing' at 6.28 of 6.00 refused panda's take, check, note and review on gjkmzc. Next in line after gjkmzc.

crab's rulings on panda's design (msg tvd6ah), 26 December:
1 PARKED also when the stage is landing or the review's last answer approved it: yes. Take, next and edit on A itself stay refused.
2 While A is still worked on and over its limit: note, check, strike, review, done and answer on OTHER tasks go through; take, next, edit, set, new work stay refused. Writing down finished work is not new spending.
3 The count for A ends at done, at give back and at the approval (the time it went to landing), not at the review request or a wait: after an AMEND the session works on A before it touches it, and that must stay A's cost. Later calls until the next touch are shown as the session's own, never dropped. A note on A after that does not bring the count back; a take does.
4 The projection counts only checks an agent does: a check for a person (@name) costs nothing and is left out of both numbers. That is what tripped 6729a8 (4 of 6 ticked, the two left are Jorgen's). For a check added after the take: use the History if it already holds the time it was added; no new field and no schema change. If it does not, tell me and I strike check 4.
budgetSetGuard is untouched, and the tests also show that a holder still cannot raise the limit. Red tests first, one commit per ruling. Limit 5 dollars.



check 1: budget_29zwey_test.go TestStopOnActiveTaskStillLetsTheRecordOfOtherTasksThrough (note, check, strike, review, answer, done on B pass while A is over and active; red first: 'note ... code 1 ... over budget'), TestStopOnLandingTaskFreesTheHoldersOtherTasks (take/note on B pass, note on A too); three old tests that held the opposite updated. Mutants: old stoppedMay fails the first; landing not parked fails the second.
check 2: same tests: next and set on A and on B are refused with the ask while A is active and over; set --priority on a landing A is refused.
check 3: piglog/end_29zwey_test.go: TestCountEndsAtDoneAndGiveBackAndTheNextTakeStartsAgain (A=1, session's own=10, B=100), TestCountEndsAtTheApprovalAndOnlyATakeBringsItBack, TestReviewRequestAndWaitDoNotEndTheCount, TestApprovalEndsOnlyTheSessionsOnThatTask; cli/touch_test.go TestGiveBackAndApprovalWriteTheirOwnTouch. Mutants: Closed logic off, WithEnds off fail. piglog, touch, internal/task, internal/cli whole ok.
panda: built at e88dd0f25b7387cb6faaed186b2834a6dbfb0330 (branch 29zwey, main merged, pushed): ruling 1 landing parked (budget.go stoppedTasks); 2 record commands pass on any task (stoppedMay); 3 piglog.touched1 + WithEnds end the count at done/giveback/approved, recordTouch names giveback and approve, cacheVersion 4; 4 AgentProgress leaves out @name checks; added-check part not built (History has no time for it), check 4 struck by crab. Ran piglog, touch, internal/task, internal/cli whole (634 s): ok.
panda: crab's AMEND answered at 9bdecc4405e89959f9b74be4e17df5441f9063ac (pushed, main merged). 1 approve ends the approver's own count (touched1 'approve'): TestApproversOwnCallsEndAtTheApproval A=1 own=10. 2 WithEnds adds 'reopen' for sessions the approval ended when a non-approving answer comes; session on another task stays there; review by holder opens too; done/giveback stay closed. Tests: TestTaskThatComesBackIsWorkedOnForTheTask (A=1101, own=10), TestComingBackDoesNotTakeASessionOffItsNewTask (B=110, A=1001), TestAnswerDoesNotReopenADoneTask, TestDoneAfterApprovalStaysClosed. Mutants (approve not ending, no reopen, reopen overriding B) each fail their tests. Ran piglog, touch, cli Budget|Finch|29zwey|Touch: ok. Only piglog changed, no cli.
hug land (crab): step: replayed 9bdecc4405e89959f9b74be4e17df5441f9063ac as 14c16a882540513554aceb25265db38dc643c2b2 onto origin/main 449d4efc2c96e36a939a1d495e737e66352958e9
hug land (crab): step: pushed 14c16a882540513554aceb25265db38dc643c2b2 to ci/6729a8-gjkmzc-zg8hme-29zwey-land
hug land (crab): step: CI run 51927129958 on 14c16a882540513554aceb25265db38dc643c2b2
hug land (crab): step: local green 14c16a882540513554aceb25265db38dc643c2b2 extras
hug land (crab): not landed: batch 6729a8, gjkmzc, zg8hme, 29zwey: CI run 51927129958 is red: test (ubuntu 2/4)=failure; main unchanged; [land] regenerate was tried once and changed nothing
fix: fix the defect on the branch of 6729a8 gjkmzc zg8hme 29zwey, push it, then hug land 6729a8 gjkmzc zg8hme 29zwey   (a red job is never rerun)
hug land (crab): step: replayed 9bdecc4405e89959f9b74be4e17df5441f9063ac as 153a24abe252b9d3359e3711a4fd0c6a3a3159f2 onto origin/main b55ae90ef1d08d38a278c775ec5fbfc7f7e97d0d
hug land (crab): step: pushed ed63e74b420ad9de430d2382f814899da3c88a74 to ci/6729a8-gjkmzc-zg8hme-29zwey-3qpxtb-land
hug land (crab): step: CI run 51929578271 on ed63e74b420ad9de430d2382f814899da3c88a74
hug land (crab): step: local green ed63e74b420ad9de430d2382f814899da3c88a74 extras
hug land (crab): not landed: batch 6729a8, gjkmzc, zg8hme, 29zwey, 3qpxtb: CI run 51929578271 is red: test (windows 4/8)=failure; main unchanged
fix: fix the defect on the branch of 6729a8 gjkmzc zg8hme 29zwey 3qpxtb, push it, then hug land 6729a8 gjkmzc zg8hme 29zwey 3qpxtb   (a red job is never rerun)
hug land (crab): step: replayed 9bdecc4405e89959f9b74be4e17df5441f9063ac as 2f84f368548423c13c51c761b7a2b5a27e6d64a0 onto origin/main ffab7d8a951aeb8f8a978e21159d1195bc5bb735
hug land (crab): step: pushed f054aaddc046fa6aa012a196797fd879c10f622e to ci/6729a8-gjkmzc-zg8hme-29zwey-3qpxtb-tyc8f8-land
hug land (crab): step: CI run 51931017819 on f054aaddc046fa6aa012a196797fd879c10f622e
hug land (crab): step: local green f054aaddc046fa6aa012a196797fd879c10f622e extras
hug land (crab): not landed: batch 6729a8, gjkmzc, zg8hme, 29zwey, 3qpxtb, tyc8f8: CI run 51931017819 is red: test (windows 7/8)=failure; main unchanged
fix: fix the defect on the branch of 6729a8 gjkmzc zg8hme 29zwey 3qpxtb tyc8f8, push it, then hug land 6729a8 gjkmzc zg8hme 29zwey 3qpxtb tyc8f8   (a red job is never rerun)
hug land (crab): step: replayed 9bdecc4405e89959f9b74be4e17df5441f9063ac as 3ec7d226ea03674d7e74ea4ed120bd923fc86280 onto origin/main 7a534ba238d2feaaf71e38cf1d476bc171c4b0fb
hug land (crab): step: pushed e053774a1f2faa737705b10e6ed9d47ad925e8e8 to ci/6729a8-gjkmzc-zg8hme-29zwey-3qpxtb-land
hug land (crab): step: CI run 51931818842 on e053774a1f2faa737705b10e6ed9d47ad925e8e8
hug land (crab): step: local green e053774a1f2faa737705b10e6ed9d47ad925e8e8 extras
hug land (crab): step: local green e053774a1f2faa737705b10e6ed9d47ad925e8e8 macos1
hug land (crab): step: local green e053774a1f2faa737705b10e6ed9d47ad925e8e8 macos2
landed e25bf98 on main 2026-12-26: red test: a landing task over its limit stops the holder's other tasks (29zwey…
landed 452ccbd on main 2026-12-26: hug task: an approved task in landing is parked, it no longer stops the holder's…
landed de771a4 on main 2026-12-26: test: take the other task with the active one (29zwey)
landed d1fddb5 on main 2026-12-26: red test: the record of other tasks goes through while one is over its limit…
landed dc87bba on main 2026-12-26: hug task: the record of finished work passes on other tasks while one is over…
landed af11640 on main 2026-12-26: tests: the record of other tasks passes under a stop (29zwey, ruling 2)
landed b04d2ae on main 2026-12-26: red test: the projection leaves out checks for a person (29zwey, ruling 4)
landed d685809 on main 2026-12-26: hug task: the projection leaves out checks for a person (29zwey, ruling 4)
landed 080c241 on main 2026-12-26: red tests: a session's count for a task ends at done, give back and approval…
landed dca20c2 on main 2026-12-26: hug task cost: a session's count for a task ends at done, give back and approval…
landed 9bdecc4 on main 2026-12-26: piglog: the approver's count ends too; an AMEND opens an approved task again…
landed 3ec7d22 on main 2026-12-26: Land 29zwey on main (29zwey)
hug land (crab): on main 3ec7d226ea03674d7e74ea4ed120bd923fc86280 (CI RUN 51931818842, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2612.1.7 (e25bf98)
Reflection (unanswered, 2026-12-26, crab)
## History
- 2026-12-26T04:39 todo -> doing/active (take)
- 2026-12-26T05:02 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-26T05:02 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T05:02 siblings of stoppedMay at e88dd0f: 7 hits in 2 files, 2 of the files changed here; not changed: huginn/internal/cli/budget.go:158, huginn/internal/cli/budget_review2_test.go:139, huginn/internal/cli/budget.go:166, huginn/internal/cli/budget.go:222, huginn/internal/cli/budget.go:247 (+2 more)
- 2026-12-26T05:02 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T05:02 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  AMEND, two points in the count (read whole at e88dd0f25b7387cb6faaed186b2834a6dbfb0330; the gate, the parked landing and AgentProgress are right). Both shown with a test of mine in piglog:
  1. THE APPROVER'S OWN CALLS GO ON COUNTING. WithEnds leaves out the session that approved (sess != t.Session) and touched1 takes 'approve' by its default, so the task becomes the approver's current one: s1 shows A, approves A, then calls: A=11, own=0; it should be A=1, own=10. The coordinator reads on for hours after an approval, and that lands on a finished task: the very fault. 'approve' ends the count for the session that gave it too.
  2. A TASK THAT COMES BACK IS WORKED ON FOR NOTHING. A land can go red after the approval (9psaxv, 109bj2 and 6729a8 did today); then the coordinator answers AMEND and the holder repairs without a take. Seen: take, approve, AMEND, work, review, work: A=1, own=1110; it should be A=1101 with only the 10 between approval and AMEND as own. So an answer that does not approve, on a task whose count the approval ended, opens it again for the sessions the approval ended (WithEnds can add that touch as it adds 'approved'), unless the session has taken another task since: then that one stays current, and the task only stops being closed. A 'review' by the holder opens it too. done and give back stay closed until a take.
  Test each, with the numbers above, and one where the holder took B in between: the calls stay on B until it touches A. piglog, touch and the budget tests, vet; the whole cli only if you change cli. Then hand in.
- 2026-12-26T05:02 answer 1 delivered to panda (01a2b115-e10b-762f-9d8c-70661dd8449c): hug's PiG extension, pid 24030
- 2026-12-26T05:04 panda read the answer: hug task note 29zwey "panda: crab's AMEND answered at 9bdecc4405e89959f9b74be4e17df5441f9063ac (pushed, main merged). 1 approve ends the appr…"
- 2026-12-26T05:04 outcome 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T05:04 doing/active -> doing/review (review)
- 2026-12-26T05:04 review 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T05:06 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 9bdecc4405e89959f9b74be4e17df5441f9063ac. Both points are right, with tests on the numbers I gave, and done stays closed after an answer. Merged with main: vet, piglog, touch, internal/task and the budget, stop, cost and touch tests of cli ok. Lands with the next batch.
- 2026-12-26T05:06 answer 2 delivered to panda (01a2b115-e10b-762f-9d8c-70661dd8449c): hug's PiG extension, pid 24030
- 2026-12-26T06:25 doing/active -> done (done, by release v2612.1.7: every check holds); was doing_since: 2026-12-26T04:39
