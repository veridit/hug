---
id: f39nqe
title: "A member stopped by a network error resumes by itself"
state: todo
type: feature
priority: "medium"
assignee: []
labels: ["team"]
rank: "zzzzzzzzzwxh"
created: 2026-12-18
updated: 2026-12-18
parent: "g681hf"
---

## Goal
A member whose turn ends on a network error is woken to continue once the network is back

## Purpose
2026-12-18 ~13:50-14:18Z: wren's pig turn ended with 'Retry failed after 3 attempts: Connection error.: getaddrinfo ENOTFOUND api.anthropic.com' and sat idle 28 minutes mid-amend on bz2ae8; it resumed only when crab sent a msg.

## Principle
Detect, don't guess: the PiG extension sees the turn end with an error; it retries the wake with backoff until a request succeeds, at most N times, then tells the foreman. No change to how pig retries inside a turn.

## Details
Related: snn616 (member restarts from role base when a task ends), mmmpk9 (a review request wakes a live reviewer).

## Depends on

## Acceptance
- [ ] Test with a fake provider that fails then recovers: the member gets a continue message after recovery, once
- [ ] After N failed wakes the foreman gets one hug msg naming the member and the error

## Notes
