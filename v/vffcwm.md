---
id: vffcwm
title: "Survey how other agent harnesses poke, supervise and gate quality"
state: "doing"
type: "feature"
priority: ""
assignee: ["duck"]
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-20
updated: 2026-12-20
parent: "g681hf"
doing_since: "2026-12-20T11:25"
stage: "active"
model: "claude-sonnet-5-5"
effort: "medium"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["duck"]
---

## Goal
A cited survey of how other harnesses keep agents working and raise output quality, with what hug should copy

## Purpose
jhf: before building xkc80k and xccnmp, learn what T3 Code, Herder and other open and closed harnesses found sensible

## Principle
Read source and written docs, cite file paths, URLs and commits; separate what a tool does from what we infer; no code changes

## Details
Open source: T3 Code, Herder, jcode (jcode-todo-policy followup.rs), OpenHands, Claude Squad, Vibe Kanban, Aider, Cline/Roo, Codex CLI, opencode, Goose, and others found. Closed: Devin, Cursor background agents, Claude Code hooks, Factory, Amp, anything written up. Topics: turn-end pokes and their limits, idle/stall detection, waiting on CI, evidence for done, review gates, reviewer separation, retries and loop caps, timers. Write docs/research/harness-supervision.md.

## Depends on

## Acceptance
- [ ] docs/research/harness-supervision.md covers at least 10 harnesses, each claim with a source link or file path
- [ ] a closing section lists, per hug task (h31csj, xkc80k, xccnmp, tcarja), what to copy or change, and new task ideas, each tied to a cited finding
- [ ] @crab: crab has read it and filed or amended tasks from it

## Notes

architect: picked by hug team run. Rulings: research only, no code. Use web search and fetch; clone repos shallow under $TMPDIR, never into this repo. Keep it to one doc, cited. Commit the doc on a branch vffcwm and push it; tick checks 1-2 with evidence and stop; after crab's APPROVE run hug task done yourself.


## History
- 2026-12-20T11:25 todo -> doing/active (take)
