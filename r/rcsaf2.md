---
id: rcsaf2
title: "A release commit's CI does not hold the Macs the next land waits for"
state: "doing"
type: chore
priority: ""
assignee: ["rabbit"]
labels: ["land"]
rank: "zzzzzzzzzzzy"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
doing_since: "2026-12-23T01:38"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["rabbit"]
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

crab rulings: base on origin/main, own branch. Move the 'already passed' step of ci.yml into a script (scripts/ci-tested.sh) that the step calls, so that a test can run it with a fake gh and a small git repository. It says one of three words: yes (this SHA has a green ci run, as today), text (the newest ancestor on the first-parent line with a green ci run differs only in CHANGELOG.md and changelog.d/), no (everything else, and also when gh or git fails or the history is too shallow: a doubt runs in full). text: the ubuntu jobs run, the macOS and Windows jobs do not. test-shards and every job that needs the shards must still pass honestly: it checks the ubuntu units only and says so. Look at who reads the run afterwards: hug land and scripts/release want every job green on the SHA they are given; a land commit always changes more than changelog text, so check that no land can get 'text' (a changelog-only branch would: then its macOS tests are skipped rightly or not? run in full on ci/ branches, 'text' is for pushes to main only). checkout needs enough history: fetch-depth for that job only. Fail first, changelog.d/rcsaf2.md, pretest once, no waiting for GitHub, then review.

crab correction: the land of vqwj7s did not get its last Mac because GitHub never assigned one (05:30Z: 'The job was not acquired by Runner of type hosted even after multiple attempts', capacity). The release run had taken one Mac and queued for two more in the same minutes, so it competed, but it was not shown to be the only cause. The goal stands.


## History
- 2026-12-23T01:38 todo -> doing/active (take)
