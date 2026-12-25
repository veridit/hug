---
id: r1jd8r
title: "hug task show starts with who, next and waits"
state: todo
type: feature
priority: ""
assignee: []
labels: ["tui"]
rank: "zzzzzzzzzvkh"
created: 2026-12-08
updated: 2026-12-08
---

## Goal
hug task show and the TUI detail open with three lines under the title: who has it, the next step, what it waits on.

## Purpose
Jørgen 2026-12-08 (xja4ss Q2, yes): the step to take is the last line today, 30+ lines down on a busy task and below the fold in the TUI.

## Principle
Nothing is removed; the three lines replace stage: and taken by:. The same lines in CLI, MCP task_show and the TUI detail.

## Details
Visual: xja4ss-q2-show-layout.md on xja4ss (real task tet13b, today vs proposed). who: NAME (assignee alias) · model · since TIME, or 'nobody' on todo. next: the same command next: prints today, plus the check text it names. waits: nothing, or the question / dependency / wait with its since time. The bottom next: line stays for agents that read the tail. TUI goldens change: review the diff (HUGINN_UPDATE_GOLDEN=1).

## Depends on

## Acceptance
- [ ] hug task show prints who:, next:, waits: as lines 2-4 for todo, doing/active, doing/asked and doing/waiting tasks (table test)
- [ ] MCP task_show returns the same three fields first (test)
- [ ] The TUI detail pane shows the three lines at the top; goldens updated and reviewed
- [ ] stage: and taken by: are gone, and nothing else is removed from the page (test diff against today's output on a fixture)

## Notes
