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


kraken: step 1 pushed: failfirst SHA e0636791008acb3454ae88b28cf72a3399c8177b on ci/zgvvbz-failfirst, run 51084178700 (queued). Locally red for the named reason: TestNewTaskByPersonReachesCoordinator 'newtaskdeliver_test.go:40: receipt <nil>, want delivered to crab'; TestNewTaskPendingUntilCoordinatorActs ':83: requests lacks the pending new task ...: no open requests or questions'. (The commit also allows --as and --model on hug task new: cli.go allowedFlags, needed so the agent/human halves reach their assertions.) Design I will build (item kind 'new task', N 1, History line 'new task 1 by NAME' written by Store.New when NewOptions.By is a person; Task.NewTask read in readReceipts; Deliver kind 'new task'; the coordinator's first write in Store.finish writes 'new task 1 acknowledged by crab'; hook ack does not acknowledge it; requests row + next for the coordinator; TUI n and capture deliver too; cache schema 43). Squid's s6cvz0 is not on main yet (also bumps schema to 43): I follow its Task.Review shape; schema number will conflict at merge. Load was 47-50 when I ran the one local test run.
## History
- 2026-12-22T10:34 todo -> doing/active (take)
