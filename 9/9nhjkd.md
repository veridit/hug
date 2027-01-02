---
id: 9nhjkd
title: "A live run with no pig under it for over a minute is shown as stuck"
state: todo
type: feature
priority: ""
assignee: []
labels: ["team"]
rank: "zzzzzzzzzzzv"
created: 2027-01-02
updated: 2027-01-02
---

## Goal
hug team ls and the TEAM page mark a member whose run is alive but has no pig process under it for over a minute.

## Purpose
5fmygc: badger and heron stood still for 20 minutes and both counted as live and working.

## Principle
One reading of 'has a pig', used by both; no guess from log time alone.

## Details
Seen in 5fmygc: the run's only child was a tmux attach client. Needs a process-tree reading per OS (ps on unix; windows has none): more than a few lines.

## Depends on

## Acceptance
- [ ] Test: a live run whose only child is not a pig is marked 'no pig' after a minute, in hug team ls and on the TEAM page

## Notes
