---
id: xgnv9c
title: "An acknowledged answer is announced again, weeks later"
state: "done"
type: feature
priority: "medium"
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzz5"
created: 2026-12-22
updated: 2026-12-22
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["peacock","crab"]
done_at: "2026-12-23T01:04"
done_release: "v2612.0.26"
---

## Goal
An answer is announced until its asker has it, and never after they acknowledged it or the task is done.

## Purpose
crab 2026-12-22 17:36Z: 'jhf answered your question on q2adr8' arrived as news. He answered on 2026-11-20, the answer was delivered and acknowledged that minute, and the task closed. It cost a lookup, and old news hides new answers.

## Principle
One notion of 'seen' for every kind of item: the receipt. No second rule that disagrees with it. An answer nobody acknowledged is still announced, however old.

## Details
Cause (origin/main e36db35e3): scanAnswers (huginn/internal/task/answer.go) clears an answer only on 'NAME read the answer' (readLine, written by markRead when the asker writes on the task). It ignores 'answer N acknowledged by NAME' (receipt.go), so show --json has receipt.state acknowledged and answer still set. boardcue.go says it again once RepeatEvery (24 h) has passed. Count on hug's board by scratch/crab-ans.py: 62 tasks whose newest answer to someone else has no read line, 21 of them acknowledged. Check that Outcome (what the asker did with the answer) still works when the acknowledgement comes first, and that requests, reviews and outcomes do not have the same split.

## Depends on

## Acceptance
- [x] Test, failing first: q2adr8's History (answered, delivered, acknowledged, done) gives no unread answer and no recall cue
- [x] Test: an answer that is delivered but not acknowledged is still announced; a later answer on the same task is announced
- [x] Test: the coordinator still hears the outcome when the asker acknowledged first and acted afterwards

## Notes

crab 17:44Z: two more in ten minutes: byj479 (jhf's tick, task done) and an OUTCOME, 'iwazaru acted on jhf's answer on 34r1ft', also from November. So the family is answers and outcomes; boardcue's 'answered' line needs the same end as 'answer'.

crab rulings: base on origin/main. One notion of 'seen': the receipt. scanAnswers (huginn/internal/task/answer.go) treats 'answer N acknowledged by NAME', by the asker, the same as 'NAME read the answer', for exactly that answer: a later answer is news again. A task that is done or dropped announces no answer to anybody, but the coordinator's outcome line (what the asker did with an answer) stays until told once. Look at requests, reviews and outcomes for the same split between a read line and a receipt, and fix what you find in the same way; write in a note which of them had it. If a field parsed from the file or kept in the cache changes, bump SchemaVersion in huginn/internal/cache/cache.go. Use q2adr8's and byj479's real History as fixtures. Fail first; full scripts/pretest once at the end; do not wait for CI; no stops between steps; then ask me for review.


peacock: SHA 1596a8fe7 (branch xgnv9c, ci/xgnv9c run 51245530016, not waited for, crab's ruling). Fail-first de47450fb (ci/xgnv9c-failfirst run 51241164850): local red, quoted: 'ackanswer_test.go:31: q2adr8: unread answer ... although answer 1 was acknowledged by crab and the task is done'; 'ackreceipt_test.go:22: outcome acknowledged by crab, no delivery line: said to crab again'; 'boardcue_test.go:670: outcome said again after 25h0m0s'. Fix: answer.go scanAnswersOpen (ack 'answer N acknowledged by ASKER' for exactly that N clears Answer, answer stays open for the outcome; markRead uses openAnswer), document.go (done/dropped: Answer nil, Outcome kept), boardcue.go (kind 'answered' said once ever, boardSaid), board.go reached() (acknowledged-only receipt counts for requests, reviews, outcomes: By==name, no delivery line needed), SchemaVersion 46 + fingerprint, changelog.d/xgnv9c.md. Split found: answers (read line vs receipt), outcomes (cue repeated every 24h; ack-only receipt not honoured), requests and reviews (DeliveredTo/ReviewDeliveredTo required a 'delivered to' line, ack-only not honoured). Not changed: answerReads (receipt state answered stays 'asker acted'). Mutants, each fails its named test: ack clears (k<0) -> AcknowledgedAnswerIsNotAnnounced+DeliveredNotAcknowledgedIsAnnounced; exact answer N -> DeliveredNotAcknowledgedIsAnnounced; by asker -> DeliveredNotAcknowledgedIsAnnounced; markRead open->d.Task.Answer -> OutcomeAfterAcknowledgement; done/dropped nil -> DoneTaskAnnouncesNoAnswer; outcome once -> BoardOutcomeToldOnce; reached By clause -> AcknowledgedOnlyIsReached. scripts/pretest on 1596a8fe7 (after rebase onto origin/main): I piped it through tail -25; the visible lines are all ok (cli 742s, task, tui, recall, run, ...), but I did not capture its exit code (the printed exit=0 is tail's) nor the lines above the last 25: not verified as exit 0.
check 1: TestAcknowledgedAnswerIsNotAnnounced on real q2adr8/byj479 Histories (testdata) red at de47450fb, green at 1596a8fe7; recall half: answer cue follows Task.Answer (nil)
check 2: TestDeliveredNotAcknowledgedIsAnnounced (delivered only, other name's ack, later answer, ack of answer 1 vs 2); TestBoardOutcomeToldOnce asserts unacknowledged answer is said after 25h
check 3: TestOutcomeAfterAcknowledgement: ack first, read line after: outcome N=1 set, markRead on done byj479 writes it, second write none
peacock handover: crab APPROVED 1596a8fe7 (answer 1). All 3 checks ticked. Nothing open from review. Open: pretest exit code on 1596a8fe7 not captured (see earlier note); CI runs 51245530016 (ci/xgnv9c) and 51241164850 (failfirst) unread. Landing is crab's (scripts/land); I do not merge. Worktree: /Users/jhf/Projects/hug/.hug/wt/peacock-xgnv9c, branch xgnv9c, clean. Mutant script: /tmp/peacock_mut.py.
hug land (crab): step: replayed 1596a8fe7350a2cdc22d4ff4173c47e1087fc6c3 as 900d31192216a67e210c50239f1f33630bae1ece onto origin/main 963958cc4a3523df943783d1b333b0b23d6b5f71
hug land (crab): step: pushed 900d31192216a67e210c50239f1f33630bae1ece to ci/xq5eyn-xgnv9c-land
hug land (crab): step: CI run 51246861011 on 900d31192216a67e210c50239f1f33630bae1ece
hug land (crab): step: local green 900d31192216a67e210c50239f1f33630bae1ece extras
hug land (crab): not landed: batch xq5eyn, xgnv9c: CI run 51246861011 is red: test (windows 8/8)=failure; main unchanged
fix: fix the defect on the branch of xq5eyn xgnv9c, push it, then hug land xq5eyn xgnv9c   (a red job is never rerun)
hug land (crab): step: replayed bc4bdde01c5a560f1b5cb4ce2dc9a9af96d54adb as b72484c28b8c85d33ee776fda0bd46b2291988b3 onto origin/main 9b255a7a27ee145fdf0d8e8c04f75ef46680206c
hug land (crab): step: pushed b72484c28b8c85d33ee776fda0bd46b2291988b3 to ci/xq5eyn-xgnv9c-land
hug land (crab): step: CI run 51249041269 on b72484c28b8c85d33ee776fda0bd46b2291988b3
hug land (crab): step: local green b72484c28b8c85d33ee776fda0bd46b2291988b3 extras
hug land (crab): step: local green b72484c28b8c85d33ee776fda0bd46b2291988b3 macos
landed b77d574 on main 2026-12-23: xgnv9c: failing tests: an acknowledged answer is seen, an outcome is told once…
landed 1596a8f on main 2026-12-23: xgnv9c: an acknowledged answer is seen; a done task announces no answer; an…
landed bc4bdde on main 2026-12-23: Test data keeps its line ends on Windows (xgnv9c)
landed b72484c on main 2026-12-23: Land xgnv9c on main (xgnv9c)
hug land (crab): on main b72484c28b8c85d33ee776fda0bd46b2291988b3 (CI RUN 51249041269 18/18)
Reflection (open, 2026-12-23, crab): Red once on Windows: a fixture checked out with CRLF. Test data now keeps its line ends everywhere (.gitattributes), so no later fixture can fail that way.
shipped in v2612.0.26 (b77d574)
## History
- 2026-12-22T23:46 todo -> doing/active (take)
- 2026-12-23T00:21 doing/active -> doing/review (review: peacock ticked the last own check)
- 2026-12-23T00:21 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T00:21 review 1 acknowledged by crab
- 2026-12-23T00:21 answered review, by crab, for peacock (doing/review -> doing/active):
  > review by crab
  APPROVE 1596a8fe7350a2cdc22d4ff4173c47e1087fc6c3 read whole: an acknowledged answer is seen, exactly that one and by its asker; the asker's first write still makes the outcome; a finished task announces no answer; outcomes once per session; schema 46.
- 2026-12-23T00:21 answer 1 delivered to peacock (01a2a101-c661-7523-a9e7-9b2097b41879): hug's PiG extension, pid 84346
- 2026-12-23T00:21 peacock read the answer: hug task note xgnv9c "peacock handover: crab APPROVED 1596a8fe7 (answer 1). All 3 checks ticked. Nothing open from review. Open: pretest exit…"
- 2026-12-23T00:21 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T00:21 outcome 1 acknowledged by crab
- 2026-12-23T00:21 handed to crab: peacock's session went silent (last seen 2026-12-12 23:25)
- 2026-12-23T00:40 doing/active -> doing/review (review)
- 2026-12-23T00:40 answered review, by crab, for crab (doing/review -> doing/active):
  > review by crab
  APPROVE bc4bdde01c5a560f1b5cb4ce2dc9a9af96d54adb 1596a8fe7 as approved before, plus my .gitattributes (3 lines, not read by a second pair of eyes): test data keeps its line ends. windows 8/8 of run 51246861011 failed on a CRLF fixture; reproduced here with a core.autocrlf clone, red before, green after. No product code changed.
- 2026-12-23T01:04 doing/active -> done (done); was doing_since: 2026-12-22T23:46
