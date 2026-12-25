---
id: d4tcja
title: "Review asks for the family: siblings searched, with the command and count"
state: todo
type: feature
priority: ""
assignee: ["panda"]
labels: ["tui"]
rank: "zzzzzzzzzxih"
created: 2026-12-20
updated: 2026-12-20
parent: "g681hf"
budget: "6.00"
---

## Goal
A review request carries a 'siblings searched' line (command, hits, fixed) and the reviewer refuses one without it

## Purpose
jhf: fix whole families, not instances; vffcwm found no harness that mechanises this, only Hermes' class-level prompt and Factory's separate validators

## Principle
A line of evidence, not a model call; the reviewer judges it; a fix with no siblings says why (none found by COMMAND)

## Details
Role texts in huginn/internal/team/texts (engineer, mechanic, architect); hug task review prints the request.

## Depends on

## Acceptance
- [ ] hug task review without a siblings line on a bug says what to add, with a fix: line (test)
- [ ] the reviewer role text asks for the sibling search before APPROVE (golden)
- [ ] @crab: two reviews carry the line and one finds a sibling

## Notes
