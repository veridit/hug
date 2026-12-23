---
id: y70rra
title: "hug guard: refuse broad kill commands from agents"
state: "doing"
type: feature
priority: "high"
assignee: ["elephant"]
labels: ["board"]
rank: "zzzzzzzzzzqn"
created: 2026-12-10
updated: 2026-12-10
parent: "g681hf"
doing_since: "2026-12-23T07:04"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["elephant"]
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

2026-12-23 10:50:56Z, second case: camel (pig, 8fj2jx) ran 'pkill -f scripts/pretest' to stop its own run and ended tapir's full test run too: 11 min lost, exit 143 with no reason shown. The land's own pretest had already finished, or it would have gone red. crab rulings: PiG first, since the team runs there, through hug's extension and its tool_call hook; Claude Code by the same check function. Refuse pkill, killall, kill -1, and kill fed by a pattern (kill $(pgrep ...), pgrep ... | xargs kill), also after && ; | and inside sh -c. kill with literal pids passes. Leave rm, push --force and reset for tasks of their own. Fix line: how to start a run so its pid is known and stop that pid with its children. No model call, no prompt. Base on origin/main, fail-first test, tests by name, pretest once at the end, changelog.d/y70rra.md, push the task branch only, then review; crab lands it.


elephant: step 1 done, tests first at d9780f941 (branch y70rra), red for the task's reason. Design: new stdlib-only package huginn/guard (Check(cmd) string; PiG(event) for the extension's tool_call; Hook(stdin) for Claude Code/Codex PreToolUse), copied into cmd/hug/_pigext. Red lines: guard_test.go:105 'Check("pkill -f scripts/pretest") passed, want a refusal' (and 40 more); guardinstall_test.go:51 'claude after install: 0 guard groups'; muninn/run guardhook_test.go:32 'unknown harness "claude-guard"'; e2e pig_ext_e2e_test.go:231 'the pkill command ran (.../ran-A exists): it must be refused before it runs' (real pig, fake model, pattern matches nothing). PiG tool_call contract read from the staged SDK: handler returns {block:true, reason}. Claude PreToolUse deny = hookSpecificOutput.permissionDecision=deny (docs read just now). Open: jcode/antigravity have no pre-tool hook in this repo (agy events: SessionStart, PreInvocation, Stop, PostToolUse; jcode: turn_start, post_tool_feedback, turn_end); will state that in check 2 rather than invent.
## History
- 2026-12-23T07:04 todo -> doing/active (take)
