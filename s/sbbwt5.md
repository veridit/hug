---
id: sbbwt5
title: "hug land misses GitHub's green while the Mac tests"
state: todo
type: bug
priority: "high"
assignee: []
labels: []
rank: "zzzzzzzzzzzx"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
---

## Goal
A land goes to main as soon as GitHub is all green or the Mac has passed the missing jobs, whichever comes first.

## Purpose
Land of rcsaf2 + cd9ydt: GitHub was green at 06:32:01Z, and the land still waited for this Mac's third macOS part. Every such land costs minutes, and the Mac's CPU.

## Principle
Whichever passes first counts, on the same commit. A red job on either side still stops the land. No test is skipped that neither side ran.

## Details
huginn/internal/land/macos.go macDecide calls lr.await(ctx, true), which returns only when every local check has ended; GitHub is not read meanwhile. Wait on the local checks and the poll interval together, and go back to the loop of waitCI to read the run again. The same block also hides the 'still queued after 10m' line, so the land looks dead. pretest --extras must still be green before main moves. When GitHub wins, end the Mac's run and its children.

## Depends on

## Acceptance
- [ ] A test whose GitHub run turns green while the local macOS run still works lands without waiting for it; it fails on today's code
- [ ] A test whose GitHub macOS job turns red while the local run still works stops the land at once, main unchanged
- [ ] The Mac's run and its children are gone after a land GitHub decided

## Notes
