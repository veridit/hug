---
id: y5hkqc
title: "Task page: the epic sits above the title, not in the meta line"
state: "done"
type: feature
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzxkh"
created: 2026-12-20
updated: 2026-12-20
parent: "z4azhr"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab"]
done_at: "2026-12-21T13:21"
---

## Goal
A task page shows its epic on a line above the task's title, so it reads as containing the task, and drops epic: from the meta line

## Purpose
jhf 2026-12-20 on d3br33 (request 2): epic:z4azhr comes after the branch (main) in the meta line, though the epic is above the task

## Principle
Same order as the crumbs (overview › epic › task); one place for the epic; no new keys

## Details
Meta line today: [doing] [asked] [bug] [high] assigned:crab · model · main  epic:z4azhr. Proposed: a dim line 'epic z4azhr  Bug run…' directly above the title, opened with Enter like any link.

## Depends on

## Acceptance
- [x] golden 100x30: a task in an epic shows 'epic ID title' above its title, and no epic: in the meta line
- [x] a task without an epic shows no epic line (golden)
- [x] @jhf: the epic's place reads right on a task page

## Questions
- 2026-12-20T21:30 question 1 by crab to jhf (check 3):
  hug v2612.0.13: on a task inside an epic, does the 'epic ID  title' line right above the title read right?
  answered 2026-12-21T13:21 by jhf:
    Well this change is correct and I can see the epic. I do wonder if we should try to make it match. The view in the board better meaning moving the epic in inside the two lines but still out as it is today. And then adding the connecting putting the task numbers there and adding the connecting wide. So it is below and that means that we could remove it from the breadcrumb. Because then the breadcrumb is everything above this task. So just have asked there.

## Notes


check 1: crab-y5hkqc a1299d0f9, tests first 47fc1d663 failed on the old code ('line above the title's rule = "  fix: hug task set ...", want "epic azzhwg  Epic"'). Fixed: TestEpicSitsAboveTheTitle PASS; golden testdata/detail/epic-line.txt at 100x30: 'epic EPIC__  Epic' right above the rule over 'Main', meta line '[doing]  [feature]  assigned:wyvern · m' without epic:. bands.txt and tab-ids.txt goldens updated the same way; header spec bands kept (rule, title, rule).
check 2: same test and golden: Linked (no epic) at 100x30 has no 'epic ' line and no 'epic:'. go test ./huginn/internal/tui/ ok 114.196s, ./internal/repocheck ok, ./internal/env ok.
crab: on main c61b6d14351900aa043d783bbb06d7ee02425875 (CI 50703636849 18/18).
landed 47fc1d6 on main 2026-12-20: y5hkqc: tests first: the epic sits on the line above the title
landed a1299d0 on main 2026-12-20: y5hkqc: a task page shows its epic on the line above the title, not in the meta…
shipped in v2612.0.13 (47fc1d6)
file:paste-1319.png (43490 bytes, sha256:5fe90a66) pasted from the clipboard in hug tui
file:paste-1320.png (81760 bytes, sha256:89ad16c0) pasted from the clipboard in hug tui
check 3: jhf 2026-12-21 13:21 local: 'this change is correct and I can see the epic' (answer 1); follow-up filed
Reflection (open, 2026-12-21, crab): Epic line above the title shipped; jhf approved and asked for the board's look inside the rules, split off.
## History
- 2026-12-20T16:34 todo -> doing/active (take with zq6pwa)
- 2026-12-20T21:30 doing/active -> doing/asked (ask)
- 2026-12-21T13:21 answered asked (check 3), by jhf, for crab (doing/asked -> doing/active):
  > hug v2612.0.13: on a task inside an epic, does the 'epic ID  title' line right above the title read right?
  Well this change is correct and I can see the epic. I do wonder if we should try to make it match. The view in the board better meaning moving the epic in inside the two lines but still out as it is today. And then adding the connecting putting the task numbers there and adding the connecting wide. So it is below and that means that we could remove it from the breadcrumb. Because then the breadcrumb is everything above this task. So just have asked there.
- 2026-12-21T13:21 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-21T13:21 answer 1 acknowledged by crab
- 2026-12-21T13:21 crab read the answer: hug task check y5hkqc 3 "jhf 2026-12-21 13:21 local: 'this change is correct and I can see the epic' (answer 1); follow-up filed"
- 2026-12-21T13:21 doing/active -> done (done); was doing_since: 2026-12-20T16:34; doing_with: zq6pwa
