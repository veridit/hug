---
id: z5v6fs
title: "After brew upgrade, pig keeps running hug's old extension"
state: todo
type: feature
priority: "high"
assignee: ["hugr"]
labels: []
rank: "zzzzzzzzzzvv"
created: 2026-12-11
updated: 2026-12-11
parent: "ezjqqz"
---

## Goal
A brew upgrade of hug brings pig onto the new hug extension without a manual step, or says so loudly at the next pig start.

## Purpose
2026-12-11 14:48Z: v0.7.146-148 shipped compaction (atbme8) and restart (snn616) in hug's PiG extension, but pig still loads the 2026-12-08 copy (muninn/pig-extension/985c686099a8); hug upgrade reports 'PiG extension is stale'. No team compaction has run since the release.

## Principle
A release is not live until what users run has it; verify the effect, not the publish.

## Details
Options: hug installs the matching extension on its first run after an upgrade (it already knows it is stale); or the extension checks hug's version at load and warns in the session. scripts/release should check 'hug upgrade' reports no stale extension after brew. Also seen: the Antigravity hook in ~/.gemini/config/hooks.json points at /Users/jhf/.jcode/scratch/hugr/live2/../bin/hug, a scratch build: live configs must never point at scratch builds.

## Depends on

## Acceptance
- [ ] After brew upgrade, the next pig start loads the new extension (test or live note)
- [ ] scripts/release fails if hug upgrade still reports a stale extension after brew

## Notes

crab 06:23 evidence: after v2612.0.17 (pg9hn8 changes the extension), hug apps install prints 'PiG extension stale ... (an older hug's extension: ...)' and 'next: restart any app that was just updated'; cat and jaguar keep the v2612.0.16 extension until their pig restarts.
