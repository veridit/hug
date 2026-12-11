---
id: vgpbbf
title: "scripts/release and land fetch every ref and fail when hug/tasks moves meanwhile"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzx"
created: 2026-12-11
updated: 2026-12-11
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
