---
id: evkbvm
title: "hug tui: the team view, jump between members and connect to them"
state: todo
type: feature
priority: "normal"
assignee: ["sheep"]
labels: ["tui","team"]
rank: "zzzzzzzzzw08"
created: 2026-12-10
updated: 2026-12-10
parent: "gegp1a"
budget: "12.00"
---

## Goal
hug tui has a TEAM page: who works on what, and Enter opens that agent's own screen; Ctrl+Q comes back.

## Purpose
Jørgen 2026-12-09 23:15Z: a permanent team; the TUI could be the way to access the team, jump between members and connect to them (to discuss).

## Principle
Lego blocks: small commands that combine; no new daemon; same for jcode, PiG and Antigravity.

## Details
To discuss with Jørgen after hug team (01z2j0) exists; he judges TUI from frames.

## Depends on

- zrym8c
## Acceptance
- [x] Frames of the team view agreed with Jørgen
- [ ] ~~From the TUI Jørgen reaches any member's session or gets its connect command~~ (not relevant: replaced by the five checks below, from the agreed design note on zxrb07, crab, 2027-01-02)
- [ ] Test: the page lists this project's live members as in the agreed picture: face, name, working / waiting for what / idle since, task title, cost today
- [ ] Test: Enter on a member in hug's own tmux server gives it the whole terminal; Ctrl+Q returns to the same row and the member runs on
- [ ] Test: a member that cannot be opened (plain window, another tmux) is listed, and Enter says why and what to do
- [ ] Test: m sends a hug msg, Space shows its last lines, s asks first and then stops that one only
- [ ] @jhf: opens an agent from hug tui, types to it and comes back

## Notes

check 1: The picture in question 3 on zxrb07 (TEAM list: face, name, state, task, minutes, cost; 'Enter open, m message, Space peek, s stop'); Jørgen in chat, 1 January 2027: 'Yes, I think we shall build it this way, except for the shortcut brings you back.' The key is now Ctrl+Q.
