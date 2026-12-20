---
id: vffcwm
title: "Survey how other agent harnesses poke, supervise and gate quality"
state: "doing"
type: "feature"
priority: ""
assignee: ["duck"]
labels: []
rank: "zzzzzzzzzzzy"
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


jhf 16:25, scope widened and made central: the main question is what kind of interaction makes long-running agents run better. Study long-running agents too (Muse, Grok bots, Hermes, and similar) as well as coding harnesses. Three failure modes to explain, each with what the harness does about it: (1) losing focus, (2) running down one path without seeing the hole (tunnel vision, fixing the instance and not the family), (3) stalling. Lead the doc with these three; the per-tool list supports them.
jhf 16:25: anything else worth showing jhf goes in a last section 'Other findings for jhf', short, each with its source.
## History
- 2026-12-20T11:25 todo -> doing/active (take)
