---
id: 2z2kdh
title: "hug team run ROLE picks a member name itself"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzx"
created: 2026-12-17
updated: 2026-12-17
parent: "g681hf"
---

## Goal
Start members by role only; hug picks a pronounceable animal name not in use and shows counts per role.

## Purpose
Jørgen 2026-12-11 and 12-17: he starts roles, not named agents; hugr-style names were bad, otter was fine.

## Principle
One command, no tmux dependency; names unique on the board; members.json stays optional.

## Details
Split from a4zj2d (otter asked 2026-12-17). hug team run ROLE --task ID; hug team ls shows counts per role. hug team up (tmux) is a later task.

## Depends on

- a4zj2d
## Acceptance
- [ ] hug team run mechanic --task ID starts a member with a fresh animal name not used on the board
- [ ] hug team ls shows each role with its live count

## Notes
