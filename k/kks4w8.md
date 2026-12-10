---
id: kks4w8
title: "hug wakes a PiG agent when the CI run it waits on ends"
state: todo
type: "feature"
priority: "high"
assignee: ["wren"]
labels: []
rank: "zzzzzzzzzzzx"
created: 2026-12-10
updated: 2026-12-10
parent: "g681hf"
---

## Goal
A PiG agent whose task waits on 'ci RUN ended' is woken by hug with the run's outcome, without polling.

## Purpose
First step of g681hf (finch's design note): today a wait is noticed only when someone reads (task.Due); nothing watches, so agents poll CI or sit idle.

## Principle
Per finch's note: a new wait kind 'ci RUN ended'; the session's own hug mcp watches only while its agent has such a wait; the wake carries the evidence and goes the way messages go (PiG extension inbox, which starts a turn when idle: extension.go:116-124); one machine-local log line per wake. No model calls, no agent polling.

## Details
Design: g681hf notes (finch, 2026-12-10). Strategy settings in hug.toml [poke] come in the next step; this one is strategy E's wake only. Test with a fake gh.

## Depends on

## Acceptance
- [ ] hug task wait ID 'ci RUN ended' records a checkable wait; a test with a fake gh shows the watcher sees the run end and wakes the agent once, with the conclusion
- [ ] Live: a PiG team member waiting on a real CI run is woken when it ends, shown in a note with the log line
- [ ] No watcher runs while the agent has no checkable wait (shown by a test)

## Notes
