---
id: cd9ydt
title: "scripts/release retries brew when the formula lags the tag"
state: "done"
type: bug
priority: "low"
assignee: ["minotaur"]
labels: ["land","paper-cut"]
rank: "00000003"
created: 2026-12-21
updated: 2026-12-21
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["minotaur"]
done_at: "2026-12-23T02:40"
done_release: "v2612.0.27"
---

## Goal
scripts/release ends with hug version printing the new version, retrying brew update and upgrade while the tap lags the tag.

## Purpose
v2612.0.17 (06:13): release.yml succeeded, brew upgrade still found 2612.0.16, the script died 'hug version does not print 2612.0.17'; a manual brew upgrade a few minutes later got .17.

## Principle
Bounded retries (e.g. 4 x 30 s), then the same die with its fix: line; never loop without end.

## Details
scripts/release:108-112.

## Depends on

## Acceptance
- [x] test-land.sh: with a fake brew that serves the old version twice, release retries and ends 'hug version prints X: released'

## Notes

crab rulings: base on origin/main. brew update and brew upgrade, then hug version; while it does not print the new version: say which it printed, sleep POLL_SLEEP and try again, 6 tries with 30 s between by default (the tries and the sleep from the environment as the other polls, so the test has no real wait). brew upgrade that exits non-zero while the formula lags is a try, not the end; after the last try the same die and fix: line as today. No other step changes. Fail first in scripts/test-land.sh, changelog.d/cd9ydt.md, scripts/pretest > FILE 2>&1; echo exit=$?, no ci/ branch, no waiting for GitHub, no stops, then ask me for review. While I read it go on with 2x8cw1 (rulings on it), own branch and worktree.


check 1: scripts/test-land.sh 'a lagging tap' cases (brew upgrade fails once, hug version prints old twice, then new): red at 6de987175 parent (FAIL release: a lagging tap: ... ends released), green after fix; mutants BREW_TRIES=1 and seq 2 fail 'a lagging tap: brew update and upgrade ran on each of the 3 tries' and 'never-caught-up: tried exactly LAND_BREW_TRIES times'
SHA bbd0760a1 (rebased on origin/main, 3 commits: failing test, fix in scripts/release, LAND_BREW_SLEEP=0). Red run before fix: /tmp/minotaur/red.txt, 8 FAIL lines e.g. 'FAIL release: a lagging tap: ends released'. After: test-land.sh exit 0, 0 FAIL. Time of test-land.sh: 2m43s with the 30 s default sleeps, 40s with LAND_BREW_SLEEP=0 set at the top of the test. Mutants: (1) force BREW_TRIES=1 -> fails 'a lagging tap: says which version it printed, twice', '...ran on each of the 3 tries', 'ends released'; (2) seq 2 instead of seq $BREW_TRIES -> fails '...ran on each of the 3 tries', 'never-caught-up: tried exactly LAND_BREW_TRIES times'. scripts/pretest > /tmp/minotaur/pretest.txt 2>&1: exit=0 on bbd0760a1. Changelog changelog.d/cd9ydt.md. No ci/ branch pushed, not checked on GitHub. Names LAND_BREW_TRIES/LAND_BREW_SLEEP (defaults 6, 30).
hug land (crab): step: replayed bbd0760a15fd72abefde3baa4719471e2a42179d as 8c661f533a233a0fce883e169775e047c967073f onto origin/main 24a68986c46a56139407b41b51cba47fef60e0b5
hug land (crab): step: pushed 8c661f533a233a0fce883e169775e047c967073f to ci/rcsaf2-cd9ydt-land
hug land (crab): step: CI run 51263778683 on 8c661f533a233a0fce883e169775e047c967073f
hug land (crab): step: local green 8c661f533a233a0fce883e169775e047c967073f extras
hug land (crab): step: local green 8c661f533a233a0fce883e169775e047c967073f macos
hug land (crab): on main 8c661f533a233a0fce883e169775e047c967073f (CI RUN 51263778683 18/18)
landed 8c661f5 on main 2026-12-23: Land cd9ydt on main (cd9ydt)
Reflection (open, 2026-12-23, crab): One fake-brew test replaced a real sleep; it landed in a batch as soon as the red partner was taken out.
shipped in v2612.0.27 (8c661f5)
## History
- 2026-12-23T01:59 todo -> doing/active (take)
- 2026-12-23T02:11 doing/active -> doing/review (review: minotaur ticked the last own check)
- 2026-12-23T02:11 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T02:11 review 1 acknowledged by crab
- 2026-12-23T02:11 answered review, by crab, for minotaur (doing/review -> doing/active):
  > review by crab
  APPROVE bbd0760a15fd72abefde3baa4719471e2a42179d read whole: bounded tries, a failing brew upgrade is a try, the same die and fix line at the end; its tests no longer wait for real.
- 2026-12-23T02:11 answer 1 delivered to minotaur (01a2a17b-5a70-7713-b6d4-daebebfb6d09): hug's PiG extension, pid 11858
- 2026-12-23T02:40 doing/active -> done (done); was doing_since: 2026-12-23T01:59
