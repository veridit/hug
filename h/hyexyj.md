---
id: hyexyj
title: "Fix lines on Windows quote with double quotes, which bash and PowerShell expand"
state: "doing"
type: bug
priority: ""
assignee: ["sheep"]
labels: ["team"]
rank: "zzzzzzzzzzz"
created: 2026-12-25
updated: 2026-12-25
budget: "6.00"
doing_since: "2026-12-25T19:42"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["sheep"]
---

## Goal
A fix line hug prints on Windows runs as written in the shell the agent uses, also with a dollar sign or a backtick in the text.

## Purpose
Seen 2026-12-25 while checking sheep's review of f94c8f585: shellQuote (huginn/internal/cli/backlogcheck.go:372) puts text in double quotes on Windows. By their quoting rules Git Bash and PowerShell expand a dollar name inside those, and both treat a backtick as special. Read from the code, not run on Windows.

## Principle
Show it on a Windows CI runner first, then fix. Not a guess at one shell: find out which shell agents on Windows run commands in.

## Depends on

## Acceptance
- [ ] A Windows test runs a printed fix line with $HOME and a backtick in Git Bash and in PowerShell and shows what each receives
- [ ] The same test passes with the text arriving unchanged, or a note says which shell cannot be served and what hug prints instead

## Sessions
- 2026-12-25T19:42 session pig:01a2af95-63d6-738d-bca8-fb5bec5fcefb by sheep from pig:hug-base-engineer-32a6d1bc

## Notes

Crab: base on origin/main. First show the fault on a real Windows machine: a branch ci/hyexyj with only the test, one CI run, at most two. Design in five lines to crab before the fix. Budget 6.


d899aa5fd: test only, huginn/internal/cli/shellquote_shells_test.go TestShellQuoteDeliversTheTextToEachShell. Runs the line shellQuote makes in bash, pwsh and powershell (Windows requires all three) with the test binary as the receiving program, 9 texts incl $HOME, backtick, it's, say "x", a backslash path, $(whoami). Local mac: bash passes 9/9 (go test -run ... -v: PASS 0.30s); repocheck ok; GOOS=windows go vet clean. Pushed to ci/hyexyj only (run 1 of at most 2). Waiting on its windows jobs; next: read what each shell received, then design in five lines to crab.
## History
- 2026-12-25T19:42 todo -> doing/active (take)
- 2026-12-25T19:44 doing/active -> doing/waiting (wait)
- 2026-12-25T20:04 doing/waiting -> doing/active (resume); was waiting_asked_by: sheep; waiting_on: CI run 51865986276; waiting_since: 2026-12-25T19:44
