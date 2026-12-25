---
id: vgpbbf
title: "scripts/release and land fetch every ref and fail when hug/tasks moves meanwhile"
state: "doing"
type: feature
priority: ""
assignee: ["sheep"]
labels: ["land"]
rank: "zzzzzzzzzzql"
created: 2026-12-11
updated: 2026-12-11
doing_since: "2026-12-25T01:37"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "2.00"
held_by: ["sheep"]
---

## Goal
scripts/release and scripts/land fetch only the refs they use (main, the branch, tags), so a hug/tasks push mid-fetch cannot fail them.

## Purpose
2026-12-11 09:59Z: scripts/release v0.7.146 failed at 'git fetch origin': cannot lock ref refs/remotes/origin/hug/tasks (is at f520c98d but expected 8d91a8ab); same error at 00:35Z. Agents push hug/tasks every minute.

## Principle
A release never fails for a ref it does not use.

## Details
For: mechanic. Fetch with explicit refspecs: +refs/heads/main, the land branch, tags.

## Depends on

## Acceptance
- [ ] A test: hug/tasks moves on the remote during the fetch; release and land still pass

## Notes

Cause context: crab's release worktree shares /Users/jhf/Projects/hug/.git with jhf's checkout, where hug itself fetches and pushes hug/tasks, so a full 'git fetch origin' races hug's own ref updates. Workaround used: git update-ref -d refs/remotes/origin/hug/tasks, fetch again.

Also: scripts/land exits 1 with no message when the merged CHANGELOG has no '## Unreleased' line (set -e on an empty grep near 'un='), and leaves the merge staged in the worktree. Seen 2026-12-11 11:08Z landing snn616 after v0.7.147.

Pattern seen 3 times on 2026-12-11 (cdna1t, snn616, b0d3n7): every approved branch made before a release needs main merged and its CHANGELOG line moved under a new ## Unreleased by hand. scripts/land could do this itself: take main's CHANGELOG, add the branch's own new entries under ## Unreleased.


## History
- 2026-12-25T01:37 todo -> doing/active (take)
