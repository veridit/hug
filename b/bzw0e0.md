---
id: bzw0e0
title: "hug team stop NAME ends exactly one member: its pig and its tmux pane"
state: todo
type: feature
priority: "high"
assignee: []
labels: ["team","plan"]
rank: "00000000005h"
created: 2026-12-21
updated: 2026-12-21
parent: "g681hf"
---

## Goal
hug team stop NAME ends that member's pig and pane by the pid hug recorded, never by a name pattern, and says what it ended.

## Purpose
crab 2026-12-22 03:35Z: ending bear with pgrep -f 'pig .*--name bear ' matched the team tmux server (its argv was the first new-session command line), killed it, and took hippo's live session down with it.

## Principle
Use DATA/team/live/NAME.json's pid (team run already writes it), not pattern matching. One member per command; refuses an unknown or dead name with a fix: line. Never touches the tmux server.

## Depends on

## Acceptance
- [ ] Test: two members live; hug team stop A ends A's pig and pane, B's keep running
- [ ] Test: an unknown or dead name is refused with fix: hug team ls

## Notes
