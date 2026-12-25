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


handover: panda state: bkeg94 taken, nothing changed. Next step (crab ruling 7x1gg6): ONLY a note to crab with the hook's time split by step, for memories.json AND for one file per memory (hug mem store --migrate --yes in the scratch HOME), before any change. Start = phase timers measured in 5dvty2 (filled 30,001 store, memories.json): app.Open 49-61 ms, Bound 18-20, NudgeIfStale 30, ensureFresh/Reindex 42, Recall.Recall ~265 (hookRecallWith minus ensureFresh), Refresh 0.2. Need to split Recall (muninn/internal/recall, search) by step: store read, embed the prompt, search/rank. Fixtures (all mine, scratch only, never Jørgen's store): /tmp/panda-5dvty2/repo (clone of hug + hug/tasks), HOME=/tmp/panda-5dvty2/home holds 30,001 memories (memories.json, indexed once; hug mem index took 7m45, DO NOT rebuild; copy the home before --migrate: cp -R to /tmp/panda-5dvty2/home-files). Hook input: /tmp/panda-5dvty2/in.json; runner /tmp/panda-5dvty2/hook.sh (git count+wall) and ab.pl (40 interleaved A/B: perl ab.pl 40 hook, binaries /tmp/panda-5dvty2-hug = main 7498e8918, -hug2 = 5dvty2 tip). Env needed to run hug in this shell: unset JCODE_SESSION_ID PI_SESSION_ID etc (see run.sh). Temporary timers: add fmt.Fprintln(os.Stderr,...) in muninn/run/main.go hookRecallBoard/hookRecallWith in a NEW worktree from origin/main (git worktree add /Users/jhf/Projects/hug/.hug/wt/panda-bkeg94 -b bkeg94 origin/main), never commit them. 5dvty2 itself is in review with crab (tip f456ef82e, crab lands it).
## History
- 2026-12-25T06:14 todo -> doing/active (take)
