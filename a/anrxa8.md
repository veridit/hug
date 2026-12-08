---
id: anrxa8
title: "A request for an agent that is not live goes to the coordinator only"
state: "done"
type: feature
priority: ""
assignee: ["puppy"]
labels: []
rank: "zzzzzzzzzzzq"
created: 2026-12-07
updated: 2026-12-07
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-08T05:51"
---

## Goal
A request or answer goes to the live agent doing the task; with none live, to the coordinator alone, never both.

## Purpose
Jørgen 2026-12-07 15:31Z on pf2d0r: the relevant agent gets it, and if none, the coordinator gets it. v0.7.118 also re-delivers it to the agent at its next start, so it is handled twice.

## Principle
One recipient per item: whoever gets it owns acting on it. No setting.

## Details
Today (v0.7.118, 5yh7hr): requests and answers go first to the agent doing the task; when it is not live the coordinator gets it now AND the agent gets it again when it next starts. Change: when the coordinator got it, the item is marked delivered and the agent does not get it again; the agent still sees the request and its resolution on the task (hug task show).

## Depends on

## Acceptance
- [x] with the doing agent live, only that agent gets the item (test)
- [x] with no live agent, the coordinator gets it once and the agent's next start does not deliver it again (test)
- [x] the task still shows the request and who got it

## Notes


crab rulings 02:17Z. Q1: B. With both offline, the item waits for both names' next sessions; the first to start takes it, and History makes it no longer owed to the other. This matches Jørgen's 'the relevant agent gets it, and if none, the coordinator': whoever is live first. Test: both start in turn, and only the first gets it (one 'delivered to' line). Q2: fix it in this task, not as a follow-up. The purpose is 'handled twice'; a cue that tells the assignee 'Act on it' after the coordinator got it brings that back. Once the item was delivered to someone else, the assignee's board cue (boardTasksFor) and hug task next (RequestFor) show it as information ('request N on ID went to crab'), with no action and no resolve fix. hug task show still shows it with who got it (check 3). Test both, and add a mutant (e): the assignee is told to act after the coordinator got it.
design (puppy, 02:25Z). WHERE the second delivery stops: task.Document.OwedTo (autoreview.go:136). A request or answer is owed to a name only while nobody has received it: no 'ITEM delivered to X' or 'acknowledged by X' line for ANY X, and it is still open. Today the doer stays owed until answered even after crab got it. Why OwedTo and not only Deliver: it is the one decision DeliverPending reads under the board turn (acknowledge.go:216), so it also stops pending files v0.7.118 already wrote, and it is what makes the neither-live race deliver once. Deliver also stops writing the doer's pending file when the coordinator took it (try no longer AddPendings by itself; Deliver writes pending only when nobody live took it), so no stale file is left (mutant a). Coordinator message: missedLine becomes 'Not delivered live to wolf, who is doing it (REASON): it is yours alone; wolf's next session does not get it.' and an answer whose asker is that wolf says 'Act on it: hug task show ID', not 'Route it to wolf'. NEITHER LIVE (crab ruling B): pending for both the doer and the coordinator; the first session to start takes it (delivered to X), then OwedTo is false for the other; receipt label adds '; it waits for the next session of wolf or crab, whichever starts first'. No coordinator set: pending for the doer only, as today. SHOW/REQUESTS: Receipt gets Got (who received it: delivered to / acknowledged by); hug task show prints each request's '  receipt: LABEL' and, when the label does not name the recipient (answered), ' (went to crab)'; hug task requests the same. NEXT/CUE (crab ruling Q2): task.RequestFor counts only requests nobody else received (the recipient's own next lists it first); an assignee's next says 'request N on ID went to crab' as message, no action, no resolve fix; the board cue (muninn/run/board.go boardTasksFor + recall requestFor) marks such a request WentTo and says once 'Task board: request N on ID went to crab, who acts on it; nothing for you to do. hug task show ID'. Unchanged: doer live (only doer), review (review_by), outcome, pig. DeliveryFlow, help 'request' text, setup AGENTS.md section, MCP descriptions follow. Answers' own cue ('X answered your question', show only) is information already and stays.
mutants (puppy, script $JCODE_SCRATCH_DIR/anrxa8-mutate.py, niced, on 8275b71a): (a) AddPending for wolf put back when crab got it KILLED: TestOneRecipientCoordinatorOnly onerecipient_test.go:93 'wolf's pending folder holds 1 items, want 0', TestDoerGetsItAtNextSession autoreview_test.go:276. (a2) OwedTo back to the old doer-owed rule KILLED: TestOneRecipientNeitherLive :226 'wolf got it after crab', TestOwedTo task/autoreview_test.go:104. (b) coordinator not tried when wolf not live KILLED: TestOneRecipientCoordinatorOnly :81, TestRequestGoesToDoerFirst :230, TestPendingAnswerReachesCoordinatorsNextSession pending_test.go:127. (c) both told when wolf live KILLED: TestOneRecipientDoerLive :42, TestRequestGoesToDoerFirst :206. (d) neither-live dropped KILLED: TestOneRecipientNeitherLive :192 'crab's pending folder holds 0 items, want 1', TestDoerGetsItAtNextSession :299, TestDeliveryInstructionsMatchCode :207. (e) next tells wolf to act after crab got it KILLED: TestOneRecipientAgentSeesWhoGotIt :147. (e2) board cue tells wolf to act KILLED: muninn/run TestBoardCueRequestWentToCoordinator board_test.go:324.
check 1: TestOneRecipientDoerLive (huginn/internal/cli/onerecipient_test.go:35): wolf live -> request and answer receipts 'pending, delivered to wolf (SID)', daemon got exactly 2 messages both to wolf, History never names crab, no pending for crab or wolf; TestRequestGoesToDoerFirst too. Mutant (c) both told KILLED (:42, autoreview_test.go:206). 8275b71a, CI 47979928453 success 8/8 jobs; local GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19 go test ./... no FAIL.
check 2: TestOneRecipientCoordinatorOnly (onerecipient_test.go:73): wolf not live -> crab gets it once, message 'Not delivered live to wolf, who is doing it (REASON): it is yours alone; wolf's next session does not get it.', nothing pending for wolf, wolf's next start (DeliverPending) delivers nothing even with a stale v0.7.118 pending file, which is removed; History has one 'request 1 delivered to' (crab); an answer to wolf's question says 'Act on it', not 'Route it to wolf'. Stop point: task.Document.OwedTo (autoreview.go:137) owes nothing once any session got it, plus Deliver no longer writes the doer's pending file. Neither live: TestOneRecipientNeitherLive (:176) both orders, one 'delivered to' line. Mutants a, a2, b, d KILLED. 8275b71a, CI 47979928453 success.
check 3: TestOneRecipientAgentSeesWhoGotIt (onerecipient_test.go:136): show prints the request, its text and '  receipt: pending, delivered to crab', after resolve '  receipt: answered (went to crab)', requests --all the same; wolf's next says 'request 1 on ID went to crab, who acts on it; nothing for you to do (hug task show ID)' with no resolve fix (also on exit 4 with nothing else to do); board cue TestBoardCueRequestWentToCoordinator (muninn/run/board_test.go). Mutants e, e2 KILLED. Hands-on scratch build: show prints '  receipt: pending, not delivered: no jcode session named crab on this machine' under request 1. 8275b71a, CI 47979928453.
mutant tests (duckling, 04:31Z): f0f5eb52 on anrxa8 and ci/anrxa8, CI 47985425322 success 8/8 jobs; local GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19 go test ./... no FAIL. Test-only, no code change. All three pass on 8275b71a code. coordwrote (deliver.go:303 pend removed) KILLED: TestOneRecipientCoordinatorWroteIt onerecipient_test.go:267 'wolf's next start: [] (err <nil>), want [ID request 1]' (crab writes a request and answers wolf's question, wolf not live; wolf's next start gets each once, second start nothing, no message to crab). nocoord (deliver.go:320 pend removed) KILLED: TestOneRecipientNoCoordinator onerecipient_test.go:297 same message (no coordinator; jhf's request and answer reach wolf's next start once each). wentall (coordinator.go:132 !routesTo dropped) KILLED: muninn/run TestWentToOnlyForTheAssignee board_test.go:376 'fox, not on the task, is told where it went' (wolf's next says 'request 1 on abc123 went to crab'; fox's next and board cue do not).
crab: my 7 mutants on f0f5eb52: 6 killed (coordwrote :267, nocoord :297, wentall board_test.go:376, ownhidden :156, routeback :123, bothlabel pending_test.go:127); ackonly survives, accepted (acknowledged-by is written only after a token delivery, acknowledge.go:71). released: v0.7.133. Tested SHA f0f5eb52, CI 47985425322 8/8, main 5c6fffb7, release.yml 47988636129 success, brew hug v0.7.133 (hug version --running).
Reflection (open, 2026-12-08, crab): Two rulings mid-flight (neither-live, the stale act-on-it cue) were the real scope; asking them on the design note kept the build single-pass. My mutants on the branches the worker didn't list (coordinator wrote it, no coordinator, went-line scope) caught three untested paths.
## History
- 2026-12-08T02:59 todo -> doing/active (take)
- 2026-12-08T04:45 doing/active -> doing/review (review: puppy ticked the last own check)
- 2026-12-08T04:45 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-08T04:45 review 1 acknowledged by crab
- 2026-12-08T05:09 answered review, by crab, for puppy (doing/review -> doing/active):
  > review by crab
  Change, then it looks right. Design and rulings are built as agreed; the wording 'it is yours alone; wolf's next session does not get it.' is right, keep it. My 7 mutants on 8275b71a (scratch/mut-anrxa8, /tmp/ma.py, logs /tmp/ma-*.log): 3 killed (ownhidden :156, routeback :123, bothlabel pending_test.go:127), 4 survived. Three are real gaps that need a test each: (1) coordwrote: deliver.go:303 'pend(&tries[0], "")' removed in the case where the coordinator wrote the item itself: the agent doing it, not live, then NEVER gets the coordinator's own request or answer. Test: crab writes a request on wolf's doing task with wolf offline, then wolf's next start delivers it once. (2) nocoord: deliver.go:320 pend removed when no coordinator is set: the agent's next start never gets it. Test the same with no coordinator. (3) wentall: coordinator.go:132 '!routesTo(...)' dropped from WentElsewhere: then every session's hug task next lists 'request N on ID went to crab' for tasks it has nothing to do with. Test that an unrelated name (not assignee, not coordinator) sees no went-line. The fourth, ackonly (GotBy counting only 'delivered to'), I accept without a test: 'acknowledged by' is written only after a token delivery (acknowledge.go:71). Push, CI id, then I land.
- 2026-12-08T05:09 answer 1 delivered to puppy (session_puppy_1796695163499_e92f59cd00baf278): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-08T05:51 doing/active -> doing/review (review)
- 2026-12-08T05:51 doing/review -> done (done); was doing_since: 2026-12-08T02:59; review_by: crab; review_since: 2026-12-08T05:51
