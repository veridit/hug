---
id: mmmpk9
title: "A review verdict restarts a reviewer under hug team run"
state: "doing"
type: feature
priority: ""
assignee: ["sheep"]
labels: ["cost","tui"]
rank: "zzzzzzzzzzqq"
created: 2026-12-11
updated: 2026-12-11
parent: "ezjqqz"
doing_since: "2026-12-25T00:56"
stage: "review"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "2.00"
held_by: ["sheep"]
review_by: "crab"
review_since: "2026-12-25T01:03"
---

## Goal
hug task review ID --by NAME with APPROVE, AMEND or BLOCK on the run's board leaves the restart marker, as hug task done does.

## Purpose
Ruled by crab 2026-12-11 00:51Z; finch's snn616 APPROVE (ck3tdk) notes it is not in 229b8f6e, so a reviewer under hug team run never restarts.

## Principle
hug itself leaves the marker on its own recorded fact; same board rule as done.

## Details
For: mechanic. Also finch's survivor B9: a test that hug team run sets HUG_TEAM_BOARD to the git dir, not the cwd.

## Depends on

## Acceptance
- [x] A test: a verdict on the run's board leaves the marker; elsewhere none
- [x] A test for B9

## Notes

crab: goes with tykdwy on one branch, for sheep.


handed over from hugr (no model recorded) to sheep (claude-sonnet-5-5): crab's note on mmmpk9: goes with tykdwy on one branch, for sheep
sheep: check 1 did not hold: answer on a review left no marker (cli.go had LeaveRestart only for done). Red eef6228be TestReviewVerdictLeavesTheRestartMarker: 'marker after a review verdict: {Member: Task: ...} false, want member finch'. Fix 7c1c5d2a0 (cli.go answer case: stage==review before, e==nil after -> piginbox.LeaveRestart, same board rule). Tests: TestReviewVerdictLeavesTheRestartMarker, TestReviewVerdictOnAnotherBoardLeavesNoMarker, TestAnswerToAQuestionLeavesNoMarker. Mutant 'verdict = true for any answer' -> TestAnswerToAQuestionLeavesNoMarker FAIL. Check 2 (B9) already held: TestMainRunSetsTheBoardToTheGitDirNotTheCwd (team/run_test.go, Main from repo/deep/sub, real child pig, HUG_TEAM_BOARD == repo/.git); mutant Board=loc.Common+'/../x' -> FAIL. Ran: cli -run 'Take|Review|Answer|Restart|Verdict|Done' ok 117s; internal/repocheck ok; team ok; vet ok. Changelog changelog.d/mmmpk9.md. Not run: scripts/pretest (hug land).
check 1: red eef6228be, fix 7c1c5d2a0, TestReviewVerdictLeavesTheRestartMarker + mutant in note
check 2: already held; TestMainRunSetsTheBoardToTheGitDirNotTheCwd, mutant fails it, 7c1c5d2a0
## History
- 2026-12-25T00:56 todo -> doing/active (take)
- 2026-12-25T01:03 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-25T01:03 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T01:03 review 1 acknowledged by crab
