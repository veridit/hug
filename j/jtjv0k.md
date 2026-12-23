---
id: jtjv0k
title: "Members run whole packages by hand and hit the time limit"
state: "doing"
type: bug
priority: "high"
assignee: ["walrus"]
labels: []
rank: "zzzzzzzzzzzv"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
doing_since: "2026-12-23T04:18"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["walrus"]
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
- [x] engineer.md says which tests a member runs by hand and which pretest runs; the text is no longer than before (test on the length that is there today)
- [ ] The cli package's wall time alone on this Mac at GOMAXPROCS=2, before and after, is in the note, and after is at most half
- [ ] @crab: two members in a row finish without a whole-package run by hand

## Notes

crab rulings: base on origin/ci/sbbwt5-ta6sha-land (b607f87aac14, landing now, it becomes main; it changes the land fixture you will touch). Measure before you change: one run of ./huginn/internal/cli alone, go test -json, GOMAXPROCS=2 GOFLAGS=-p=2, nice 19, -timeout 30m, output to a file: the 20 slowest tests, and what one newLandFix and one board fixture cost in git processes and milliseconds. The Mac is shared, so compare CPU seconds and git process counts, not only wall time. Then the cheapest big win: a template repository (board, origin, clone) made once per test binary and copied for each test (cp -c on macOS clones without copying, plain copy elsewhere), with paths inside git config rewritten. Every test keeps its own folder, and what it checks does not change: no test is dropped, merged or weakened. Say in the note which tests still take over 3 s and why. If half is not reached, stop and tell me what is left instead of cutting tests. engineer.md: one sentence replaced in step 2, not a line added. push nothing to ci/ branches.


check 1: engineer.md 1875 -> 1831 bytes; step 2 and the Before-landing pretest clause reworded, no line added; ee37e8bec text, a4491d42d TestEngineerTextSaysByHandVersusPretest (green); team pkg ok
## History
- 2026-12-23T04:18 todo -> doing/active (take)
