---
id: zxrb07
title: "hug team: start, restart and attach to members (to discuss)"
state: "doing"
type: feature
priority: "high"
assignee: ["finch"]
labels: []
rank: "zzzzzzzzzzzt"
created: 2026-12-10
updated: 2026-12-10
parent: "gegp1a"
doing_since: "2026-12-10T11:27"
stage: "active"
model: "claude-fable-5-2"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
Jørgen and the foreman can start, restart and attach to team members at will, in jcode, PiG or Antigravity.

## Purpose
Jørgen 2026-12-09 23:13Z, dogfooding the PiG team (epic gegp1a).

## Principle
Built on hug's names, msg, tasks and hug.toml on hug/tasks; same for jcode, PiG and Antigravity.

## Details
To discuss with Jørgen before design: spawn, restart after crash or upgrade, attach a terminal to a running member.

## Depends on

## Acceptance
- [ ] A design note agreed with Jørgen
- [ ] Jørgen starts and attaches to a member from hug

## Notes

crab 23:23Z, Jørgen: members need not all run; shut down to spare cache/cost but keep context. Found: pig has --fork <session> (fork a session into the current dir), --session <id> and --continue; jcode's swarm spawn has no fork option (crab's tool), jcode /btw makes a child session with history for an interactive user. Idea for round two: a primed base session per role (read AGENTS.md, BRIEF, the role's code areas), never worked in; each task forks it (pig --fork BASE), and the fork is stopped after its report. A fork started within the provider's cache window reuses the cached prefix.

crab 23:25Z, Jørgen: a fork gets its own distinct, easy-to-pronounce name (STT-friendly), never wren2.

crab 11:22: Jørgen 10:21Z wants one window: start hug in agent mode, get the foreman, jump to each member's console from there instead of many terminal tabs, open some in their own window when wanted, and save the whole setup so a crash or reboot restores the foreman, every member and their state. 'Needs a design session; technically possible.' crab's first-step proposal for that session: the roster (01z2j0) records each member's harness, session id and folder; 'hug team up' opens one tmux session (tmux 3.6b installed) with a window per member, resuming each session (pig --session ID, jcode resume, agy); running it again after a crash restores everyone, since state lives in the harness session files plus hug tasks and messages; switching is tmux keys or the TUI team view (evkbvm) with Enter to jump; a member can be broken out to its own terminal window. Later, only if tmux limits us: hug's TUI hosts the panes itself. Design note by finch after g681hf.

crab 11:23: Jørgen 10:22Z: Claude Code does this well today (several agents, switch between them in one TUI), but locks you into its model, its harness and its session handling. hug's version is the same experience across jcode, PiG and Antigravity, any model, sessions owned by each harness and restored by hug. finch: study Claude Code's agent switching as the reference for the UX.


## History
- 2026-12-10T11:27 todo -> doing/active (take)
