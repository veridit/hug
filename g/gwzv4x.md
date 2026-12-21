---
id: gwzv4x
title: "scripts/pretest: the local tests a diff needs before land"
state: todo
type: feature
priority: "high"
assignee: []
labels: []
rank: "zzzzzzzzzzzv"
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

crab 01:20 evidence: w5bgjj passed tui locally on its own base; y5hkqc landed first (epic line above the title) and w5bgjj's land CI 50705201368 failed on hahr3c_tmux_test.go:242 'differs from ../testdata/hahr3c/prompt-waits.txt'. The pretest must run on the replayed merge (what land pushes), and include tmux for tui changes.
