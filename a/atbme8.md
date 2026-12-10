---
id: atbme8
title: "Team pig sessions compact at about 150k tokens"
state: "doing"
type: feature
priority: "high"
assignee: ["hugr"]
labels: []
rank: "zzzzzzzzzzzy"
created: 2026-12-10
updated: 2026-12-10
parent: "ezjqqz"
doing_since: "2026-12-10T15:08"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
Every hug team pig session compacts when its context passes ~150k, keeping the last ~30k verbatim; shown working in a session log.

## Purpose
Jørgen 2026-12-10 14:02Z: get spending under control. wren compacted once in 13.5 h, at ~980k; calls above 600k cost $49 of his $86.

## Principle
pig's own compaction settings; no pig changes. Prove the setting loads and fires before relying on it.

## Details
crab wrote /Users/jhf/Projects/hug/.pig/settings.json: compaction enabled, reserveTokens 850000 (1M window - 150k), keepRecentTokens 30000. Findings: 'pig status' in the hug checkout says 'project trust: untrusted (no saved decision ...)', and docs say an untrusted project's file is ignored; -p ignores it without --approve. A probe in scratch/pigcompact1 (reserve 998000, keep 500, haiku, --approve, 3 turns ~4.6k context) wrote no compaction entry: cause unknown. Options: trust the hug project, or put compaction in ~/.pig/agent/settings.json (affects every pig session, seid-lang too: Jørgen decides).

## Depends on

## Acceptance
- [ ] Probe: a scratch pig session with a low threshold writes a compaction entry; the exact setting and trust that made it fire, noted
- [ ] A live team session's log shows a compaction at ~150k

## Notes


## History
- 2026-12-10T15:08 todo -> doing/active (take)
