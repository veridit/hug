---
id: yyyy2x
title: "Release v0.7.125: groups are tags; run hug upgrade on the real boards?"
state: "done"
type: feature
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzzi"
created: 2026-12-07
updated: 2026-12-07
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-07T15:38"
---

## Goal
Jørgen decides whether crab runs hug upgrade on the real hug and seid-lang boards, turning groups into tags as tested on copies.

## Purpose
0r39a5 shipped in v0.7.125 (main 7ba06a01); the copies migrated cleanly, the real boards still have group: lines and lint will flag them as old-layout.

## Principle
Never change live data without Jørgen's yes; the copy is the rehearsal.

## Details
Copies (0r39a5 check 5): hug 16 grouped tasks in 9 groups -> 16 tags, files 697 = 697, a second run nothing to do; seid-lang 33 in 5 groups -> 33 tags. Each upgrade is one commit on the board's hug/tasks branch, so it can be reverted.

## Depends on

## Acceptance
- [x] Jørgen answers yes (crab runs hug upgrade on both boards and notes the commits) or no

## Questions
- 2026-12-07T04:28 question 1 by crab to jhf (check 1):
  Shall I run hug upgrade on your real hug and seid-lang boards now (groups become tags, one revertible commit each, as tested on copies)?
  answered 2026-12-07T15:35 by jhf:
    Jørgen 2026-12-07 14:35Z: hug itself should tell the agent, after hug was upgraded, to run hug upgrade on its board, instead of crab asking him and him telling the agent. Make that so, at least for the future.

## Notes


check 1: Jørgen 14:35Z: hug itself tells the agent to run hug upgrade on its board (filed 19z3db); the agent on each board runs it, nobody relays.
hug board upgraded by crab 14:37Z (board coordinator, on Jørgen's ruling that the agent on the board runs it): commit 535b58e3 'hug upgrade: groups become tags in 408 tasks', 16 grouped tasks now carry the tag (checked each), 392 empty group lines removed; hug task lint old-layout findings 11 -> 0. seid-lang is left to its own agent; 19z3db makes hug tell it.
Reflection (open, 2026-12-07, crab): Asking jhf to relay a mechanical step was the wrong path; hug should name it to the agent (19z3db).
## History
- 2026-12-07T04:28 todo -> todo/design (ask)
- 2026-12-07T15:35 answered design (check 1), by jhf, for crab (todo/design -> todo/ready):
  > Shall I run hug upgrade on your real hug and seid-lang boards now (groups become tags, one revertible commit each, as tested on copies)?
  Jørgen 2026-12-07 14:35Z: hug itself should tell the agent, after hug was upgraded, to run hug upgrade on its board, instead of crab asking him and him telling the agent. Make that so, at least for the future.
- 2026-12-07T15:35 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-07T15:35 answer 1 acknowledged by crab
- 2026-12-07T15:36 crab read the answer: hug task check yyyy2x 1 "Jørgen 14:35Z: hug itself tells the agent to run hug upgrade on its board (filed 19z3db); the agent on each board runs …"
- 2026-12-07T15:38 todo/ready -> doing/active (take with n7jbmx)
- 2026-12-07T15:38 doing/active -> done (done); was doing_since: 2026-12-07T15:38; doing_with: n7jbmx
