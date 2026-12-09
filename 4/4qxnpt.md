---
id: 4qxnpt
title: "Killed index rebuild leaves index .new without journal or locks (ubuntu CI)"
state: todo
type: bug
priority: "high"
assignee: []
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-09
updated: 2026-12-09
---

## Goal
A killed index rebuild always leaves the old index usable, and TestRebuildKilledLeavesOldIndex fails only on a real defect.

## Purpose
It went red on ubuntu in CI 48397417512 (w3kxm2, code outside muninn) and 48108726833 (ci/1qe1xk); failed runs are never rerun, so it blocks landing. Find out whether hug or the test is wrong.

## Principle
Name the cause from the code and the failing runs before changing anything; if hug can leave a bare .new, fix hug; if the test reads a state mid-way, make it wait on an event, never on time.

## Details
Failure: indexdb_test.go:765 'the killed rebuild left [index-000002.db.new]: want index-000002.db.new with its journal or locks'. muninn/run indexdb_test.go TestRebuildKilledLeavesOldIndex; rebuild code from 1qe1xk (index-NNNNNN.db, index.current).

## Depends on

## Acceptance
- [ ] Cause named with file:line and the failing runs explained (note)
- [ ] A deterministic test fails first on the cause (run id), then passes with the fix
- [ ] CI 8/8; mutants of the fix killed

## Notes
