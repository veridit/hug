---
id: xq5eyn
title: "hug land lets the Mac sleep in the middle of a land"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzl"
created: 2026-12-22
updated: 2026-12-22
parent: "g681hf"
---

## Goal
A land started on mains power runs to its end: the Mac does not sleep under it, also after the screen went dark.

## Purpose
2026-12-22: the land of z31v58 + chevj1 held caffeinate -i -w PID, and the Mac still slept 18:54:31 to 19:10:28 local ('Maintenance Sleep', pmset -g log), 16 minutes in the middle of its macOS tests. -i stops only idle sleep of a Mac that is awake; this one was in a dark wake after an ordinary sleep at 17:20.

## Principle
Hold only while the land runs, and only on mains power: caffeinate -s does nothing on battery, so a Mac in a bag still sleeps. Never change a system setting.

## Details
huginn/internal/land/resilience.go:217: exec caffeinate -i -w PID. Use -i -s -w PID. crab added 'caffeinate -s -w 95302' by hand to that land at 23:11Z; write in a note whether the Mac stayed awake to its end (pmset -g log). scripts/release: the same question, its caller holds caffeinate -i today.

## Depends on

## Acceptance
- [ ] Test: the land asks for -i and -s, tied to its own pid
- [ ] help land says what is held and that battery is different

## Notes

crab 23:16Z: with caffeinate -s added at 23:11Z the Mac stayed awake to the land's end at 23:14Z (3 minutes, so weak evidence).
