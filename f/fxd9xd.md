---
id: fxd9xd
title: "Take refuses new work while you hold a stale task, and says each one's step"
state: todo
type: feature
priority: "high"
assignee: []
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-08
updated: 2026-12-08
---

## Goal
An agent holding a doing task untouched for a day must decide on it before hug task take gives it new work.

## Purpose
Jørgen 2026-12-08 21:38Z: in-progress tasks piled up (28 doing, 25 on crab). Hug's one-line hourly reminders were in crab's log (ypfrp3 'Close it' 9 times, 'shipped, but doing' 13 times) and were skipped. He wants no automatic moves: the agent decides, and hug makes that decision the price of new work.

## Principle
Never move a task by itself. Block the next take, list each stale task with its one step, and let the agent pick done, act, note or leave. No bypass, including --with.

## Details
Stale: doing, held by the taker, nothing on it (note, check, commit, answer by the agent) for 24 h. A task whose question is open to a person is not stale (the person holds it). The step per task comes from task.StepOf: every check holds -> hug task done ID; a person answered N days ago -> act on the answer (show it); else -> hug task note ID "where it stands" or hug task leave ID (cgxch3). take exits 3 with one fix: line per task. hug task next --mine lists the agent's stale tasks first, same steps. Example today: crab holds ta6fy6, 6njp77, 0s652z, a2k4r5 (jhf answered 11-25 and 12-07, all checks hold) and ypfrp3. Same for the MCP task_take and task_next. Lint side: a doing task's open check that names a person in hug.toml [people] (Jørgen confirms ...) with no question open to that person is flagged 'unasked-person-check', fix: hug task ask ID --to NAME (hya1st and 32ym01 sat 13 days that way).

## Depends on

## Acceptance
- [ ] In a temp board, an agent holding a task untouched for 24 h is refused by hug task take (and task_take) with exit 3, one line per stale task and its fix: (done / act on the answer / note or leave); --with does not get past it (test)
- [ ] A task with a question open to a person does not count as stale, and a note, check or commit by the holder resets the clock (test)
- [ ] hug task next --mine lists the agent's own stale tasks first with the same steps (test)
- [ ] Lint flags a doing task's open check naming a [people] person when no question to that person is open, with fix: hug task ask ID --to NAME; asking clears it (test)
- [ ] A week after release, no agent on the hug board holds a doing task untouched for over 2 days (crab checks with hug task ls; noted with the date)

## Notes
