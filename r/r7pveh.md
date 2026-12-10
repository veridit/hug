---
id: r7pveh
title: "hug's PiG widget: who this agent is, its role, task and usage"
state: todo
type: "feature"
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzy"
created: 2026-12-10
updated: 2026-12-10
parent: "gegp1a"
---

## Goal
Each PiG session shows a small hug widget and footer: name, role, model, current task and step, waits, and a usage graph.

## Purpose
Jørgen 2026-12-10 11:07Z: the compact status (in jcode too) does not satisfy him; he wants to see at a glance what agent this is, its role, and a better usage graph, and has more in mind.

## Principle
Built with PiG's own extension UI calls, nothing patched into pig; hug supplies the facts (name, role from the team table, task and step, waits, team liveness); small and calm, updated on events, not on a timer. jcode's status line is jcode's; only what its hooks allow.

## Details
pig 1.7.0 exposes SetStatus, SetWidget, SetFooter, SetHeader and SetTitle to extensions (strings in ~/.local/bin/pig); hug's extension today uses Cwd, GetSessionFile, GetSessionID, IsIdle, Notify, SendUserMessage (cmd/hug/_pigext/pig/hug/extension.go). Usage data: find what the SDK exposes (tokens, cost, context) before designing the graph. Related: g681hf (plan view), 01z2j0 (roles), zxrb07 (team window). Jørgen to add the rest of his list here.

## Depends on

## Acceptance
- [ ] A PiG session shows the widget with name, role, model and current task, shown by a frame Jørgen approves
- [ ] A usage graph in the footer from data PiG exposes, shown by a frame Jørgen approves

## Notes
