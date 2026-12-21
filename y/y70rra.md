---
id: y70rra
title: "hug guard: refuse broad kill commands from agents"
state: todo
type: feature
priority: ""
assignee: []
labels: ["board"]
rank: "zzzzzzzzzzqn"
created: 2026-12-10
updated: 2026-12-10
---

## Goal
An agent's command that can kill processes it did not start is refused before it runs.

## Purpose
2026-12-09 23:54:30Z hugr ran pkill -f 'hug mcp' -u jhf to stop its own scratch server and killed about 20 of 22 hug mcp; Jørgen's sessions everywhere died and messaging broke (0971dm). PiG has no command check; Jørgen 2026-12-10: no approval needed, but be cleverer.

## Principle
A cheap local check, no model call, no approval prompt. Refuse only what can reach processes the agent did not start (pkill, killall, kill -1, pattern kills); kill by PID of the agent's own children passes. Every refusal ends with a fix: line naming the safe form. One check shared by every harness hug hooks into.

## Details
PiG: hug's PiG extension (cmd/hug/_pigext/pig/hug/extension.go) can hook the tool_call event; the pig 1.7.0 binary has tool_call and a block/reason pair (strings), not yet verified to block. Claude Code: PreToolUse hook. Antigravity and jcode: check what their hooks allow. Candidates beyond kill: rm -rf outside the agent's worktree or scratch, git push --force to main, git reset --hard or stash in the user's root checkout.

## Depends on

## Acceptance
- [ ] In a PiG session, pkill -f 'hug mcp' is refused before it runs and names the safe form; kill of a PID the session started runs
- [ ] The same check runs for Claude Code and every other harness whose hooks can block, shown by a test per harness
- [ ] The check adds under 5 ms per command, measured

## Notes

wren 2026-12-10 (0971dm): hugr's command was 'pkill -f ... -n 0'; the trailing 0 became one more pattern and also killed pig's Go extension cell (its path holds a 0). The guard must catch a pattern that broad (a bare digit or short string under -f), not only 'hug mcp'.
