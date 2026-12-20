---
id: 4qczxw
title: "Capture's big test counts its store statements, so it cannot pass slow"
state: todo
type: "chore"
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-20
updated: 2026-12-20
parent: "z4azhr"
---

## Goal
The big capture test bounds its store work by a statement count with a positive control, replacing its lost slowdown guard

## Purpose
967881 (swift2): the app capture test lost its slowdown guard and needs a work counter; none exists in muninn/internal/store

## Principle
Tests fail for defects, never for slowness: count work, never time it; a counter test needs a positive control

## Details
TestCaptureEightCandidatesOnTwentyThousandUnits. Add a test-only statement trace in muninn/internal/store like store.TurnTrace; the test asserts an upper bound on statements for 20,000 units and that the trace saw some.

## Depends on

## Acceptance
- [ ] Test: the bound fails when a mutant makes capture issue one statement per unit (full package, -overlay)
- [ ] Test: the trace counts more than zero statements (positive control)

## Notes
