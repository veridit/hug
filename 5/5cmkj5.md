---
id: 5cmkj5
title: "A clean /reload drops a name given with hug msg name"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzy"
created: 2026-12-11
updated: 2026-12-11
parent: "ezjqqz"
---

## Goal
A PiG session named with hug msg name keeps that name across /reload.

## Purpose
finch's 0971dm APPROVE (ye2c2c, 2026-12-11 01:02Z): after a clean /reload the name is gone; HUG_USER members are not hit.

## Principle
A name belongs to the session, not to one extension cell's life.

## Details
For: mechanic. Same area as cdna1t (wren: who/delivery read the live record's name).

## Depends on

## Acceptance
- [ ] A test: name, /reload, the name still resolves to the session

## Notes
