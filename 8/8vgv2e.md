---
id: 8vgv2e
title: "What a pig session learned becomes memories when it is compacted"
state: todo
type: feature
priority: "high"
assignee: []
labels: ["mem", "pig", "team"]
rank: "zzzzzzzzzzzm"
created: 2027-01-02
updated: 2027-01-02
parent: "gegp1a"
---

## Goal
At a compaction, what other agents will need becomes memory by itself; what only this conversation needs stays in its files.

## Purpose
Jørgen, 2 January 2027: 'it should automatically form memories as well. We have to think about the memory support for this because some things should just be part of the old conversation and some things should become memories.'

## Principle
Few and true beats many: a memory costs every later agent. What the board or the docs already say is not a memory.

## Details
TODAY (read by crab): hug mem capture makes memories from a transcript, but its adapters are only stdin and jcode (hug mem capture --help). So pig's sessions, where the whole team works now, form none by themselves; only what an agent writes with memory_remember. capture already has what is needed after the candidates: duplicates, conflicts, trivial ones refused, an audit (muninn/README.md 'Automatic capture', muninn/docs/CAPTURE.md).
THE SORTING, a proposal: the fork that is asked at the compaction (jfhtt5) gets one more question: 'What did you learn here that an agent who never saw this conversation would need, in another task or later, and that is not on the board or in the docs? At most five; none is a good answer.' Each with its evidence (the person's words or the command that showed it) and its type (rule, preference, fact). The candidates go through capture's own gate, not a second one.
NOT MEMORY: the state of a task, a number measured today, what was tried and failed in this one task (file and board), anything secret.
WHO CHECKS: to be settled: saved at once with source 'compaction' and undoable, or queued for the foreman. His live memories are not touched in the trial: --dry-run only. Recall itself is not changed.
AFTER the design of jfhtt5; first a free or cheap trial on old sessions.

## Depends on

- jfhtt5
## Acceptance
- [ ] Trial with --dry-run on at least 6 real pig compactions: each candidate judged useful, already known, or wrong; Jørgen sees the list
- [ ] Test: a compaction of a member's pig session gives its candidates to capture's gate; a failure never hinders the compaction
- [ ] Test: nothing that stands on the task or in the docs is saved; none is a valid answer
- [ ] @jhf: the memories of one week are ones he would keep

## Notes
