---
id: 1qrt8q
title: "PiG workers: hug starts and drives PiG agents over RPC"
state: todo
type: feature
priority: ""
assignee: []
labels: []
group: ""
rank: "zzzzzzzzzzzy"
created: 2026-12-06
updated: 2026-12-06
---

## Goal
hug starts a PiG agent in a worktree, prompts it, waits and reads its answer, so any coordinator can spawn workers.

## Purpose
Jørgen 2026-12-06: come back later to how PiG forks workers. The ajfy9q spike proved PiG's RPC works; jcode swarm reaps idle workers and ignores the model (5dxzxe).

## Principle
hug drives PiG's own RPC (pig --mode rpc --listen); it builds no runtime of its own. The board stays the record of who works on what.

## Details
Spike: /Users/jhf/.jcode/scratch/pig-rpc-spike/spike.py and spike.log. Steps: pig --mode rpc --listen <0700 tmpdir>/w.sock --no-session in the worker's folder; set_model; set_thinking_level; prompt (answers disposition started); poll get_state until isStreaming=false and pendingMessageCount=0, or wait for the agent_settled event; get_last_assistant_text. Ran in 6.69s with haiku-4-5. Limits (PiG rpc.md): one server per working folder; one session per connection, and closing it ends the session, so hug holds the connection open or resumes with a session file and switch_session; the socket has no auth beyond mode 0600. Mid-run: steer, follow_up, abort. Related: ajfy9q check 3, 5dxzxe, btk63z (messages must reach PiG sessions).

## Depends on

## Acceptance
- [ ] hug starts a PiG worker in a task's worktree with a chosen model and thinking level, and records it on the task
- [ ] hug sends the worker a prompt and a follow-up, and returns its answer when it is idle
- [ ] a worker survives its coordinator's restart: hug resumes the session from its file

## Notes
