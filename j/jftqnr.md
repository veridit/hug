---
id: jftqnr
title: "scripts/ci-goldens.sh looks in the wrong folder since the tmux tests moved"
state: todo
type: bug
priority: "medium"
assignee: []
labels: ["test"]
rank: "zzzzzzzzzzzj"
created: 2027-01-02
updated: 2027-01-02
---

## Goal
A screen that CI found changed can be taken over from CI's log again, by hand and by hug land.

## Purpose
2 January 2027: the land of evkbvm was lost to one stale golden; hug land said 'regenerate was tried once and changed nothing'.

## Principle
The test and the script read the path from one place.

## Details
The tests in huginn/internal/tui/tmux print 'golden drift ../testdata/tmux/140x40-no-color/help.txt' (relative to their own package); the script puts huginn/internal/tui/ before it and says 'is not in this tree ... wrote nothing'. crab's way round: sed the log 's#golden drift ../testdata/#golden drift testdata/#', then --log FILE: worked. Also: 'wrote nothing' ended in hug land's line as 'changed nothing': say the reason there.

## Depends on

## Acceptance
- [ ] Red test with a log line as the tmux package prints it
- [ ] hug land's message names why nothing was regenerated

## Notes
