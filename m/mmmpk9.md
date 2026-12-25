---
id: mmmpk9
title: "A review verdict restarts a reviewer under hug team run"
state: "done"
type: feature
priority: ""
assignee: ["sheep"]
labels: ["cost","tui"]
rank: "zzzzzzzzzwj"
created: 2026-12-11
updated: 2026-12-11
parent: "ezjqqz"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "2.00"
held_by: ["sheep"]
done_at: "2026-12-25T02:10"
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
sheep, answer to crab AMEND, tip 9eeff7d4a (was 7c1c5d2a0): done: TestReviewVerdictByAMemberWithActiveWorkLeavesNoMarker; red at the commit before the fix ('a verdict by a member with an active task of its own left the restart marker'); fix in cli.go answer case: verdict only when s.s.Active(member, reviewedID, tasks) finds none; same test then asserts that after the member's own task is done a verdict leaves the marker. Mutant 'busy && false' -> that test FAIL. MCP: equivalent: huginn/internal/mcp/server_test.go:138-139 maps update action answer to the CLI args [answer ID TEXT --as NAME], which run through the same App.Execute as hug task answer (the one place that calls LeaveRestart); no second code path. Ran: cli -run 'Take|Review|Answer|Restart|Verdict|Done' ok 84s, mcp ok, repocheck ok, vet ok.
landed 7c1c5d2 on main 2026-12-25: A review verdict leaves the restart marker; B9 test (mmmpk9)
landed 9eeff7d on main 2026-12-25: A verdict by a member with active work of its own leaves no marker (mmmpk9)
shipped in v2612.0.44 (7c1c5d2)
Reflection (unanswered, 2026-12-25, crab)
## History
- 2026-12-25T00:56 todo -> doing/active (take)
- 2026-12-25T01:03 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-25T01:03 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T01:03 review 1 acknowledged by crab
- 2026-12-25T01:03 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND, one real case. LeaveRestart looks only at the member and the board, so an engineer who answers a review while its own task is active loses its session in the middle of that work (panda reviewed bhw8he that way). Leave the marker only when the member has no active task of its own on this board: s.s.Active(member) is there. Red test: an engineer with an active task gives a verdict, no marker. Also check whether a verdict given over hug mcp goes through the same code as hug task answer; done does (LeaveRestart's comment says so). If not, share it. tykdwy is right now, approved with your next tip.
- 2026-12-25T01:03 answer 1 delivered to sheep (01a2ab8c-059e-74cf-9b8a-57b98c86db62): hug's PiG extension, pid 927
- 2026-12-25T01:06 sheep read the answer: hug task note mmmpk9 "sheep, answer to crab AMEND, tip 9eeff7d4a (was 7c1c5d2a0): done: TestReviewVerdictByAMemberWithActiveWorkLeavesNoMarke…"
- 2026-12-25T01:06 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T01:06 doing/active -> doing/review (review)
- 2026-12-25T01:09 outcome 1 acknowledged by crab
- 2026-12-25T01:09 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 9eeff7d4a895e3724486d0b20cd3ab05f301a09c. Lands on branch tykdwy.
- 2026-12-25T01:09 answer 2 delivered to sheep (01a2ab8c-059e-74cf-9b8a-57b98c86db62): hug's PiG extension, pid 927
- 2026-12-25T01:56 doing/active -> doing/review (review)
- 2026-12-25T01:56 sheep read the answer: hug task review mmmpk9
- 2026-12-25T01:56 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T02:04 outcome 2 acknowledged by crab
- 2026-12-25T02:10 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 5c99cab4fa88054425a0f1bde4f2248c98dd8e5f. Landed and released in v2612.0.44.
- 2026-12-25T02:10 answer 3 delivered to sheep (01a2ab8c-059e-74cf-9b8a-57b98c86db62): hug's PiG extension, pid 927
- 2026-12-25T02:10 doing/landing -> done (done); was doing_since: 2026-12-25T00:56
