---
id: qdxpch
title: "hug team fork leaves the caller's HUG_USER in the member's environment"
state: todo
type: feature
priority: "high"
assignee: ["hugr"]
labels: ["cost","team"]
rank: "zzzzzzzzzzqv"
created: 2026-12-11
updated: 2026-12-11
parent: "ezjqqz"
---

## Goal
A forked member's environment holds exactly one HUG_USER: its own name.

## Purpose
Live probe 2026-12-11 18:25Z: the probe pig's env had HUG_USER=crab (inherited) and HUG_USER=probe (appended); hug task take inside it saw crab.

## Principle
A member is only ever itself.

## Details
huginn/internal/team/team.go builds env by appending HUG_USER=NAME (and HUG_TEAM_*) to os.Environ(); drop any existing HUG_USER/HUG_TEAM_* first. For: mechanic.

## Depends on

## Acceptance
- [ ] A test: with HUG_USER=x in the caller, the fork's env has one HUG_USER, the member's name

## Notes

crab: goes with kt4t3j, same branch.
