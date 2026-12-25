---
id: sm4px7
title: "Shorten the hug section that setup puts in every project's AGENTS.md"
state: "doing"
type: chore
priority: ""
assignee: ["panda"]
labels: ["cost", "docs"]
rank: "zzzzzzzzzzy"
created: 2026-12-25
updated: 2026-12-25
parent: "ezjqqz"
doing_since: "2026-12-25T02:21"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["panda"]
---

## Goal
The section hug setup installs says the same rules in at most half the characters.

## Purpose
Every session of every project reads it. One paragraph (how requests and answers are delivered) is about 3.4 KB of the text and mostly explains hug's insides.

## Principle
Keep every rule an agent must act on; drop how hug works inside. What a command's own output or --help says is not repeated.

## Details
agentSection in huginn/internal/cli/setup.go; its tests pin some wordings. After 4gzfyc: append the old text's hash.

## Depends on

## Acceptance
- [ ] Characters and tokens before and after in a note, with each dropped sentence and where the agent learns it instead
- [ ] Crab reads the new text before it lands

## Notes


## History
- 2026-12-25T02:21 todo -> doing/active (take)
