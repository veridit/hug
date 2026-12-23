---
id: 8fj2jx
title: "Memory lookups hide the real error behind 'no visible memory'"
state: todo
type: bug
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzv"
created: 2026-12-23
updated: 2026-12-23
---

## Goal
A lookup that fails for another reason than not found or hidden says that reason.

## Purpose
TestPhysicalSourceBoundaryResolverAndForget/client failed once on the busy Mac (horse's pretest of p6t4r8, 2026-12-23 08:15Z) with 'visible=true err=no visible memory', and 60 repeats were green. Nobody can tell a busy database from a hidden memory, in the test or for a user.

## Principle
A hidden memory still reads exactly like one that does not exist: no message may reveal that it is there. Every other error (database busy, unreadable, ambiguous among visible ones) is named, with a fix: line.

## Details
muninn/internal/app/binding.go ResolveAll: units, err := a.DB.ResolveAll(ref); any err becomes 'no visible memory'. store's ResolveAll gives a plain fmt.Errorf for not found and for ambiguous, so give those a type first. An ambiguous prefix counts hidden rows too: with a hidden memory sharing the first 4 characters, a visible one is refused; look among the visible ones. The same pattern is at binding.go 566 to 595. The test should print the wrapped error.

## Depends on

## Acceptance
- [ ] Test: a database error in a lookup is named, not 'no visible memory'
- [ ] Test: hidden and absent give the same words
- [ ] Test: a short id shared by a visible and a hidden memory resolves to the visible one, and says nothing of the other

## Notes
