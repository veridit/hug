---
id: nn7bbf
title: "hug team run: choose the model of each role, and keep the choice"
state: todo
type: feature
priority: "high"
assignee: []
labels: []
rank: "zzzzzzzzzzz9"
created: 2026-12-31
updated: 2026-12-31
parent: "gegp1a"
---

## Goal
Jorgen sets which model a role starts with, once, from the start menu or one command.

## Purpose
Jorgen, 31 December, on the start menu (ygjs8g): 'It looks pretty good, but how do I adjust the default model?' It showed deepseek/deepseek-v4-pro, pig's own default, for every role, while this team runs on Claude. hug team run foreman typed as it is would start the foreman on it.

## Principle
The choice belongs to the board's role, not to pig's default, which is for his own pig sessions. A flag still wins. Setting a model never changes the role's instructions.

## Details
Measured on v2701.0.0: front matter model: in .hug/team/ROLE.md works and the menu then says 'the role's own'. But for every role except foreman that file REPLACES hug's text (team.go rawTexts), so a file with only a model gives a member with no instructions. Nothing says so. Proposed: m in the menu on a role opens a list of pig's models, Enter keeps it; hug team set ROLE --model M [--thinking L] does the same; kept in hug.toml as [team.ROLE], on the board's branch, so it holds on every machine. hug team run says the model before it starts.

## Depends on

## Acceptance
- [ ] Tmux test: m on a role, a model chosen, and the next hug team run shows it as the role's own and starts with it
- [ ] Test: hug team set ROLE --model M writes the same, a model pig does not have is refused with a fix: line
- [ ] Test: a ROLE.md with only front matter keeps hug's own text for the role
- [ ] Test: the flag wins over the board, the board over pig's default, for each built-in role and foreman

## Notes

crab: two older tasks touch this. gegp1a's design (finch) has [team.NAME] in hug.toml, keyed by member, with model and why; j7xx5q wants the reason beside the model. My proposal [team.ROLE] would collide with a member of the same name. So: decide the key with that design before any code, and take j7xx5q's 'why' as an optional field, not a second place. Until it is built: hug team run ROLE --model PROVIDER/MODEL; for the foreman alone, front matter 'model:' at the top of .hug/team/foreman.md also works, since that file adds to hug's text (tried on a scratch board, v2701.0.0).

Jørgen in chat, 2 January 2027: 'Why do I need to run foreman specifying both the model and the thinking? When we set up the team, don't we set the default model and thinking effort level for that model?' So: model AND thinking, per role, both in the menu and in hug team set; hug team run NAME and a restart use them with no flags. crab did the foreman's today by front matter in .hug/team/foreman.md (anthropic/claude-opus-5-6, high; tried with v2701.1.1 on a scratch board: base and fork both get the flags); that file is on this Mac only (.hug is ignored by git). engineer and mechanic still need the flags until this is built.
