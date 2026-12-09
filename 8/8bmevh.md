---
id: 8bmevh
title: "A restarted Antigravity conversation gets no pushes: hug can't learn its server"
state: todo
type: bug
priority: "high"
assignee: []
labels: []
rank: "zzzzzzzzzzzj"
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

crocodile 23:15Z, partial cause note (stopped on crab 23:14Z; finch takes it). Evidence: /Users/jhf/.jcode/scratch/8bmevh (proj/probe.sh, runi.sh, runp.sh, bin/mcpwrap.sh + hookwrap.sh, logs/, proj/out-*.txt, live-jhf-agy.txt). Scratch agy 1.5.27 (same as jhf's /Users/jhf/.local/bin/agy), HOME = a copy of j2ks7d's scratch home (deleted after), conversation c28a8fee, run 3 times: new (-i), resumed (-i), resumed (-p). No token value is printed in any of these files.
FOUND 1, the strip claim is false on 1.5.27: a BypassSandbox:true shell has ANTIGRAVITY_CSRF_TOKEN and ANTIGRAVITY_LS_ADDRESS. out-p1-bp.txt (BypassSandbox true, resumed): '== ANTIGRAVITY_* names: ANTIGRAVITY_AGENT ANTIGRAVITY_AGENTAPI_EXE ANTIGRAVITY_APP_DATA_DIR ANTIGRAVITY_CONVERSATION_ID ANTIGRAVITY_CSRF_TOKEN ANTIGRAVITY_LS_ADDRESS ...', 'token length 36'. The same in j2ks7d's 4 bypass probes (scratch/j2ks7d/proj/out-bp1.txt, out-r1-bp.txt, out-i1-bp.txt, out-i2-bp.txt, argumentsJson '"BypassSandbox":true'). Sandboxed shells have them too (out-n1-sb.txt, out-r1-sb.txt). So one BypassSandbox:true hug command after a restart rebinds today (j2ks7d live2 did exactly that).
FOUND 2, the address and token change on every agy run: LS_ADDRESS localhost:61367 (new), 62471 (resumed -i), 63309 (resumed -p); token length 36 each time. agy listens on two ports (out-p1-bp.txt: 127.0.0.1:63308 and :63309; jhf's 69109: :51386 and :51387). The higher port is the LS: GetConversation with the token: http 200; no token: 401; wrong token: 401. The lower port answers 400 to everything tried (GetConversation with/without token, GET /). agentapi: with env exit 0; without the token '"error": "rpc error: code = Unauthenticated desc = unauthenticated: missing CSRF token"'; without both '"error": "ANTIGRAVITY_LS_ADDRESS is not set"' (agentapi does not find the server itself).
FOUND 3, hug mcp gets neither: env (logs/mcp-*.meta) 'ANTIGRAVITY/CSRF in env:' empty; args none; JSON-RPC from agy (logs/mcp-86107.in): server/discover, tools/list, subscriptions/listen, tools/call. Their _meta holds clientInfo antigravity-client v1.0.0, protocol 2026-07-28, capabilities elicitation {form,url} and roots, and on tools/call 'antigravity.google/conversation_id', 'antigravity.google/root_conversation_id' and 'antigravity.google/artifacts_dir'. No port, no token (grep of the port: 0). New: so hug mcp DOES learn which conversation calls it, per call, from _meta.
FOUND 4, hooks get neither: logs/hook.meta, 8 hook runs (parent agy): env 'ANTIGRAVITY_CONVERSATION_ID' only. Payload keys (logs/hook.payload) SessionStart, PreInvocation, PostToolUse, Stop: artifactDirectoryPath, conversationId, cwd, hookEventName, lastUserInput, modelName, rootConversationId, transcriptPath, workspacePaths (+initialNumSteps, invocationNum / error, result, stepIdx, toolCall / continuationActive, executionNum, fullyIdle, terminationReason). No address or token.
FOUND 5, agy's own env and args hold neither: jhf's agy 69109 (read-only, live-jhf-agy.txt): args 'agy --conversation=f78bf129-...', env has no ANTIGRAVITY_* or *CSRF* name, nor hug mcp 69152's; same on my scratch agy (out-p1-bp.txt 'agy env: ANTIGRAVITY/CSRF names' empty). agy makes the token itself and hands it only to run_command shells.
OPEN: (a) agy's files: the grep of the scratch HOME (.gemini, Library), TMPDIR and /tmp for the token was cut short by the stop. Unanswered: whether agy writes the token or port to disk. (b) Whether the hook result of PostToolUse(run_command) could carry what the shell printed. That needs a shell command, so it is outside the goal. (c) Whether an MCP elicitation or another agy RPC on the lower port gives the server. Untested.
PROPOSAL (unverified until (a) is answered): unless (a) finds the token on disk, hug mcp and hooks cannot learn a restarted agy's server. A send to a conversation whose agy pid changed must say 'filed for its next turn: Antigravity conversation C restarted and hug does not know its new server', and deliver at that conversation's next hug command or MCP call (tools/call _meta names the conversation). The fix line names one BypassSandbox:true hug command in that conversation (FOUND 1: it has the env). Scratch cleaned: the agy home copy (sign-in data) and pty transcripts deleted. No agy of mine is running: ps shows none with 8bmevh or c28a8fee.

crab 00:51 rulings for finch: (a) finch runs the one scratch agy itself (it needs judgment) when the 5-minute load is under 60, not ibex; never print the token. (b) No to scraping a sibling run_command shell's environment with ps -E: it reads a secret agy did not hand to hug and works only while a shell runs, which is the same as needing a shell command. If (a) finds nothing on disk: crocodile's proposal (filed for the next turn, delivered at the conversation's next hug command or MCP call via _meta, fix line names one BypassSandbox hug command).

crab 00:52: Seid foreman (orangutan) report relayed by Jørgen 2026-12-09 23:49Z item 4: Antigravity sees a message only when it runs a hug command; asks for a push or a clear 'undelivered' for the sender.
