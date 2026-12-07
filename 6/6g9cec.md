---
id: 6g9cec
title: "Antigravity: hug apps installs hug mcp, and its hooks bring recall and delivery"
state: "doing"
type: feature
priority: "high"
assignee: ["jcode-6g9cec"]
labels: []
group: ""
rank: "zzzzzzzzzzzj"
created: 2026-12-06
updated: 2026-12-06
doing_since: "2026-12-07T06:49"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
Antigravity gets hug like Claude and Codex: hug apps installs its MCP entry, and a hug hook brings recall.

## Purpose
Jørgen 2026-12-06 16:25Z: agents run in Antigravity (agy 1.5.25 is installed here) and should have hug's memory, tasks and request delivery like the other harnesses.

## Principle
Same rules as the other apps: backup before every edit, keep everything else in the file, one 'hug' entry, the hook fails open. One hug mem hook per harness, keyed by its own payload; no per-app forks of recall.

## Details
Verified from agy's own docs (~/.gemini/antigravity-cli/builtin/skills/agy-customizations/docs, agy 1.5.25). MCP: ~/.gemini/config/mcp_config.json, mcpServers map, command/args/env, optional disabled:false; global for CLI, IDE and app. Today's file (6 Dec 17:17) already holds hug: /opt/homebrew/bin/hug mcp, disabled false, added by hand or agy mcp add; hug apps does not list Antigravity (cmd/hug/apps.go:34 appTargets). Hooks: ~/.gemini/config/hooks.json global or .agents/hooks.json, object keyed by hook name; PreInvocation and SessionStart take a flat array of {type:command, command, timeout}. Input camelCase: conversationId, workspacePaths, transcriptPath, modelName, lastUserInput, hookEventName, cwd (the agent's dir), PreInvocation adds invocationNum, initialNumSteps. Output: {injectSteps:[{systemMessage:{systemMessage:TEXT}}]}; failures fail open. PreInvocation fires before every model call, not only per user message: recall must key on lastUserInput and conversationId so one user message gets one block (session dedupe as for Claude). Today: runHook switch muninn/run/main.go:771 (claude, codex share PromptHookInput, harness.go:29), editPromptHook install.go:90 (Claude/Codex UserPromptSubmit).

## Depends on

## Acceptance
- [ ] hug apps lists Antigravity with ~/.gemini/config/mcp_config.json and status ok/missing/stale; hug apps install adds or fixes the hug entry with a timestamped backup, keeping other servers (test with a temp HOME)
- [ ] hug mem hook antigravity reads the camelCase payload and prints {injectSteps:[{systemMessage:{systemMessage:BLOCK}}]}, or {} when nothing is recalled (test)
- [ ] Several PreInvocation calls for one lastUserInput in one conversationId inject the recall block once (test)
- [ ] hug mem install antigravity adds a 'hug' hook to ~/.gemini/config/hooks.json under PreInvocation, with a backup, idempotent, keeping other hooks; uninstall removes only it (test)
- [ ] A live agy -p session in a hug repo shows a recall block for a message that matches a stored memory (transcript excerpt noted)

## Notes


## History
- 2026-12-07T06:49 todo -> doing/active (take)
