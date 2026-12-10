---
id: a9tgz1
title: "hug mcp exits when the app that started it is gone"
state: "doing"
type: bug
priority: "high"
assignee: ["wren"]
labels: []
rank: "zzzzzzzzzzz1"
created: 2026-12-10
updated: 2026-12-10
doing_since: "2026-12-10T10:15"
stage: "active"
model: "claude-opus-5-5"
effort: "high"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
A hug mcp process ends when its parent app or server exits, so stale ones never pile up and hold memory.

## Purpose
crab 2026-12-09 23:27Z for Jørgen's CPU check: 22 hug mcp processes held 1.5 GB of 64 GB; several belong to removed or old jcode servers (e.g. 1402 under jcode 54786, started 18 Nov) and closed apps.

## Principle
Exit on stdin EOF or parent gone, never on a timer that could cut a live client; no new daemon.

## Details
Survey: ps -Ao rss,etime,command | grep 'hug mcp' (22, 1.5 GB at 23:26Z). Check why stdin EOF does not end them today (reparented to launchd? parent keeps the pipe?).

## Depends on

## Acceptance
- [ ] Cause note with the survey: per stale hug mcp, its parent and why it lives
- [ ] Test: hug mcp exits when its parent exits or closes stdin (fail-first on CI)
- [ ] A day later: no hug mcp whose parent is gone (ps survey in a note)

## Notes


## History
- 2026-12-10T10:15 todo -> doing/active (take)
