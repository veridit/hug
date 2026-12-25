---
id: 8vw5fy
title: "Defects waived as known-red keep pushing until fixed"
state: todo
type: feature
priority: ""
assignee: []
labels: ["team","plan"]
rank: "00000000000a"
created: 2026-12-25
updated: 2026-12-25
parent: "g681hf"
---

## Goal
A defect parked as known-red or pre-existing keeps coming back to an agent as its next step, until it is fixed.

## Purpose
Jørgen 2026-12-25 16:08Z, on four Seid epics that each got a 'Bounded-memory & zero-waiver gate' as acceptance text: 'And this is a failure of poking - I.e. of the automated guidance of a harness to ensure quality of work - and to push trough.' An agent told to stop waiving defects wrote the ban into more tasks. Nothing pushed anyone to fix one.

## Principle
The harness pushes, not more text: hug reads the lists itself, with no model call. A waiver is an open piece of work with an owner, or it is refused. Each project names its own list files; hug knows no Seid paths. A poke names one defect and one command, is logged with what followed (g681hf check 3), and stops when it leads to nothing. Design first.

## Details
Measured read-only in Seid's checkout 2026-12-25: 8 rows left in the parity, runtest and Perceus known-red lists point at 7 tasks (30z20h, be369v twice, btbrtc, 026bax, t2yt5b, 7gbsd8, 3bf2se); all 7 are todo with nobody assigned. Row btbrtc also names pkys6b, which is dropped. The Linux nightly list has 206 rows, all owned by b6ezs6: todo, nobody, last updated 2026-11-16. The other known-red lists are empty, so the lists do get emptied when someone works on them. Proposal: (1) hug.toml names the list files and how a row names its task. (2) hug reports rows whose task is missing, dropped, done or has no assignee. (3) Those tasks go ahead of new features in hug task next. (4) An epic is not done while a row belongs to it or its children. (5) An idle agent holding such a task is poked with the row and the command that shows it red.

## Depends on

## Acceptance
- [ ] A design note answers: how a project names its lists, what counts as moving, when the poke fires and when it gives up; approved by the coordinator
- [ ] On a test board, a listed defect whose task is dropped, done, missing or unassigned is reported with a fix line
- [ ] On a test board, hug task next offers a listed defect's task before a new feature, and done on its epic is refused while the row stands
- [ ] Live in one project: an idle agent is poked with one listed defect, and the log shows what followed

## Notes
