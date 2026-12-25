---
id: 5y7hpe
title: "Move Jørgen's memories to one file per memory"
state: todo
type: chore
priority: ""
assignee: []
labels: ["memory"]
rank: "zzzzzzzzzzzz"
created: 2026-12-25
updated: 2026-12-25
parent: "ezjqqz"
---

## Goal
Jørgen's live memories are stored one file per memory, checked against the old store.

## Purpose
Several agents then remember at once without waiting for each other. fr2205 built it and exj7gq made it about four times faster (136 s instead of 537 s on a copy).

## Principle
Only after Jørgen's yes. A dated backup is kept; hug mem store --export-json writes the old file back.

## Details
Run: hug mem store --migrate --yes, then hug mem store --check. Release v2612.0.43 or later. 33,352 memories on 2026-12-24.

## Depends on

## Acceptance
- [ ] Jørgen says yes, and when
- [ ] hug mem store --check passes on the live store; the count before and after is equal and noted

## Notes
