---
id: sqrsna
title: "Antigravity: notifications reach live agy conversations, with hook setup"
state: "doing"
type: feature
priority: "high"
assignee: ["sqrsna-engineer"]
labels: []
rank: "zzzzzzzzzzzx"
created: 2026-12-07
updated: 2026-12-07
doing_since: "2026-12-08T05:51"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
Requests, answers, outcomes and reviews reach live Antigravity conversations, acknowledge via hooks.json, and install via hug apps.

## Purpose
Jørgen runs agents and coordinators in Antigravity (agy CLI 1.5.25, IDE, and Desktop App). 6g9cec (v0.7.127) added ~/.gemini/config/mcp_config.json to hug apps and PreInvocation recall in hug mem hook antigravity, leaving live task notifications (request, answer, outcome, doing/review), hook receipt acknowledgment, offline pending catch-up, and hug apps / hug setup wiring of ~/.gemini/config/hooks.json unbuilt (DeliveryFlow in huginn/internal/cli/deliver.go:31 still only reaches jcode and PiG).

## Principle
Automatic over configured (zmqwae, 6stht9): bind conversationId and its local Antigravity Language Server automatically from hooks.json and hug task take (or HUG_USER=NAME for a coordinator or named session), with no polling daemon. Prove the receiver before recording delivered (1n8qd7): verify the conversation on its running Connect HTTP+JSON ConversationService before or during push, and record pending, not delivered: REASON when offline. Keep ANTIGRAVITY_CSRF_TOKEN strictly in 0600 local runtime state (never on hug/tasks, in History receipts, hook.log, or stdout). Preserve all other MCP servers and hooks with timestamped backups and --dry-run, and always fail open (exit 0, valid JSON object on stdout).

## Details
1. MCP and hook installation (cmd/hug/apps.go:58, cmd/hug/main.go:36, huginn/internal/cli/setup.go:298, muninn/internal/harness/antigravity.go:119): 6g9cec already inspects and installs mcpServers.hug ({command: <hug>, args: ["mcp"]}, flagging disabled: true as stale, writing a timestamped .bak-TS backup, preserving all other servers and keys, and supporting --dry-run) in ~/.gemini/config/mcp_config.json. Extend hug apps [install] [--dry-run], hug setup, hug upgrade --apply --machine, and help text so Antigravity hook status in ~/.gemini/config/hooks.json is also inspected (ok/missing/stale/absent) and installed or updated whenever ~/.gemini/config exists (matching zmqwae and 6stht9), keeping all other hooks and handlers with timestamped backups and idempotent re-runs.

2. Antigravity 1.5.25 local HTTP+JSON server and push delivery (verified from builtin/skills/conversations/SKILL.md, agy-customizations/docs/hooks.md, agy-customizations/docs/mcp_servers.md, and agy agentapi --help): each running Antigravity session (agy CLI, IDE, 2.0 App) hosts a local Language Server on loopback and exports to child shells ANTIGRAVITY_AGENT=1, ANTIGRAVITY_LS_ADDRESS (host:port, no scheme), ANTIGRAVITY_CSRF_TOKEN, ANTIGRAVITY_CONVERSATION_ID, ANTIGRAVITY_AGENTAPI_EXE (e.g. ~/.local/bin/agy), ANTIGRAVITY_APP_DATA_DIR (~/.gemini/antigravity-cli, antigravity, antigravity-ide), and ANTIGRAVITY_PROJECT_ID. Connect HTTP+JSON endpoints live at POST http://$ANTIGRAVITY_LS_ADDRESS/product.v1.ConversationService/<Method> with headers Content-Type: application/json, Connect-Protocol-Version: 1, and x-antigravity-csrf-token: $ANTIGRAVITY_CSRF_TOKEN (plus GET /healthz). GetConversation with {"conversationId": "<id>"} returns Conversation {id, metadata, annotations: {title, tags, archived}, state: {summary, runState: "RUN_STATE_IDLE"|"RUN_STATE_RUNNING"|"RUN_STATE_CANCELLING", updateTime}}; ListConversations lists active conversations. Live message delivery runs <ANTIGRAVITY_AGENTAPI_EXE> agentapi send-message [--title=<title>] <conversationId> <content> with ANTIGRAVITY_LS_ADDRESS and ANTIGRAVITY_CSRF_TOKEN in env (or the underlying Connect HTTP+JSON RPC if verified identical): Antigravity Reactive Wakeup starts a turn immediately when RUN_STATE_IDLE and queues in <appDataDir>/brain/<conversationId>/.system_generated/messages/ when RUN_STATE_RUNNING, writing a SYSTEM_MESSAGE step ([Message] ... content=<content>) to transcriptPath (<appDataDir>/brain/<conversationId>/.system_generated/logs/transcript.jsonl).

3. Session identity and hooks.json lifecycle (muninn/internal/harness/antigravity.go, muninn/run/main.go:906, huginn/internal/cli/cli.go:360): in ~/.gemini/config/hooks.json (top-level "hug" key), SessionStart, PreInvocation, and Stop take flat [{type: "command", command: "<hug> mem hook antigravity", timeout: 15}] arrays; PostToolUse takes [{matcher: "run_command|call_mcp_tool", hooks: [...]}]. Hook stdin is camelCase JSON {conversationId, workspacePaths, transcriptPath, artifactDirectoryPath, modelName, lastUserInput, hookEventName, cwd} (PreInvocation adds invocationNum, initialNumSteps; PostToolUse adds toolCall: {id, name, args}); SessionStart and PreInvocation emit {"injectSteps": [{"systemMessage": {"systemMessage": "..."}}]} or {}. Record live presence in 0700 local runtime storage (0600 files holding conversationId, agent handle(s), lsAddress, csrfToken, agentapiExe, transcriptPath, cwd, lsPID, updatedAt; pruned on Stop or dead PID): (a) HUG_USER=NAME binds NAME <-> conversationId at SessionStart/PreInvocation (covering an agy board coordinator before taking any task); (b) hug task take in run_command and PostToolUse on call_mcp_tool (hug/task_take) bind the worker handle (--as/agent/model) and task to conversationId without requiring HUG_USER. Verify in a 1-turn live agy probe whether hooks.json and hug mcp subprocesses inherit ANTIGRAVITY_LS_ADDRESS and ANTIGRAVITY_CSRF_TOKEN directly; if not, capture them from run_command or LS process discovery keyed by conversationId / LS PID.

4. Delivery, acknowledgment, and offline catch-up (huginn/internal/cli/deliver.go:244, huginn/internal/cli/acknowledge.go): in App.Deliver, try live Antigravity sessions for recipient to alongside jcode and PiG: confirm liveness via ConversationService/GetConversation (LS reachable and !annotations.archived), stage InboxItem ({board, task, kind, n, to, token, missed}) in <agy-inbox>/<conversationId>/, push via agentapi send-message (removing InboxItem on error), and record History delivered to <to> (agy:<conversationId>): Antigravity LS at <host:port> (or pending, not delivered: <reason>); update DeliveryFlow (deliver.go:31). In antigravityHook (muninn/run/main.go:906-913), run Acknowledge and DeliverPending BEFORE ClaimAntigravityTurn because reactive SYSTEM_MESSAGE wakeups do not change lastUserInput: Acknowledge costs one ReadDir of a missing inbox dir when empty, scans the tail of transcriptPath for a SYSTEM_MESSAGE (or USER_INPUT) step containing it.Token (ignoring PLANNER_RESPONSE and GENERIC steps so quoted tokens never false-ack), commits acknowledged by <to>, and removes the inbox file. Store undelivered items in a harness-neutral pending dir (not only <JCODE_HOME>/hug-inbox/pending/<to>/) and drain still-owed items (Document.OwedTo under board turn lock, compatible with anrxa8) once on next SessionStart/PreInvocation via injectSteps.

## Depends on

## Acceptance
- [ ] hug apps and hug setup report Antigravity MCP (~/.gemini/config/mcp_config.json) and hook (~/.gemini/config/hooks.json) status (ok/missing/stale/absent); hug apps install [--dry-run] creates or updates both with timestamped backups, preserving other servers and hooks, idempotently on a second run (test with temp HOME)
- [ ] Session binding records conversationId, agent handle (from HUG_USER or hug task take / MCP task_take), transcriptPath, and local Antigravity server endpoint in 0600 runtime state without leaking ANTIGRAVITY_CSRF_TOKEN to hug/tasks, receipts, stdout, or hook.log, and rejects path-traversal conversationIds (test + mutant)
- [ ] Deliver pushes request, answer, outcome, and doing/review notifications to a live Antigravity conversation (including when board coordinator is an agy agent) after verifying liveness via Connect HTTP+JSON ConversationService/GetConversation, waking RUN_STATE_IDLE or queueing on RUN_STATE_RUNNING, and records pending, not delivered: REASON when the server is down or the conversation is missing or archived (test against mock HTTP ConversationService + fake agentapi)
- [ ] hug mem hook antigravity acknowledges a delivered item once its token appears in a SYSTEM_MESSAGE step of transcriptPath even when lastUserInput is unchanged on a reactive wakeup (ignoring tokens in PLANNER_RESPONSE or GENERIC steps), and drains owed offline pending items once at next session or turn start via injectSteps without duplicate delivery across harnesses (test)
- [ ] Live end-to-end agy check (temp HUG_HOME and session/workspace config, real ~/.gemini/config sha256 verified unchanged before and after as in 6g9cec): a hug task request or answer to a live agy coordinator or worker reaches the conversation without polling and transitions to acknowledged on hug task requests (transcript and History excerpt noted)

## Notes

crab 16:50Z, placement: filed by the Antigravity Seid agent (gemini-4-carbon/high) for crab; lint clean. Queued after 6stht9 (both edit cmd/hug/apps.go hug apps install) and anrxa8 (both edit huginn/internal/cli/deliver.go; anrxa8 sets the one-recipient rule this delivery must follow: live agent, else coordinator alone). One worker, opus-5-5 high, same gates as 6g9cec: live check on a temp HUG_HOME with ~/.gemini/config sha256 unchanged. Relation: this is the Antigravity leg of btk63z phase 2 (push delivery); 4j18k7 (phase 1) is pull-only and does not touch deliver.go.


## History
- 2026-12-08T05:51 todo -> doing/active (take)
