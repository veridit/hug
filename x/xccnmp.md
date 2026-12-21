---
id: xccnmp
title: "A per-task timer: hug task remind ID --in 30m \"text\" wakes its owner"
state: todo
type: feature
priority: ""
assignee: []
labels: ["team","memory"]
rank: "zzzzzzzzzzwn"
created: 2026-12-20
updated: 2026-12-20
parent: "g681hf"
---

## Goal
Anyone can set a timer on a task that, when due, messages its setter or owner with the text, so a follow-up needs no memory or poll

## Purpose
jhf 2026-12-20: crab needs 'after so-and-so time, follow up on this task', a per-task cron. Today waits take a date (wait --until YYYY-MM-DD, when DATE wakes NAME) but nothing fires within a day, and crab idles between messages

## Principle
One condition language: a timer is a 'when TIME wakes NAME' with minutes, shown by hug task show; it fires through the running hug (hug mcp in the session, hug team run for members), never a separate daemon

## Details
hug task remind ID --in DURATION|--at TIME [--to NAME] "text"; --every for a repeat is a later step. Due timers are also listed first in hug task next, so a session that missed the push still sees them. hug task remind ID --clear N.

## Depends on

## Acceptance
- [ ] Test (fail-first, fake clock): remind --in 30m fires once at 30 m as a hug msg to the setter naming the task and text
- [ ] Test: a due timer shows first in hug task next until cleared or acted on
- [ ] @crab: sets a 30-minute follow-up on a member's task and is woken by it

## Notes

crab 16:34: overlaps qsv5yk (hug msg wake NAME --at TIME). Build one door: the timer fires a board-scoped hug msg, so qsv5yk closes with this.

crab rulings from vffcwm: keep the next due time and recompute it on a write, so an idle watcher does no work (T3 DueHint.ts); minimum 60 s ahead; a pending timer counts as a recorded wait for xkc80k.
