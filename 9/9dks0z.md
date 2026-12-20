---
id: 9dks0z
title: "hug team run's message to the coordinator names the wrong sender"
state: "doing"
type: "bug"
priority: ""
assignee: ["kite2"]
labels: []
rank: "zzzzzzzzzzzy"
created: 2026-12-19
updated: 2026-12-19
parent: "g681hf"
doing_since: "2026-12-20T00:04"
stage: "active"
model: "claude-sonnet-5-5"
effort: "medium"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["kite2"]
---

## Goal
A message hug team run sends for a member (start failed, session ended) shows that member as its sender

## Purpose
g3j22b live check 2026-12-20: wren2's 'session ended' message arrived as 'hug msg from jhf (terminal)', so the coordinator cannot tell which member's run it is from the sender line

## Principle
The sender is who the message is about and from; set it the way hug msg reads it, not by guess

## Details
huginn/internal/team/run.go notifyCoordinator sets HUG_USER=NAME on top of os.Environ(); hug msg send still named jhf (terminal): find what it reads (harness, terminal detection).

## Depends on

## Acceptance
- [ ] Test (fail-first): notifyCoordinator's hug msg send is recorded with the member as sender
- [ ] Live: the next member run end shows 'hug msg from NAME'

## Notes

mechanic: kite2. crab rulings: (1) Find what hug msg send reads for the sender (file:line note): notifyCoordinator (team/run.go) sets HUG_USER=NAME on os.Environ(), yet the live message on 2026-12-20 04:49Z said 'from jhf (terminal)'. (2) Fail-first test on the real notifyCoordinator path (HUG_TEAM_NOTIFY points at a built hug, or a recorder that checks the env it got). (3) Fix the cause; if hug msg prefers a harness/terminal identity over HUG_USER, decide by the rule hug msg documents and say which in the note. (4) CHANGELOG under ## Unreleased; GOMAXPROCS=2 nice -n 19. Tick checks and stop; after crab's APPROVE run hug task done yourself.


## History
- 2026-12-20T00:04 todo -> doing/active (take)
