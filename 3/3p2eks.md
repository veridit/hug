---
id: 3p2eks
title: "System tags: tags whose meaning hug keeps, shown and filtered like any tag"
state: todo
type: feature
priority: ""
assignee: []
labels: ["tui"]
rank: "zzzzzzzzzx0r"
created: 2026-12-19
updated: 2026-12-19
---

## Goal
One list of system tags (epic, plan, then e.g. blocked); hug sets or derives them, they show and filter like tags, styled apart

## Purpose
jhf 2026-12-19: epic and plan are tags with meaning hug manages; one homogeneous model instead of a special case per feature

## Principle
A tag either has no meaning to hug (free) or is a system tag with exactly one owner in code; derived ones are never stored, so they cannot drift

## Details
Two kinds. Derived (computed on read, never in the file): epic (has children), later blocked (unmet deps). Kept (stored in tags:, written only by hug): plan (pyb4x1, hug task plan; removed on close). One table in internal/task: name, kind, meaning, the command that sets it. hug task tags lists them with meaning; ls --label/--tag, TUI label filter and the palette accept them; TUI draws them in their own colour. A hand-set derived tag is refused with fix:.

## Depends on

## Acceptance
- [ ] hug task tags lists epic and plan as system tags with their meaning (test)
- [ ] hug task ls --label epic and the TUI label filter show exactly the tasks with children; epic is in no task file (test)
- [ ] hug task set ID --tag epic is refused with a fix: line naming hug task set CHILD --parent ID (test)
- [ ] TUI header and rows draw system tags in their own style beside the free tags (golden)

## Notes
