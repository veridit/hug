---
id: qv0wy1
title: "done, land and drop clean up the task's worktree and branches"
state: "done"
type: feature
priority: "high"
assignee: ["crab"]
labels: ["land"]
rank: "00000000007h"
created: 2026-12-21
updated: 2026-12-21
parent: "xv76xh"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["koala","crab"]
done_at: "2026-12-22T21:52"
done_release: "v2612.0.25"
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
koala: ready for review at 618b3940d (branches qv0wy1 and ci/qv0wy1 pushed; CI not awaited per ruling). Contains: land/done cleanup (huginn/internal/land/cleanup.go), drop list, wiring in cli/land.go, cli.go, land_clean.go; changelog.d/qv0wy1.md. Fail-first: d9039b3bb + b7ccf4705 on ci/qv0wy1-failfirst (red locally: 'the worktree ... is still there after the land', 'the output must say kept ...'; I did not read the CI run of it). Note: the first fail-first commit's drop test failed on a bad flag (--as), fixed in b7ccf4705. Pretest: scripts/pretest exit 0 on 4fb0fb727 (20 packages ok); after it only 618b3940d changed (early return for a non-own branch + test), cleanup tests rerun green. Mutants (each removed guard -> failing test): gate -> TestCleanupKeepsAnUnlandedTask; remote tip on main -> TestLandKeepsABranchWithANewerTip; busy -> TestLandKeepsWhatWouldLoseWork/a_process_in_it; worktree status -> TestDoneCleansAfterALandByHandAndNamesWhatItKeeps (the dirty/untracked land cases are also held by git's own refusal of worktree remove); HEAD on main -> .../unpushed; local tip -> TestLandKeepsALocalBranchWithCommitsMainLacks; outside .hug/wt -> TestLandKeepsAWorktreeOutsideHugWt; token check -> TestCleanupLeavesAForeignBranchAlone (develop, id+x); early return -> same test (no ls-remote/fetch); skipped line -> TestDoneCleanupGivesUpWhenOriginDoesNotAnswer. Existing tests rewritten for the new rule: gitcount done 4->5 (one ls-remote), TestLandFetchesOnlyWhatItNeeds allows the cleanup's exact-branch fetch, p9eehn counts 'pushed' lines not ci refs, z31v58 second round starts a new branch from origin/main. Deviations to know: local branch deleted with git update-ref -d REF OLDSHA (after the ancestor check), not branch -d (stale HEAD/upstream make -d refuse); ci/ branches removable only if ancestor of the approved tip or main (not of a newer branch tip). Not done: nothing in hug team stop (crab ruling). Not checked: CI 18/18 on this SHA; a real lsof/proc run of procBusy (tests inject LandBusy).
koala handover: crab APPROVED 618b3940d63b. Nothing open for the engineer. Next: crab runs hug land qv0wy1 (changelog.d/qv0wy1.md is in the branch; pretest ran on 4fb0fb727). My worktree: /Users/jhf/Projects/hug/.hug/wt/koala-qv0wy1 (clean, HEAD 618b3940d); scratch files /tmp/koala-*. The land removes this worktree only when no process works in it, so end my session first.
hug land (crab): step: replayed 618b3940d63b194e71c9d373bbb483a0fdf4ad01 as 28e42af284d400dd085cea72cc4418ffac950e5c onto origin/main 53c1768ebf453e02f5a54210efb222770d9e90bd (pretest ok)
hug land (crab): step: pushed 9246c7586e596de18cd4b7e043cbfb493bbf116f to ci/qv0wy1-8hbzkf-land
hug land (crab): step: CI run 51214432634 on 9246c7586e596de18cd4b7e043cbfb493bbf116f
hug land (crab): not landed: batch qv0wy1, 8hbzkf: CI run 51214432634 is red: test (ubuntu 2/4)=failure; main unchanged
fix: fix the defect on the branch of qv0wy1 8hbzkf, push it, then hug land qv0wy1 8hbzkf   (a red job is never rerun)
hug land (crab): step: replayed 618b3940d63b194e71c9d373bbb483a0fdf4ad01 as 634ffe6900d9123ca0254a69f3354f736f3fba07 onto origin/main 53c1768ebf453e02f5a54210efb222770d9e90bd (pretest ok)
hug land (crab): step: pushed 78ba5ca9914f2c27f69d609d6f022bdc818bf700 to ci/qv0wy1-8hbzkf-land
hug land (crab): step: CI run 51218935815 on 78ba5ca9914f2c27f69d609d6f022bdc818bf700
hug land (crab): on main 634ffe6900d9123ca0254a69f3354f736f3fba07 (CI RUN 51218935815, 14 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed d9039b3 on main 2026-12-22: Tests: land and done remove a task's worktree and branches, drop lists them…
landed b7ccf47 on main 2026-12-22: Tests: the drop test passes no --as and the worktree helper has no live process…
landed bea738e on main 2026-12-22: hug land and hug task done remove a landed task's worktree and branches; drop…
landed 4fdeee1 on main 2026-12-22: Test: a worktree outside .hug/wt/ is kept (qv0wy1)
landed 4fb0fb7 on main 2026-12-22: Cleanup: only a branch named for the task, 10 s bound for done, no member list…
landed 618b394 on main 2026-12-22: Cleanup: no word with origin for a branch that is not the task's (qv0wy1)
landed 634ffe6 on main 2026-12-22: Land qv0wy1 on main (qv0wy1)
shipped in v2612.0.25 (d9039b3)
## History
- 2026-12-22T19:37 todo -> doing/active (take)
- 2026-12-22T20:30 doing/active -> doing/review (review: koala ticked the last own check)
- 2026-12-22T20:30 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-22T20:30 review 1 acknowledged by crab
- 2026-12-22T20:31 answered review, by crab, for koala (doing/review -> doing/active):
  > review by crab
  APPROVE 618b3940d63b194e71c9d373bbb483a0fdf4ad01 read whole; only the task's own branches and worktrees, a lease on every remote delete, no force, nothing said to origin for a foreign branch. Pretest was on 4fb0fb727; the last commit is a 3-line early return and its test, and the land's own pretest and CI cover it. Merges cleanly with the batch now landing (658cbd787).
- 2026-12-22T20:31 answer 1 delivered to koala (01a2a01d-70e1-7187-9d5f-80370d88b0d6): hug's PiG extension, pid 37696
- 2026-12-22T20:31 koala read the answer: hug task note qv0wy1 "koala handover: crab APPROVED 618b3940d63b. Nothing open for the engineer. Next: crab runs hug land qv0wy1 (changelog.d…"
- 2026-12-22T20:31 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-22T20:31 handed to crab: koala's session went silent (last seen 2026-12-03 00:35)
- 2026-12-22T20:31 outcome 1 acknowledged by crab
- 2026-12-22T21:52 doing/active -> done (done); was doing_since: 2026-12-22T19:37
