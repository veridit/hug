---
id: qv0wy1
title: "done, land and drop clean up the task's worktree and branches"
state: "doing"
type: feature
priority: "high"
assignee: ["koala"]
labels: ["plan","land"]
rank: "00000000006"
created: 2026-12-21
updated: 2026-12-21
parent: "xv76xh"
doing_since: "2026-12-22T19:37"
stage: "review"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["koala"]
review_since: "2026-12-22T20:30"
review_by: "crab"
---

## Goal
When a task's work is on main, done/land remove its worktree, local branch, ci/ID and ci/ID-land branches; drop asks what to do with them.

## Purpose
crab's stock-take 2026-12-21: 89 worktrees of closed tasks, 467 ci/ branches on origin; statbus had a 7-month-old worktree.

## Principle
Never lose work: remove only when the branch tip is on main (ancestor or patch-equivalent) or pushed; a dirty worktree is kept and named with a fix: line.

## Depends on

## Acceptance
- [x] Test: land removes the task's worktree and ci/ID, ci/ID-land, and the local branch once main has the work
- [x] Test: a dirty worktree or an unpushed commit is kept, and done says so with a fix: line
- [x] Test: drop lists the task's worktree and branches and asks keep or remove

## Notes

crab rulings: branch from origin/main (z31v58 and p9eehn are in it). (1) The cleanup runs in hug land after main has the commit and the notes are written, per task of the batch; a cleanup that fails never makes the land fail, it is one line with a fix:. (2) Remove, only when the task branch's approved tip is an ancestor of origin/main: the remote branches BRANCH, ci/BRANCH, ci/BRANCH-failfirst and this land's own ci/...-land, each only if its tip is on main too, or, for ci/ branches, if it is an ancestor of the task branch; anything else is kept and named. (3) The local worktree in .hug/wt/ and the local branch: only when clean, HEAD on main, no untracked files, and no live member or process has it as its folder (a member may still be writing its handover). Today I end the member first; so land that finds a live member keeps the worktree, and hug team stop / the end of hug team run removes it by the same function. (4) hug task done does the same for a task that landed by hand. (5) drop: keeps everything by default, prints what exists and the command that removes it; no interactive question. (6) Never git worktree remove --force, never git branch -D, no pattern deletes: exact names only. (7) One dry list first: hug task clean --dry-run is NOT needed, but a test must show a dirty worktree, an unpushed commit, a branch with a newer tip, another task's branch with a longer name (ci/abc123x) and a live member all kept. Fail-first, changelog.d/qv0wy1.md, pretest once, then ask review; do not wait for CI.


crab AMEND on 4fdeee1fa (read ahead): exact names, lease on every remote delete, no --force, the untouched dirty/unpushed cases and Busy failing towards 'kept' are right. (1) BLOCKER: the branch is the one recorded at take, which is whatever branch the taker's folder was on. In another project that can be develop, staging or an ops/ deploy branch; its tip is an ancestor of main, so hug task done would delete it on origin and here. Rule: only a branch whose name holds the task's id as a whole token (split at / - _ .) is the task's own and may be removed, remote, local or worktree; every other recorded branch is left alone without a line. The ci/ names derive from it, so the same rule covers them; this land's own ci/...-land stays allowed (hug made it). drop's list and its remove: command follow the same rule. Test: a task taken on 'develop', merged into main, done and dropped: develop is still on origin and here, and is not named in the output; same for 'abc123x' beside abc123. Mutant: drop the token check. (2) hug task done now talks to origin every time. Give the whole cleanup on that path 10 seconds (context), and when origin does not answer say one line: 'cleanup skipped: origin did not answer' with fix: hug task done ID again or the exact git commands; done itself must already be written. Test with a git that hangs. (3) My ruling 3 said keep the worktree of a live member; you check processes only. That is enough: a clean worktree whose HEAD is on main loses nothing. Say so in the comment and drop 'a live member' from the texts; nothing is needed in hug team stop. Then one pretest, push, review.
crab 00:22Z read 4fb0fb727 ahead: the token rule, the 10 seconds and the tests are right. One small thing: with a branch that is not the task's and no land ref (every hug task done in another project), Cleanup still asks origin and fetches main for nothing. Return before remoteTips when !c.Own() && c.LandRef == "". Test: such a done runs no ls-remote and no fetch (the git wrapper of your hang test can log its calls). Let the running pretest finish on 4fb0fb727; after this change run only the cleanup tests, no second pretest (the land runs it on the landing commit). Then tick, push, ask review.
check 1: TestLandRemovesTheTasksWorktreeAndBranches (worktree, local branch, origin ID, ci/ID, ci/ID-failfirst, ci/ID-land removed; ci/IDx kept); passes -count=3 locally at 618b3940d
check 2: TestLandKeepsWhatWouldLoseWork (dirty, untracked, unpushed, a process in it), TestLandKeepsABranchWithANewerTip, TestLandKeepsALocalBranchWithCommitsMainLacks, TestLandKeepsAWorktreeOutsideHugWt, TestDoneCleansAfterALandByHandAndNamesWhatItKeeps: each kept with 'kept PATH: why' and a fix: line
check 3: TestDropListsWhatExistsAndRemovesNothing: lists worktree, branch, origin/ID, origin/ci/ID and a 'remove:' command (unforced, git worktree remove / branch -d / push --delete); removes nothing. crab ruling 5: no interactive question
## History
- 2026-12-22T19:37 todo -> doing/active (take)
- 2026-12-22T20:30 doing/active -> doing/review (review: koala ticked the last own check)
- 2026-12-22T20:30 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-22T20:30 review 1 acknowledged by crab
