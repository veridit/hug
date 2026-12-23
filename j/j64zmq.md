---
id: j64zmq
title: "A release tests the same code a third time"
state: todo
type: chore
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzs"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
---

## Goal
release.yml goes straight to the build when the tagged commit differs from a fully tested one only in changelog text.

## Purpose
On v2612.0.27 the Test step took 6 min 49 s (06:41:11 to 06:48:00Z), most of the release's time. The parent commit had passed all 18 jobs, and main's CI was testing the release commit at the same time.

## Principle
Never skips a test that has not passed on the same code: anything but yes or text from scripts/ci-tested.sh runs the tests as today, and so does an error. The no-secrets gate always runs.

## Details
release.yml's Test step can ask scripts/ci-tested.sh, as ci.yml does since rcsaf2 (words yes, text, no). It needs fetch-depth 50 and actions: read, and statuses: read once 2x8cw1 is in. Do it after 2x8cw1. TestLines or the wall-clock skips printed by the step must not be relied on elsewhere: check.

## Depends on

- 2x8cw1
## Acceptance
- [ ] A test shows release.yml skips its Test step on yes and text and runs it on no and on an error
- [ ] @crab: the first release after it publishes without the Test step, on a commit whose parent has a green run

## Notes
