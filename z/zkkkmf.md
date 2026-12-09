---
id: zkkkmf
title: "A question reaches the agent asked, and its answer the agent who asked"
state: "doing"
type: bug
priority: "high"
assignee: ["bug"]
labels: []
rank: "zzzzzzzzzzzw"
created: 2026-12-09
updated: 2026-12-09
doing_since: "2026-12-09T14:09"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
An agent asked a question on any task is told at once, and the asker hears the answer, whether or not either one holds the task.

## Purpose
Jørgen 2026-12-09 13:07Z: in seid-lang orangutan missed Antigravity's question on j9kwpt for 9 minutes, and the answer never reached Antigravity live.

## Principle
Deliver to the people in the question (its asker and its addressee), not to the task's holder. hug task requests or next names every open question to me.

## Details
Evidence, seid-lang j9kwpt (todo, assignee []): 13:53 local 'hug task ask j9kwpt' wrote design_for: orangutan, design_asked_by: antigravity, stage design. orangutan (screenshot): 'it came as a board question on ticket j9kwpt, and hug task requests didn't list it as an open request'. runRequests (huginn/internal/cli/requests.go:17) lists only t.Requests, never questions. Answered 14:01; Antigravity (screenshot): 'it didn't push live only because j9kwpt is still todo with assignee: []; hug pushes live once a ticket is doing under antigravity'. Delivery kinds in cli/deliver.go:47-120 and agydeliver.go:167-176 are request, answer, review: no question kind for the addressee, and the answer goes by assignee. 3jtfw9 (done) promised 'the asking agent is told'. Antigravity delivery itself depends on j2ks7d.

## Depends on

## Acceptance
- [ ] An agent asked a question on a todo task nobody holds gets it in its session at once and in hug task requests (or next --mine) until it answers (test)
- [ ] The answer reaches the asking agent's session though it does not hold the task (test, jcode and PiG; Antigravity after j2ks7d)
- [ ] Live: orangutan and a PiG agent in seid-lang exchange one ask/answer on a todo task, each told within a turn (note)

## Notes


crab 13:10Z, more evidence (jhf screenshot, orangutan's jcode): the receipt path back to the answerer works: orangutan got 'hug: antigravity acted on orangutan's answer on j9kwpt ...' after Antigravity took j9kwpt. But orangutan also said 'my answer on j9kwpt went to it live', while Antigravity said it was not pushed (todo, assignee []). So the answerer is told the answer was delivered when it was not: the receipt must say 'filed, not yet delivered' until the asker's session has it.
## History
- 2026-12-09T14:09 todo -> doing/active (take)
