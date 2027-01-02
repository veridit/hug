---
id: zj3xse
title: "An agent that runs elsewhere joins the board by a sharing link"
state: todo
type: feature
priority: "low"
assignee: []
labels: ["team", "mcp"]
rank: "zzzzzzzzzzzy"
created: 2027-01-02
updated: 2027-01-02
---

## Goal
Somebody in Claude Code on the web can use hug's tasks and messages, and take part in the team.

## Purpose
Jørgen, 2 January 2027: a stretch goal, 'I think that's what we're aiming at'; not now.

## Principle
What works by git alone comes first. A link has an owner, a limit and an end.

## Details
Jørgen in chat, 2 January 2027: "cloud instances and other things where you don't run locally but where you can still talk to Hug, meaning that we need an MCP or an ACP that can participate using a sharing link at some point and talk to things that are not running locally but running somewhere else. This is a stretch goal. We're not going to do it right now ... use some of the PIG ROM or PyRoam design [PiG Roam / pi-roam] to be able to connect things. That way someone running Claude code on the web could install an MCP or an ACP and then start to use Hug, both for tasks, messages and team management."

FACTS, read 2 January: hug mcp speaks stdio only, so it must run on the same machine as the agent. Claude Code's cloud sessions take MCP servers two ways: a .mcp.json in the repository (a session with one repository loads it) and the connectors set up at claude.ai, which are remote servers (code.claude.com/docs/en/mcp-quickstart, .../cloud-environments). So two roads:
 1. WITHOUT a server of ours: .mcp.json starts hug mcp inside the cloud machine; tasks travel by git as today (branch hug/tasks). Needs: hug installed there by the environment's setup script, and the right to push that branch. Messages between machines do not travel that way in time. Cheapest first trial.
 2. WITH hug on a machine that is always on (3da8n0, the server): hug mcp over HTTP behind a sharing link. Needed for messages in time and for steering the team.
NOT the same: an agent that calls hug's tools is never woken by them. To wake a cloud session: claude -p "..." --cloud SESSION queues a message (code.claude.com/docs/en/claude-code-on-the-web).
A SHARING LINK gives a stranger's agent a voice in the team: what it may read and write, for how long, and taking it back, is the first design question, before any code. Messages from there are marked as from another project (0e74q8).

## Depends on

- 3da8n0
## Acceptance
- [ ] Design note: both roads, what a link may do and how it is taken back; Jørgen chooses
- [ ] Road 1 tried in one cloud session: a task read and a note written from there
- [ ] @jhf: wants road 2 built, or not

## Notes
