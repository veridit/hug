---
id: 8pkmq4
title: "Capture bookkeeping is kept for a set time, not forever"
state: todo
type: feature
priority: ""
assignee: []
labels: ["tui","memory"]
rank: "zzzzzzzzzvlh"
created: 2026-12-08
updated: 2026-12-08
---

## Goal
capture_seen and capture_backlog drop rows older than a set age, so muninn.db stops growing with every captured session.

## Purpose
1qe1xk measured 216 MB in capture_seen (920,960 rows) and 107 MB in capture_backlog (461,467 rows), with no retention; capture_runs already has one (capture_audit.go:109).

## Principle
Drop only what capture can never need again: a row whose session can no longer be re-read, or older than the age. Never drop a row that would make capture read a session twice.

## Details
Found by piglet on 1qe1xk (DESIGN-1qe1xk.md, store copy 2026-12-08 11:45Z). Decide the age from what capture reads: the hook reads recent turns, backfill reads a backlog. Space comes back at dream's VACUUM.

## Depends on

## Acceptance
- [ ] A capture_seen row older than the age is dropped by dream, and capture does not re-read its session (test)
- [ ] capture_backlog rows for sessions that no longer exist or are older than the age are dropped (test)
- [ ] On a store copy: rows and MB before and after, and a capture run after it proposes nothing it proposed before (note with numbers)

## Notes
