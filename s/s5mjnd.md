---
id: s5mjnd
title: "Release v0.7.119: memory saves no longer wait on a reindex"
state: "done"
type: feature
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzx9"
created: 2026-11-29
updated: 2026-11-29
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-07T15:59"
---

## Goal
Jørgen notices no memory tool hanging or timing out while hug reindexes, over a week on v0.7.119.

## Purpose
One release, one question: t0qap9 shipped alone.

## Principle
One question per shipped release, asked here only.

## Details
Shipped: t0qap9 (dolphin, ea3ba3d9, CI 46211198250 8/8; main 574d81cb; release.yml 46218748320; brew hug v0.7.119). Measured on a copy of a large store: a full reindex held the write lock 575.6 s in one stretch on v0.7.118; on v0.7.119 the longest hold is 2.5 s, and a waiting remember got in within 2.6 s (8302 waits, none over 5 s). A remember indexes only what it wrote. Neighbour lists and topic groups are byte-identical to before.

## Depends on

## Acceptance
- [x] Jørgen sees no hug memory call hang or time out during a reindex for a week on v0.7.119

## Notes


check 1: Jørgen 2026-12-07 14:59Z: none (no hug memory call hung or timed out in the week on v0.7.119).
Reflection (open, 2026-12-07, crab): nothing: a dated one-week question with a one-word answer form got 'none' back.
## History
- 2026-11-29T04:16 todo -> doing/active (take with rvb3j5)
- 2026-11-29T04:16 doing/active -> doing/waiting (ask jhf after 2026-12-06)
- 2026-12-06T17:26 doing/waiting -> doing/asked (woke: the date 2026-12-06 has come, asked jhf); was waiting_ask_check: 1; waiting_ask_for: jhf; waiting_ask_what: v0.7.119 has been installed a week. Did any hug memory call (remember, search, or a slow prompt) hang or time out in that time? Reply 'none', or roughly when it happened.; waiting_asked_by: crab; waiting_on: the date 2026-12-06, then ask jhf; waiting_since: 2026-11-29T04:16; waiting_until: 2026-12-06
- 2026-12-07T15:59 answered asked (check 1), by jhf, for crab (doing/asked -> doing/active):
  > v0.7.119 has been installed a week. Did any hug memory call (remember, search, or a slow prompt) hang or time out in that time? Reply 'none', or roughly when it happened.
  none
- 2026-12-07T15:59 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-07T15:59 answer 1 acknowledged by crab
- 2026-12-07T15:59 crab read the answer: hug task check s5mjnd 1 "Jørgen 2026-12-07 14:59Z: none (no hug memory call hung or timed out in the week on v0.7.119)."
- 2026-12-07T15:59 doing/active -> done (done); was doing_since: 2026-11-29T04:16; doing_with: rvb3j5
