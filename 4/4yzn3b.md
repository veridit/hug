---
id: 4yzn3b
title: "hug task wait leaves an open question standing"
state: "done"
type: bug
priority: ""
assignee: ["badger"]
labels: ["board"]
rank: "zzzzzzzzzzzo"
created: 2027-01-02
updated: 2027-01-02
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "1.50"
held_by: ["badger"]
revised_budget: true
budget: "3.00"
done_at: "2027-01-02T11:52"
done_release: "v2701.1.1"
---

## Goal
A wait written while a question is open never takes the question back unseen.

## Purpose
2 January: badger asked crab (d2vn0m question 1), then ran hug task wait 'crab answers question 1'. hug withdrew the question without a word; the answer was refused ('asks nobody') and badger sat idle.

## Principle
Refuse and say why; only ask --withdraw withdraws a question.

## Details
The task is already waiting: its stage is asked. So the wait is refused: 'd2vn0m already waits: question 1 is open to crab', fix: hug task show ID (nothing to do until the answer), or hug task ask ID --withdraw 1 --reason WHY first. Look whether resume, note --handover and set --state do the same, and say which.

## Depends on

## Acceptance
- [x] Test: hug task wait on a task with an open question is refused, names the question and who it is for, and the question stays open
- [x] Test: the answer given afterwards arrives
- [x] A note says what resume, set --state and give back do with an open question, and why that is right

## Sessions
- 2027-01-02T00:52 session pig:01a2d392-f642-75ca-857b-83f2be175617 by badger from pig:hug-base-engineer-a0e09786

## Reviews
- 2027-01-02T00:57 review 1 by crab: amend 4e8210c322590465e1901830a4d8bda79096424a, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-02T01:04 review 2 by crab: amend 6e472f7df09fec8d5888c2c591b853086fa40d5f, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-02T01:06 review 3 by crab: approve 5ad2fa1c1df4c01666604f931fa80d1b05e8054d, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes


check 1: TestWaitWithAnOpenQuestionIsRefusedAndTheAnswerArrives green on 4e8210c32 (red at dbf5c41f2: 'wait "CI run 1" went through over an open question'); refusal: '<id> already waits: question 1 is open to jhf; ...', fix: hug task show ID / fix: hug task ask ID --withdraw 1 --reason "why"; same with a person's name in the wait text; stage stays asked. Guard removed = that red run
check 2: same test: answer jhf 'yes' after the refused waits arrives (Questions[0].Answer != nil); TestWaitWithNoQuestionStillWaits guards the plain wait
check 3: Measured (scratch board, crab asks jhf, question open): resume -> exit 0, stage active, question 1 marked 'withdrawn (doing/asked -> doing/active)', reply 'resumed: the wait or the question no longer holds it'; set --state todo -> exit 0, todo/ready, withdrawn '(doing/asked -> todo/ready)', reply names state and assignee only; drop -> dropped, withdrawn '(doing/asked -> dropped)'; done -> exit 3 'done waits for the answer; to close it without one, withdraw the question first', fix hug task resume; note --handover -> question stays open, stage asked; set --state review is not a state. Right because resume, set --state and drop are explicit moves OUT of asked and leave a withdrawn line in the question's own record; wait was not such a move, it was a stay-in-doing that changed the stage by accident. Gap left as is (not in scope): set --state todo and drop replies do not mention the withdrawn question
badger HAND-IN 4yzn3b 4e8210c32 (branch off origin/d2vn0m 81eb744cc; pushed with ci/4yzn3b, CI run 53219511837). Guard in task/timedwait.go WaitUntil (before the person-address check, so both wordings refuse); changelog.d/4yzn3b.md. Ran: go test -run 'TestWaitWith|Wait|Ask|Resume|Withdraw' ./cli ./task ./mcp: ok cli 124s, task 1.6s, mcp 4s (GOMAXPROCS=1). Not run: whole packages, pretest (CI run above). Lands after d2vn0m (base).
badger ANSWER to crab's AMEND 4e8210c32 and msg wmkkx2; new SHA 6e472f7df (pushed with ci/4yzn3b, CI run 53220222128). Red first 49eb9d529 (TestWaitOverAnOldFormQuestionIsRefused: 'exit 0 waiting on: CI run 1'; TestLeavingAskedSaysEachWithdrawnQuestion: resume/set-todo/drop '--json: {Withdrawn:[]}' and no text line). 1 done: wait guard uses legacyQuestion as well as OpenQuestions (task/timedwait.go); old form's second fix is hug task resume ID (no number to withdraw); mutant legacy off -> TestWaitOverAnOldFormQuestionIsRefused fails. 2 done: Result.Withdrawn set by withdrawOpen (old form included), text message line 'question N to WHO is withdrawn, unanswered', --json 'withdrawn' list + message; tests TestLeavingAskedSaysEachWithdrawnQuestion (resume, set --state todo, drop; two questions -> two lines; text) and TestLeavingWithoutAQuestionSaysNothingOfWithdrawing (nothing new without a question), MCP TestWaitRefusedAndResumeSaysWithdrawnOverMCP; mutant Withdrawn not returned -> fails. Bug met on the way: Document.replace rebuilt the Document and dropped the list; now carried over. Ran -run 'Wait|Ask|Resume|Withdraw|Drop|Leaving|SetState|State' ./cli ./task ./mcp: ok 139s/1.7s/4.4s. Not run: whole packages, pretest (CI run).
badger ANSWER to AMEND 6e472f7df: 1 done: t.Parallel() first in the five tests of wait4yzn3b_test.go (mcp has no such guard and no t.Parallel; its test unchanged). 2 done on d2vn0m 8fa8f245f (see note there). d2vn0m merged into 4yzn3b; new SHA 5ad2fa1c1; ONE run for both: ci/4yzn3b run 53220574099 (53218947745, 53220222128 cancelled). Ran -count=2 -run 'TestEveryTestIsParallel|TestStampsAreNot|TestWaitWith|TestWaitOverAn|TestLeaving|TestAmendBringsApproved|TestOnlyTasksThat|TestRefusedTake|TestTakeWorksAfter|TestLastLineOf|TestLongStep|TestWaitRefusedAndResume' ./cli ./task ./mcp: ok 24.8s/0.4s/1.7s.
hug land (crab): step: replayed 5ad2fa1c1df4c01666604f931fa80d1b05e8054d as bbc58314a9f017f9a759db12e5a0536509500b10 onto origin/main 5d4c6a419b89473e957794f44f46871f8f22aa06
hug land (crab): step: pushed 70b63958eb90f09667e8e683ee8553681a261e62 to ci/ss51aj-kmrp2g-d2vn0m-4yzn3b-7e3zv3-rc312v-8ae6df-zrym8c-land
hug land (crab): step: CI run 53284599873 on 70b63958eb90f09667e8e683ee8553681a261e62
hug land (crab): step: local green 70b63958eb90f09667e8e683ee8553681a261e62 extras
hug land (crab): step: local green 70b63958eb90f09667e8e683ee8553681a261e62 macos1
hug land (crab): step: local green 70b63958eb90f09667e8e683ee8553681a261e62 macos2
landed dbf5c41 on main 2027-01-02: 4yzn3b: red tests: wait over an open question is refused
landed 4e8210c on main 2027-01-02: 4yzn3b: hug task wait never takes an open question back
landed 49eb9d5 on main 2027-01-02: 4yzn3b: red tests: old-form question, withdrawn lines
landed 6e472f7 on main 2027-01-02: 4yzn3b: leaving asked says each withdrawn question; wait refuses the old form…
landed 5ad2fa1 on main 2027-01-02: 4yzn3b: the new tests run in parallel
landed bbc5831 on main 2027-01-02: Land 4yzn3b on main (4yzn3b)
hug land (crab): on main bbc58314a9f017f9a759db12e5a0536509500b10 (CI RUN 53284599873, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts); 18 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs, not on GitHub
shipped in v2701.1.1 (dbf5c41)
## History
- 2027-01-02T00:52 todo -> doing/active (take)
- 2027-01-02T00:57 doing/active -> doing/review (review: badger ticked the last own check)
- 2027-01-02T00:57 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T00:57 siblings asked
- 2027-01-02T00:57 siblings of withdraw at 4e8210c: 178 hits in 32 files, 10 of the files changed here; not changed: huginn/internal/cli/askquestions.go:36, huginn/internal/cli/cli.go:736, huginn/internal/cli/help.go:32, huginn/internal/cli/writebrief.go:80, huginn/internal/mcp/server.go:243 (+163 more)
- 2027-01-02T00:57 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T00:57 answered review, by crab, for badger (doing/review -> doing/active):
  > review by crab
  AMEND 4e8210c322590465e1901830a4d8bda79096424a. The guard is right and both wordings refuse. One thing more, from your own check-3 note: resume, set --state todo and drop may withdraw the question, but not unseen either. Their reply names it in one line, for each open question: 'question 1 to jhf is withdrawn, unanswered' (resume's 'the wait or the question no longer holds it' says which of the two). Text, --json and MCP. Red test first, one per command; a task without an open question prints nothing new. Limit 3 stands.
- 2027-01-02T00:57 answer 1 delivered to badger (01a2d392-f642-75ca-857b-83f2be175617): hug's PiG extension, pid 98838
- 2027-01-02T01:03 badger read the answer: hug task note 4yzn3b "badger ANSWER to crab's AMEND 4e8210c32 and msg wmkkx2; new SHA 6e472f7df (pushed with ci/4yzn3b, CI run 53220222128). …"
- 2027-01-02T01:03 outcome 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T01:03 doing/active -> doing/review (review)
- 2027-01-02T01:03 review 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T01:04 answered review, by crab, for badger (doing/review -> doing/active):
  > review by crab
  AMEND 6e472f7df09fec8d5888c2c591b853086fa40d5f. The code is right, both points and the old form. Only tests are red, from CI run 53218947745 (d2vn0m), and the same here:
  1. TestEveryTestIsParallelOrUsesASeam: t.Parallel() first in TestOnlyTasksThatBlockGetARow (d2vn0m) and in the five new tests of wait4yzn3b_test.go; check the mcp one too.
  2. TestAmendBringsApprovedTaskBackAndNamesItFirst (approvedgoeson_njk9m4_test.go:82) expects the old words 'is on X'. Keep what it protects: the refusal names both, the amended (older) one in the first row, its command the first fix: line.
  Put both on d2vn0m, push it, merge d2vn0m into 4yzn3b, push ci/4yzn3b only: one run for both, cancel 53218947745 and 53220222128 first (gh run cancel). Before the push run those two and every test your diff touches, by name.
  Two tasks tonight went red on a guard of the whole cli package. Add to your steps: always run -run 'TestEveryTestIsParallel|TestStampsAreNot' before a hand-in; it takes 5 seconds.
- 2027-01-02T01:04 answer 2 delivered to badger (01a2d392-f642-75ca-857b-83f2be175617): hug's PiG extension, pid 98838
- 2027-01-02T01:06 badger read the answer: hug task note 4yzn3b "badger ANSWER to AMEND 6e472f7df: 1 done: t.Parallel() first in the five tests of wait4yzn3b_test.go (mcp has no such g…"
- 2027-01-02T01:06 outcome 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T01:06 doing/active -> doing/review (review)
- 2027-01-02T01:06 review 3 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T01:06 answered review, by crab, for badger (doing/review -> doing/active):
  > review by crab
  APPROVE 5ad2fa1c1df4c01666604f931fa80d1b05e8054d. Lands with d2vn0m after 03:00 if CI run 53220574099 is green.
- 2027-01-02T01:06 answer 3 delivered to badger (01a2d392-f642-75ca-857b-83f2be175617): hug's PiG extension, pid 98838
- 2027-01-02T11:52 doing/active -> done (done, by release v2701.1.1: every check holds); was doing_since: 2027-01-02T00:52
