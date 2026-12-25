---
id: 69gmye
title: "The board line offers done on a task whose review it already handed over"
state: "done"
type: bug
priority: ""
assignee: ["panda"]
labels: ["board"]
rank: "zzzzzzzzzzzx"
created: 2026-12-25
updated: 2026-12-25
parent: "ezjqqz"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda"]
done_at: "2026-12-25T05:36"
done_release: "v2612.0.47"
---

## Goal
A task in review is never offered hug task done, also after hug has handed the review to its reviewer.

## Purpose
Found by panda in 8svjjp: boardTasksFor blanks the step once the review is delivered, and the cue's fallback for an empty step then says 'every check holds, close it' to a session that owns the task.

## Principle
An empty step means hug has nothing to say; only a source that gives no steps at all (an older board, a replay) falls back to the counts.

## Details
muninn/run/board.go, boardTasksFor (sets BoardStep{} when ReviewDeliveredTo); muninn/internal/recall/boardcue.go, case "", "take" fills mineAll from Checks and Open.

## Depends on

## Acceptance
- [x] Test, red first: a task in review, every check ticked, its review delivered to a session that is also an owner: that session hears nothing about done
- [x] Test: a task from a source that gives no steps still falls back to the counts

## Notes


check 1: TestBoardCueNoDoneAfterTheReviewWasDelivered (muninn/run/board_test.go) red first: 'Task board: every check of abc123 holds (Tags). Close it: hug task done abc123' for owner=reviewer crab after review 1 delivered; green with BoardStep{Kind: "delivered"} at muninn/run/board.go:112; mutant (back to BoardStep{}) fails it. 6e8cacb3c
check 2: same test, second half: a BoardTask with no step (Kind "", Checks 1, Open 0) still gets 'hug task done abc123'
Tip 6e8cacb3c on branch 69gmye from origin/main 8230a5bea (no overlap with 8svjjp's files). Whole muninn/run, muninn/internal/recall, internal/repocheck ok. No pretest.
hug land (crab): step: replayed 6e8cacb3c4e7c492b0975edd4d0add2ce4d7e228 as 5741fa3eeb23f35791608ce5cb1556674a137ad3 onto origin/main 86ab26c4f6e3bbea2cf2eb04766c03be8be9456f
hug land (crab): step: pushed 0eabe83d59a0bcfcc84bf86a2543291b0db5e790 to ci/ysct15-b5xz4c-hx6xj7-8svjjp-69gmye-ka2ctn-land
hug land (crab): step: CI run 51760258364 on 0eabe83d59a0bcfcc84bf86a2543291b0db5e790
hug land (crab): step: local green 0eabe83d59a0bcfcc84bf86a2543291b0db5e790 extras
hug land (crab): step: local green 0eabe83d59a0bcfcc84bf86a2543291b0db5e790 macos
landed 6e8cacb on main 2026-12-25: Board cue: a delivered review is not an empty step, so no done is offered…
landed 5741fa3 on main 2026-12-25: Land 69gmye on main (69gmye)
hug land (crab): on main 5741fa3eeb23f35791608ce5cb1556674a137ad3 (CI RUN 51760258364, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2612.0.47 (6e8cacb)
Reflection (open, 2026-12-25, panda): The pokes said 'not in review' for tasks crab had already landed; the landed note's next line (hug task review ID --by crab) was the wrong step, done was right. Otherwise nothing.
## History
- 2026-12-25T04:21 todo -> doing/active (take)
- 2026-12-25T04:23 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-25T04:23 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T04:23 review 1 acknowledged by crab
- 2026-12-25T04:23 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 6e8cacb3c4e7c492b0975edd4d0add2ce4d7e228. Branch 69gmye. Read by me: no reader of the step's kind matches 'delivered', so it says nothing and the counts stay out; the fallback for a source without steps is tested. The merged tests run before the land, with 8svjjp and hx6xj7.
- 2026-12-25T04:23 answer 1 delivered to panda (01a2ac10-29fd-725f-867b-fee3cf201a7a): hug's PiG extension, pid 68584
- 2026-12-25T05:36 doing/active -> done (done, by release v2612.0.47: every check holds); was doing_since: 2026-12-25T04:21
- 2026-12-25T05:36 panda read the answer: hug task done 69gmye
- 2026-12-25T05:36 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T05:36 outcome 1 acknowledged by crab
