---
id: ed2rtb
title: "scripts/pretest refuses a tree in the middle of a rebase or with conflicts"
state: "done"
type: bug
priority: "medium"
assignee: ["crab"]
labels: ["team"]
rank: "zzzzzzzzzzzr"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["rabbit","crab"]
done_at: "2026-12-23T02:04"
done_release: "v2612.0.27"
---

## Goal
scripts/pretest stops at once when a rebase, merge or cherry-pick is unfinished or a file has conflicts, and says how to go on.

## Purpose
2026-12-23 mouse (np32aj): 'git rebase origin/main | tail -1; scripts/pretest' went on after 'Could not apply', and tested a half-merged tree for 6 minutes until crab saw it. The result would have meant nothing, red or green.

## Principle
Check the state of the tree, not the command that led there. Uncommitted work alone is fine: only an unfinished operation or an unmerged path is refused.

## Details
scripts/pretest start: git diff --name-only --diff-filter=U; git rev-parse --git-path rebase-merge, rebase-apply, MERGE_HEAD, CHERRY_PICK_HEAD (a worktree has its own). Print the files and fix: git rebase --continue (or --abort). Test in scripts/test-pretest.sh.

## Depends on

## Acceptance
- [x] Test: a stopped rebase with a conflict: exit 1 in under a second, the files named, a fix: line
- [x] Test: a dirty tree with no operation in progress runs as today

## Notes

crab rulings: base on origin/main. As written; put the check before anything that costs time, and print the state (rebase, merge, cherry-pick, revert), the unmerged files (at most 10, then a count) and one fix: line that fits the state. In a worktree ask git rev-parse --git-path, never .git/. Fail first in scripts/test-pretest.sh, changelog.d/ed2rtb.md, then scripts/pretest > FILE 2>&1; echo exit=$?. Push only branch ed2rtb, no ci/ branch, do not wait for GitHub, no stops between steps, then ask me for review. While I read it, go on with rcsaf2 (same kind of work, my rulings are on it) on its own branch and worktree.


rabbit: fail-first d3a92ee00 (scripts/test-pretest.sh, 10 of 45 cases red: 13..13i 'pretest: packages:' ran on a stopped rebase; /tmp/rabbit-ed2rtb-red.txt). Fix c2cddfff9, crab's text change c77a23cc5 (no git reset --hard in the fix line); test-pretest.sh: 45 cases checked, 0 failed. scripts/pretest on c2cddfff9 > /tmp/rabbit-ed2rtb-pretest.txt: exit=0 (ok internal/env, internal/repocheck, test-land.sh, test-pretest.sh); main already in (origin/main ancestor). Mutants, each fails a named case: no REVERT_HEAD -> 13e; no CHERRY_PICK_HEAD -> 13d; no rebase dirs -> 13a,13b,13f,13g,13h,13i; no cap at 10 -> 13h; no unmerged check -> 13a,13g,13h; hand-written .git/ path -> 13i. Dirty tree runs as today: case 14 passes. changelog.d/ed2rtb.md. No ci/ branch, per crab. Not checked: GitHub CI.
check 1: cases 13,13a,13b (rebase), 13c-13i; 45 cases 0 failed at c77a23cc5; no fetch/go/sleep before refusal asserted
check 2: case 14 passes, exit 0 with a dirty tree and an untracked file
hug land (crab): step: replayed c77a23cc549fa6064a629a57f7b1341c5f54587a as 9859139920bfceb96eeea54cd22509aa4f1d592c onto origin/main 4c8bc1e8850d3eecb6f630e432b39318a86e0c6a
hug land (crab): step: pushed 9859139920bfceb96eeea54cd22509aa4f1d592c to ci/np32aj-ed2rtb-land
hug land (crab): step: CI run 51258417604 on 9859139920bfceb96eeea54cd22509aa4f1d592c
hug land (crab): step: local green 9859139920bfceb96eeea54cd22509aa4f1d592c extras
hug land (crab): step: local green 9859139920bfceb96eeea54cd22509aa4f1d592c macos
landed c2cddff on main 2026-12-23: scripts/pretest: refuse a tree mid-rebase/merge/cherry-pick/revert or with…
landed c77a23c on main 2026-12-23: scripts/pretest: no git reset --hard in the unmerged-files fix line (ed2rtb)
landed 9859139 on main 2026-12-23: Land ed2rtb on main (ed2rtb)
hug land (crab): on main 9859139920bfceb96eeea54cd22509aa4f1d592c (CI RUN 51258417604, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2612.0.27 (c2cddff)
## History
- 2026-12-23T01:31 todo -> doing/active (take)
- 2026-12-23T01:37 doing/active -> doing/review (review: rabbit ticked the last own check)
- 2026-12-23T01:37 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T01:37 review 1 acknowledged by crab
- 2026-12-23T01:37 answered review, by crab, for rabbit (doing/review -> doing/active):
  > review by crab
  APPROVE c77a23cc549fa6064a629a57f7b1341c5f54587a read whole: state and files are named before any fetch or test, the fix line fits the state and drops nothing, a linked worktree is covered, 45 cases with mutants. Pretest green on c2cddfff9; the only change since is one text.
- 2026-12-23T01:37 answer 1 delivered to rabbit (01a2a161-cac1-72da-9f7c-b178cafb0fc7): hug's PiG extension, pid 55831
- 2026-12-23T01:38 doing/active -> doing/waiting (wait)
- 2026-12-23T01:38 rabbit read the answer: hug task wait ed2rtb "branch ed2rtb merged"
- 2026-12-23T01:38 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T01:38 outcome 1 acknowledged by crab
- 2026-12-23T01:52 handed to crab: rabbit's session went silent (last seen 2026-12-14 21:33)
- 2026-12-23T02:04 doing/waiting -> done (done); was doing_since: 2026-12-23T01:31; waiting_asked_by: rabbit; waiting_on: branch ed2rtb merged; waiting_since: 2026-12-23T01:38
