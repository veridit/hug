---
id: ykxvxk
title: "A message from Claude Code or Codex goes out as Jørgen"
state: "doing"
type: bug
priority: "high"
assignee: ["panda"]
labels: ["msg"]
rank: "zzzzzzzzzzzx"
created: 2026-12-24
updated: 2026-12-24
doing_since: "2026-12-24T20:30"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda"]
---

## Goal
A hug message or note written by an agent in Claude Code or Codex carries that agent's own name, never the person's.

## Purpose
Found by panda on 2026-12-24 under q5fc65: hug msg from a Claude Code or Codex shell finds no session it knows, so it is sent as the user at the terminal (jhf). A receiver then takes an agent's words for Jørgen's.

## Principle
The same naming as je6dqa: hug gives the session a name from its list and says so. When hug cannot tell which session it is, it says an agent wrote it, not the person.

## Details
cliCaller in huginn/internal/msg finds no jcode id and no Antigravity or PiG marker. Both apps have a session id in their hooks; whether their shells carry a marker is not checked. After je6dqa. Then the first line for both apps can also give the command to reach the coordinator.

## Depends on

## Acceptance
- [ ] Note: what a Claude Code shell and a Codex shell carry that names the session, seen on this Mac
- [ ] Test: a send from each app's shell has the session's own name as sender, never the OS user
- [ ] Test: hug task note and ask from each app record that name
- [ ] Test: the first line in both apps gives the name and the command to reach the coordinator

## Notes


panda FACTS (check 1 NOT done): no Claude Code or Codex session runs on this Mac now (ps: only Claude.app chrome-native-host helpers; claude -> ~/.local/share/claude/versions/2.1.323, codex /opt/homebrew/bin/codex), so I could read no shell environment and no process chain. Looked for traces and found none: ~/.codex/shell_snapshots empty; no CODEX_*/CLAUDECODE names in ~/.claude/projects, ~/.codex/sessions or the 40 newest archived_sessions (only CODEX_HOME, CLAUDE_CONFIG_DIR, CLAUDE_PROJECT_DIR, CLAUDE_TEAM_NAME as text people wrote, not observed). KNOWN FROM HUG's CODE: the hook payload (muninn/internal/harness/harness.go:27-37) carries session_id, cwd, hook_event_name, transcript_path (Claude); hooks run as a child of the agent, but a plain 'hug msg' in the agent's bash gets no payload. msg.cliCaller (huginn/internal/msg/msg.go:1099) after jcode/agy/pig finds only agentMarkers (ANTIGRAVITY_*, PI_SESSION_*) and otherwise returns the OS user (msg.go ~1140: Party{Name: user, Harness: hTerminal}); neither app's variables are in that list. PROBE for crab: /tmp/panda-ykxvxk/probe.sh, run once from a bash tool inside a running Claude Code and a running Codex (prints variable names with values cut to 12 chars, and the pid/ppid/comm chain). I start no session and copy no login.
panda FACTS, each with its source; UNPROVEN = not seen on a live session (none runs; crab will have the probe run).
CLAUDE CODE 2.1.323 (installed ~/.local/share/claude/versions/2.1.323, symlinked as ~/.local/bin/claude; 'strings' of its bundled JS):
 F1 the Bash tool's shell and hook commands are spawned with env {CLAUDECODE:'1', CLAUDE_CODE_SESSION_ID:<session id>, CLAUDE_CODE_CHILD_SESSION:'1', CLAUDE_CODE_SESSION_ATTENDED, CLAUDE_PID:String(process.pid)} (function jFn, spread into three spawn sites; AI_AGENT too for source 'agent'). So the shell carries the session id AND the pid of claude itself.
 F2 for hooks jFn gets sessionId = the hook payload's session_id (function zRe), so a SessionStart hook sees CLAUDE_PID and session_id together: it can record {session id, claude pid} with no process-name guess.
 F3 hook payload fields: session_id, cwd, hook_event_name, transcript_path (muninn/internal/harness/harness.go:27-37, whose comment says verified against the hooks reference).
 UNPROVEN: that the shell's CLAUDE_CODE_SESSION_ID equals the payload session_id (two code paths: Upt() vs payload); that the claude process's executable name is 'claude' (the file is versions/2.1.323, so ps/p_comm may say '2.1.323' or 'claude'; CLAUDE_PID avoids the question).
CODEX 0.147.0 (installed /opt/homebrew/Caskroom/codex/0.147.0/bin/codex, Mach-O) and public source openai/codex main codex-rs/core/src/exec_env.rs (fetched):
 F4 create_env injects CODEX_THREAD_ID into every shell command 'even when include_only is set'; the string CODEX_THREAD_ID is in the installed binary. inject_session_env also adds CODEX_SESSION_ID and CODEX_VERSION in main; strings of 0.147.0 show CODEX_THREAD_ID, CODEX_SANDBOX, CODEX_SANDBOX_NETWORK_DISABLED but NOT CODEX_SESSION_ID: that one is newer than the installed codex.
 F5 no pid variable exists in Codex's shell env (source above).
 F6 hook payload: session_id/cwd/hook_event_name (same harness.go comment, 'codex-rs/hooks/src/engine/output_parser.rs').
 UNPROVEN: that Codex's payload session_id equals CODEX_THREAD_ID; the executable name of the codex process (brew cask: 'codex' Mach-O; an npm install runs a vendored binary under node); that a hook's parent pid is codex.
HUG TODAY: msg.go cliCaller recognises ANTIGRAVITY_* and PI_SESSION_* only (agentMarkers); nothing for either app, so the OS user is the sender. hug msg has no --as flag (grep msg.go); HUG_USER names only a pig run. So a refusal fix cannot say 'use --as'.
## History
- 2026-12-24T20:30 todo -> doing/active (take)
