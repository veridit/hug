---
id: dr2dk4
title: "Everything hug team can do, hug tui can do: page keys and palette"
state: todo
type: feature
priority: "high"
assignee: []
labels: ["tui", "team"]
rank: "zzzzzzzzzzzw"
created: 2027-01-02
updated: 2027-01-02
parent: "gegp1a"
---

## Goal
Whatever Jørgen can do with hug team in the shell he can do from hug tui, by key on the team page or by name in the palette.

## Purpose
Jørgen, 2 January 2027: 'anything I can do from hug team ... I can also do from the hug tui for the team view, right?'

## Principle
One command behind the shell word, the key and the palette row. What is not in the TUI is said, with why.

## Details
Jørgen in chat, 2 January 2027: "anything I can do from hug team run hug team whatever I can also do from the hug tui for the team view, right?" Yes. And before: "the team interaction on that page, as well as relevant command palette commands to control."
Checked against hug team help (v2701.1.1). In evkbvm already: open (run NAME), stop, list, message, peek. Missing, so here:
- start: role (foreman too, when none runs), name or 'a new one', task or none, and model, thinking and folder with their defaults shown, so Enter takes them (the choice kept per role is nn7bbf).
- the project's members that do not run (.hug/team/members.json, Seid has them): listed below the running ones; Enter starts one.
- give a free member a task; restart one (stop, then start with the same task) after asking.
- the coordinator: who it is, and hug task coordinator NAME.
- hug team fork is not a command of its own here: it is start without the next task afterwards; offered as 'start for one task only'.
One command behind key and palette row. The marked member's commands first under its name, then the page's, then the global tree. stop and restart always ask, with the name and the task. The same words as in the page's footer.
The picker of hug team run without a ROLE and this page show the same rows from the same code.
After 2vjb3c (palette files) and evkbvm (the page). Draw it 100 wide before the code.

## Depends on

- evkbvm
- 2vjb3c
- ak2mas
- nn7bbf
## Acceptance
- [ ] Test: a table of every hug team command and flag names its key or palette row, or why it has none; a new command without an entry fails the test
- [ ] Test: on the TEAM page the palette offers the marked member's commands first: open, message, peek, give a task, restart, stop; then start
- [ ] Test: from any other view the same by name: team open sheep, team message sheep, team start engineer; on a task also 'start an engineer on this task'
- [ ] Test: start asks role, name, task, model, thinking with defaults that Enter takes, and opens the new agent; Ctrl+Q comes back
- [ ] Test: a project member that does not run is listed and Enter starts it
- [ ] @jhf: starts, gives a task to and stops an agent without leaving hug tui

## Notes
