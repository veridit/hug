---
id: cd9ydt
title: "scripts/release retries brew when the formula lags the tag"
state: todo
type: bug
priority: "low"
assignee: []
labels: ["plan","land","paper-cut"]
rank: "00000003"
created: 2026-12-21
updated: 2026-12-21
parent: "g681hf"
---

## Goal
scripts/release ends with hug version printing the new version, retrying brew update and upgrade while the tap lags the tag.

## Purpose
v2612.0.17 (06:13): release.yml succeeded, brew upgrade still found 2612.0.16, the script died 'hug version does not print 2612.0.17'; a manual brew upgrade a few minutes later got .17.

## Principle
Bounded retries (e.g. 4 x 30 s), then the same die with its fix: line; never loop without end.

## Details
scripts/release:108-112.

## Depends on

## Acceptance
- [ ] test-land.sh: with a fake brew that serves the old version twice, release retries and ends 'hug version prints X: released'

## Notes
