---
id: qznm10
title: "attach and detach take several files: one commit, one note"
state: todo
type: feature
priority: ""
assignee: []
labels: ["board"]
rank: "zzzzzzzzzzzy"
created: 2027-01-02
updated: 2027-01-02
budget: "5.00"
---

## Goal
hug task attach and detach take several names or a pattern and leave one note and one commit.

## Purpose
orangutan, 2 January 2027: a script attached about 750 files to Seid's 0p4m88 with one call and one note each; taking them off again costs as many calls and adds as many notes.

## Principle
The task's owner does it with the tool, nobody edits the branch by hand. What is removed is named, and can be got back from git.

## Details
Measured on Seid's board, read only: 748 files n8gchp__tmp__*, 550 KB in the folder, 750 note lines in a 150 KB task file. detach ID NAME NAME ... and detach ID --match 'n8gchp__tmp__*': says how many and how large, asks at a terminal, needs --yes without one. One note: '748 files removed (n8gchp__tmp__*), in git until COMMIT'. The notes that only say 'file:NAME (...)' for a removed file go with it: --with-notes, never another note. attach ID FILE FILE ...: one note listing them, over about 20 a count and the folder; and a word when one task gets its 50th file.

## Depends on

## Acceptance
- [ ] Test: detach with several names and with --match makes one commit and one note that names the commit that still holds them
- [ ] Test: --with-notes removes only the attach notes of the removed files; every other note is byte for byte the same
- [ ] Test: attach with several files makes one commit and one note
- [ ] Test: without a terminal --match refuses without --yes and says how many
- [ ] orangutan has cleaned 0p4m88 with it

## Notes
