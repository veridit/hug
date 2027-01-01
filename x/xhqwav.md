---
id: xhqwav
title: "On battery, a land gives GitHub time to start the macOS tests"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzy"
created: 2027-01-01
updated: 2027-01-01
---

## Goal
On battery a land lets GitHub run the macOS tests when it starts them within five minutes, and runs them here only after that.

## Purpose
The last three lands each ran two or three macOS shards on Jorgen's laptop, about 10 minutes each, because hug asks for GitHub's jobs seconds before they start. In run 53095006772 GitHub started all three 14 seconds after the run was made.

## Principle
Every test still runs on the exact commit that lands; only where it runs changes. On mains power nothing changes.

## Details
huginn/internal/land/macos.go planMac: a job with no step counts as not started at once. On battery (pmset -g batt: 'InternalBattery' with a draining state; note that macOS says 'charging' on a weak charger while the charge falls, so read the current's sign, ioreg AppleSmartBattery InstantAmperage) wait up to 5 minutes from the run's creation before running a shard here. Say it on a progress line.

## Depends on

## Acceptance
- [ ] Test: on battery, jobs with no step 1 minute after the run was made: no shard runs here; after 5 minutes it does
- [ ] Test: on mains power the plan is as before
- [ ] Test: a weak charger that lets the battery fall counts as battery
- [ ] A land on battery leaves the macOS tests to GitHub, seen in its log

## Notes

crab, 1 January 02:03: on hold with all local tests until orangutan says Seid's gate31 has ended (msg v8xj2t).
