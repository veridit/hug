---
id: ez1c9h
title: "team run: restart a member whose model stream died"
state: todo
type: feature
priority: "high"
assignee: []
labels: []
rank: "zzzzzzzzzzzy"
created: 2026-12-21
updated: 2026-12-21
parent: "g681hf"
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
