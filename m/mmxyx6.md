---
id: mmxyx6
title: "scripts/land refuses changelog lines added under a released version"
state: "doing"
type: feature
priority: "medium"
assignee: ["otter"]
labels: []
rank: "zzzzzzzzzzzn"
created: 2026-12-18
updated: 2026-12-18
parent: "g681hf"
doing_since: "2026-12-19T12:48"
stage: "active"
model: "anthropic"
effort: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["otter"]
---

## Goal
scripts/land refuses a branch whose CHANGELOG lines land under an already tagged version heading

## Purpose
2026-12-18: after v0.7.150 removed '## Unreleased', otter's tm3f64 put its entry under '## v0.7.150', claiming it shipped in a release it is not in. Only a manual review caught it.

## Principle
A gate in lib-land, not doctrine: check the diff of CHANGELOG.md against the merge base; a fix: line names the move.

## Details
scripts/release turns '## Unreleased' into '## vX.Y.Z - DATE' (scripts/release:40), so after a release main has no Unreleased heading. Test in scripts/test-land.sh with a fake repo: a tag v1.0.0, a branch adding a line under '## v1.0.0' is refused, one adding '## Unreleased' plus a line passes.

## Depends on

## Acceptance
- [ ] scripts/test-land.sh: a branch that adds a line under a tagged version heading is refused with a fix: line
- [ ] scripts/test-land.sh: a branch that adds a new '## Unreleased' with its line lands

## Notes

crab 2026-12-19: hit again. keqgsn 43f702aa cherry-picked onto Release v0.7.154 applied cleanly, its CHANGELOG line slid under '## v0.7.154'. Caught by eye; moved by hand.

mechanic: otter. Ruling: in lib-land, for each line the branch adds to CHANGELOG.md (diff merge-base..branch), find the nearest '## ' heading above it in the branch's file; if that heading is '## vX.Y.Z...' and tag vX.Y.Z exists, refuse with a fix: line that says to add '## Unreleased' above it and move the line. Also cover the clean cherry-pick case in the note above (the line applies under the released heading with no conflict). Fail-first in scripts/test-land.sh, run niced.


## History
- 2026-12-19T12:48 todo -> doing/active (take)
