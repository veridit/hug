---
id: bzfx0p
title: "Graph save holds the write turn 4.4 s: bound it by stepBudget"
state: "doing"
type: feature
priority: "high"
assignee: ["jcode-bzfx0p"]
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-07
updated: 2026-12-07
doing_since: "2026-12-07T07:40"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
communityStep and saveGraph never hold hug's write turn longer than other index steps: they split by stepBudget or compute outside the turn.

## Purpose
rsb08b stress run 47752579797 (macos): one round held the turn 4.4 s in communityStep/saveGraph, CPU-bound, with no stepBudget; t0qap9's goal (Jørgen) is that each lock hold is seconds and memory writes never wait on index work.

## Principle
Compute outside the turn, write inside it in bounded steps, as t0qap9 did for the other index steps.

## Details
Found by vole on rsb08b (report 05:39Z). stepBudget covers the other steps but not communityStep/saveGraph.

## Depends on

## Acceptance
- [ ] a test on a store large enough to need several community steps shows no single turn hold in communityStep/saveGraph over stepBudget plus one write
- [ ] the graph result is identical to before on a store copy (compare saved communities)

## Notes


## History
- 2026-12-07T07:40 todo -> doing/active (take)
