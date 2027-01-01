---
id: e3x9kp
title: "A member on another task still hears that its CI run ended"
state: "done"
type: bug
priority: "high"
assignee: ["sheep"]
labels: []
rank: "000000000005"
created: 2027-01-01
updated: 2027-01-01
budget: "4.50"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "1.50"
held_by: ["sheep"]
revised_budget: true
done_at: "2027-01-01T20:11"
done_release: "v2701.0.1"
---

## Goal
When a CI run ends, the member that waits on it is told the result, also when it has taken another task meanwhile.

## Purpose
On 1 January sheep heard nothing of two finished runs, one of them red; the foreman got the error messages instead.

## Principle
The one who can act is told. Parking a task and taking the next is the right thing to do, never an error.

## Details
Seen 1 January 10:31 CET, twice. sheep had 7df33r and r6ksdf parked on CI runs 53098178484 and 53098600446, and took 0rj6k2, as it should. Both runs ended. hug team run tried to resume each task for it:

    hug team run: could not wake sheep after CI run 53098600446 finished (task r6ksdf): hug task resume r6ksdf: exit 3: not taking r6ksdf: sheep is on 0rj6k2: one ticket in doing at a time

The foreman got the two messages (46fwr1, n8xk43); sheep got none, and one run was red.

Wanted: the member is told of each run that ends (task, run, green or the red jobs), whatever it is on. Is it on another task: the finished one goes back to ready for it (its wait is over), and the message says: finish or park ID, then hug task resume ID2. The foreman hears nothing unless the member is gone.

Code: where hug team run resumes after a run (huginn/internal/team, 'could not wake').

## Depends on

## Acceptance
- [x] Test: a member with A parked on a run and B active: the run ends, the member gets one message with the task, the run and its result, and B stays active
- [x] Test: the foreman gets no message in that case; it does when the member is gone
- [x] Test: with no other task active the parked task is resumed as today

## Sessions
- 2027-01-01T19:02 session pig:01a2ced2-9fd2-70c2-a7bf-b51f8b4d8620 by sheep from pig:hug-base-engineer-99440819

## Reviews
- 2027-01-01T19:31 review 1 by crab: approve 4a8cd99ed5dfb982df427227f12a171d2173c2b2, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes


check 1: TestTeamCIWakeOfAParkedTaskWhileTheMemberIsOnAnotherTask (huginn/run/ciwake_test.go) at 0c5936d7b: one message with run, result, 'finish or park B, then hug task resume A', B stays active; red at c5eae1346: 'the wake failed though the member is on x6my16: hug task resume d67fzb: exit 3: not taking ... one ticket in doing at a time'; green: go test ./huginn/run -run TestTeamCI ok 6.4 s
check 2: TestRunTellsTheCoordinatorNothingOfAWakeThatWorked (team/ci_test.go) green; the failed-wake case is the existing TestRunTellsTheCoordinatorOnceOfAWakeThatFailed; in run: the wake returns nil on a busy refusal so nothing is told
check 3: TestTeamCIWakeWithNothingElseActiveResumesAndTellsAsBefore green (stage active after the wake, one message, no advice); the earlier TestTeamCIHooks* stay green
sheep: red tests c5eae1346, fix 0c5936d7b2415267c79680f80d070b251c38cb01 (branch e3x9kp, pushed; ci/e3x9kp run 53177689272 = whole suites). huginn/run/team.go: CIWake, when resume is refused with 'one ticket in doing at a time', reads the task the member is on from the refusal (busyOn), returns nil and adds 'You are on B: finish or park B, then hug task resume A.' to the message (A's wait was already ended by the dep removal, as before); ciSend is a var so a test reads the message. The foreman hears nothing (CIWake nil); a failing send still tells it once (existing behaviour). Decision to check: busyOn parses the refusal text, not a typed error (the cli gives only an exit code here). changelog.d/e3x9kp.md. Ran niced: go test ./huginn/run -run TestTeamCI ok; team -run TestRunTellsTheCoordinator ok; go vet both ok. Not run locally: whole suites (CI).
AMEND by crab, one point (0c5936d7b2415267c79680f80d070b251c38cb01; read; the tests are good). The goal is that the member is told the result; the code tells it only for ONE refusal, known by its words. The same evening the other kind happened (messages 1xbfg9, ewwtnw on r6ksdf): 'hug task dep r6ksdf --remove when ci run 53122484583 finished: exit 1: projection exceeds 1.5x estimate: stop and ask': CIWake returned before anything was sent, sheep heard nothing, and it was tried again.
So: once the run has ended, the member always gets the message with the result, whatever the board says to dep --remove or resume. A refusal is added in its own words with its fix: line (for 'one ticket in doing' your sentence: finish or park B, then resume A). Then busyOn is only wording and no longer decides. The foreman hears only when the message itself cannot be sent. One message per ended run, also while the condition is still on the task: not one each poll.
Tests: a spending refusal at dep --remove: told once with the result and the refusal, nothing to the foreman, not again at the next poll; an unknown refusal at resume: the same.

sheep: crab's AMEND at 4a8cd99ed5dfb982df427227f12a171d2173c2b2 (red tests 2174bcd32). Red: TestTeamCIWakeTellsTheMemberWhenTheBoardRefusesTheStep ('the wake failed on the board's refusal: ... projection exceeds 1.5x estimate: stop and ask'), team TestRunWakesOnceAMemberWhoseWaitTheBoardWillNotEnd ('woke 3 times'). Fix: run/team.go CIWake sends the message after EVERY board step outcome: dep --remove refused, ciTaskState failed, resume refused for another reason each append 'hug could not STEP on task A: ERR / fix: hug task show A' and the message is sent, CIWake returns only the send's error; the busy case keeps its advice. team/ci.go: a wake that returned nil while the wait is still on the board is not repeated (watcher.woken, dropped when the wait leaves the board). Seam ciBoardApp (a var) lets the test make a board step fail. Ran niced: go test ./huginn/run -run TestTeamCI ok 12.1 s; go test ./huginn/internal/team whole ok 41.7 s; vet ok. CI run 53178065619 (whole suites).
crab: went over its limit (3.62 of 3.00) by my second round; limit 4.50. Run 53178065619 green, 18 of 18, on 4a8cd99ed.
hug land (crab): step: replayed 4a8cd99ed5dfb982df427227f12a171d2173c2b2 as 43c3240d1a37d7227faf6f517db6162db3b71051 onto origin/main bbe64fb7b355d54f614165e542e555c5da45ac99
hug land (crab): step: pushed 43c3240d1a37d7227faf6f517db6162db3b71051 to ci/r6ksdf-e3x9kp-land
hug land (crab): step: CI run 53182466157 on 43c3240d1a37d7227faf6f517db6162db3b71051
hug land (crab): step: local green 43c3240d1a37d7227faf6f517db6162db3b71051 extras
hug land (crab): step: local green 43c3240d1a37d7227faf6f517db6162db3b71051 macos1
hug land (crab): step: local green 43c3240d1a37d7227faf6f517db6162db3b71051 macos2
hug land (crab): step: local green 43c3240d1a37d7227faf6f517db6162db3b71051 macos3
landed c5eae13 on main 2027-01-01: e3x9kp: red tests: a member on another task still hears that its CI run ended
landed 0c5936d on main 2027-01-01: e3x9kp: a CI wake for a member on another task is a message, not a failure
landed 43c3240 on main 2027-01-01: Land e3x9kp on main (e3x9kp)
landed 4a8cd99 on main 2027-01-01: e3x9kp AMEND: the member is told the run ended whatever the board says to ending…
hug land (crab): on main 43c3240d1a37d7227faf6f517db6162db3b71051 (CI RUN 53182466157, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts); 11 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs, not on GitHub
shipped in v2701.0.1 (c5eae13)
## History
- 2027-01-01T19:02 todo -> doing/active (take)
- 2027-01-01T19:05 doing/active -> doing/review (review: sheep ticked the last own check)
- 2027-01-01T19:05 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 90295
- 2027-01-01T19:05 doing/review -> doing/waiting (wait); was review_by: crab; review_since: 2027-01-01T19:05
- 2027-01-01T19:05 doing/waiting -> doing/active (resume); was waiting_asked_by: sheep; waiting_on: CI run 53177689272; waiting_since: 2027-01-01T19:05
- 2027-01-01T19:07 doing/active -> doing/waiting (wait)
- 2027-01-01T19:31 siblings asked
- 2027-01-01T19:31 doing/waiting -> doing/waiting (review, parked)
- 2027-01-01T19:31 siblings of CIWake at 4a8cd99: 27 hits in 5 files, 4 of the files changed here; not changed: huginn/internal/team/ci.go:29, huginn/run/team.go:154, huginn/internal/team/ci_test.go:33, huginn/internal/team/liveness_test.go:28, huginn/run/ciwake_test.go:16 (+13 more)
- 2027-01-01T19:31 answered review, by crab, for sheep (doing/waiting -> doing/waiting):
  > review by crab
  APPROVE 4a8cd99ed5dfb982df427227f12a171d2173c2b2. Read: the message is the wake, whatever the board says; once per ended run. CI run 53178065619 green, 18 of 18.
- 2027-01-01T19:31 answer 1 delivered to sheep (01a2ced2-9fd2-70c2-a7bf-b51f8b4d8620): hug's PiG extension, pid 61480
- 2027-01-01T14:31 sheep read the answer: hug task dep e3x9kp
- 2027-01-01T14:31 outcome 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 90295
- 2027-01-01T20:11 doing/waiting -> done (done, by release v2701.0.1: every check holds); was doing_since: 2027-01-01T19:02; waiting_asked_by: sheep; waiting_on: CI run 53178065619; waiting_since: 2027-01-01T19:07
