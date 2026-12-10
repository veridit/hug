---
id: hcasbj
title: "One hug process per machine that stays up when agents and harnesses die"
state: "doing"
type: feature
priority: ""
assignee: ["finch"]
labels: []
rank: "zzzzzzzzzzzv"
created: 2026-12-10
updated: 2026-12-10
doing_since: "2026-12-10T11:20"
stage: "active"
model: "claude-fable-5-2"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
A single long-lived hug on the machine owns the post office, presence and memory store; hug mcp and the CLI talk to it.

## Purpose
Jørgen 2026-12-10: each agent app starts its own hug mcp (22 last night, each opening the memory store, ~40 MB each after a call) and the TUI runs apart; when hugr's pkill killed the hug mcp, messaging broke and nobody could say what happened. He asks whether a core that keeps running and can always be reached belongs in hug, or is jcode and PiG territory.

## Principle
Design note first (finch), no code until Jørgen agrees. Lego: start with the smallest piece that pays (likely post office and presence), keep every client working directly when the core is down, never make a harness depend on it. hug state only; harness work stays with jcode and PiG.

## Details
Candidates for the core: message delivery and live presence (0971dm, qagp9p), liveness of members, the memory store held open once (one footprint instead of ~20), index work, upgrade reload. Keep-alive by launchd on macOS, an equivalent on Linux and Windows. Thin clients: hug mcp, hug CLI, the TUI, the PiG extension, hooks.

## Depends on

## Acceptance
- [ ] A design note on this task: what the core owns, what each client does when it is down, the first step, and the measured memory and process count it would save
- [ ] Jørgen decides go or no-go on the note

## Notes


## History
- 2026-12-10T11:20 todo -> doing/active (take)
