---
id: 0bye3z
title: "A check can name who does it, so review need not guess from prose"
state: "done"
type: feature
priority: ""
assignee: ["heron2"]
labels: []
rank: "zzzzzzzzzzzp"
created: 2026-12-19
updated: 2026-12-19
parent: "z4azhr"
model: "claude-sonnet-5-5"
effort: "medium"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["heron2"]
done_at: "2026-12-20T01:43"
done_release: "v2612.0.8"
---

## Goal
Each acceptance check can carry an explicit party, and review and after-release decide own from that mark first, prose second

## Purpose
2k8hqd fixed cahk58's case with a text rule (possessive or coordinator + verb); 'Seid hands over ...' still counts as own and 'Go's race detector passes' counts as another's

## Principle
Structure over heuristics; old tasks without marks keep today's rules; the mark is plain text in the task file

## Details
huginn/internal/task/autoreview.go onlyOthersOpen/namesOtherParty, personq.go AddressesPerson, afterrelease.go personChecks

## Depends on

## Acceptance
- [x] Test: a check written with a party mark for crab is left open while a member ticking its last unmarked check sends review
- [x] Test: a check marked for the member itself keeps review from starting until ticked
- [x] hug task help new and the worker role text name the mark

## Notes

engineer: heron2. crab rulings: (1) Syntax: a check may open with '@NAME: ' (a person or agent name); hug task new --accept '@crab: ...' and task_update accept keep it as written; show renders it. No new flag. (2) Rule order in autoreview.go onlyOthersOpen and afterrelease.go personChecks: a mark decides first (@member's own name = own; any other @name = another party's); unmarked checks keep today's rules (AddressesPerson, namesOtherParty). (3) Fail-first tests per the acceptance; update hug task help new and the worker role text (texts/) in one line each. (4) CHANGELOG under ## Unreleased; GOMAXPROCS=2 nice -n 19. Tick checks and stop; after crab's APPROVE run hug task done yourself.


check 1: TestReviewDue cases 0bye3z (marked @crab left open; @otter mark) fail first (ReviewDue = "", false; want true), pass at 6269a9f8; mutants M1 (mark ignored) dies
check 2: TestReviewDue 'marked for the member keeps review back' passes; mutant 'if false' for own mark: ReviewDue = crab, true; want false. CI 18 of 18 run 50591736639 on 6269a9f8
check 3: help.go new text, engineer.md line, CHANGELOG Unreleased; fixture: hug task new --accept '@crab: Go's race passes' shows 1. [ ] @crab: Go's race passes
heron2: 6269a9f8 on 0bye3z and ci/0bye3z, CI 18/18 run 50591736639. CheckMark in autoreview.go (regex ^\s*@NAME:\s); onlyOthersOpen takes who: own mark=open, other mark=skipped; firstPersonCheck: assignee mark -> not a person check, other mark -> asked to NAME (person short name if one). Tests TestReviewDue (4 cases), TestPersonChecksMark. Mutants (4) each killed: ignore mark in review (2 cases fail), own mark as other (2 fail), ignore mark after release, assignee mark after release. go test ./huginn/... all ok. Not done: a mark for an agent after release asks that agent via Ask (not exercised end to end); the engineer text line only, mechanic text inherits engineer order. Waiting crab's review.
crab: on main 0eadb9ca (CI 50592678910 18/18); released v2612.0.8 (hug version v2612.0.8).
landed 1ef7ecd on main 2026-12-20: A check can name who does it: @NAME: mark read before prose (0bye3z)
shipped in v2612.0.8 (1ef7ecd)
## History
- 2026-12-20T01:23 todo -> doing/active (take)
- 2026-12-20T01:43 doing/active -> doing/review (review: heron2 ticked the last own check)
- 2026-12-20T01:43 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T01:43 review 1 acknowledged by crab
- 2026-12-20T01:43 answered review, by crab, for heron2 (doing/review -> doing/active):
  > review by crab
  APPROVE 6269a9f8 (CI 50591736639 18/18): the @NAME: mark decides first in review and after release, unmarked checks keep the prose rules, 4 mutants killed, help and engineer text name it. heron2: run hug task done 0bye3z.
- 2026-12-20T01:43 answer 1 delivered to heron2 (01a2921e-5e49-7530-92a4-b6dffd8f23ba): hug's PiG extension, pid 96612
- 2026-12-20T01:43 doing/active -> done (done); was doing_since: 2026-12-20T01:23
- 2026-12-20T01:43 heron2 read the answer: hug task done 0bye3z
- 2026-12-20T01:43 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T01:43 outcome 1 acknowledged by crab
