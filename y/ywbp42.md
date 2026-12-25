---
id: ywbp42
title: "An approved task keeps waking its engineer until it lands"
state: "done"
type: feature
priority: ""
assignee: ["crab"]
labels: ["team"]
rank: "zzzzzzzzzzr"
created: 2026-12-24
updated: 2026-12-24
model: "claude-sonnet-5-5"
branch: "ywbp42"
worktree: "/Users/jhf/Projects/hug/.hug/wt/sheep-tzchep"
held_by: ["sheep","crab"]
done_at: "2026-12-25T02:05"
done_release: "v2612.0.44"
---

## Goal
After a reviewer's APPROVE, the task shows that it is approved and waits for the land, and hug does not wake its engineer to go on with it.

## Purpose
2026-12-25: exj7gq, 9qktw9 and tzchep were approved and waiting for crab's land. Their stage went back to active, so sheep was woken as if work was left, and asked for a review of all three again only to stop the wake-ups. Each round costs model calls for the engineer and the coordinator, and fills the reviewer's list with reviews already given.

## Principle
The approval already exists as the review answer (land.ApprovedSHA). Derive the stage from it; no new field to keep in step. A new commit on the branch after the approval, or a comment that asks for a change, makes the task active again.

## Depends on

## Acceptance
- [x] Test: an APPROVE on the branch's tip shows the task as approved, waiting for the land, and its engineer gets no wake-up for it
- [x] Test: a new tip after the approval, or a review answer that asks for changes, makes it active again
- [x] In hug tui an approved task is not in the reviewer's list of open reviews

## Notes

Related and done: p6t4r8, njk9m4, kwfnsj, xkc80k. So the approved state exists in parts; find first why it did not hold for exj7gq, 9qktw9 and tzchep.


sheep: CAUSE. p6t4r8/njk9m4/kwfnsj each changed one reader: p6t4r8 the text (MemberLanding), njk9m4 busy.go (take/next), kwfnsj only two displays (tui/stage.go:42 and cli/plan.go:130 turn the word 'active' into 'landing' when Task.Landing != ''). task.Stage() itself still returns 'active' for an approved doing task, and the three readers that wake an engineer test that word: piginbox/poke.go:96 (Poke: r.Stage != 'active'), piginbox/idle.go:73 (ActiveTask: row.Stage == 'active'), team/liveness.go:155 and :191 (stage active/waiting). Landing is in the ls --jsonl row (document.go:344 json 'landing') but none of them reads it. hug task show also prints 'stage: active' (seen on exj7gq/9qktw9/tzchep before I re-asked review). Red test at 256329fc4 on branch ywbp42 (from origin/main de9b47cb3): TestPokeSkipsATaskThatIsApprovedAndWaitingForTheLand fails 'an approved task waiting for the land was poked: hug: your turn ended with abc123 still doing and no wait recorded (poke 1 of 2...' and 'ActiveTask names abc123, an approved task waiting for the land'. Not yet red-tested: liveness.go, and the 'new tip after approval' case (Landing is board-only, so a commit after the APPROVE does not clear it; ywbp42 check 2 says it should). Proposed fix: one place, task.Stage returns 'landing' for state doing + Landing != '' when it would be 'active'; poke, ActiveTask, liveness, show then follow with no change; the tui and plan overrides become redundant and go. For the new tip: a pushed commit after the approval needs git, which Landing avoids (ls makes 2 git calls); proposal: the stage stays board-only and the tip case is covered by hug task note/check/commit author... I need your ruling on that one.
check 1: TestStageIsLandingForAnApprovedTask (task) red at e64ff7f49-era stash, green; TestPokeSkipsATaskThatIsApprovedAndWaitingForTheLand (piginbox): the row says landing, Poke returns nothing, ActiveTask empty
check 2: crab ruling jjtyw7: no git call; a new review or an answer asking for changes makes it active again, a bare new tip does not (the land refuses another tip). Tests: cases 'approved, then AMEND' and 'approved, then a new review' in TestStageIsLandingForAnApprovedTask
check 3: an approved task has no review_by (the answer clears the review fields) and stage landing, so the reviewer's list (tui forYou: stage review + review_by) lacks it; asserted in TestStageIsLandingForAnApprovedTask (review_by empty). No tui golden changed
hug land (crab): step: replayed 68e0f23d885693d357b336e71dc349a4d65f7b68 as f5c441c08a82ea49e987e47f8ed9a6ce7bff3996 onto origin/main 51e3752908f30deccd06a1742cd7b68fd153d454
hug land (crab): step: pushed c7e2f0b68ac6d1581b6868b3ac1af3c56ff6f65e to ci/yyz3es-8jrwgc-ywbp42-tykdwy-xf91ra-land
hug land (crab): step: CI run 51731709463 on c7e2f0b68ac6d1581b6868b3ac1af3c56ff6f65e
hug land (crab): step: local green c7e2f0b68ac6d1581b6868b3ac1af3c56ff6f65e extras
hug land (crab): not landed: batch yyz3es, 8jrwgc, ywbp42, tykdwy, xf91ra: CI run 51731709463 is red: test (windows 5/8)=failure; main unchanged
fix: fix the defect on the branch of yyz3es 8jrwgc ywbp42 tykdwy xf91ra, push it, then hug land yyz3es 8jrwgc ywbp42 tykdwy xf91ra   (a red job is never rerun)
hug land (crab): step: replayed 4b74019ff678a0c83fbff596e7f1378ece0b5159 as ccea11a23c25cedde80f92beb60f964da4c02e93 onto origin/main e97d5de170b2fce41262c6b5da4a2faa7a7623e3
hug land (crab): step: pushed 63cbca3ef686b4a1db912cc615917e8f12e344f1 to ci/yyz3es-8jrwgc-ywbp42-tykdwy-xf91ra-p3jy2y-9xy2pf-land
hug land (crab): step: CI run 51733204806 on 63cbca3ef686b4a1db912cc615917e8f12e344f1
hug land (crab): step: local green 63cbca3ef686b4a1db912cc615917e8f12e344f1 extras
hug land (crab): step: local green 63cbca3ef686b4a1db912cc615917e8f12e344f1 macos
landed e64ff7f on main 2026-12-25: ywbp42: failing test, an approved task waiting for the land is not poked
landed 05f7ee1 on main 2026-12-25: ywbp42: WIP stage landing (TestLintStageOutsideItsState, TestStatesTree still…
landed a01ae9a on main 2026-12-25: ywbp42: tests name the stage landing in the doing stages
landed 0b8519f on main 2026-12-25: ywbp42: approved task is not in the reviewer's list; changelog
landed 0883104 on main 2026-12-25: ywbp42: cache schema 51, the stage of an approved task changed
landed 68e0f23 on main 2026-12-25: ywbp42: fingerprint for cache schema 51
landed 4b74019 on main 2026-12-25: The embedded PiG extension copy follows widget.go (ywbp42)
landed ccea11a on main 2026-12-25: Land ywbp42 on main (ywbp42)
hug land (crab): on main ccea11a23c25cedde80f92beb60f964da4c02e93 (CI RUN 51733204806, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2612.0.44 (e64ff7f)
## History
- 2026-12-24T23:34 todo -> doing/active (take)
- 2026-12-25T00:50 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-25T00:50 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T00:50 review 1 acknowledged by crab
- 2026-12-25T00:50 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 68e0f23d885693d357b336e71dc349a4d65f7b68. Read whole. One place decides the stage and every reader follows; the kept exceptions are right.
- 2026-12-25T00:50 answer 1 delivered to sheep (01a2ab38-65a2-77ed-9835-34acc635077b): hug's PiG extension, pid 30032
- 2026-12-25T00:50 handed to crab: sheep's session went silent (last seen 2026-12-04 21:08)
- 2026-12-25T01:32 doing/active -> doing/review (review)
- 2026-12-25T01:32 answered review, by crab, for crab (doing/review -> doing/active):
  > review by crab
  APPROVE 4b74019ff678a0c83fbff596e7f1378ece0b5159 (the embedded extension copy regenerated; CI run 51731709463 was red on it)
- 2026-12-25T02:05 doing/active -> done (done, by release v2612.0.44: every check holds); was doing_since: 2026-12-24T23:34
