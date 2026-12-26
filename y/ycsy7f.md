---
id: ycsy7f
title: "Fix lines join commands with \u0026\u0026, which Windows PowerShell 5.1 lacks"
state: "doing"
type: feature
priority: ""
assignee: ["sheep"]
labels: []
rank: "zzzzzzzzzzzt"
created: 2026-12-25
updated: 2026-12-25
doing_since: "2026-12-26T01:18"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["sheep"]
---

## Goal
Every fix line hug prints on Windows runs as pasted in the shell it is written for.

## Purpose
Found in the review of hyexyj 2026-12-26: about 20 fix lines join commands with && (gitbranch.go, unborn.go, cli/setup.go, cleanup.go and others); hyexyj changed only the remembered-check line.

## Principle
One joining function beside shellquote.Quote, not a special case per line. A failed first command must still stop the second. After hyexyj.

## Details
git grep '&& (hug|git|rm|cd)' in non-test Go files. PowerShell 7 has &&, 5.1 does not, and shellquote.Current() cannot tell them apart. Lines using rm, mv or printf need their own look.

## Depends on

## Acceptance
- [ ] A Windows test runs a joined fix line in Git Bash, pwsh 7 and PowerShell 5.1: both commands run, and a failing first one stops the second
- [ ] A repository check fails on a printed command that joins with && outside the shared function

## Sessions
- 2026-12-26T01:18 session pig:01a2b0bc-d22d-70aa-8083-319c492f9876 by sheep from pig:hug-base-engineer-87371345

## Notes


## History
- 2026-12-26T01:18 todo -> doing/active (take)
