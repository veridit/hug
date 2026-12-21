---
id: e1mrhw
title: "deduce misses commits named 'ID: subject', so shipped tasks go unasked"
state: todo
type: bug
priority: "high"
assignee: []
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-20
updated: 2026-12-20
parent: "g681hf"
---

## Goal
Every task landed on main gets its landed and shipped notes, so a release asks its person checks by itself.

## Purpose
v2612.0.13 shipped vm3vm8, y5hkqc, 9zmq16, xkc80k, 1qy8cq; only w5bgjj (subject ends '(w5bgjj)') got 'shipped in v2612.0.13'. The others' commits start 'vm3vm8: ...' and the land merge says 'Land crab-vm3vm8 on main', so deduce saw no id and crab had to ask jhf by hand.

## Principle
Read the id where agents put it, not where a rule says. No doctrine for commit messages; the tool adapts.

## Details
hug task deduce: 'a commit whose subject ends with ticket ids'. Fix both ends: deduce also takes a leading 'ID: ' (a known task id only), and scripts/land writes 'Land BRANCH on main (ID)' when BRANCH names one task id. Replay: hug task deduce --since v2612.0.12 must then note the five.

## Depends on

## Acceptance
- [ ] Test (fail-first): deduce on a commit 'k7m2qx: fix the thing' reaching main notes 'landed' on k7m2qx; a leading word that is no task id is ignored
- [ ] test-land.sh: scripts/land crab-k7m2qx commits 'Land crab-k7m2qx on main (k7m2qx)'
- [ ] hug task deduce --since v2612.0.12 on the real board notes 'shipped in v2612.0.13' on vm3vm8, y5hkqc, 9zmq16, xkc80k and 1qy8cq

## Notes
