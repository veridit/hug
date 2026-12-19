---
id: wmvp49
title: "PiG codemode tool calls with computed arguments are refused by hug mcp"
state: todo
type: bug
priority: "normal"
assignee: []
labels: []
rank: "zzzzzzzzzzwe"
created: 2026-12-10
updated: 2026-12-10
parent: "z4azhr"
---

## Goal
A hug MCP call made from a PiG codemode script verifies whether its arguments are literals or computed, and every refusal's fix line works.

## Purpose
finch 2026-12-10 03:16Z, reproduced: msg_read with id built as part+'66' in a codemode script was refused 'no PiG session ... has this msg_read call open, so hug cannot verify who sends'; the same call with the id written out worked. finch lost two replies this way (text built as 'finch: ' + body).

## Principle
Verify the caller by what is true of it; never refuse a legitimate call; a fix line must work when followed.

## Details
finch's reading: huginn/internal/msg/session.go callsTool, codemode case, accepts a call only when the script contains the tool name and every string argument literally. Defects: (1) legitimate computed-argument calls refused; (2) fix 'msg_read again from your conversation' fails the same way. Options for the architect: match on tool name plus the PiG tool-call event's own arguments if PiG records them, else a fix line 'write the arguments as literal strings, or call the tool directly'.

## Depends on

## Acceptance
- [ ] Cause note with file:line and what PiG records of a codemode call's inner tool calls
- [ ] Test: a codemode call with a computed argument is accepted, or refused with a fix line that works (fail-first)

## Notes

crab 04:19: wren confirmed at session.go:291 (every string arg must appear literally in the script's code). Also: the refusal has no message field, so an agent may not notice its reply was lost.
