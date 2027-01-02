---
id: 8ae6df
title: "After a release the person is asked with steps, and only when he has the version"
state: "doing"
type: bug
priority: ""
assignee: ["badger"]
labels: []
rank: "zzzzzzzzzzzu"
created: 2027-01-01
updated: 2027-01-01
budget: "4.00"
doing_since: "2027-01-02T01:40"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["badger"]
---

## Goal
A check that waited for the release reaches the person as a question he can follow, when the released version is installed.

## Purpose
v2701.0.1, 1 January: hug asked Jørgen three checks by their raw text at 20:11, four minutes before brew had the version; one named a task that is closed (ysct15 check 4, 'link dependency 74ct finds hd74ct'). The foreman withdrew and rewrote all three.

## Principle
The task's agent or the foreman writes the question before the release; the release sends it. A check with no written question goes to the foreman, never raw to the person.

## Details
huginn/internal/task/afterrelease.go: the release asks q.For with the check's text. scripts/release runs it at the tag, not after the install.

## Depends on

## Acceptance
- [x] Test: a check with a prepared question is asked with that text after the release; one without goes to the coordinator
- [ ] Test: nothing is asked before the installed version is the released one

## Sessions
- 2027-01-02T01:40 session pig:01a2d392-f642-75ca-857b-83f2be175617 by badger from pig:hug-base-engineer-a0e09786

## Notes


check 1: TestReleaseAsksThePersonWithThePreparedQuestion (note 'question for check N: text', later lines indented; asked_what is that text) and TestReleaseWithoutAQuestionGoesToTheCoordinator (asked of crab, with the fix 'hug task ask ID --to jhf --check 3') green; red at f0909d394 (asked jhf the raw check). Mutant prepared off fails both
## History
- 2027-01-02T01:40 todo -> doing/active (take)
