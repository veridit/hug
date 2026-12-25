---
id: amq7p7
title: "A land's script test puts a fake git in the folder every test run uses"
state: "done"
type: bug
priority: "high"
assignee: ["crab"]
labels: ["team"]
rank: "zzzzzzzzzzzd"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
model: "claude-opus-5-5"
effort: "high"
branch: "amq7p7"
worktree: "/Users/jhf/Projects/hug/.hug/wt/crab-amq7p7"
held_by: ["crab"]
done_at: "2026-12-23T07:36"
done_release: "v2612.0.31"
---

## Goal
scripts/test-pretest.sh never writes outside its own temporary folder.

## Purpose
2026-12-23 11:03:17Z: the end of njk9m4's land ran it; case 15a linked the shared hug-real-git-UID/git to its fake and removed the fake. 44 cli tests of tapir's running pretest went red (gckywj), a 15 minute run lost.

## Principle
The test's whole TMPDIR is its own folder, set once at the top, not case by case. A check in the test proves the caller's folder is untouched.

## Details
scripts/test-pretest.sh: rg_git without TMPDIR in 15a to 15e; 15g sets it and then unsets it. scripts/ci-local-shards runs it at the end of every land.

## Depends on

## Acceptance
- [x] Test: after the script ran, the caller's TMPDIR holds no hug-real-git folder made by it (red before the fix)

## Notes


check 1: scripts/test-pretest.sh case 16, e4ff788f6: red before the fix (53 cases, 1 failed, the link named the test's folder), green after; a caller's empty TMPDIR stays empty, and the shared link here did not change on a second run.
hug land (crab): step: replayed e4ff788f60f3ef3dccfb580f2bbbc08e76c34fe5 as 68a4ae2695216e6f5f243e2f37b913a13d955ef3 onto origin/main 9e92c686855b7c905779a8abcb916b59b81a7186
hug land (crab): step: pushed 68a4ae2695216e6f5f243e2f37b913a13d955ef3 to ci/bzyt7r-8fj2jx-gckywj-amq7p7-land
hug land (crab): step: CI run 51317655093 on 68a4ae2695216e6f5f243e2f37b913a13d955ef3
hug land (crab): step: local green 68a4ae2695216e6f5f243e2f37b913a13d955ef3 extras
hug land (crab): step: local green 68a4ae2695216e6f5f243e2f37b913a13d955ef3 macos
landed f2a5f14 on main 2026-12-23: Fail-first: test-pretest leaves the caller's real-git folder alone (amq7p7)
landed e4ff788 on main 2026-12-23: test-pretest: the whole script's TMPDIR is its own folder (amq7p7)
landed 68a4ae2 on main 2026-12-23: Land amq7p7 on main (amq7p7)
hug land (crab): on main 68a4ae2695216e6f5f243e2f37b913a13d955ef3 (CI RUN 51317655093, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
Reflection (open, 2026-12-23, crab): A test script sets its own TMPDIR once, at the top.
shipped in v2612.0.31 (f2a5f14)
## History
- 2026-12-23T07:09 todo -> doing/active (take with 8fj2jx)
- 2026-12-23T07:10 doing/active -> doing/review (review)
- 2026-12-23T07:10 answered review, by crab, for crab (doing/review -> doing/active):
  > review by crab
  APPROVE e4ff788f60f3ef3dccfb580f2bbbc08e76c34fe5  crab's own two-line fix, red before and green after.
- 2026-12-23T07:36 doing/active -> done (done); was doing_since: 2026-12-23T07:09; doing_with: 8fj2jx
