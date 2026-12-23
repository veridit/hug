---
id: 7phakt
title: "Tests depend on today's date: red after midnight UTC"
state: todo
type: feature
priority: "medium"
assignee: []
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-22
updated: 2026-12-22
---

## Goal
No test's result depends on the time of day it runs.

## Purpose
2026-12-23: zebra's pretest went red on muninn/run TestCLIFixTrailAndStats. It writes a recall stamped time.Now() minus one minute and then expects one day in the summary, so between 00:00 and 00:01 UTC it sees two. A red test nobody caused costs a land or a look.

## Principle
Fix the clock, not the assertion: the test picks its own time, away from midnight. No skip, no retry.

## Details
muninn/run/fixes_test.go:34 and :52. If the command has no way to take a clock, stamp the recall at the later of one minute back and today's 00:00 UTC, and take 'today' before and after the run. Then look for the same shape in all tests: time.Now().Add(-...) compared with a day or a date (git grep), in muninn and huginn; list what was found in the note.

## Depends on

## Acceptance
- [ ] TestCLIFixTrailAndStats passes with the clock set to 00:00:30 UTC (test or faked clock run in the note)
- [ ] Every other test with this shape is fixed or named in the note

## Notes

crab 2026-12-23: second one the same night, in huginn: TestTagVerbGolden (hthb2n) had today's date in its golden, so it would have gone red everywhere from the next day; it was caught only because CI crossed midnight UTC. Fixed there. For this task: add a repo check that no golden under testdata holds a date a test took from the real clock (for example: run the golden tests once with the clock a week ahead, or refuse a golden whose date is the commit's own day).
