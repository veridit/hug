---
id: 1szqpb
title: "A running hug team run puts an older PiG extension back"
state: todo
type: bug
priority: "high"
assignee: []
labels: ["team"]
rank: "zzzzzzzzzzzz"
created: 2026-12-24
updated: 2026-12-24
---

## Goal
Starting or refreshing a member never replaces hug's PiG extension with an older one.

## Purpose
Seen 2026-12-24: v2612.0.37 with the new widget was installed at 22:58Z. At 23:18:48Z sheep's hug team run, started before the release, gave sheep a fresh session and first installed its own older extension for every pig on the Mac. The new sheep session has no widget, and hug apps said stale.

## Principle
Newer wins. A hug that finds an extension from a newer hug leaves it. A long-running hug team run uses the installed hug for each new session, not the one it was started with.

## Details
Fork in huginn/internal/team/team.go:330 calls InstallPigExt, which treats any other version as stale (inspectPigExt, cmd/hug/apps_pigext.go). The folder name is a content hash, so which one is newer is not known today. The way out may be to write the hug version beside the copy, or to let hug team run start its new sessions through the installed hug. Same family: hug mcp already restarts itself after an upgrade.

## Depends on

## Acceptance
- [ ] Test: an older hug finds the extension of a newer hug and leaves it, in hug team run and in hug apps install without a force flag (red first)
- [ ] Test: a hug team run started before an upgrade gives its next fresh session the installed hug's extension
- [ ] Test: a really older extension is still replaced

## Notes
