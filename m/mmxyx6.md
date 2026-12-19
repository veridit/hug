---
id: mmxyx6
title: "scripts/land refuses changelog lines added under a released version"
state: todo
type: feature
priority: "medium"
assignee: []
labels: []
rank: "zzzzzzzzzzzn"
created: 2026-12-18
updated: 2026-12-18
parent: "g681hf"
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
