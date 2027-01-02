---
id: wavzj5
title: "team test TestAFailingRunBringsTheWindowBackWithoutAKey flaked once under load"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzv"
created: 2027-01-02
updated: 2027-01-02
---

## Goal
The test in huginn/internal/team/host_zrym8c_test.go passes under load, or says why it waits.

## Purpose
It failed once in a loaded pretest and blocks a green run.

## Principle
Find the wait first; no raised timeout, no retry.

## Details
Seen at d5954c1d8 in scripts/pretest on a loaded Mac (CPU idle 10-27%): host_zrym8c_test.go:476: waiting for done-1: signal: killed after 32.8 s; the window showed 'building base hug-base-engineer-6584b319 (no base yet for these inputs)' then 'hug team: building the engineer base failed (exit status 1)'. Alone, go test -count=3 -run that test passes in 1.2 s. So the run started building a base image: the test may reach a real base build when its inputs have no cached base.

## Depends on

## Acceptance
- [ ] The test does not build a base (or names what it waits for), and passes 3 times in a row with the machine loaded

## Notes
