---
id: kmrp2g
title: "One pair of plain words for what a task needs, everywhere"
state: "doing"
type: feature
priority: ""
assignee: ["sheep"]
labels: []
rank: "000000000005"
created: 2027-01-01
updated: 2027-01-01
stage: "active"
budget: "6.00"
doing_since: "2027-01-01T22:34"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "4.00"
held_by: ["sheep"]
---

## Goal
The page, the menu, the prompts and hug task show use the same plain words for a link between two tasks.

## Purpose
Jørgen, 1 January, on the prompt 'new task ggy459 waits for, in the same epic (z4azhr Bug run ...)': 'we are using different words waiting for or dependency and dependent. I think we should use a clear and simple language'; the epic's text is too much; and no 'random task number which you don't need to know ahead of time'.

## Principle
The prompt says what the page will show afterwards. 'This task' instead of an id when it is the one on the screen. 'Waits' is kept for a person, a date, a CI run or a review. Old words still work when typed; files and JSON do not change.

## Details
Today: 'waits for' (tui.go openNew), 'Dependencies' and 'needed by' (detail.go), 'dependency' and 'dependent' (link and unlink in palettetree.go, hug task show in cli.go:3163), 'depends on' (waitrow.go:188, the stage), 'new child of ID' (tui.go openNew). The prompt's 'ggy459' is the task on the screen, but reads as the new task's number.

## Depends on

## Acceptance
- [x] @jhf: chooses the words
- [ ] Test: the page, the stage, link, unlink, dep's menu, the prompts and hug task show use only the chosen words
- [ ] Test: the new-task prompt names no id and fits on one line at 80 columns, with the longest epic title of this board
- [ ] Test: the old words typed after link, unlink and dep still work
- [ ] @jhf: has made a task this way and it reads well

## Questions
- 2027-01-01T20:05 question 1 by crab to jhf (check 1):
  Which words should hug use when one task needs another?
  
  Today there are five names for the same thing. My proposal is two: **needs** and **needed by**.
  
  On the task's page:
  
  ```
  NEEDS
    Fix the login page        [todo]   k3m9pq
  NEEDED BY
    Release the new version   [doing]  w7x2ab
  ```
  
  When you make a new task from a page:
  
  ```
  new task that this one needs:
  in the epic "Bug run 2026-12-19" · Tab: no epic, no link
  ```
  
  - No number in the prompt. In the one you saw, ggy459 was the task you stood on, not the new one
  - The epic gets a short name on the small line below
  - On an epic's own page it says: new task in this epic:
  - "Waits" is then only for a person, a date, a test run or a review
  
  (a) needs / needed by
  (b) waits for / waited for by
  (c) depends on / needed by
  
  I suggest (a): short, and easy to read from both sides.
  answered 2027-01-01T15:30 by jhf:
    a

## Sessions
- 2027-01-01T22:34 session pig:01a2d2e7-34d1-70fc-a63d-ed85ed274964 by sheep from pig:hug-base-engineer-a12621de

## Notes


crab, for the builder: Tab keeps today's two steps (tui.go:2413): first it drops the link, then the epic; so the small line reads 'in the epic "NAME" · Tab: without the link', not 'no epic, no link' as in the question.
check 1: Jørgen, 1 January: a (needs / needed by)
## History
- 2027-01-01T20:05 todo -> todo/design (ask)
- 2027-01-01T15:30 answered design (check 1), by jhf, for crab (todo/design -> todo/ready):
  > Which words should hug use when one task needs another?
  >
  > Today there are five names for the same thing. My proposal is two: **needs** and **needed by**.
  >
  > On the task's page:
  >
  > ```
  > NEEDS
  >   Fix the login page        [todo]   k3m9pq
  > NEEDED BY
  >   Release the new version   [doing]  w7x2ab
  > ```
  >
  > When you make a new task from a page:
  >
  > ```
  > new task that this one needs:
  > in the epic "Bug run 2026-12-19" · Tab: no epic, no link
  > ```
  >
  > - No number in the prompt. In the one you saw, ggy459 was the task you stood on, not the new one
  > - The epic gets a short name on the small line below
  > - On an epic's own page it says: new task in this epic:
  > - "Waits" is then only for a person, a date, a test run or a review
  >
  > (a) needs / needed by
  > (b) waits for / waited for by
  > (c) depends on / needed by
  >
  > I suggest (a): short, and easy to read from both sides.
  a
- 2027-01-01T15:30 answer 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 90295
- 2027-01-01T20:32 crab read the answer: hug task check kmrp2g 1 "Jørgen, 1 January: a (needs / needed by)"
- 2027-01-01T22:34 todo/ready -> doing/active (take)
