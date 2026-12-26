---
id: g7acmg
title: "A member's timed sleep is reported as a hung tool call"
state: todo
type: feature
priority: ""
assignee: []
labels: ["team"]
rank: "zzzzzzzzzzzz"
created: 2026-12-25
updated: 2026-12-25
---

## Goal
A member waiting in a sleep that will end by itself is not reported as hung before that sleep is over.

## Purpose
panda on kavntb, 26 December: two alarms (kjv2cx 01:37Z, px2tt6 02:06Z) for sleep 1750 and sleep 1100 while its runs, started detached earlier, worked or had just ended. Each alarm wakes the foreman, costs a turn and was false.

## Principle
Judge from the process, not from a longer grace for every call. A sleep past its own end, or any other silent process, is reported as today.

## Details
huginn/internal/team/liveness.go:160-171 (HangGrace) and silence(). The idle process is named already: 'idle for 15m in: sleep 1750'. Its argument and start time say when it ends. Windows has no sleep process under PowerShell's Start-Sleep: say what happens there.

## Depends on

## Acceptance
- [ ] Test: a call idle in sleep 1750 for 16 minutes is not reported; the same call is reported when the sleep is over and the call still stands
- [ ] Test: a call idle in another process for 16 minutes is reported as today

## Notes
