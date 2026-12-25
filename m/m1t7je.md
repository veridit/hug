---
id: m1t7je
title: "hug msg send reads the message body from stdin or a file"
state: "doing"
type: feature
priority: "high"
assignee: ["sheep"]
labels: ["team","plan"]
rank: "00000000000c"
created: 2026-12-10
updated: 2026-12-10
doing_since: "2026-12-25T12:35"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["sheep"]
---

## Goal
hug msg send NAME - (stdin) or --file PATH sends the text as given, so shell quoting never changes it; MCP is unaffected.

## Purpose
Seid foreman (orangutan) report relayed by Jørgen 2026-12-09 23:49Z: backticks in message text were executed by the shell (orangutan and kimi).

## Principle
The text is bytes from the file or stdin, never re-parsed; the help names the safe form.

## Details
Same for hug msg reply and hug task note/ask if cheap.

## Depends on

## Acceptance
- [ ] Test: a body with backticks, $( ) and quotes arrives byte-identical
- [ ] hug msg help shows the stdin form, with a fix line on a quoting error where detectable

## Notes


## History
- 2026-12-25T12:35 todo -> doing/active (take)
