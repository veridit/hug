---
id: k9xkvp
title: "hug task note ID - reads the note from stdin, as answer ID - does"
state: "doing"
type: bug
priority: ""
assignee: ["sheep"]
labels: ["plan"]
rank: "00000000000f"
created: 2026-12-25
updated: 2026-12-25
doing_since: "2026-12-25T12:36"
doing_with: "m1t7je"
stage: "review"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["sheep"]
review_by: "crab"
review_since: "2026-12-25T13:58"
---

## Goal
hug task note ID - keeps the text from stdin, so a long note is not saved as a bare dash.

## Purpose
crab 2026-12-25: hug task note qsv5yk - < file said nothing and saved '-'. answer, check, request and resolve read - as stdin, so note is expected to.

## Principle
Same rule and same code as hug task answer ID -. Empty stdin is refused with a fix line and writes nothing.

## Details
Look for other commands that take free text and save a bare '-': ask, drop, wait, strike --reason.

## Depends on

## Acceptance
- [x] Test, red first: note ID - with text on stdin keeps the text verbatim over several lines
- [x] Test: empty stdin is refused with a fix line, and nothing is written
- [x] A note lists each command that takes free text and what it does with -, and those that save a bare dash are fixed

## Notes


At cdb5af4791ddb0c3caa2f3a71f344f03ae94cb49 (branch m1t7je, shared with m1t7je): TestNoteDashKeepsStdinVerbatim red before (note saved '-'), green; empty stdin refused with a fix line, task file unchanged (TestNoteDashWithEmptyStdin...). Survey of text commands with '-' on stdin (scratch test, since removed): ask reads stdin already; wait saved a bare dash: fixed (TestWaitDashReadsStdin; survey showed savedDash=true before). Not surveyed properly: strike --reason, drop, review, design, done: my arguments were refused (exit 2 / unknown flag), so I cannot say what they do with '-'. Ran: textin, msg (whole), repocheck, cli -run Note|Answer|Ask|Help|Request|Resolve|Check|Wait|PersonQ. Not run: whole cli.
check 1: TestNoteDashKeepsStdinVerbatim at cdb5af4791ddb0c3caa2f3a71f344f03ae94cb49
check 2: TestNoteDashWithEmptyStdinIsRefusedAndWritesNothing at cdb5af4791ddb0c3caa2f3a71f344f03ae94cb49
check 3: refuseDash (cli.go, one place after parse): TestEveryCommandIsInTheDashTable fails for a command missing from dashTable, TestDashInACommandThatDoesNotReadStdinIsRefusedAndSavesNothing: new, done, strike, review, design, set, take, search, dep refuse with a fix and the task file is unchanged; mutant (call disabled) failed 9 rows; at bafad6bfae43b52cbb7760dde356e96ce8609ac5
## History
- 2026-12-25T12:36 todo -> doing/active (take with m1t7je)
- 2026-12-25T13:23 doing/active -> doing/waiting (wait)
- 2026-12-25T13:24 doing/waiting -> doing/active (resume); was waiting_asked_by: crab; waiting_on: a moment: crab approves hptg9a; waiting_since: 2026-12-25T13:23
- 2026-12-25T13:58 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-25T13:58 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T13:58 review 1 acknowledged by crab
