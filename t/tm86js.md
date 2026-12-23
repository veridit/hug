---
id: tm86js
title: "A member that stops with a handover is restarted fresh on the same task"
state: todo
type: feature
priority: "high"
assignee: []
labels: ["team"]
rank: "zzzzzzzzzzx3"
created: 2026-12-20
updated: 2026-12-20
parent: "g681hf"
---

## Goal
When a member writes its handover and stops with its task still doing, hug team run starts a fresh fork of the role base on that task

## Purpose
common.md tells members to hand over at about 100k tokens and stop; nothing starts the next session, so lynx (twice) and duck (16:39) stalled until crab stepped in

## Principle
Restart only on a handover note written in this session; at most 2 restarts per task without a new ticked check or commit, then tell the coordinator once (jhf: restarting in a loop is wrong too)

## Details
snn616 restarts on hug task done; h31csj tells the coordinator after 5 min idle. This adds the handover case to snn616's restart path (huginn/internal/team/run.go marker DATA/team/restart/NAME.json).

## Depends on

## Acceptance
- [ ] fake pig: a handover note then idle restarts the member on the same task with the handover as start message
- [ ] fake pig: a third handover with no new tick or commit tells the coordinator and does not restart
- [ ] @crab: a live member crosses a handover without crab's help

## Notes

crab 2026-12-23: twice in one hour. fish (sjcxpj, 00:44Z) and dove (qs6xxh, 01:49Z) each wrote a handover after the fail-first step at about 100k tokens and stopped, as common.md:12 says; the session sat idle until crab happened to look and sent 'go on'. dove was found by chance through a timer. This is the most frequent stall left: do it next, after mgph0a or qs6xxh frees a slot.
