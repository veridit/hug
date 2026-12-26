---
id: th8b2j
title: "Plain pig asks which role, then joins the hug team"
state: "dropped"
type: feature
priority: ""
assignee: ["sheep"]
labels: ["team"]
rank: "zzzzzzzzzzzu"
created: 2026-12-25
updated: 2026-12-25
budget: "8.00"
dropped_reason: "Jorgen 23:10Z: hug team run is nice, with a picker that shows what already runs. Replaced by the picker in hug team run."
dropped_at: "2026-12-25T19:10"
---

## Goal
In a hug project, pig opens with one question, which role, and then works with hug's team integration on.

## Purpose
Jørgen 2026-12-25 23:09Z: 'What I would like is to select what role and then get pig loaded with hug team integration activated', then 'Or just run pig - and get a question'. No new command to remember. Replaces 6njz5a (hug pig).

## Principle
hug's pig extension asks with pig's own Select at session start. Asked only when a person sits there: terminal UI, a new session, a folder with a hug board, not started by hug team run, no prompt given on the command line. Never in -p, rpc or json mode, and never again in a resumed session: the choice is kept with the session. 'Just pig' is first, so Enter or Esc gives an ordinary pig. After a role is chosen the pig waits for the person's first message; it takes no task by itself. A second foreman is refused, naming the one that runs. Role texts, names and live files come from the same code as hug team run. A setting turns the question off.

## Details
SDK (Go, sdk-2d94ddd32ac02ee6): Context.Select, SetModel, SetThinkingLevel, SetSessionName, before_agent_start's systemPrompt; read there, not yet tried live, so try them first. Name and role are read from HUG_USER and HUG_TEAM_ROLE at load (piginbox.TeamMember, TeamRole; about ten places in pig/hug/extension.go): one place must give them for both ways of starting. The fresh session after each finished task belongs to hug team run's outer loop and is not part of this. Same file as 0stvf7: build after it.

## Depends on

## Acceptance
- [ ] Tmux frame: pig in a hug project shows the question with Just pig first; choosing engineer gives the widget with name and role, and the role text is in the system prompt
- [ ] Test: no question with -p, rpc or json mode, a prompt on the command line, hug team run, a resumed session, or a folder without a board
- [ ] Test: Just pig and Esc leave the session without team rules
- [ ] Test: a resumed session keeps its name and role without asking
- [ ] Test: choosing foreman while one runs is refused and names it, and the list comes back
- [ ] Jørgen: plain pig gets me into the role I pick

## Notes


## History
- 2026-12-25T19:10 todo -> dropped (drop)
