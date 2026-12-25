---
id: chcy50
title: "msg_send from jcode codemode fails: 'no session has this msg_send caller'"
state: todo
type: feature
priority: ""
assignee: []
labels: ["team"]
rank: "zzzzzzzzzweh"
created: 2026-12-11
updated: 2026-12-11
---

## Goal
hug's msg_send MCP tool works when jcode calls it from codemode, as it does from a direct call.

## Purpose
orangutan 2026-12-11 00:00Z (430t4y): batched sends from codemode in his jcode session failed with 'no session ... has this msg_send caller', so several of his messages never arrived; direct calls work.

## Principle
Find the caller the same way for every call path; a send that cannot be attributed fails loudly to the caller, with a fix line, never silently.

## Details
Likely: codemode runs tools from a sandbox whose process or session env differs from the session's, so hug's caller lookup (ancestor pids / session id) misses. Repro in a jcode session: codemode tools.msg_send vs direct msg_send.

## Depends on

## Acceptance
- [ ] A test: msg_send from a codemode-style caller (no session ancestry, session id passed as jcode does) is attributed to the right session
- [ ] Live: orangutan sends from codemode and the message arrives

## Notes

Related: wmvp49 (PiG codemode tool calls with computed arguments refused by hug mcp). Same family: tool calls arriving through a codemode sandbox. Fix both with one caller rule.
