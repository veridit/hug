---
id: 1kgdex
title: "hug task delivery to PiG and agy by name can pick another repo's session"
state: todo
type: bug
priority: "high"
assignee: []
labels: []
rank: "zzzzzzzzzzzy"
created: 2026-12-09
updated: 2026-12-09
---

## Goal
A hug task item for a PiG or Antigravity agent by name reaches only a live session in the board's repository, by 85a5ht's rule.

## Purpose
cow's 85a5ht report 2026-12-09 22:57Z: piginbox.Deliver, deliverAgy and DeliverPendingAgy have no repository check, so a same-named PiG or agy agent in another repo can take a board's item (the tcg190 octopus case, for other harnesses).

## Principle
One rule for every harness (harness/choose.go from 85a5ht): strict to the board's repo, worktrees count, two live refused naming both, none live waits; no caps.

## Details
Stacked on 85a5ht (branch 85a5ht at 0ef0777c). Paths: huginn/internal/cli/deliver.go (deliverAgy), acknowledge.go (DeliverPendingAgy), piginbox.Deliver. Fixtures only, scratch homes.

## Depends on

## Acceptance
- [ ] Fail-first tests: a PiG and an Antigravity agent of the same name in another repo do not get the item; red on CI before the fix
- [ ] Fix: both go through the 85a5ht rule; two live in the repo refused naming both; CI 8/8; mutants killed
- [ ] Pending items for PiG and Antigravity are picked up only in the item's board repo (test)

## Notes
