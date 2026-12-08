---
id: 6stht9
title: "hug apps installs hug's PiG extension when PiG is present"
state: "doing"
type: feature
priority: ""
assignee: ["jcode-6stht9"]
labels: []
rank: "zzzzzzzzzzzr"
created: 2026-12-07
updated: 2026-12-07
doing_since: "2026-12-08T01:09"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
hug apps install puts hug's PiG extension in place where pig is installed, and hug apps shows its status.

## Purpose
Jørgen 2026-12-07 14:35Z on zmqwae: yes, hug apps should also install the PiG extension when applicable.

## Principle
Automatic over configured: only when pig is on PATH; idempotent; keeps other extensions; never touches config when pig is absent.

## Details
The extension source is pig/hug in the repo (1n8qd7, ajfy9q); brew ships only the hug binary, so the worker must decide how the extension reaches the user's machine (embed the source in the binary and write it out, or a release asset) and how pig loads it (pig install <path>). Status ok/missing/stale like other apps targets.

## Depends on

## Acceptance
- [ ] hug apps lists the PiG extension with status ok/missing/stale; hug apps install installs it via pig's own install, once, keeping other extensions (test with a temp HOME and a fake pig)
- [ ] with pig not on PATH, hug apps install leaves PiG alone and says why
- [ ] a real pig run after hug apps install in a temp HOME gets recall from the extension (excerpt noted)

## Notes


## History
- 2026-12-08T01:09 todo -> doing/active (take)
