---
id: tzchep
title: "57 memories have neighbour lists that miss a closer memory"
state: "done"
type: feature
priority: ""
assignee: ["crab"]
labels: ["memory"]
rank: "zzzzzzzzzzzs"
created: 2026-12-24
updated: 2026-12-24
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["sheep","crab"]
done_at: "2026-12-25T01:09"
done_release: "v2612.0.43"
---

## Goal
Every neighbour list in the live index equals the list a from-scratch build gives, also for memories indexed long ago.

## Purpose
A missing neighbour can hide a related memory from recall. The fast move (exj7gq) copies lists as they are, so it would carry these along.

## Principle
Find which path left them (many missing memories date from 2026-11-04/05) before repairing. Repair only the wrong lists, never by a full rebuild on the user's machine. Test on synthetic data; the live store is not touched without Jørgen's yes.

## Details
Measured 2026-12-25 on an isolated copy with 33352 memories: old index vs lists built by the slow move. 71 of 786848 rows in 57 lists differ; the slow move has a closer memory in each. Example: unit 20404 misses 20518 at 0.889 and holds 16307 at 0.727 instead. All 30 missing memories are active in the old index with unchanged content and full lists of their own.

## Depends on

## Acceptance
- [x] The path that leaves a list without a closer memory is named, with a red test
- [ ] ~~Wrong lists in an existing index are found and refilled without a full rebuild, and indextest.CheckNeighbors passes afterwards~~ (not relevant: An index rebuild already heals the lists at the same cost, and no new wrong lists appear since 49f25ba63, crab, 2026-12-24)

## Notes


handover: sheep: tzchep taken (needed --with h98fb0), worktree .hug/wt/sheep-tzchep branch tzchep from origin/main 572eabc2c, commit 9522a3908 = TestNeighborsFullListsMatchBruteForceUnderChurn (250 memories, K=16, capped passes, 8 seeds): GREEN on main, so the native-source churn paths (add/change/forget/remove, MaxEmbed passes) do not leave wrong lists today. Git log: candidates are pre-fix code of 2026-11-04 (0f7097723 incremental offers, 5b8b4575b gradual model switch/capped hooks) fixed 11-06 (1a12adc83 duplicates, 49f25ba63 converge capped passes). Next: (1) reproduce the old path by running the same test on the tree at 5b8b4575b or 0f7097723 (git worktree add a scratch worktree there, copy the test; if red there and green on 49f25ba63 the path is named: 'capped pass before 49f25ba63'); (2) try other paths still untested for full lists: ApplyNative/ApplyFiles targeted forgets, model switch with gradual embed, markdown/jcode sources, retire-then-revive; (3) item 2 regardless: a repair that finds wrong lists without full rebuild (for each active unit compare its list with brute top-K, refill only the wrong ones, e.g. 'hug mem index --repair-neighbors', queue them in index_pending) with a red test that corrupts a few lists in a synthetic index and expects CheckNeighbors green after. Ask crab for the shape before building the command.
sheep: CAUSE named. Scratch worktrees in /tmp/sheep-scratch (detached, no commits). Same test (neighbour lists of 250 memories vs brute force under churn, capped MaxEmbed passes, 8 seeds; = my 9522a3908 ported to the old tree): RED at 5b8b4575b (2026-11-04) 'knn_test.go:196: round 1: unit 146 neighbour 4 sim 0.6061, want 0.6218' (a closer memory missing, seeds 1,2,5,6 fail; the uncapped run of the same test is green); RED at 1a12adc83^ and at 1a12adc83 ('round 1: unit 32 neighbour 1 sim 0.6225, want 0.6596'); GREEN at 49f25ba63 (2026-11-06, ok 10.0s). So the path is: a capped pass (hook, MaxEmbed) checkpoints a source while its vector is still missing; the pass that later embeds it found no source change, so the unit was never offered to the other units' lists. 49f25ba63 added embeddedHashes -> dirty (pipeline.go 'A capped previous pass may already have checkpointed the source while its vector was still missing'). Lists written between 11-04 and 11-06 by such passes are what stays wrong in old indexes; this matches the many missing memories dated 11-04/05. Not checked: the live copy's dates per wrong list beyond that (crab's measurement). On main the test is green (regression guard, 9522a3908); no code fix is needed for item 1, the repair of existing lists is item 2.
check 1: cause: capped pass left vector missing, later embed never offered the unit to others' lists; red at 5b8b4575b and 1a12adc83 (round 1 unit 146 neighbour 4 sim 0.6061, want 0.6218), green at 49f25ba63; regression test 9522a3908 green on main
sheep: crab ruled (2616dk): no repair command; item 2 struck (a rebuild heals the lists, 57 of 50441, no new ones). The test red at 5b8b4575b/1a12adc83 is TestNeighborsFullListsMatchBruteForceUnderChurn (neighbors/knn_test.go, 250 memories, capped passes, 8 seeds): on branch tzchep at add506cea (rebased on origin/main de9b47cb3, pushed), go test -run TestNeighborsFullListsMatchBruteForceUnderChurn -count=1 prints 'ok ... 7.582s'. Test-only; no changelog. Scratch worktrees removed. Asking review to land.
handover: done on my side: only add506cea (test) is to land; nothing open. Scratch removed. Wait for crab's review.
sheep correction: my first push of add506cea was refused (non-fast-forward, branch was rebased); the note above said pushed too early. Now force-with-lease pushed: origin/tzchep = add506cea02df95e68ee02677a092f669b7a15ef (git ls-remote). Ready for review.
hug land (crab): step: replayed add506cea02df95e68ee02677a092f669b7a15ef as 80e7c046dccb0dd6060c54fba8b7f98269f47786 onto origin/main d9a4667f8b5138f34c704dc2ec9e9ae8c174c1f9
hug land (crab): step: pushed 80e7c046dccb0dd6060c54fba8b7f98269f47786 to ci/g5rw1v-s2fzxz-exj7gq-9qktw9-tzchep-land
hug land (crab): step: CI run 51718082048 on 80e7c046dccb0dd6060c54fba8b7f98269f47786
hug land (crab): step: local green 80e7c046dccb0dd6060c54fba8b7f98269f47786 extras
hug land (crab): not landed: batch g5rw1v, s2fzxz, exj7gq, 9qktw9, tzchep: CI run 51718082048 is red: test (windows 3/8)=failure, test (ubuntu 1/4)=failure; main unchanged
fix: fix the defect on the branch of g5rw1v s2fzxz exj7gq 9qktw9 tzchep, push it, then hug land g5rw1v s2fzxz exj7gq 9qktw9 tzchep   (a red job is never rerun)
hug land (crab): not landed: no branch g5rw1v on origin
fix: git push origin g5rw1v   (from the worker's worktree), then hug land g5rw1v
hug land (crab): step: replayed add506cea02df95e68ee02677a092f669b7a15ef as 827be6cf83d476cbdf4bc0a992961221027a064d onto origin/main d0e0526ba08abdf7fcab17698cb9eadc1ec557a6
hug land (crab): step: pushed 0db978753bd9fb1afe8c6e62809a26837bf23ff7 to ci/g5rw1v-s2fzxz-exj7gq-9qktw9-tzchep-e4wde3-kt4t3j-land
hug land (crab): step: CI run 51719958291 on 0db978753bd9fb1afe8c6e62809a26837bf23ff7
hug land (crab): step: local green 0db978753bd9fb1afe8c6e62809a26837bf23ff7 extras
hug land (crab): not landed: batch g5rw1v, s2fzxz, exj7gq, 9qktw9, tzchep, e4wde3, kt4t3j: CI run 51719958291 is red: test (ubuntu 3/4)=failure; main unchanged
fix: fix the defect on the branch of g5rw1v s2fzxz exj7gq 9qktw9 tzchep e4wde3 kt4t3j, push it, then hug land g5rw1v s2fzxz exj7gq 9qktw9 tzchep e4wde3 kt4t3j   (a red job is never rerun)
hug land (crab): step: replayed 0273ff9aada2586a425bd313821a63117b6d145e as 9dd9e44692db12d00f9df4ee4a1d454d1fa0cc73 onto origin/main 790f7ce261236d6d45bc239be1480cfa6d77cb24
hug land (crab): step: pushed 9dd9e44692db12d00f9df4ee4a1d454d1fa0cc73 to ci/exj7gq-9qktw9-tzchep-land
hug land (crab): step: CI run 51726207595 on 9dd9e44692db12d00f9df4ee4a1d454d1fa0cc73
hug land (crab): step: local green 9dd9e44692db12d00f9df4ee4a1d454d1fa0cc73 extras
hug land (crab): step: local green 9dd9e44692db12d00f9df4ee4a1d454d1fa0cc73 macos
landed 9dd9e44 on main 2026-12-25: Land tzchep on main (tzchep)
hug land (crab): on main 9dd9e44692db12d00f9df4ee4a1d454d1fa0cc73 (CI RUN 51726207595, 14 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2612.0.43 (9dd9e44)
## History
- 2026-12-24T23:21 todo -> doing/active (take with h98fb0)
- 2026-12-24T23:26 doing/active -> doing/review (review)
- 2026-12-24T23:27 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE add506cea02df95e68ee02677a092f669b7a15ef. Right size: 7.6 s, red on the old code, green on main. Lands in the next batch with Panda's branch.
- 2026-12-24T23:27 answer 1 delivered to sheep (01a2ab38-65a2-77ed-9835-34acc635077b): hug's PiG extension, pid 30032
- 2026-12-24T23:33 doing/active -> doing/review (review)
- 2026-12-24T23:33 sheep read the answer: hug task review tzchep
- 2026-12-24T23:33 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T23:33 outcome 1 acknowledged by crab
- 2026-12-25T00:34 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 0273ff9aada2586a425bd313821a63117b6d145e. One seed, 60 memories, still red on the old bug.
- 2026-12-25T00:34 answer 2 delivered to sheep (01a2ab38-65a2-77ed-9835-34acc635077b): hug's PiG extension, pid 30032
- 2026-12-25T00:50 handed to crab: sheep's session went silent (last seen 2026-12-04 21:08)
- 2026-12-25T01:09 doing/active -> done (done, by release v2612.0.43: every check holds); was doing_since: 2026-12-24T23:21; doing_with: h98fb0
