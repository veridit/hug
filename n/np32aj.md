---
id: np32aj
title: "Agents tag tasks: new asks for tags, lint advises, instructions say how"
state: todo
type: feature
priority: "high"
assignee: []
labels: ["board","team","plan"]
rank: "000000001l"
created: 2026-12-21
updated: 2026-12-21
parent: "g681hf"
---

## Goal
Agents organize work with tags: task new offers the board's tags, lint advises on untagged open tasks, instructions explain tags.

## Purpose
jhf 2026-12-21 18:26 local: statbus's board, after its cleanup, uses tags well (pr, half-done, release-check, branches, next-release, owner-decision, plus area tags); encourage that. hug's own board had 155 of 181 open tasks untagged and no tag list.

## Principle
Tags stay plain labels (system tags are 3p2eks). Two kinds in the advice: an area, and a workflow state the board cannot otherwise express (pr, half-done, owner-decision, next-release). Advice, never an error.

## Details
hug setup's AGENTS.md section and the role texts (huginn/internal/team/texts) gain two lines on tags. hug task new without --tag prints the board's tags as a next: line. crab tagged hug's 181 open tasks on 12-21 (tui, board, team, land, memory, cost, docs, paper-cut, owner-decision).

## Depends on

## Acceptance
- [ ] Test: hug task new without --tag on a board with a tag list prints 'next: hug task set ID --tag …' naming the listed tags
- [ ] Test: lint gives advice (not an error) for an open task with no tag when the board lists tags
- [ ] The AGENTS.md section and role texts say how to tag: one area tag, plus a workflow tag when needed (golden)

## Notes
