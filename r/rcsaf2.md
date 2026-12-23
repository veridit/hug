---
id: rcsaf2
title: "A release commit's CI does not hold the Macs the next land waits for"
state: todo
type: chore
priority: ""
assignee: []
labels: ["land"]
rank: "zzzzzzzzzzzy"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
---

## Goal
CI on a release commit that only moves changelog text runs no macOS or Windows jobs, so the next land gets the Macs.

## Purpose
On 2026-12-23 the land of vqwj7s waited more than 15 minutes for its last Mac job behind the main run of v2612.0.26, whose commit differs from the already tested b72484c28 in CHANGELOG.md and five changelog.d files only. Every release does this to the land after it.

## Principle
Skip a repeated test, never a new one: compare the files with the commit CI passed; anything but CHANGELOG.md and changelog.d/ runs in full.

## Details
ci.yml's secrets job already says tested=true for a main commit that passed on a land branch; a release merge is a new SHA, so it runs in full. Extend that step: take the merge's first parent, or the newest ancestor with a green run, and git diff --name-only to it. Keep one Ubuntu job, because tests may read CHANGELOG.md. scripts/release checks the commit it is given, not the release commit, so its gate does not change; check that.

## Depends on

## Acceptance
- [ ] A test of the step: a merge that changes only CHANGELOG.md and changelog.d/ on a green parent skips the macOS and Windows jobs
- [ ] The same merge with one more file changed, or a parent without a green run, runs every job
- [ ] @crab: the CI run of the next release commit starts no Mac

## Notes
