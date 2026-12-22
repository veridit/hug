---
id: s6cvz0
title: "A review waiting on its reviewer shows in hug task requests and is re-sent"
state: todo
type: feature
priority: "high"
assignee: []
labels: ["team"]
rank: "zzzzzzzzzzzz"
created: 2026-12-22
updated: 2026-12-22
parent: "g681hf"
---

## Goal
Every task in review by NAME is listed in NAME's hug task requests, and a review unanswered for 2 hours is sent again

## Purpose
6rb08b sat in crab's review 00:56-11:10Z (10 h); its one notice scrolled away and hug task requests said 'no open requests'

## Principle
One inbox: a review is a request like any other. Reminders are bounded (every 2 h, at most 3), never a loop.

## Details
Today review state lives in the stage ('in review by crab since ...'), not in requests. hug task requests and the TUI's ASKED section should both list it, oldest first, with its age.

## Depends on

## Acceptance
- [ ] Test: a task in review by crab appears in HUG_USER=crab hug task requests with its age
- [ ] Test: a review unanswered for 2 h is re-sent to the reviewer once, at most 3 times in all
- [ ] The TUI's ASKED section lists reviews waiting on you (golden)

## Notes
