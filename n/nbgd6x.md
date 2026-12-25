---
id: nbgd6x
title: "show and ls print a task's tags, and --tag works in ls as in set"
state: "doing"
type: feature
priority: ""
assignee: ["sheep"]
labels: ["plan"]
rank: "000000000006"
created: 2026-12-25
updated: 2026-12-25
doing_since: "2026-12-25T15:14"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "4.00"
held_by: ["sheep"]
---

## Goal
A task's tags, such as a release tag, are seen in show and in ls lines, open or done, under one name: tag.

## Purpose
Orangutan 2026-12-25 18:20Z (xckmmy): Jørgen wants a tag per release (v26.12.0, v27.01.0) on tasks, planned and done. ls --label finds them, but show prints no tag and neither does ls; and ls says --label where set says --tag.

## Principle
One word, tag. --label keeps working in ls and is not shown in help as a second name. A task without tags prints exactly as today.

## Details
show: one line 'tags: a, b' near type and priority. ls: the tags after the title, dim, dropped first when the line is too narrow; not on the lines agents read by --jsonl, which already has labels. Look at search, next, plan, epic views and the MCP task_list and task_show for the same gap. Watch the length of what agents read: only tags, no extra line in ls.

## Depends on

## Acceptance
- [x] Test: show prints the tags, and prints nothing new for a task without tags
- [x] Test: ls prints them for open and done tasks, and ls --tag X equals ls --label X
- [ ] A note lists the other views (search, next, plan, epic, MCP, tui) and what each shows

## Notes


check 1: TestShowPrintsTheTagsAndNothingNewWithoutThem at e45c21987e442f1318d2be77dee1cfe100508d23; red before (no tags line)
check 2: TestLsPrintsTheTagsOfOpenAndDoneTasksAndTagIsLabel at e45c21987e442f1318d2be77dee1cfe100508d23: open and done rows, and ls/search/next/board --tag equal --label; red before (unknown flag --tag)
## History
- 2026-12-25T15:14 todo -> doing/active (take)
