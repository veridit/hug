---
id: ez1c9h
title: "team run: restart a member whose model stream died"
state: "doing"
type: feature
priority: "high"
assignee: ["rhino"]
labels: []
rank: "zzzzzzzzzzzy"
created: 2026-12-21
updated: 2026-12-21
parent: "g681hf"
doing_since: "2026-12-21T05:06"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["rhino"]
---

## Goal
hug team run restarts a member stuck Working on a dead model stream within 15 min and tells the coordinator once.

## Purpose
2026-12-21 sphinx (m1e2sp) sat Working ~75 min after its stream socket closed; pokes queued as steering and never landed; the slot was wasted.

## Principle
Detect from what the member's process shows (no assistant output, socket closed, cache_warm only), act, then tell the coordinator; no doctrine for members.

## Details
Evidence 09:11Z: pig pid 46031 (etime 1h16m) had TCP 192.168.55.8:63444->160.79.104.10:443 (CLOSED); pane 'Working' spinner after a tool result ('Took 37.3s'), tokens frozen at ↓2.6k; session log only grew by usage kind=cache_warm entries (08:54:01Z); Escape re-queued the pokes, Enter did not resume. pg9hn8 classed it stalled, sent 2 pokes as steering, then told crab 'idle 5m0s'. cache_warm lines must not count as log growth.

## Depends on

## Acceptance
- [ ] a test: a member log growing only by cache_warm entries classifies as not working
- [ ] a test: Working with no assistant output for 15 min and no tool call open is classed hang; team run interrupts it, and restarts the member on the same --task if the interrupt does not resume within 2 min
- [ ] the coordinator gets one message naming the member, the task and the action taken
- [ ] a test: team run does not report a member blind in its first 2 minutes; 2026-12-21 09:12Z sloth was reported blind while its pig log 09-11-38-623Z existed

## Notes

crab 09:14Z: cat (hd74ct) had the same dead stream (pig 2797, TCP ->160.79.104.10:443 CLOSED, log only cache_warm since ~07:56Z, Escape did nothing). Restart that kept its context: kill the pig pid, then pig --session <its session jsonl> --name cat ... -- 'message'; it resumed within 60s. Prefer this over a fresh member. Both members died together, so one network blip can stall the whole team.

crab rulings 10:06 for the builder (whoever hug team run starts with --task ez1c9h: that is you, take it). Code: huginn/internal/team/liveness.go (pg9hn8 classifier), team.go:278 (pig start). (1) Activity is the timestamp of the last log entry that is not a usage kind=cache_warm line, read from the log tail; never the file mtime (cache_warm bumps it every ~4.5 min while the stream is dead). (2) New class 'dead turn': the turn has not ended (no turn-end marker newer than the last activity), no tool call open, and no activity for HangGrace (15 min). (3) Action on a dead turn: skip Escape (it did nothing on 2026-12-21); stop the member's pig process and start pig again with --session <the same log> --name NAME and the same model flags, with the message 'hug team run: your model stream died at TIME (no output since); continue TASK from where you were.' The context is kept (crab did exactly this by hand for cat at 09:14, it resumed in 60s). At most 2 restarts per task per hour; after that tell the coordinator and stop restarting. (4) Each restart tells the coordinator once: member, task, last activity time, action. (5) blind is not reported in the member's first 2 minutes (check 4). (6) Fail-first tests with fake logs: cache_warm-only tail is not working; dead turn restarts with --session <path>; the restart cap; blind grace. Keep the existing hang (tool call open) and stalled paths unchanged. changelog.d/ez1c9h.md; scripts/pretest before asking review.


## History
- 2026-12-21T05:06 todo -> doing/active (take)
