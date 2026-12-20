---
id: hf0zrp
title: "Task text is written for people: short paragraphs and lists, not one blob"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-20
updated: 2026-12-20
parent: "g681hf"
---

## Goal
Agents write task sections, notes and questions as short paragraphs and lists, and lint flags a wall of text with a fix

## Purpose
jhf 2026-12-20: a statbus task's Details was one 300-word paragraph with inline A. to F. items, fine for an AI and unreadable for a person; the task page already renders Markdown (glamour), so formatting would show

## Principle
Rules where agents read them (hug task help, the AGENTS.md block hug setup writes, MCP tool texts, team role texts); a lint finding with a fix line, never a rewrite by hug; multi-line text must be easy to pass

## Details
Rules to state: one idea per paragraph, at most about 60 words; an enumeration (A. B. C., 1) 2) 3), first/second) becomes a Markdown list; names, paths and commands in backticks; questions one per ask. Lint: a paragraph over about 120 words, or 3+ inline enumeration markers in one paragraph. Input: --details - and note - read stdin, as answer - does (cli.go:422).

## Depends on

## Acceptance
- [ ] lint test: the statbus Details text (one paragraph, A. to F.) gets a wall-of-text finding whose fix: line shows how to set it from stdin as a list
- [ ] hug task set ID --details - and hug task note ID - read multi-line text from stdin (test)
- [ ] the rules appear in hug task help new, the AGENTS.md block and MCP task_new/task_update descriptions (golden)
- [ ] @jhf: a week of new tasks reads well on a task page

## Notes
