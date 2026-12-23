---
id: az7zxy
title: "A member with a reused name gets the old holder's messages"
state: "doing"
type: bug
priority: "high"
assignee: ["ibis"]
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
doing_since: "2026-12-23T05:13"
stage: "active"
model: "claude-sonnet-5-5"
effort: "medium"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["ibis"]
---

## Goal
A new member starts with an empty inbox, also when its name was used before.

## Purpose
9rz2we gives names out again. ibis found (2026-12-23) that a message to NAME whose session has ended goes to the next session of that name in the repository: right when the same agent comes back, wrong when hug gave the name to somebody new, who then reads and obeys orders about another task.

## Principle
The takeover stays for the same agent: a handover, a resumed session, a coordinator that restarts, a member started with --name. Only a name hug picked itself starts clean. The old messages are kept and still shown to the sender as unread; nothing is marked read or deleted.

## Details
huginn/internal/msg/msg.go mine(), both the hTeam branch and the takeover branch; huginn/internal/team/live.go where Pick gives the name. Suggestion: the start that picked the name records when; mine() leaves out messages to an earlier session sent before that. Check how a handover (tm86js) starts the next session: it must keep the time of the first start, so that messages sent during the handover arrive. A sender whose message nobody will get now should see it: look at what hug msg shows for a message to an ended session, and say in the note what you find.

## Depends on

## Acceptance
- [ ] Test: a member with a picked, reused name sees no message sent to the earlier holder, by inbox, by push and by team reply
- [ ] Test: after a handover the same member still gets a message sent while it was between sessions
- [ ] Test: a session started with --name, and a restarted coordinator, take over unread messages as today

## Notes


## History
- 2026-12-23T05:13 todo -> doing/active (take)
