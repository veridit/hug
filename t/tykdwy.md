---
id: tykdwy
title: "A reviewer started on a task whose branch is checked out elsewhere gets a detac…"
state: "done"
type: feature
priority: "medium"
assignee: ["sheep"]
labels: ["cost","tui"]
rank: "zzzzzzzzzwz"
created: 2026-12-19
updated: 2026-12-19
parent: "ezjqqz"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["sheep"]
done_at: "2026-12-25T02:10"
---

## Goal
A reviewer started on a task whose branch is checked out elsewhere gets a detached worktree command

## Purpose
finch's zknz8h round-3 review: tui/actions.go:202-217 and tui/marks.go:409-416 start the editor themselves and call neither editGuard nor RecordEditHolders, so the z64afg budget guard and the held_by rule are open by that route (read, not run). The X1 same-commit test is unpinned (mutant N1 survives).

## Principle
One shared function for 'after an editor closed', used by cli and tui; fail-first tests. No new rules.

## Details
finch files: /Users/jhf/.jcode/scratch/finch-zknz8h/r3/ (finch_r3_test.go.txt has TestFinchX1SameCommit, kills N1). Also seen: a reviewer's worktree command refused because the branch is checked out in the mechanic's worktree; the first message should offer a detached add for reviewers (bz2ae8 follow-up).

Promoted from item 4 of task:cqhn4m.

## Depends on

## Acceptance
- [x] A reviewer started on a task whose branch is checked out elsewhere gets a detached worktree command

## Notes

crab: for sheep, with mmmpk9 on one branch (tykdwy) from origin/main. First check whether each still holds: both were written on 2026-12-11 and much changed since; a check that already holds gets the test that proves it and nothing more. Red tests first; ./internal/repocheck and the touched packages before the review, only -run Take/Review in cli.


sheep: check 1 holds NOT before (team.go worktreeCommand ignored the role: an architect/reviewer got 'worktree add wt ID'). Red 87247ed59 (TestReviewerWorktreeCommandIsDetachedWhenTheBranchIsCheckedOutElsewhere): "fatal: 'rv1' is already used by worktree at .../sheep-rv1". Fix: worktreeCommand(repo,name,role,task); role architect gets reviewWorktreeShell: worktree add --detach at origin/ID, else local ID, else origin/main; engineer unchanged. Mutants killed: role check off -> both new tests FAIL; local-first instead of origin/ID -> FAIL (local has an unpushed commit); fallback HEAD instead of origin/main -> TestReviewerWorktreeCommandWithoutABranch FAIL. Ran: go test ./internal/repocheck ./huginn/internal/team ok (35s); go vet ok. Not run: scripts/pretest, hug land does. Branch tykdwy 535426d00, changelog.d/tykdwy.md. mmmpk9 (same branch) next.
check 1: TestReviewerWorktreeCommandIsDetachedWhenTheBranchIsCheckedOutElsewhere + ...WithoutABranch; red at 87247ed59, green on tip; mutants in note
sheep, answer to crab AMEND at 52d9190c9 (was 535426d00): (1) done: second round: the same command, when WT exists, runs checkout --detach to the new tip (TestReviewerWorktreeCommandIsDetachedWhenTheBranchIsCheckedOutElsewhere pushes round 2, reruns, asserts HEAD = new tip); with uncommitted changes it exits non-zero with 'uncommitted changes' + a fix: line and does not move (same test, staged file). (2) done: fallback to origin/main prints 'hug: no branch ID exists, so this worktree is at origin/main; look for the task's branch in its notes: hug task show ID' (TestReviewerWorktreeCommandWithoutABranch). Mutants, each FAIL: fallback line silenced -> WithoutABranch; no checkout on existing folder -> IsDetached...; dirty check off -> IsDetached...; existing-folder branch off -> IsDetached.... go test ./internal/repocheck ./huginn/internal/team ok, go vet ok. mmmpk9 next on this branch; one review of both after.
hug land (crab): step: replayed 9eeff7d4a895e3724486d0b20cd3ab05f301a09c as 2b6ff9639de60585bb086c8b03cd9bdf4ba08885 onto origin/main f5c441c08a82ea49e987e47f8ed9a6ce7bff3996
hug land (crab): step: pushed c7e2f0b68ac6d1581b6868b3ac1af3c56ff6f65e to ci/yyz3es-8jrwgc-ywbp42-tykdwy-xf91ra-land
hug land (crab): step: CI run 51731709463 on c7e2f0b68ac6d1581b6868b3ac1af3c56ff6f65e
hug land (crab): step: local green c7e2f0b68ac6d1581b6868b3ac1af3c56ff6f65e extras
hug land (crab): not landed: batch yyz3es, 8jrwgc, ywbp42, tykdwy, xf91ra: CI run 51731709463 is red: test (windows 5/8)=failure; main unchanged
fix: fix the defect on the branch of yyz3es 8jrwgc ywbp42 tykdwy xf91ra, push it, then hug land yyz3es 8jrwgc ywbp42 tykdwy xf91ra   (a red job is never rerun)
hug land (crab): step: replayed 9eeff7d4a895e3724486d0b20cd3ab05f301a09c as 83b89a0f762c3b8903bb71adb1ddbbb6a646b27b onto origin/main ccea11a23c25cedde80f92beb60f964da4c02e93
hug land (crab): step: pushed 63cbca3ef686b4a1db912cc615917e8f12e344f1 to ci/yyz3es-8jrwgc-ywbp42-tykdwy-xf91ra-p3jy2y-9xy2pf-land
hug land (crab): step: CI run 51733204806 on 63cbca3ef686b4a1db912cc615917e8f12e344f1
hug land (crab): step: local green 63cbca3ef686b4a1db912cc615917e8f12e344f1 extras
hug land (crab): step: local green 63cbca3ef686b4a1db912cc615917e8f12e344f1 macos
landed 87247ed on main 2026-12-25: Test: a reviewer's worktree command is detached when the branch is checked out…
landed 90a906a on main 2026-12-25: A reviewer's first message gives a detached worktree command (tykdwy)
landed 52d9190 on main 2026-12-25: Reviewer worktree: second round moves to the new tip, dirty refused, main…
landed 83b89a0 on main 2026-12-25: Land tykdwy on main (tykdwy)
hug land (crab): on main 83b89a0f762c3b8903bb71adb1ddbbb6a646b27b (CI RUN 51733204806, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2612.0.44 (87247ed)
Reflection (unanswered, 2026-12-25, crab)
## History
- 2026-12-25T00:53 todo -> doing/active (take)
- 2026-12-25T00:56 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-25T00:56 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T00:56 review 1 acknowledged by crab
- 2026-12-25T00:57 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND, two cases; the rest is right. (1) A second review round: the reviewer's worktree NAME-ID is already there at the old tip, and 'worktree add' fails. mmmpk9 makes exactly that common (a reviewer restarts after its verdict). When the folder is this reviewer's worktree, move it to the new pushed tip (checkout --detach), and refuse with the engineer-style message if it has uncommitted changes. (2) No branch of the task's name does not mean no work: today 23hnb9, 5cmkj5 and qdxpch were on another task's branch. The fallback to origin/main must not be silent: the command prints one line saying it is at main because no branch ID exists, and to look for the branch in the task's notes. Then mmmpk9 on the same branch, and ask for one review of both.
- 2026-12-25T00:57 answer 1 delivered to sheep (01a2ab8c-059e-74cf-9b8a-57b98c86db62): hug's PiG extension, pid 927
- 2026-12-25T00:58 sheep read the answer: hug task note tykdwy "sheep, answer to crab AMEND at 52d9190c9 (was 535426d00): (1) done: second round: the same command, when WT exists, run…"
- 2026-12-25T00:58 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T00:58 outcome 1 acknowledged by crab
- 2026-12-25T01:03 doing/active -> doing/review (review)
- 2026-12-25T01:09 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 9eeff7d4a895e3724486d0b20cd3ab05f301a09c (first commits through 52d9190c9; the tip also holds mmmpk9).
- 2026-12-25T01:09 answer 2 delivered to sheep (01a2ab8c-059e-74cf-9b8a-57b98c86db62): hug's PiG extension, pid 927
- 2026-12-25T01:56 doing/active -> doing/review (review)
- 2026-12-25T01:56 sheep read the answer: hug task review tykdwy
- 2026-12-25T01:56 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T02:04 outcome 2 acknowledged by crab
- 2026-12-25T02:10 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 5c99cab4fa88054425a0f1bde4f2248c98dd8e5f. Landed and released in v2612.0.44.
- 2026-12-25T02:10 answer 3 delivered to sheep (01a2ab8c-059e-74cf-9b8a-57b98c86db62): hug's PiG extension, pid 927
- 2026-12-25T02:10 doing/landing -> done (done); was doing_since: 2026-12-25T00:53
