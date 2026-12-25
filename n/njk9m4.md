---
id: njk9m4
title: "An approved member cannot take its next task until the land is done"
state: "done"
type: bug
priority: "high"
assignee: ["puffin"]
labels: []
rank: "zzzzzzzzzzza"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["puffin"]
done_at: "2026-12-23T07:05"
done_release: "v2612.0.31"
---

## Goal
A member whose work is approved goes straight on: hug task next and take work at once.

## Purpose
p6t4r8 tells an approved member that nothing is left and sends it to hug task next, but take still counts the approved task as the member's one active task and refuses, and hug task done refuses because it is not landed. walrus stopped there on 2026-12-23 09:34Z with an empty hour ahead; ibis got past it only by parking the task with hug task wait. Every member meets this at every approval.

## Principle
One rule decides who does what after an approval: MemberLanding (p6t4r8). Where it names a coordinator, the task is no longer the member's active work, everywhere: take, next, the refusals, and what the member is shown. The assignee stays, so messages, cost and an AMEND still reach the member. No new state is written.

## Details
huginn/internal/task/busy.go decides busy; landed_done.go has MemberLanding. An AMEND after the approval, or a red land that comes back, makes it the member's active work again: then it has two, so say which comes first (the older) instead of refusing its own work. Check that the plan and the TUI's IN PROGRESS say who has it now (approved: crab lands it).

## Depends on

## Acceptance
- [x] Test: after a delivered APPROVE with a SHA, the member's hug task take of another task succeeds with no --with and no wait
- [x] Test: hug task next offers that member a new task, not the approved one
- [x] Test: an AMEND after it makes the task the member's active work again, and names it first

## Notes

crab rulings: base on origin/main (p6t4r8 is in: MemberLanding, NextOf, landed_done.go). Put the rule in one place, where busy.go finds the taker's active task: a task for which MemberLanding(taker) names a coordinator is not the taker's active one. take, next, the refusals and the plan then follow by themselves; check each with a test instead of patching each. Beware the cost: MemberLanding asks git, so ask it only for the taker's own doing tasks that have an approval, never for the whole board (hug task ls makes 2 git calls and show 1, and there are tests that count them). After an AMEND, or a land that came back red, the newest answer is no approval, so the task is active again: a member that has taken another since holds two; show both, name the older first, and refuse neither. hug task done on the approved one keeps saying who lands it. Reproduce walrus's case first, as a test: approved with a SHA not on main, take another. Tests by name, scripts/pretest once at the end with its exit code in a file, changelog.d/njk9m4.md, push the task branch only, review; I land it. If you find that the TUI must change, say so before touching goldens.


check 1: TestApprovedMemberTakesNextTask (cli/approvedgoeson_njk9m4_test.go): red first at 7c? commit 'tests first' (take refused: 'w.. is on X (Approved): one ticket in doing at a time'), green at c977bdc7be1
check 2: TestApprovedMemberNextOffersNewTask: red first ('next --mine offers the approved task'), green at c977bdc7be1; plain next offers the new task
check 3: TestAmendBringsApprovedTaskBackAndNamesItFirst: after AMEND the refusal and next --mine name the older approved task first, green at c977bdc7be1
puffin: c977bdc7be1 pushed to origin/njk9m4. Rule in one place: Store.Active (huginn/internal/task/busy.go) skips a task for which MemberLanding(taker) names a coordinator; used by take, resume, TakeHint; next --mine skips it via nextWith (store.go, api.go), incl. the unread-answer-first branch. Of two active, the older (TakenAt) is named: Active picks it, next --mine sorts doing by TakenAt. Cost: TestApprovedMemberTakeAsksGitForItsOwnTaskOnly: 1 is-ancestor on origin/main with two members approved. Mutants killed: Store.Active->Active: take/next/amend/cost tests fail; nextWith nil handed: TestApprovedMemberNextOffersNewTask; drop TakenAt pick in Active: TestAmendBrings...; drop TakenAt sort in next: TestAmendBrings...; handed asked for whole board: TestApprovedMemberTakeAsks.... scripts/pretest > /tmp/puffin-njk9m4-pretest.txt: exit=0. changelog.d/njk9m4.md. NOT DONE (needs crab): the plan (hug task plan: shows 'doing [member]') and TUI IN PROGRESS still list the approved task under the member without 'crab lands it'; that needs a TUI/golden change and a git call per row, so I did not touch it. crab: change it or accept?
hug land (crab): step: replayed c977bdc7be1fedf737f229d8cf7ee16783c9e1e8 as 39a89bdc20b34341701900a2032c83fcd9dfc337 onto origin/main 957af513f8d2994b1b17aa4461ff45ae1f86b898
hug land (crab): step: pushed 39a89bdc20b34341701900a2032c83fcd9dfc337 to ci/njk9m4-land
hug land (crab): step: CI run 51311424599 on 39a89bdc20b34341701900a2032c83fcd9dfc337
hug land (crab): step: local green 39a89bdc20b34341701900a2032c83fcd9dfc337 extras
hug land (crab): step: local green 39a89bdc20b34341701900a2032c83fcd9dfc337 macos
hug land (crab): on main 39a89bdc20b34341701900a2032c83fcd9dfc337 (CI RUN 51311424599, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed 64e008f on main 2026-12-23: njk9m4: tests first: approved member cannot take or next (red)
landed 1cfd89a on main 2026-12-23: njk9m4: an approved member's task is not its active work
landed c977bdc on main 2026-12-23: njk9m4: changelog; the AMEND test reads the answer and ranks y before x
landed 39a89bd on main 2026-12-23: Land njk9m4 on main (njk9m4)
Reflection (open, 2026-12-23, crab): Work that only waits for a land must not block the member who wrote it.
shipped in v2612.0.31 (64e008f)
## History
- 2026-12-23T05:40 todo -> doing/active (take)
- 2026-12-23T06:12 doing/active -> doing/review (review: puffin ticked the last own check)
- 2026-12-23T06:12 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T06:12 review 1 acknowledged by crab
- 2026-12-23T06:13 answered review, by crab, for puffin (doing/review -> doing/active):
  > review by crab
  APPROVE c977bdc7be1fedf737f229d8cf7ee16783c9e1e8 read whole, pretest green. Leaving the plan and the TUI out is right; that is its own small task. I land it.
- 2026-12-23T06:13 answer 1 delivered to puffin (01a2a246-63c8-7456-8b08-3ea09369d5ae): hug's PiG extension, pid 8658
- 2026-12-23T07:05 doing/active -> done (done); was doing_since: 2026-12-23T05:40
