---
id: gckywj
title: "Land regenerates goldens a clean replay made stale"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzr"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
---

## Goal
A land whose local check fails only because generated files are out of date regenerates them and goes one more round, with nobody rebasing.

## Purpose
z93kec and 5w34j6 merged cleanly but failed on goldens szmfs9 had changed: two rebases and two new approvals by hand in one night.

## Principle
Judged by result, not by reading test output. Only files hug.toml lists as generated may change. One such round per land. A real failure stops the land as today.

## Details
Split from ta6sha, which does the conflict case and brings [land] generated and regenerate. When a local check ends red: run regenerate once in the replay. It changed listed files only: commit that, cancel the outdated CI run as a red local check does today, push the new land commit and go one more round. It changed nothing, or an unlisted file: stop with today's message, naming the unlisted file. The land note names the files and lines, the whole diff is in the land's log folder. For this repo generated should list the TUI goldens only (huginn/internal/tui/testdata/*.txt and *.ans, and the tmux package's), not **/testdata/**.

## Depends on

- ta6sha
## Acceptance
- [ ] Test: a clean replay whose local check fails until regenerate has run lands in one more round, the note naming the files
- [ ] Test: a local check still red after regenerate, or regenerate changing nothing or an unlisted file, stops the land with main unchanged

## Notes

crab 2026-12-23: hug.toml [land] generated and regenerate are set since 09:04Z (the TUI's expected screens: testdata/*/*.txt and testdata/tmux/*/*.txt, not the boards used as input). Tried on clean main b607f87aa: 0 files changed, 6 min 39 s on the busy Mac at 2 processes. So regenerate only when the replay changed what the screens are made of, not on every land.
