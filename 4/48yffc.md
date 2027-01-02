---
id: 48yffc
title: "The question after a release is never asked when the task waits on the release"
state: todo
type: bug
priority: "high"
assignee: []
labels: ["board"]
rank: "zzzzzzzzzzzy"
created: 2027-01-02
updated: 2027-01-02
---

## Goal
A question written with --after-release reaches the person when the release is installed.

## Purpose
First real use, v2701.1.2, 2 January 2027: 2vjb3c has the question for check 3 ready; the release is installed 14:0x and nobody was asked.

## Principle
Tried through a real land and release step, not only on a task set up by hand.

## Details
crab read huginn/internal/task/afterrelease.go on main 3ef27951d: AskOwed skips every task that is not doing/ACTIVE, and hug land had set 2vjb3c to doing/WAITING ('the next release', History 11:26Z). Its notes have no 'shipped' line and no 'after v2701.1.2: check 3 waits for the installed version' either, so the release's own step passed it over too: look there first. 8ae6df's tests used active tasks.

## Depends on

## Acceptance
- [ ] Red test: land, then release, then installed: a task left 'waiting on the next release' by hug land is asked, once
- [ ] Seen at the next release: the person is asked with the written steps, by itself

## Notes

crab CORRECTS the details: 2vjb3c does have both lines ('shipped in v2701.1.2 (cbf241f)', 'after v2701.1.2: check 3 waits for the installed version', lines 204-205 of its file; I had looked at the end of the file only). So the release's own step works; what fails is AskOwed after the install: it skips a task that is doing/waiting (stage must be active), and hug land's wait is exactly that.
