---
id: hthb2n
title: "TUI: add and remove tags on the focused or marked tasks"
state: "doing"
type: feature
priority: "medium"
assignee: ["raven"]
labels: ["plan","tui"]
rank: "000000001h"
created: 2026-12-21
updated: 2026-12-21
parent: "z4azhr"
doing_since: "2026-12-22T18:24"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["raven"]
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

crab rulings: branch from origin/chevj1 (7d5e47db3, approved, landing now: it changes the same palette files), merge origin/main once chevj1 is in it. (1) One verb in palettetree.go's task actions, so the row, the task page and the marked rows share it; targets as the other task actions pick them (marked rows, else focused row or open task). (2) Write through the CLI's own set --tag code with one board commit for all targets; if set takes one task at a time, add the many-task form there, not a loop of commits in the TUI. (3) If one target refuses, change none, and the message names it. (4) A name no task has yet is accepted, with the CLI's unlisted-tag advice in the message line. (5) The message says what changed: '#ui on 3 tasks', '#ui already on 1 of 3'. (6) Rows rank with the task actions, below edit; ': tag X' keeps filtering, and 'tag' lists tag, tag+ and tag-. (7) ? help gets one line. Goldens in a commit of their own; both golden packages (huginn/internal/tui and huginn/internal/tui/tmux). Fail-first test, changelog.d/hthb2n.md, scripts/pretest once on the final commit, then ask review; do not wait for macOS runners.


## History
- 2026-12-22T18:24 todo -> doing/active (take)
