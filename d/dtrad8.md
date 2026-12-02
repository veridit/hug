---
id: dtrad8
title: "A task filed from another repo is announced to the board's coordinator"
state: todo
type: feature
priority: ""
assignee: []
labels: []
group: ""
rank: "zzzzzzzzzzzy"
created: 2026-12-01
updated: 2026-12-01
---

## Goal
A task filed on this board from another repository is told to the board's coordinator at once, naming task, filer and origin.

## Purpose
Jørgen 2026-12-01: new tasks should notify the leader, maybe only when filed externally; that makes filing across repos sensible (today the seid agent's findings about hug reach crab only by Jørgen copying them).

## Principle
Same delivery as requests and answers (Deliver, a new kind 'new', delivered or not delivered in History, a missed one waits for the coordinator's next session). External is derived, never declared: the filer's own working directory (the harness session's folder, or the MCP caller's directory from 5kn3n7) is outside this board's repository. A task filed from inside the board tells nobody, so workers filing follow-ups make no noise. The coordinator is the board's [board] coordinator; with none set, nobody is told and History says why.

## Details
Today: hug task new writes and tells nobody; Deliver runs for request, answer, review and outcome only (huginn/internal/cli/cli.go:1721-1738). A board is found from the working directory (cli.go:258-271 gitbranch.Locate(cwd)), so filing on another board is 'cd OTHER && hug task new' or task_new over that board's MCP; the shell's cwd then is the board, so 'external' must come from the session's own folder (jcode session working_dir; Claude/Codex: the hook's cwd) or the MCP caller's directory, not from the process cwd. Related: btk63z (messages between agents across repos) is the larger design; this is the one event it needs first. The filer's reply says who was told, like a request's receipt.

## Depends on

- 5kn3n7
## Acceptance
- [ ] A task filed by a session whose working directory is outside this board's repository is delivered to the board's coordinator in one line (task id, title, filer, filer's repository); History records delivered or not delivered with the reason (test)
- [ ] A task filed from inside the board's repository, by any agent or person, tells nobody (test)
- [ ] The filer's reply names who was told, or why nobody was (test)
- [ ] Over MCP, task_new uses the caller's directory to tell external from internal, the same way as the CLI (test)

## Notes
