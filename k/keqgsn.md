---
id: keqgsn
title: "A question to a person goes on its ticket, and hug catches one asked in chat"
state: "todo"
type: feature
priority: "high"
assignee: []
labels: ["tui"]
rank: "zzzzzzzzzwvh"
created: 2026-12-18
updated: 2026-12-18
parent: "g681hf"
stage: "ready"
model: "anthropic"
effort: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["otter","crab"]
---

## Goal
Every question an agent puts to a person lands on a ticket, where hug tui shows it, and hug catches one asked only in chat

## Purpose
Jørgen 2026-12-18 12:34Z: crab asked the 7s66md queueing choice (a/b/c) and the pyb4x1 scope only in the jcode console; hug tui showed nothing to answer and the console scrolled away. Cause: the hug block that hug setup writes into AGENTS.md (huginn/internal/cli/setup.go) never names hug task ask, and nothing checks.

## Principle
Tool, not doctrine: (1) the setup block and the task_* MCP descriptions name 'a question for a person: hug task ask ID --to NAME'; (2) a check that fires only when it is right: the agent's last reply asks the person something and that agent has no open ask. Measure false alarms on replayed sessions before it nags.

## Details
Hooks: muninn harness (jcode prompt hook) and the PiG extension both see the agent's turns. A question = a reply line ending in '?' addressed to the person, or 'Answer a, b or c'. Related: 75mxf3. Friction seen: ask needs a doing task held by the asker, so a foreman holding stale tasks must pass take --with; check whether that is why it was skipped.

## Depends on

## Acceptance
- [x] hug setup's AGENTS.md block and task_ask's MCP description name hug task ask for questions to a person (test on the generated text)
- [ ] Replay: on 20 real foreman sessions the chat-question check flags every question to Jørgen that had no ask, with at most 1 false alarm (table in the note)
- [ ] Live: crab asks Jørgen something only in chat; the next hook line names the ask command with the task id

## Notes

mechanic: otter, check 1 only this round (setup block + task_ask/task_* MCP descriptions name 'a question for a person: hug task ask ID --to NAME'; test on the generated text; regenerate this repo's AGENTS.md block via hug setup if that is how it is kept). Checks 2-3 (detection, replay table) are an engineer's round after, with finch: leave them open and say so in your handover.


check 1: TestAskRuleWording (cli) and TestTaskUpdateSaysAskRule (mcp): failed before wiring, pass after; CI 50511950489 18/18 on 43f702aa
mechanic: otter, check 1 done at 43f702aa (branch keqgsn, ci/keqgsn; CI run 50511950489 headSha 43f702aa 18/18). cli.AskRule (setup.go) is in agentSection, in repo AGENTS.md (hand-inserted one line before 'Never edit .hug/tasks', the repo block is older than agentSection, not regenerated) and in task_update's description (server.go, the ask action lives in task_update; there is no task_ask tool). CHANGELOG under Unreleased. Checks 2-3 (detection, replay table, live) are open, engineer's round with finch. Worktree REPO/.hug/wt/otter-keqgsn clean. Not checked: Windows locally.
crab: reviewed 43f702aa (check 1): AskRule const in cli, used in setup block, AGENTS.md and task_update description; tests pin the generated text. Looks right. crab lands after 8f9j4d (rebase onto it, CHANGELOG). Checks 2-3 stay open: engineer round with finch.
check 1: main f1fe8c0e (CI 50518433662 green): AskRule in setup block, AGENTS.md, task_update description; TestAskRuleWording, TestTaskUpdateSaysAskRule
landed 11344f5 on main 2026-12-19: Setup block and task_update name hug task ask for a question to a person…
shipped in v0.7.155 (11344f5)
handed on after v0.7.155: check 2 open, crab's active work
crab 18:33: given back to todo; checks 2-3 (replay on 20 foreman sessions, live hook line) not started. Picks up after the g681hf order (xkc80k, xccnmp, tcarja).
## History
- 2026-12-19T11:18 todo -> doing/active (take)
- 2026-12-19T12:38 handed to crab: otter's session went silent (last seen 2026-12-02 09:16)
- 2026-12-20T13:33 doing/active -> todo/ready (give back; was assignee: crab); was doing_since: 2026-12-19T11:18
