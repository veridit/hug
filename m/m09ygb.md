---
id: m09ygb
title: "hug team staffs the next queued task when a member slot frees"
state: todo
type: feature
priority: ""
assignee: []
labels: ["team"]
rank: "zzzzzzzzzxq8"
created: 2026-12-20
updated: 2026-12-20
parent: "g681hf"
---

## Goal
The foreman queues tasks with a role; hug team starts the next one itself when a slot frees and load allows, and tells the foreman

## Purpose
jhf 2026-12-20: crab runs bash loops to wait for a free slot and for load under 30 before starting the next member; that belongs in hug, so the foreman stays free and nothing waits on a person

## Principle
The queue is the board (a tag or plan rank plus a rulings note), not a new store; limits are settings (members 2, load 30); hug only starts what the foreman queued, never picks work itself

## Details
Today: crab's watcher polls hug team ls for fewer than 2 live, gates on sysctl vm.loadavg, then runs tmux new-session 'hug team run ROLE --task ID --model M'. hug team run already tells the coordinator when a run ends (g3j22b) and names members (2z2kdh). Related: 3m16v3 (team plan screen), snn616 (restart from base).

## Depends on

## Acceptance
- [ ] test with a fake clock and fake load: a run ends, one task is queued, load 20: hug starts it and messages the coordinator 'started NAME on ID'
- [ ] test: load 50 holds the start and says why once; a second slot opens only up to the members setting
- [ ] @crab: one evening with no hand-started member; starts noted

## Notes
