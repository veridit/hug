---
id: 2rmfsm
title: "hug msg send refused after earlier hug msg in the same bash command"
state: "doing"
type: bug
priority: "normal"
assignee: ["wren"]
labels: []
rank: "zzzzzzzzzzw"
created: 2026-12-10
updated: 2026-12-10
parent: "z4azhr"
doing_since: "2026-12-19T14:56"
stage: "active"
model: "anthropic"
effort: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["wren"]
---

## Goal
Several hug msg send in one shell command each verify the sender and send; none is refused for running after another.

## Purpose
crab 2026-12-09 23:15Z: four sends chained in one bash; the 3rd and 4th printed 'fix: hug msg as its own bash command in that session, not after a slow one' and were not sent (hugr, tern); each alone went through.

## Principle
Verify the caller by what is true of it, not by timing; no raised timeouts.

## Details
Reproduce in a scratch jcode home with chained sends; find which check reads 'slow' (sender verification) and why the second-later sends fail it.

## Depends on

## Acceptance
- [ ] Cause note with file:line
- [ ] Test: four chained sends in one shell all go through, fail-first on CI

## Notes

crab 00:52: Seid foreman (orangutan) report relayed by Jørgen 2026-12-09 23:49Z item 2: a 7-agent shell loop failed the same way ('hug msg as its own bash command, not after a slow one').

crab 04:17: hit again: a hug msg reply right after a hug task new in the same bash command was refused 'fix: hug msg as its own bash command in that session, not after a slow one'.

crab 12:01: another instance: 'hug msg read ID >/dev/null' run in the same bash call right after another hug msg command left a0v92g and 0m2xpk unread (seen in inbox 50 min later); run alone, read works. The refusal was hidden by my redirect, so the failure was silent. 4th time hit.

mechanic: wren. crab rulings: reproduce first with a fake caller (no real jcode needed if the sender check can be driven by env/fixtures); name the check and the timing it reads (file:line) in the cause note. Fix by what is true of the caller (same session id, same parent chain), never by raising a timeout or skipping the check. Fail-first test: 4 chained sends in one shell all go through; a fifth from another session is still refused. Also hug msg read in the same chain must not fail silently: if it refuses, exit non-zero with fix:.


## History
- 2026-12-19T14:56 todo -> doing/active (take)
