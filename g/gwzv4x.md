---
id: gwzv4x
title: "scripts/pretest: the local tests a diff needs before land"
state: todo
type: feature
priority: "high"
assignee: []
labels: []
rank: "zzzzzzzzzzzw"
created: 2026-12-20
updated: 2026-12-20
parent: "g681hf"
---

## Goal
scripts/pretest BASE runs, niced, the packages the diff touches, the packages that import them, and the repo-wide guards.

## Purpose
2026-12-20: two red CI runs from my partial local runs: 0515h3 (tui changed, tmux help goldens not run) and 9zmq16 (tmux tests changed, internal/env and internal/repocheck guards not run). Each cost a CI round and a re-land.

## Principle
The diff decides, not the agent's memory. Repo guards always run. Bounded and niced; above load 100 it says what it skipped. hug land runs it before pushing.

## Details
Reverse deps: go list -f over ./...; guards: internal/repocheck, internal/env, embedded copies; tui changes also run huginn/internal/tui/tmux.

## Depends on

## Acceptance
- [ ] Test: a diff touching only a tmux test file runs internal/env and internal/repocheck
- [ ] Test: a diff touching huginn/internal/tui runs its tmux package too
- [ ] Under load > 100 it prints each skipped package and exits non-zero unless --allow-skip

## Notes
