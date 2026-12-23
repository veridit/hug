---
id: jtjv0k
title: "Members run whole packages by hand and hit the time limit"
state: todo
type: bug
priority: "high"
assignee: []
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
---

## Goal
A member runs the tests it touches by name, and whole packages only once, through scripts/pretest.

## Purpose
Three members on 2026-12-23 (minotaur, kangaroo, horse) ran all of huginn/internal/cli by hand, hit go test's own 10 or 15 minute limit on the busy Mac, took it for a hang and hunted for it: 10 to 15 minutes each, and then pretest ran the same package again.

## Principle
Say it once where the member reads it, and make the slow package quicker. No test is dropped. A line added to engineer.md replaces another, the text does not grow.

## Details
engineer.md step 2 can say: while you work, go test -run the names you touch; whole packages are pretest's, once, on the commit you ask to land. The cli package has 590 tests, 315 of them parallel, about 80 s of CPU but 6 to 14 minutes on the clock at nice 19 with GOMAXPROCS=2: most of the time is git child processes in fixtures. Measure first: go test -json, the 20 slowest and the fixtures' git calls per test (newLandFix and the board fixture make a repository, a bare origin and a clone each time; a template repository copied once per test is the usual cure).

## Depends on

## Acceptance
- [ ] engineer.md says which tests a member runs by hand and which pretest runs; the text is no longer than before (test on the length that is there today)
- [ ] The cli package's wall time alone on this Mac at GOMAXPROCS=2, before and after, is in the note, and after is at most half
- [ ] @crab: two members in a row finish without a whole-package run by hand

## Notes
