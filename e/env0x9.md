---
id: env0x9
title: "A task that waits for the next release is not called forgotten"
state: todo
type: bug
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzz"
created: 2027-01-01
updated: 2027-01-01
budget: "2.50"
---

## Goal
hug team run lets a landed task that waits on the next release rest, and pokes nobody about it.

## Purpose
1 January, messages 9hxb13 and xhg22f: sheep was poked, then the foreman told, about d45avf and 7df33r: 'its wait is over: the wait names nothing hug can see pending'. Both had just landed and waited for the release, as they should.

## Principle
An alarm means somebody must act. The release itself ends this wait (afterrelease.go).

## Details
huginn/internal/team/liveness.go waits(): no wait line and no date counts as over. task.LandWaitOn ('the next release', huginn/internal/task/afterrelease.go:268) is a wait hug itself writes and ends; treat it as live. Look for the same in the pig extension's pokes (huginn/piginbox).

## Depends on

## Acceptance
- [ ] Test: an idle member whose landed task waits on the next release is not poked, and the foreman hears nothing
- [ ] Test: a wait with free text that names nothing is still told, as today

## Notes
