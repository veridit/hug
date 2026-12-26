---
id: y63jfs
title: "Who the agent is stands in one place in pig: at the top, not at the bottom"
state: "doing"
type: feature
priority: ""
assignee: ["sheep"]
labels: ["team"]
rank: "zzzzzzzzzzzz"
created: 2026-12-26
updated: 2026-12-26
parent: "ezjqqz"
budget: "4.00"
doing_since: "2026-12-26T01:28"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["sheep"]
---

## Goal
pig shows the agent's name once, on hug's upper line, and the model once, on pig's own line; hug's bottom line is only usage.

## Purpose
Jorgen, 26 December: 'Look - crab is designated on top and on bottom, maybe only ONE place, and not enough space on the bottom, so on top only? The model is displayed two places, maybe only the second last line?'

## Principle
Nothing said twice. The bottom line's room is for usage. At rest the team panel stays one row (piginbox/panel.go says why).

## Details
Main at v2612.1.3. The name is in SetStatus("hug", who) in pig/hug/extension.go showWho (the bottom line) and in SelfLines' head in huginn/piginbox/widget.go (above the input, with role and model), and not in the coordinator's panel. Wanted: (1) the bottom line is only the usage (pigusage.StatusText with no name part, for every session). The terminal title keeps the name. (2) SelfLines: no model. A member's widget becomes ONE line: name, task, dots, check or wait, ctx; the role only when there is room. (3) The coordinator's folded panel row begins with itself: '🦀 crab · foreman │ 🐼 panda q5t0yh 0/2 waits on crab · +1'; the role goes first when it is narrow, its name never; with nobody else live the row is '🦀 crab · foreman'. The opened list has the same name on its first row. (4) A session that is not named yet keeps its line, without the model.

## Depends on

## Acceptance
- [ ] Test: no hug line on the bottom holds the name or role, in a member's, the foreman's and a hand-started session; the usage starts the line
- [ ] Test: no hug line holds the model
- [ ] Test: the foreman's name starts the panel's row, folded and open, at 80 columns with three members and with nobody else live; at rest it is one row
- [ ] Test: a member's own widget is one line and never wider than the terminal
- [ ] Live captures at 80 and 100 columns of a foreman and a member: the name once, the model once
- [ ] Test: a member's widget has no ctx count (pig's own line shows it) and pig's folder line does not repeat the name, or the note says why pig cannot leave it out

## Sessions
- 2026-12-26T01:28 session pig:01a2b0bc-d22d-70aa-8083-319c492f9876 by sheep from pig:hug-base-engineer-87371345

## Notes


## History
- 2026-12-26T01:28 todo -> doing/active (take)
