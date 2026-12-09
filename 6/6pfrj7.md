---
id: 6pfrj7
title: "An agy-started hug mcp never reloads into a new hug while idle"
state: "doing"
type: bug
priority: "high"
assignee: ["ant"]
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-09
updated: 2026-12-09
doing_since: "2026-12-09T12:59"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
A hug mcp that Antigravity started reloads into the installed hug within a minute of a brew upgrade, like jcode's do.

## Purpose
rvb3j5 check 3 review 2026-12-09 09:02Z: pid 95773 (hug mcp under agy 95717, conversation f78bf129, started 12-08 19:24) still runs the removed hug 5 h after v0.7.139 and through v0.7.137, while 8 jcode-started mcps of the same age reloaded. Jørgen's agy agents then run old hug code (old msg/name rules) with no sign.

## Principle
Reproduce with a real agy -p first, find why idleCheck never reloads (cmd/hug/reload.go:326: a request left in r.inflight, a partial message, or a rejected probe), fix that cause; no timeouts or retries.

## Details
Leads: idleCheck returns early when len(r.inflight) > 0 or partial is non-empty, so a request agy never completes or cancels (notifications/cancelled not clearing inflight?) would block reload forever. Or the probe failed once and r.rejected pins the old file. agy does not log hug mcp's stderr (cli-*.log has no 'hug mcp:' lines), so the test must capture stderr itself. Do not signal or kill 95773 on Jørgen's machine; repro in a scratch agy.

## Depends on

## Acceptance
- [ ] A scratch agy -p session's hug mcp, after its binary is replaced, runs the new hug within 60 s (test or scripted repro, output in a note)
- [ ] The cause is named with file:line and a test that fails first on it
- [ ] After the next release, hug version --running shows no agy-started mcp on an older hug after 2 minutes (crab, noted)

## Notes


## History
- 2026-12-09T12:59 todo -> doing/active (take)
