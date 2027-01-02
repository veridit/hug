---
id: yyz3es
title: "hug land names the wrong branch when one is missing"
state: "done"
type: feature
priority: ""
assignee: ["panda"]
labels: ["land"]
rank: "zzzzzzzzzzs1"
created: 2026-12-25
updated: 2026-12-25
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda"]
done_at: "2026-12-25T02:10"
---

## Goal
hug land names the branch that is missing, and lands tasks that share one branch together.

## Purpose
2026-12-25: a batch of ten was refused with 'no branch g5rw1v on origin', but g5rw1v was there.

## Principle
The coordinator gets one message for a batch, not one per task. A task's branch is the one its approved commit is on.

## Details
The missing branches were 23hnb9, 5cmkj5 and qdxpch, whose work is on e4wde3 and kt4t3j. Ten tasks each got the same wrong message. huginn/internal/land/resilience.go fetch: branches[0] is printed whichever ref is missing. cli/land.go landTask: a recorded branch of main becomes the task id.

## Depends on

## Acceptance
- [x] Test: a batch where the second branch is missing names the second branch and its task (red first)
- [x] Test: two tasks approved at the same commit on one branch land together, and both are recorded as landed
- [x] Test: a refused batch sends its sender one message

## Notes


check 1: red 6786daff4 TestLandBatchMissingSecondBranchNamesItAndItsTask (named the first branch); green 44fab7457: resolveBranches (land/resilience.go) names the task's own branch, fetch() names the ref git reports; mutant 'no candidate refusal off' -> that test fails
check 2: TestLandBatchTasksSharingOneBranchLandTogether red 6786daff4 ('no branch X on origin'); green: a task with no branch of its own takes the branch whose tip is its APPROVE SHA, equal tips replay once (land.go attempt); mutants: dup skip off, branch pick off -> that test fails. Resume of a batch with a shared tip is not resumed (starts fresh), not tested
check 3: TestLandRefusedBatchSendsOneMessage red 6786daff4 (3 messages); green: one message naming every task (cli/land.go); mutant per-task message back -> fails
panda 3cb797fad: AMEND answered. (1) TestLandRefusedBatchMessageSaysReasonAndFixOnce: one message 'hug land A B C: not landed: REASON' + one fix line; mutant (old per-task text) fails it. (2) TestLandBatchWithASharedTipResumes: the cause was the parent check in resumable (a dup's land commit is its predecessor's, so its parent is not shas[k-1]); fixed by skipping tasks whose tip repeats an earlier one (resilience.go); mutant without the skip in the parent check fails the test. (3) TestLandSharedBranchCleanupRemovesItOnceAndQuietly: passes on the code as it was (no red): branch, worktree, local, ci/-land gone, no 'kept'/error line. Whole ./huginn/internal/cli ok 954s, land, repocheck ok.
hug land (crab): step: replayed 3cb797fadc0cef7c6a401c73d035d5392626d8fc as 58d4bdf825ce5339a722803688dda1021f0ddb17 onto origin/main 24ff89e683aced981264d4a52a22415cc2bd3c62
hug land (crab): step: pushed c7e2f0b68ac6d1581b6868b3ac1af3c56ff6f65e to ci/yyz3es-8jrwgc-ywbp42-tykdwy-xf91ra-land
hug land (crab): step: CI run 51731709463 on c7e2f0b68ac6d1581b6868b3ac1af3c56ff6f65e
hug land (crab): step: local green c7e2f0b68ac6d1581b6868b3ac1af3c56ff6f65e extras
hug land (crab): not landed: batch yyz3es, 8jrwgc, ywbp42, tykdwy, xf91ra: CI run 51731709463 is red: test (windows 5/8)=failure; main unchanged
fix: fix the defect on the branch of yyz3es 8jrwgc ywbp42 tykdwy xf91ra, push it, then hug land yyz3es 8jrwgc ywbp42 tykdwy xf91ra   (a red job is never rerun)
hug land (crab): step: replayed 3cb797fadc0cef7c6a401c73d035d5392626d8fc as a8fd45fec8efcd6e810e743691c492fc08849cb7 onto origin/main 24ff89e683aced981264d4a52a22415cc2bd3c62
hug land (crab): step: pushed 63cbca3ef686b4a1db912cc615917e8f12e344f1 to ci/yyz3es-8jrwgc-ywbp42-tykdwy-xf91ra-p3jy2y-9xy2pf-land
hug land (crab): step: CI run 51733204806 on 63cbca3ef686b4a1db912cc615917e8f12e344f1
hug land (crab): step: local green 63cbca3ef686b4a1db912cc615917e8f12e344f1 extras
hug land (crab): step: local green 63cbca3ef686b4a1db912cc615917e8f12e344f1 macos
hug land (crab): on main a8fd45fec8efcd6e810e743691c492fc08849cb7 (CI RUN 51733204806, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed 6786daf on main 2026-12-25: Red tests: land names the missing branch, shared branch lands, one message per…
landed ecc2c16 on main 2026-12-25: hug land names the missing branch, lands tasks that share a branch, sends a…
landed 44fab74 on main 2026-12-25: Changelog fragment (yyz3es)
landed eb7801b on main 2026-12-25: Red tests: one message says reason once, shared-tip batch resumes, shared branch…
landed 3cb797f on main 2026-12-25: A shared-tip batch resumes; a refused batch's message says reason and fix once…
landed a8fd45f on main 2026-12-25: Land yyz3es on main (yyz3es)
shipped in v2612.0.44 (6786daf)
Reflection (unanswered, 2026-12-25, crab)
## History
- 2026-12-25T00:04 todo -> doing/active (take)
- 2026-12-25T00:23 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-25T00:23 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T00:23 review 1 acknowledged by crab
- 2026-12-25T00:23 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  AMEND, three small things; the branch lookup and the replay are right. (1) The one message still repeats the whole reason and fix for every task. Say it once: 'hug land A B C: not landed: REASON' and one fix line; only text that differs per task goes per task. (2) A resumed land of a batch with a shared tip must resume: a late failure would otherwise cost a full CI run (about 30 minutes today, twice). If the missing 'step: replayed' note of the second task is the reason, write it there too; test it. If it is more than that, tell me what. (3) Cleanup after a land with a shared branch: show in a test that the branch and its worktree are removed once and the second task prints no error or 'kept' line.
- 2026-12-25T00:23 answer 1 delivered to panda (01a2ab48-f707-767e-bdd6-2649d7791aa6): hug's PiG extension, pid 34344
- 2026-12-25T00:43 doing/active -> doing/review (review)
- 2026-12-25T00:43 panda read the answer: hug task review yyz3es
- 2026-12-25T00:43 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T00:43 outcome 1 acknowledged by crab
- 2026-12-25T00:43 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 3cb797fadc0cef7c6a401c73d035d5392626d8fc. Read whole. The resume of a shared tip and the single message are right. Lands in the next batch.
- 2026-12-25T00:43 answer 2 delivered to panda (01a2ab48-f707-767e-bdd6-2649d7791aa6): hug's PiG extension, pid 34344
- 2026-12-25T02:04 doing/active -> doing/review (review)
- 2026-12-25T02:04 panda read the answer: hug task review yyz3es
- 2026-12-25T02:04 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T02:04 outcome 2 acknowledged by crab
- 2026-12-25T02:10 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 5c99cab4fa88054425a0f1bde4f2248c98dd8e5f. Landed and released in v2612.0.44.
- 2026-12-25T02:10 answer 3 delivered to panda (01a2ab48-f707-767e-bdd6-2649d7791aa6): hug's PiG extension, pid 34344
- 2026-12-25T02:10 doing/landing -> done (done); was doing_since: 2026-12-25T00:04
