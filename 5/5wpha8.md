---
id: 5wpha8
title: "Compact a team session when it goes idle while the cache is warm"
state: "dropped"
type: feature
priority: "high"
assignee: ["hugr"]
labels: ["cost","land"]
rank: "zzzzzzzzzzq1"
created: 2026-12-10
updated: 2026-12-10
parent: "ezjqqz"
dropped_reason: "Does not pay. Replay of 167 logged sessions (note by panda, 2026-12-25): best case saves 2.3 percent of the total, 0.1 percent if the summary costs more than assumed, and costs 23 percent more if the context left after it is 90k instead of 50k."
dropped_at: "2026-12-24T22:24"
---

## Goal
When a member's run ends waiting (CI, review, message) with context over a floor (start 80k), hug compacts it while the cache is warm.

## Purpose
Jørgen 14:33Z go. Compacting while warm costs ~$0.50 at 500k on Opus; resuming then reads ~40k instead of the whole context, cold or warm.

## Principle
Same extension and settings as atbme8 (floor adjustable per model and member, 0 never). Log each with before/after tokens and the gap until the next call, so the floor is tuned from data.

## Details
Data 2026-12-10: wren 48 gaps over 5 min, 45 still warm after; finch 4 cold calls at ~700k cost $14 of $70. Idle = agent_end with the session waiting (hug task wait, CI run pending, or no queued input).

## Depends on

## Acceptance
- [ ] Test: agent_end while waiting and over the floor compacts once; under the floor or not waiting does not
- [ ] A day of logs: each idle compaction's cost vs the saving on the calls after it, noted

## Notes

panda, replay for crab z3jk54 item 1 (no code; script /tmp/panda-tab/idle.py, same 167 sessions, 11,041 calls, same model as the table on atbme8 with one fix: a cold call's removed tokens now come from its cacheWrite, so the 256k baseline is $375 not $390). Policy added to the baseline (256k at run end): at a run end with context over FLOOR and a gap of at least G seconds until the next call (hindsight: hug cannot know the wait in advance), compact. Net against the baseline, all sessions / forks: floor 80k, G=120s: -$8.5 (-2.3%) / -$4.2 (-1.9%), 121 / 72 compactions; G=300s: -3.0% / -2.5%. Floor 80k with no gap condition: +4.3% / +5.6% (WORSE). Floor 120k, G=120s: -3.9% / -3.0%. SENSITIVITY: summary input 0.8 x context instead of 0.55: floor 80k G=120s -0.1% / -0.1%; floor 120k -2.6% / -1.9%. Context left after compaction 90k instead of 50k: floor 80k +23.3% / +12.6% (worse), floor 120k +4.1% / +2.3%. Run ends over 80k: 580, median gap 44 s, 238 gaps >=120 s, 184 >=300 s (cache cold anyway). READING: at the asked floor of 80k the saving is 2.3% at best, 0.1% under a dearer summary, and negative when the context after a compaction is 90k; every run end over 80k that is not a long wait loses. A 120k floor would save 2-4% but only with the gap known in advance, which the extension cannot know (a waiting state is not visible at agent_end except hug task wait). Not shown: the real size after a compaction at 80k-120k (the three real ones were taken at 258k-985k, 45-53k left); cache expiry (5 min) is in the logs' own cold calls only. VERDICT: net saving under 2 percent at 80k: crab's rule says drop 5wpha8.


## History
- 2026-12-24T22:24 todo -> dropped (drop)
