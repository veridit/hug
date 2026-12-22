---
id: sjcxpj
title: "hug land on a Mac runs the same tests twice: pretest, then the macOS run"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzx"
created: 2026-12-22
updated: 2026-12-22
parent: "g681hf"
---

## Goal
A land on a Mac tests each package once here, and GitHub's run starts at the same time instead of after the pretest.

## Purpose
p9eehn added the local macOS run: every package, on the land commit. scripts/pretest runs a part of the same tests on the same commit just before it, and only then is the commit pushed to CI. The pretest of z31v58 + chevj1 (2026-12-22) had run over 5 minutes before CI could start; droid's own took about 10.

## Principle
A shortcut in waiting, never in testing: every check the pretest makes still runs once on the land commit. A red result still stops the land before main and names the task. Where the macOS run is not used (Linux, Windows, another project), today's order stays.

## Details
internal/land/land.go and macos.go. The macOS run covers all packages, vet, reflow and the pure build. Pretest adds what it does not: scripts/test-land.sh and scripts/test-pretest.sh when scripts change, and the markers and CHANGELOG checks if any (read the script, list them in the note). Idea: push ci/ID-land and start the macOS run at once, run only pretest's extra parts, cancel the CI run when something here is red. Measure one land before and after. First check whether go's test cache already makes the second run cheap: a different worktree path may defeat it. After z31v58, ta6sha and qv0wy1, which change the same code.

## Depends on

## Acceptance
- [ ] Fail-first test: on a Mac the land pushes ci/ID-land before the local tests end, and no package's tests run twice
- [ ] Test: a red local run cancels the CI run, pushes nothing to main and names the task
- [ ] The time of one real land before and after, in a note

## Notes
