---
id: kks4w8
title: "hug wakes a PiG agent when the CI run it waits on ends"
state: "dropped"
type: "feature"
priority: "high"
assignee: ["wren"]
labels: []
rank: "0000000a"
created: 2026-12-10
updated: 2026-12-10
parent: "g681hf"
dropped_reason: "covered by h31csj (hug task wait ID --ci RUN), released in v2612.0.11 and checked live at 17:49 (lion woken by ci on xkc80k)."
dropped_at: "2026-12-20T16:22"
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

crab 16:34: h31csj (hug task wait ID --ci RUN, woken by hug team run) covers this for team members. Close this when h31csj is released, unless a pig agent outside hug team run needs it.


crab: dropped, covered by h31csj (hug task wait ID --ci RUN), released v2612.0.11, live 17:49.
## History
- 2026-12-20T16:22 todo -> dropped (drop)
