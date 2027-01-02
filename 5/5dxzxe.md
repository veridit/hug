---
id: 5dxzxe
title: "Own agent harness: persistent workers, messages and wakes on the board"
state: todo
type: spike
priority: ""
assignee: []
labels: ["team"]
rank: "zzzzzzzzzq5h"
created: 2026-11-17
updated: 2026-11-17
---

## Goal
We decide whether hug grows its own swarm layer: persistent workers, messages never lost, and waits that wake agents.

## Purpose
Jørgen 2026-11-17 morning: overnight, jcode reaped all four workers after 30 idle minutes (logs 22:18-22:44: 'Reaped idle spawned swarm worker ... idle > 1800s'), each was waiting on a turn on main or a reply, and nothing landed for 10 hours. The coordinator's todos either nag (open) or go silent (waiting), DMs were lost several times on 2026-11-16, and turns on main were passed by hand in DMs. Workers are easy to spawn and easy to lose, so knowledge workers cannot stay around.

## Principle
The board is the truth: queues, turns, waits and messages live in hug, not in the harness's memory. A wait names its condition (16dxsr: task done, branch merged, CI green, date) and whoever it wakes. A worker that goes quiet is resumed from its ticket, not lost. Spike first: no build until Jørgen approves a design.

## Relevant details
Decide whether hug grows its own swarm layer, likely on a Go agent harness such as a Go port of Pi: workers that persist across idle time and restarts, messages that are never lost, and waits that are real conditions on the board which wake the right agent when they become true.

Evidence: ~/.jcode/logs (2026-11-16 22:18:26 vole, 22:30:24 dragon, 22:34:24 humpback, 22:44:24 guppy reaped). Related: 16dxsr (conditions as dependencies), tb0dra (reflection), bxqtkt (contributions), m8shdj/0hkaa5 (write turns and background sync, the base for a main-push turn). Candidate pieces: hug task wait ID --until CONDITION, a main-push turn like the board turn, hug msg on the hug/tasks branch, a supervisor that resumes a worker from its taken ticket.

## Depends on

## Acceptance
- [ ] a design note compares extending jcode, building on a Go harness, and a thin hug supervisor, with the cost of each; Jørgen picks one
- [ ] the chosen design is split into build tickets with acceptance

## Notes

Jørgen 2026-12-06 19:45Z: wants to coordinate several harnesses (Pi, jcode, Antigravity, ...), maybe 'a mixture of Herdr and Orca' (crab's reading of 'Rex'). crab's split for the design note: RUNTIME layer (start, prompt, wait, read an agent's terminal, keep it alive, state working/blocked/idle) is what Herdr (Apache-2.0, CLI + socket API, detects 20+ agents) and Orca (worktree per agent, orchestration tasks/dispatch, mailbox the agent pulls) do; COORDINATION layer (tasks with checks, memory, messages, who is the coordinator, review, release) is hug's. Proposal: hug does not build a runtime; it gets an adapter to one (Herdr first: terminal-native, fits jcode/Pi/agy CLIs) for start/prompt/wait, and keeps btk63z messages + board as the shared state every harness reads via CLI/MCP. Replaces the jcode-swarm-only path (reaping, ignored model param) for cross-harness lanes.

crab 2026-12-06 20:25Z, ajfy9q spike: PiG's RPC is a working runtime surface for hug, no Herdr needed for PiG workers. Script /Users/jhf/.jcode/scratch/pig-rpc-spike/spike.py (log spike.log there): starts 'pig --mode rpc --listen <0700 tmpdir>/w.sock --no-session' in the worker's folder, connects, set_model anthropic/claude-haiku-4-5 (ok), set_thinking_level low (ok), prompt 'run hug version > hug-version.txt, reply DONE' -> disposition started at 0.62s; polled get_state each 1 s until isStreaming=false and pendingMessageCount=0: idle after 6 polls (6.69s), messages=5; get_last_assistant_text 'DONE'; file holds 'hug v0.7.121'; SIGTERM -> rc 143, socket removed. Facts for the design: one server per working folder (sessions inherit the server's cwd), one session per connection and closing the connection ends the session, so hug must hold the connection open for a persistent worker (or use a session file + switch_session to resume); events stream on the same connection (agent_settled marks a run's end, cheaper than polling); steer/follow_up/abort exist for mid-run messages; socket has no auth beyond mode 0600.

Jørgen 2026-12-06 (thinking, not a ruling): hug may stay tasks, memory and communication; communication fits because requests and answers live on tasks and pass between agents as they are answered. Running a team (start/resume workers, models, worktrees) may belong to another tool: he is looking at Herdr and Orca. Each harness can be driven from outside (help output, untested except PiG): PiG --mode rpc (spike), claude -p stream-json + --resume, agy stream-json + --conversation, codex exec/app-server, jcode run. 1qrt8q (PiG workers) waits on this.

Jørgen 2026-12-06, the target: teams of different agents with different profiles. The lead (he talks to it) over architects, engineers, mechanics, operators, several of each; architect/engineer/mechanic each have private secretary sub-agents for legwork so their context stays lean; members keep a built-up context instead of stopping and starting. He can do this in Claude Code today, not in jcode because it reaps idle workers; he wants it regardless of harness. So the team (definition, tasks, memory, messages) sits outside any harness; each harness only keeps a member alive/resumable (PiG RPC + session file; claude --resume) and takes and returns messages; secretaries stay inside the member's own harness (Claude Code sub-agents; PiG child sessions, D664).

Jørgen 2026-12-06: the team lead is called the foreman. Team roles: foreman, architect, engineer, mechanic, operator. Role-specific memory is to be pondered and measured: memory scope today is 'global' or a project (muninn/internal/store/store.go:33, hug mem rescope); a role would be a second dimension, kept only if replayed per-role messages show a blind-judged recall gain (AGENTS.md, muninn/docs/RECALL4.md).

Jørgen 2026-12-06: first version covers Claude Code, PiG, jcode and agy. jcode lead (unverified): ~/.jcode/config.toml:5 hibernation_idle_secs = 1800 equals the 30-min reaping ('idle > 1800s', 2026-11-16 logs); the binary documents JCODE_HIBERNATION_IDLE_SECS as an override and has an 'Idle and budget reaper'. To test on a temporary jcode server, not live config: does raising it keep a spawned swarm worker alive? agy (help only): --input-format stream-json (one turn per line), --conversation ID resume, --model, --effort.

crab: Jørgen's direction of 2 January 2027 is on 7cgfx8: pig is home, others are guests. It settles much of check 1 here (no own harness).
