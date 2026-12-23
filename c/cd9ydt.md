---
id: cd9ydt
title: "scripts/release retries brew when the formula lags the tag"
state: "doing"
type: bug
priority: "low"
assignee: ["minotaur"]
labels: ["plan","land","paper-cut"]
rank: "00000003"
created: 2026-12-21
updated: 2026-12-21
parent: "g681hf"
doing_since: "2026-12-23T01:59"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["minotaur"]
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
- [ ] test-land.sh: with a fake brew that serves the old version twice, release retries and ends 'hug version prints X: released'

## Notes

crab rulings: base on origin/main. brew update and brew upgrade, then hug version; while it does not print the new version: say which it printed, sleep POLL_SLEEP and try again, 6 tries with 30 s between by default (the tries and the sleep from the environment as the other polls, so the test has no real wait). brew upgrade that exits non-zero while the formula lags is a try, not the end; after the last try the same die and fix: line as today. No other step changes. Fail first in scripts/test-land.sh, changelog.d/cd9ydt.md, scripts/pretest > FILE 2>&1; echo exit=$?, no ci/ branch, no waiting for GitHub, no stops, then ask me for review. While I read it go on with 2x8cw1 (rulings on it), own branch and worktree.


## History
- 2026-12-23T01:59 todo -> doing/active (take)
