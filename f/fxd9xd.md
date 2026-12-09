---
id: fxd9xd
title: "Take refuses new work while you hold a stale task, and says each one's step"
state: "doing"
type: feature
priority: "high"
assignee: ["hibiscus"]
labels: []
rank: "zzzzzzzzzzzw"
created: 2026-12-08
updated: 2026-12-08
doing_since: "2026-12-09T10:03"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
An agent holding a doing task untouched for a day must decide on it before hug task take gives it new work.

## Purpose
Jørgen 2026-12-08 21:38Z: in-progress tasks piled up (28 doing, 25 on crab). Hug's one-line hourly reminders were in crab's log (ypfrp3 'Close it' 9 times, 'shipped, but doing' 13 times) and were skipped. He wants no automatic moves: the agent decides, and hug makes that decision the price of new work.

## Principle
Never move a task by itself. Block the next take, list each stale task with its one step, and let the agent pick done, act, note or leave. No bypass, including --with.

## Details
Stale: doing, held by the taker, nothing on it (note, check, commit, answer by the agent) for 24 h. A task whose question is open to a person is not stale (the person holds it). The step per task comes from task.StepOf: every check holds -> hug task done ID; a person answered N days ago -> act on the answer (show it); an open check naming a [people] person with no question open to them -> hug task ask ID --to NAME (hya1st and 32ym01 sat 13 days that way); else -> hug task note ID "where it stands" or hug task leave ID (cgxch3). take exits 3 with one fix: line per task. hug task next --mine lists the agent's stale tasks first, same steps. Same for the MCP task_take and task_next. Example today: crab holds ta6fy6, 6njp77, 0s652z, a2k4r5 (jhf answered 11-25 and 12-07, all checks hold) and ypfrp3.

Lint split (Jørgen 2026-12-08 21:57Z, yes): hug task lint checks only that task files are correct (format, links, ids, sections). The board-state rules leave lint and become the steps take and next list for the holder: doing-idle, stale-owner, shipped-not-done, checks-all-hold, landed-unchecked, todo-has-commit. Today (v0.7.136) they are 15 of 15 findings on the hug board, all labelled broken like a corrupt file; e.g. doing-idle flags 1qe1xk after 2 h while piglet works it. shipped-not-done splits: an open check naming a person becomes the ask step; other open checks of a part-shipped task (hktdgs check 4, 24403z, 7zg9mf) are plain todo work and no longer a finding. A stale owner (no live session) goes to the board's coordinator as a step in its next.

## Depends on

## Acceptance
- [ ] In a temp board, an agent holding a task untouched for 24 h is refused by hug task take (and task_take) with exit 3, one line per stale task and its fix: (done / act on the answer / note or leave); --with does not get past it (test)
- [ ] A task with a question open to a person does not count as stale, and a note, check or commit by the holder resets the clock (test)
- [ ] hug task next --mine lists the agent's own stale tasks first with the same steps (test)
- [ ] ~~Lint flags a doing task's open check naming a [people] person when no question to that person is open, with fix: hug task ask ID --to NAME; asking clears it (test)~~ (not relevant: replaced by check 8: the unasked person check is a step, not lint (lint split), crab, 2026-12-08)
- [ ] A week after release, no agent on the hug board holds a doing task untouched for over 2 days (crab checks with hug task ls; noted with the date)
- [ ] hug task lint on the hug board reports no board-state finding (the 6 codes above are gone from lint and its code list), and a broken file is still reported (test)
- [ ] A part-shipped task with only plain open checks gets no finding and no step; one with a check naming a person gets the ask step (test)
- [ ] An open check naming a [people] person with no question open to them gives the holder the step hug task ask ID --to NAME in take and next; asking clears it (test)
- [ ] Live check after release: crab's own stale tasks today (ta6fy6, 6njp77, 0s652z, a2k4r5, ypfrp3, hya1st, 32ym01 and the parked ones) are left as they are until then; crab's next hug task take is refused listing them with their steps, and crab clears each by the step given (output and the cleared list noted)

## Notes

crab 2026-12-08 21:59Z: Jørgen: crab does not clean up its stale doing tasks by hand; they stay as the live fixture, and crab clears them when the released take refuses with their steps, which verifies the feature on real data.


## History
- 2026-12-09T10:03 todo -> doing/active (take)
