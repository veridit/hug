---
id: 8bmevh
title: "A restarted Antigravity conversation gets no pushes: hug can't learn its server"
state: todo
type: bug
priority: "high"
assignee: []
labels: []
rank: "zzzzzzzzzzzx"
created: 2026-12-09
updated: 2026-12-09
---

## Goal
A message to an Antigravity conversation reaches it live after agy restarts or resumes, without the agent running any shell command.

## Purpose
Jørgen 2026-12-09 22:29Z relay from agy in seid-lang (f78bf129, agy restarted 23:13 local): push needs the conversation's server address and token; only its shell has them, and no shell path can give them to hug.

## Principle
hug learns the server from what it can verify itself (hug mcp is agy's own child); no secrets through tool arguments, no polling; if it cannot learn it, the message waits for the next turn and the sender is told so.

## Details
push (huginn/internal/msg/agents.go:597-600) needs agylive's LSAddress+CSRF; j2ks7d's Seen drops them when the agy pid changes, and only a hug command in agy's shell records new ones. Relay: sandboxed shell has ANTIGRAVITY_LS_ADDRESS/ANTIGRAVITY_CSRF_TOKEN but Seatbelt blocks ~/.hug (unable to open database file (14)); BypassSandbox: true can write ~/.hug but agy strips ANTIGRAVITY_*. crab 23:30 local: hug mcp 69152's parent is agy 69109 (agy --conversation=f78bf129...), which listens on 127.0.0.1:51386 and :51387 (lsof); ps -E shows no ANTIGRAVITY_* in either env, so where hug mcp could read the token is unknown. j2ks7d F3 (old LSAddress) was dropped because the port changes on resume. Relay's proposal: hug mcp finds its parent agy's listener and token at msg_name. Verify the strip claim first. After 85a5ht (same msg package).

## Depends on

## Acceptance
- [ ] Cause note: where a restarted agy's token can be read by hug mcp or a hook, with ps/lsof evidence, or that it cannot
- [ ] Test: a restarted agy conversation (new port) gets a hug msg pushed live, without a shell command
- [ ] If it cannot be learned: the send says 'filed for its next turn' and why, with a fix line that works
- [ ] Jørgen: orangutan's hug msg send to the agy in seid-lang arrives live after an agy restart

## Notes
