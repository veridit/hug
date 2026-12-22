---
id: zgvvbz
title: "A task a person creates reaches the coordinator until it is triaged"
state: "doing"
type: feature
priority: "high"
assignee: ["kraken"]
labels: ["plan","team"]
rank: "000000008"
created: 2026-12-21
updated: 2026-12-21
parent: "g681hf"
doing_since: "2026-12-22T10:34"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["kraken"]
---

## Goal
A task a person creates is delivered to the board coordinator like a request, and stays pending until the coordinator acts on it.

## Purpose
jhf 2026-12-21 13:41 local: crab saw 5w34j6 only after jhf added a request to it; a new task sent the coordinator nothing.

## Principle
Reuse the request delivery and receipt (pending, delivered, acknowledged), no second mechanism. Only tasks made by a person, not by agents. Triaged = the coordinator edits, takes, drops, links or resolves it.

## Depends on

## Acceptance
- [ ] Test: hug task new by HUG_USER=jhf delivers one message to the coordinator; an agent's hug task new does not
- [ ] The new task shows a pending receipt until the coordinator acts on it, then acknowledged (test)
- [ ] Jørgen makes a task and the coordinator reacts without a request after release

## Notes

crab 14:34Z rulings: branch from origin/main. 'Made by a person': the creator is human: hug task new run by a HUG_USER the board knows as a person (hug.toml people, or --model human), or created in the TUI; never an agent with --model. Deliver it as a request of kind 'new task' through the existing Deliver/receipt path, to the board coordinator. Triaged = the coordinator's first write to it (edit, set, take, drop, dep, note, answer): that acknowledges the receipt. It also shows in the coordinator's hug task requests until triaged (s6cvz0, landing, builds reviews the same way: reuse its shape if on main when you start, else follow it). changelog.d/zgvvbz.md.


## History
- 2026-12-22T10:34 todo -> doing/active (take)
