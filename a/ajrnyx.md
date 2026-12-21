---
id: ajrnyx
title: "hug task next picks by role: each role has a set of tags"
state: todo
type: feature
priority: ""
assignee: []
labels: ["team"]
rank: "zzzzzzzzzzr1"
created: 2026-12-10
updated: 2026-12-10
parent: "gegp1a"
---

## Goal
A team member's hug task next offers the best task whose tags match their role, without anyone naming tasks for them.

## Purpose
Jørgen 2026-12-10: instead of hard-wiring who does what, tag tasks with roles or skills, give each role a set of tags, and let a member ask: given my role, what is next? Today next filters by one --label only; tags exist (hug task set --tag, hug.toml tags) but next cannot use them, and the foreman hands out every task by message.

## Principle
Lego: tags stay plain board tags; a role is a named set of tags in hug.toml beside the team table (gegp1a); next with no flag uses the caller's role (whoami, q5fc65); --tag repeatable means any of them. No scoring model, no new task fields.

## Details
hug task next has --label (one value); hug task set --tag NAME|OLD=NEW|OLD= exists; hug task tags lists hug.toml tags = [...]. Example: [roles.engineer] tags = ["code", "bug"], [roles.mechanic] tags = ["scripts", "chore"], [roles.architect] tags = ["design", "review"]. Open: all-of sets (a+b) only if a real case needs them.

## Depends on

## Acceptance
- [ ] hug task next --tag A --tag B lists the best unblocked todo carrying A or B, shown by a test
- [ ] A member whose role is in hug.toml gets their role's tags applied by plain hug task next, shown by a test
- [ ] hug task tags shows each role's tag set and flags a role tag not on the board

## Notes
