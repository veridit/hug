---
id: z93kec
title: "Overview: a dropped row shows its drop reason, dimmed"
state: todo
type: feature
priority: "low"
assignee: ["snake"]
labels: ["plan","tui","paper-cut"]
rank: "0000000003"
created: 2026-12-21
updated: 2026-12-21
parent: "z4azhr"
---

## Goal
A dropped task's row in RECENTLY CLOSED shows its drop reason, dimmed, at every width.

## Purpose
Left over from yyf4kn check 1 (crab note): the section is renamed and jhf verified a dropped task no longer reads as done, but the reason is not shown and the 'dropped' cell only appears at wide widths.

## Principle
The reason goes in the title cell after the title, dimmed and truncated first; no extra row.

## Depends on

## Acceptance
- [ ] Golden at 80 and 180 columns: a dropped row shows 'dropped' and its reason, dimmed

## Notes

crab 04:45Z, for yeti: take it. Branch from origin/main. Fail-first golden at 80 and 180 columns. changelog.d/z93kec.md.
