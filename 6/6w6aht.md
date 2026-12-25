---
id: 6w6aht
title: "hug task new says 'renamed:' when it only re-ranks other tasks"
state: todo
type: feature
priority: ""
assignee: []
labels: ["board"]
rank: "zzzzzzzzzwl"
created: 2026-12-12
updated: 2026-12-12
---

## Goal
hug task new reports re-ranked neighbours as 're-ranked', or says nothing, so nobody thinks task ids changed.

## Purpose
2026-12-12 09:20Z: creating yh6nzc printed 'renamed: b0d3n7, mmmpk9, z5v6fs, qdxpch'; commit a2498d42 only shifted their rank (zzzzzzzzzzzx -> zzzzzzzzzzzw), ids unchanged.

## Principle
Output says what changed. Appends near rank 'zzz...' should not need to shift neighbours each time.

## Details
For: mechanic. Also check why the tail of the rank space is crowded (every append lands at zzzz...).

## Depends on

## Acceptance
- [ ] hug task new at the end of a crowded queue prints no 'renamed:' line; a test covers the wording

## Notes
