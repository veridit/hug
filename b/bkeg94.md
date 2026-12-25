---
id: bkeg94
title: "The prompt hook takes half a second on a filled store"
state: "doing"
type: bug
priority: ""
assignee: ["panda"]
labels: ["memory"]
rank: "zzzzzzzzzzzy"
created: 2026-12-25
updated: 2026-12-25
doing_since: "2026-12-25T06:14"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["panda"]
---

## Goal
The recall hook answers in at most half of today's time on a store of 30,000 memories, with the same recall.

## Purpose
Every prompt of every agent waits for it. Panda measured .49 s wall on 30,001 synthetic memories (5dvty2, 2026-12-25): git is 40 ms of it, about 450 ms is inside hug.

## Principle
Profile before any change. The recalled memories and their order stay the same; no daemon, no cache that can be stale. Never Jørgen's store: synthetic data only.

## Details
Numbers and fixture in the notes of 5dvty2. Not known yet: how much is reading the store, embedding the prompt, searching; and whether it differs between memories.json and one file per memory. Wall was .491 with user+sys .436. Start cost of hug itself is 5479y5.

## Depends on

## Acceptance
- [ ] A note splits the hook's time by step on 30,000 synthetic memories, for memories.json and for one file per memory
- [ ] 40 interleaved runs before and after: median at most half
- [ ] The same prompts recall the same memories in the same order before and after

## Notes


## History
- 2026-12-25T06:14 todo -> doing/active (take)
