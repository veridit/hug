---
id: zmqwae
title: "Release v0.7.123: notifications reach the session's own jcode daemon and PiG"
state: todo
type: feature
priority: ""
assignee: []
labels: []
group: ""
rank: "zzzzzzzzzzzr"
created: 2026-12-07
updated: 2026-12-07
design_for: "jhf"
design_since: "2026-12-07T00:11"
design_asked_by: "crab"
design_question: "Should hug apps install the PiG extension for you (pig install of hug's pig/hug), or will you load it yourself with pig -e?"
stage: "design"
---

## Goal
Jørgen confirms on his machine that hug's notifications reach this jcode crab and a PiG session, and says how the PiG extension gets loaded.

## Purpose
1n8qd7 shipped in v0.7.123 (main 7cacd151, release.yml 47713903261); the PiG extension is loaded by hand today with pig -e <repo>/pig/hug.

## Principle
Automatic over configured, and never change Jørgen's PiG setup without his yes.

## Details
Worker kitten's question: should hug load the PiG extension for him (hug apps running pig install of hug's pig/hug), or will he load it himself with pig -e? brew ships the hug binary only, so the extension source is in the repo today.

## Depends on

## Acceptance
- [ ] Jørgen answers: hug apps installs the PiG extension, or he loads it himself

## Questions
- 2026-12-07T00:11 question 1 by crab to jhf (check 1):
  Should hug apps install the PiG extension for you (pig install of hug's pig/hug), or will you load it yourself with pig -e?

## Notes


## History
- 2026-12-07T00:11 todo -> todo/design (ask)
