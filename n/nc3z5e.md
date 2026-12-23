---
id: nc3z5e
title: "hug land blames the branch when its own folder was emptied"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzy"
created: 2026-12-22
updated: 2026-12-22
parent: "g681hf"
---

## Goal
A land whose replay folder lost files says so, rebuilds it and runs the macOS tests again; it never tells a worker to fix a branch for it.

## Purpose
On 2026-12-23 the land of awqd2c hthb2n k2kvm6 stopped with exit 127, 'sh: scripts/ci-local-macos: No such file or directory'. The script is in the land commit 658cbd787cf4, and pretest had run from the same folder. A second hug land on the same commit found it. The land lost a turn and its fix: line told us to change good branches.

## Principle
Compare the folder with the land commit when a local run fails; do not guess from the exit code. A test that really fails is never rerun.

## Details
huginn/internal/land/macos.go runNiced, startMac, macDecide. After a failed local run: git status --porcelain and rev-parse HEAD in the replay folder; missing or changed tracked files, or a folder that is gone, is the land's own problem. Who emptied it is NOT known: no command of crab, koala or goat did it in that minute by their session logs; both members had a pretest running.

## Depends on

## Acceptance
- [ ] A test empties the replay folder before the macOS command starts: the land says which files were gone, rebuilds the folder at the same commit and goes on to land
- [ ] A test where the macOS command fails with the folder whole: refused as today, run once
- [ ] Emptied twice: the land stops, names the folder and gives a fix: that is hug land again, not a branch change

## Notes
