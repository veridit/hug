---
id: 6njz5a
title: "hug pig: pick a role and get a pig in the team"
state: "dropped"
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzo"
created: 2026-12-25
updated: 2026-12-25
dropped_reason: "Jorgen 23:09Z prefers no new command: plain pig asks for the role. Replaced by th8b2j."
dropped_at: "2026-12-25T19:10"
---

## Goal
Jørgen types hug pig, picks a role from a list, and is in a pig with hug's team integration on.

## Purpose
Jørgen 2026-12-25 23:09Z: 'What I would like is to select what role and then get pig loaded with hug team integration activated.' Today he must know hug team run ROLE and its flags, and plain pig joins no team.

## Principle
A short way into hug team run, not a second starter: the same code picks the name, role text, model and live file. The list is the project's roles, one line each on what the role does, how many run now, and the model. hug pig ROLE skips the list. What comes after -- goes to pig. Works in any project with a hug board. A second foreman is refused, naming the one that runs. The command name is proposed by Crab; Jørgen also mentioned hug agent.

## Depends on

## Acceptance
- [ ] Tmux frame: hug pig in a terminal lists the roles, arrow keys or j/k and Enter start that role's pig, Esc starts nothing
- [ ] Test: hug pig ROLE starts the same member as hug team run ROLE
- [ ] Test: without a terminal and without a role it refuses and names the roles, with a fix: line
- [ ] Test: hug pig foreman while a foreman runs is refused and says which one
- [ ] Jørgen: hug pig gets me into the role I pick

## Notes


## History
- 2026-12-25T19:10 todo -> dropped (drop)
