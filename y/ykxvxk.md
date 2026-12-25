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
## History
- 2026-12-24T20:30 todo -> doing/active (take)
