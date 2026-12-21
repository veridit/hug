---
id: hthb2n
title: "TUI: add and remove tags on the focused or marked tasks"
state: todo
type: feature
priority: "medium"
assignee: []
labels: ["plan","tui"]
rank: "000000001h"
created: 2026-12-21
updated: 2026-12-21
parent: "z4azhr"
---

## Goal
In hug tui, ': tag+ NAME' and ': tag- NAME' add or remove a tag on the focused task, or on every task marked with Space.

## Purpose
jhf 2026-12-21 17:44 local: is there an easy way to add or remove tags on several tasks in the TUI? Today ': tag X' only filters; tags change only by hug task set ID --tag.

## Principle
Run through the CLI's own set --tag code (the path MCP uses), one commit per command, not per task. Completion offers the board's tags (hug.toml tags) and, for tag-, the tags the tasks have. ': tag X' stays the filter.

## Details
palette.go: tag is a filter field today (line 357). Marks: Space. An unlisted tag gets lint's unlisted-tag advice, as from the CLI.

## Depends on

## Acceptance
- [ ] Test: with 3 tasks marked, ': tag+ ui' adds ui to all 3 in one board commit; ': tag- ui' removes it
- [ ] Test: with nothing marked it acts on the focused task (row or task page); Tab completes tag names
- [ ] Jørgen tags a few tasks from the TUI after release
- [ ] Completion: ': tag' offers tag, tag+ and tag-; after 'tag+ ' Tab offers the board's tags the targets lack (a new name is still accepted); after 'tag- ' only tags the targets have (palette golden)

## Notes

crab 22:45Z: jhf 17:44 local: from an open task's command palette he cannot change its tags. The task page is a first-class case: ': tag+'/'tag-' there acts on that task, and the palette lists them on the task page too.
