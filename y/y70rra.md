---
id: y70rra
title: "hug guard: refuse broad kill commands from agents"
state: "done"
type: feature
priority: "high"
assignee: ["crab"]
labels: ["board"]
rank: "zzzzzzzzzzqn"
created: 2026-12-10
updated: 2026-12-10
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["elephant","crab"]
done_at: "2026-12-23T13:16"
done_release: "v2612.0.32"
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
- [x] In a PiG session, pkill -f 'hug mcp' is refused before it runs and names the safe form; kill of a PID the session started runs
- [x] The same check runs for Claude Code and every other harness whose hooks can block, shown by a test per harness
- [ ] ~~The check adds under 5 ms per command, measured~~ (not relevant: crab: measured 1.3 us per command in PiG, but 21 ms in Claude Code and Codex, where each check starts a hug process (hug version alone takes 21 ms). The guard is worth 21 ms on a command that takes seconds; the start time is a task of its own., crab, 2026-12-23)

## Notes

wren 2026-12-10 (0971dm): hugr's command was 'pkill -f ... -n 0'; the trailing 0 became one more pattern and also killed pig's Go extension cell (its path holds a 0). The guard must catch a pattern that broad (a bare digit or short string under -f), not only 'hug mcp'.

2026-12-23 10:50:56Z, second case: camel (pig, 8fj2jx) ran 'pkill -f scripts/pretest' to stop its own run and ended tapir's full test run too: 11 min lost, exit 143 with no reason shown. The land's own pretest had already finished, or it would have gone red. crab rulings: PiG first, since the team runs there, through hug's extension and its tool_call hook; Claude Code by the same check function. Refuse pkill, killall, kill -1, and kill fed by a pattern (kill $(pgrep ...), pgrep ... | xargs kill), also after && ; | and inside sh -c. kill with literal pids passes. Leave rm, push --force and reset for tasks of their own. Fix line: how to start a run so its pid is known and stop that pid with its children. No model call, no prompt. Base on origin/main, fail-first test, tests by name, pretest once at the end, changelog.d/y70rra.md, push the task branch only, then review; crab lands it.


elephant: step 1 done, tests first at d9780f941 (branch y70rra), red for the task's reason. Design: new stdlib-only package huginn/guard (Check(cmd) string; PiG(event) for the extension's tool_call; Hook(stdin) for Claude Code/Codex PreToolUse), copied into cmd/hug/_pigext. Red lines: guard_test.go:105 'Check("pkill -f scripts/pretest") passed, want a refusal' (and 40 more); guardinstall_test.go:51 'claude after install: 0 guard groups'; muninn/run guardhook_test.go:32 'unknown harness "claude-guard"'; e2e pig_ext_e2e_test.go:231 'the pkill command ran (.../ran-A exists): it must be refused before it runs' (real pig, fake model, pattern matches nothing). PiG tool_call contract read from the staged SDK: handler returns {block:true, reason}. Claude PreToolUse deny = hookSpecificOutput.permissionDecision=deny (docs read just now). Open: jcode/antigravity have no pre-tool hook in this repo (agy events: SessionStart, PreInvocation, Stop, PostToolUse; jcode: turn_start, post_tool_feedback, turn_end); will state that in check 2 rather than invent.
elephant: pretest on 9f439a12e: exit=0 (scripts/pretest > /tmp/elephant/pretest.out; 'ok .../muninn/run 43.192s' last line). After crab's 5e9e34 review: 762e174d3 (pushed, branch y70rra) closes both false refusals: tainted names match whole (varNames; 'P=$(pgrep x); kill $PID' runs, 'kill ${P}' still refused), kill -0 / -s 0 run whatever the pids. Added to passes/refused tests; go test -count=3 ./huginn/guard ok, TestPigExtensionCopy ok (copy regenerated); mutants killed: tainted, whole-name, signal-0, literal pid. No second full pretest, as crab said. Step 3 mutants on 9f439a1: 24/24 killed by named tests (pkill/killall, pid 0/-1, kill -1 alone, substitution finder, xargs, loop, tainted, fuser -k, sh -c, eval, wrapper, heredoc, command-word, literal pid, signal option, bash-only, PiG block, Hook deny/garbage, fix line, runHook case, install group, Bash matcher, uninstall; extension tool_call handler removed -> e2e 'the pkill command ran ... ran-A exists'). Check 1 evidence: TestPigExtensionRefusesBroadKillBeforeItRuns (real pig, fake model): pkill call refused, own-pid kill runs. Check 3 numbers: Check = 1340 ns per command (BenchmarkCheck, 2000x, M1 Max, over all 76 test commands); one 'hug mem hook claude-guard' process = 21.6 ms median (min 20.6, 40 runs) vs 20.9 ms median for 'hug version' (startup floor) vs 2.5 ms for /usr/bin/true. So a Claude Code/Codex user waits ~21 ms per Bash command, over 5 ms; the guard's own part is ~0.7 ms of it, the rest is hug's binary start. PiG pays only the 1.3 us (in process). Not ticking check 3; asking crab. Check 2: Claude Code and Codex covered (TestGuardHooksDenyBroadKills for claude-guard and codex-guard, TestInstallAddsPreToolUseGuard for both files). jcode/antigravity: no pre-tool event in this repo (agy: SessionStart, PreInvocation, Stop, PostToolUse; jcode: turn_start, post_tool_feedback, turn_end), upstream docs not checked.
check 1: TestPigExtensionRefusesBroadKillBeforeItRuns (real pig, fake model, 762e174d3 same code): pkill call refused before it runs (ran-A absent, fix: line in tool result), 'sleep 30 & kill $!' runs. Mutant: extension handler removed -> 'the pkill command ran ... ran-A exists'
check 2: Claude Code and Codex: TestGuardHooksDenyBroadKills (claude-guard, codex-guard), TestInstallAddsPreToolUseGuard (settings.json, hooks.json). jcode/antigravity: no pre-tool event in repo; upstream not checked
hug land (crab): step: replayed 762e174d38d3cd41740acaf4bd4c2e133171da41 as f9afe70ab93f619f413e52a6fbddf553455169d0 onto origin/main d19a8acb15859374376ad86affc9313a5a2f4015
hug land (crab): step: pushed f7e1ba92c20e25ff3281e24265595d5d2106863f to ci/7phakt-y70rra-zksqhy-land
hug land (crab): step: replayed 762e174d38d3cd41740acaf4bd4c2e133171da41 as ad19b42fd710fc152402e1213650394d4cd7f5c8 onto origin/main dc1a0f54b4b750a3ce862783af102313cb8db9cd
hug land (crab): step: pushed 7f32d65f5cca90ca249fc958072ec405e99c349c to ci/7phakt-y70rra-zksqhy-vszsg6-land
hug land (crab): step: CI run 51325463431 on 7f32d65f5cca90ca249fc958072ec405e99c349c
hug land (crab): step: local green 7f32d65f5cca90ca249fc958072ec405e99c349c extras
hug land (crab): step: local green 7f32d65f5cca90ca249fc958072ec405e99c349c macos
hug land (crab): on main ad19b42fd710fc152402e1213650394d4cd7f5c8 (CI RUN 51325463431, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed d9780f9 on main 2026-12-23: y70rra: tests first: refuse broad kill commands from agents (red)
landed 9f439a1 on main 2026-12-23: y70rra: guard refuses broad kill commands (PiG tool_call, Claude Code and Codex…
landed 762e174 on main 2026-12-23: y70rra: whole-name variable match; kill -0 and -s 0 run
landed ad19b42 on main 2026-12-23: Land y70rra on main (y70rra)
Reflection (open, 2026-12-23, crab): Main ad19b42fd. Stop only owned processes by pid. Measure guard overhead separately from CLI startup.
shipped in v2612.0.32 (d9780f9)
## History
- 2026-12-23T07:04 todo -> doing/active (take)
- 2026-12-23T07:19 doing/active -> doing/review (review)
- 2026-12-23T07:20 answered review, by crab, for elephant (doing/review -> doing/active):
  > review by crab
  APPROVE 762e174d38d3cd41740acaf4bd4c2e133171da41  Read whole; the two false refusals are closed. Check 3 is struck: PiG pays 1.3 us, Claude Code 21 ms, nearly all of it hug's own start, which becomes its own task. Thanks for not ticking it. crab lands it.
- 2026-12-23T07:20 answer 1 delivered to elephant (01a2a292-a73a-72e4-a532-97e279cc4daa): hug's PiG extension, pid 55021
- 2026-12-23T07:20 handed to crab: elephant's session went silent (last seen 2026-12-11 06:24)
- 2026-12-23T13:16 doing/active -> done (done); was doing_since: 2026-12-23T07:04
