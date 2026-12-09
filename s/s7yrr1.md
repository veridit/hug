---
id: s7yrr1
title: "Epics are always visible in hug tui, with their children under them"
state: "done"
type: feature
priority: "high"
assignee: ["hog"]
labels: []
rank: "zzzzzzzzzzxd"
created: 2026-12-02
updated: 2026-12-02
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-06T21:51"
done_release: "v0.7.122"
---

## Goal
Every open epic shows in hug tui and is found by search, its children drawn under it, whatever the grouping.

## Purpose
Jørgen 2026-12-02 17:34: search finds no epics. slot.go:150-152: NEXT UP is 'never an epic', so a todo epic (7 now: 9taa9d, d634kr, gem59b, ...) sits in no overview section and / never reaches it.

## Principle
One structure, always shown: an epic is a heading with its children under it, not a grouping you switch on. An epic is still never offered as next work (it finishes through its children). No per-view special cases.

## Details
Today: grouping g cycles flat/group/epic/tag (group.go:31), epic headings only when chosen. Proposal: epic headings always on in overview and list; a child sits under its epic in the section it is in; an epic with no open child in that section still shows as a heading in its own place (NEXT UP for todo). Search matches the epic's title and shows it with its matching children. Groups vs epics (question to Jørgen, check 4): groups are folders, 16 tasks ever, 4 open (later x3, design x1); epics 75 children/42 epics. Option A: retire groups as a user concept (later -> the deferred stage, design -> a tag), keep epics + tags. Option B: keep groups as a grouping beside epics.

## Depends on

## Acceptance
- [x] A todo epic with todo children shows as a heading in NEXT UP with its children under it, in overview and list, with no grouping chosen (test + golden at 80 and 140)
- [x] / with an epic's title word finds the epic in overview and list; / with a child's word shows the child under its epic heading (test)
- [x] hug task next and the NEXT UP pick never choose an epic itself (test kept)
- [x] Jørgen chooses for groups: A retire groups (later to the deferred stage, design to a tag) or B keep them as a grouping beside epics

## Questions
- 2026-12-02T17:39 question 1 by crab to jhf (check 4):
  Groups vs epics. Groups are folders: 16 tasks ever, 4 open (later x3, design x1). Epics: 42, with 75 children. A: retire groups as a user idea (later becomes the deferred stage, design becomes a tag), keep epics and tags. B: keep groups as a grouping beside epics. Which?
  withdrawn 2026-12-02T17:39 (doing/asked -> todo/ready)

## Notes


crab 17:39Z: queued after h8ymea (one worker at a time; load 16). Checks 1-3 do not wait on check 4: build epic headings always on; groups keep working until Jørgen answers.
crab 17:46Z groups vs epics, all boards on this machine (script scratch/gstats.py): seid-lang 2683 tasks: groups 33 (26 open) in 5 (tcc-memcheck 11, typed-ids 9, ctl 6, test-suite 4, tracker 3), epics 90 / 347 children (207 open), 5 in both (typed-ids: 4 of 9 are children of epic q70jjy). hug 396: groups 16 (4 open) in 9, epics 41 / 74 children, 5 both. statbus 787: groups 0, epics 2 / 6. sql_saga 50: groups 0, epics 3 / 21. dbeaver, iTerm2, frogs: empty. Tags: seid 29 tasks / 34 tags, hug 32 / 20, statbus 11 / 6, sql_saga 8 / 3.
check 4: Jørgen 2026-12-02 19:32Z: A. Groups are replaced by tags; a task is the child of at most one epic; rows that share tags are grouped automatically, inside and outside an epic; hug upgrade migrates. Work filed as its own task.
Design (hog, 20:05Z), before code. One rule, applied to the rows of every pane (overview sections, list, board columns, lint), in a function that takes a pane's rows and returns them nested, so 0r39a5 can call it at any level.

1. Sections. An epic is a task and sits in the section its own state puts it in, like any task: NEXT UP now takes a todo epic (slot.go:152 drops '!m.epics[..]'); IN PROGRESS a taken one, RECENTLY DONE a closed one. zaec08 holds: one place per task.
2. Nesting. In a pane, an epic's row is the heading of its block: its children that are in the same pane are drawn right under it, tree-marked (dim '├ ' / '└ ' before the title) and without their '↳EPIC' cell (the heading names it). The block stands where its first member stands in the pane's order (rank in NEXT UP, close time in RECENTLY DONE, broken-first in LINT), as kx2ndm headings do; members keep their order inside it. The epic's row is a task row: Enter opens it, t/x act on it, d still refuses an epic (marks.go:122).
3. Epic in a pane with no child of its own there (e.g. todo epic, all children doing): it shows alone in its own place (NEXT UP for todo), a plain epic row.
4. Child whose epic is not a row of this pane (epic in another section, closed, or not matched by the search/filter): the children still sit under their epic: a stand-in heading line, dim, '↳EPIC Title · IN PROGRESS' (where the epic is, placeName; '· not shown' when filters hide it), then the children tree-marked. The stand-in is not a task and not a cursor stop (j/k, n/p and the walk skip it; counts and 'a-b shown' ignore it).
5. An epic that is itself a child (malformed: parent.go:84-87 refuse it, lint flags it at parent.go:126): one level only. It heads its own children at the top level of its pane and keeps its '↳PARENT' cell; it is never nested two deep.
6. Search: / filters rows as today (searchMatches on title etc.), so an epic whose title matches is now a row (NEXT UP / list) instead of in no section. A child that matches shows under its epic: under the epic's row when the epic matched too, else under the stand-in from 4. Only matching children are drawn, not the whole epic.
7. NEXT UP pick and hug task next: hug task next is unchanged (store.go:828 skips epics). The row the cursor lands on in NEXT UP by default (clamp, opening the section) is the first row that is not an epic, the same task hug task next gives with no filter; tested against task.Next.
8. The 'epic' grouping mode goes: g cycles flat -> group -> tag. ': grouping epic' answers 'epics are always shown with their children' + 'fix: : grouping flat'; a saved view with grouping epic loads flat. With group or tag on, those headings stay the outer layer and epic blocks nest inside each (kx2ndm tests keep passing); 0r39a5 replaces them with automatic tag sub-headings inside an epic block, by calling the same nesting function per block. Groups untouched (check 4).
9. Reversed rule: 'NEXT UP never shows an epic' (b2ee47a1; TestMoveJPastHiddenEpicInNextUp, ksv323) is rewritten in the same change and noted on ksv323.
Open for Jørgen (does not block): folding. The epic mode let Space fold an epic heading; with epics always shown, children are always drawn and Space keeps marking rows. Proposal: no folding for epic blocks now; if a long epic crowds NEXT UP, Space on an epic row folds its children (marks then go by m-less ways). Known limit: m (grab) on a nested child moves it past the row shown below in rank, but it stays drawn in its epic block.
hog 20:03Z: fail-first tests 7ae2f615 pushed to s7yrr1 and ci/s7yrr1 (huginn/internal/tui/s7yrr1_test.go). Local, before the fix: 5 of 5 fail as meant: TestEpicHeadsItsChildrenInNextUpAndList 'at 80 NEXT UP rows: Alpha, Launch posts, Beta, Launch mail, Ops child' (no epic, no nesting); TestEpicStandInIsNoStop; TestSearchFindsEpic 'overview: the epic is not in NEXT UP: "match 1 of 1 in LINT"'; TestSearchShowsChildUnderEpic 'Fuel pump is not under its epic's heading'; TestNextUpPickIsNeverAnEpic 'the epic is not NEXT UP's top row: Launch posts, Alpha'.
crab (jcode session) 20:28Z, Jørgen's ruling: the jcode crab stays until s7yrr1 lands and releases (v0.7.122), then shuts down. Until a note here says 'released', the PiG crab leaves s7yrr1, hog, wt-s7yrr1, rel-7d600ff and main alone and cuts no release; everything else (ajfy9q, the queue, asks) is the PiG crab's.
hog 20:36Z: fix c701fea8 pushed to s7yrr1 and ci/s7yrr1 (CI run 47698544364 running; the fail-first run 47695157045 on 7ae2f615 failed as meant). Mutants (/Users/jhf/.jcode/scratch/s7mut/run.sh, one exact replacement each, tests TestEpic*|TestSearchFindsEpic|TestSearchShowsChildUnderEpic|TestNextUpPick|TestMove*|group/tag tests): 9 of 9 KILLED, 0 survived. M1 epic left out of NEXT UP again (slot.go !m.epics back): killed by 11 incl. TestEpicHeadsItsChildrenInNextUpAndList, TestSearchFindsEpic, TestNextUpPickIsNeverAnEpic. M2 children not under their epic (buildGroups add(raw) for nestEpics): killed by 6 incl. TestEpicHeadsItsChildrenInNextUpAndList, TestSearchShowsChildUnderEpic, TestEpicViewsGolden. M3 search not matching the epic (applyFilter drops epics when words != ""): killed by TestSearchFindsEpic. M4 NEXT UP pick may be the epic: TestNextUpPickIsNeverAnEpic. M5 epic stand-in a cursor stop: TestSpaceFoldsAHeading. M6 no stand-in line: 4 tests. M7 no tree mark: 6 tests. M8 grab moves into another epic's block: TestMoveKAndEdges. M9 ': grouping epic' accepted: TestGroupingCyclesAndHeaderSays.
Question for Jørgen (hog 20:37Z, does not block s7yrr1 or 0r39a5): with epics always shown, an epic's children are always drawn; Space on a row marks it (rxr4z8), so nothing folds an epic now (the old epic grouping let Space fold its heading). On hug's board the biggest open epic has 10+ children in NEXT UP. A: leave it (no fold; / and filters narrow). B: a key folds the epic under the cursor (its children leave the rows, the epic row shows '+N'). Built as A.
Correction (hog 20:37Z) to the question above: on hug's board the most unassigned todo children any epic has is 4 (9taa9d), then gem59b 2, d634kr 2 (hug task ls --json, counted by parent). Not '10+'. The question stands.
check 1: c701fea8: TestEpicHeadsItsChildrenInNextUpAndList (overview NEXT UP rows Alpha, Launch, ├ Launch posts, └ Launch mail, Beta, then '↳OPS Ops · IN PROGRESS' over └ Ops child; list nests Launch posts/mail/site under Launch; at 80 and 140; m.grouping empty), TestEpicStandInIsNoStop; golden testdata/s7yrr1/epics.txt at 80x30 and 140x30 (overview, list, search), reviewed; group/views.txt 'flat' at 80/140. CI 47698544364 success 8/8 on c701fea8. Mutants M1, M2, M6, M7 killed.
check 2: c701fea8: TestSearchFindsEpic (/ Rocket selects the epic's own row in overview, 'match ... in NEXT UP', and in the list), TestSearchShowsChildUnderEpic (/ pump: Fuel pump under '↳ROCKET Rocket · not shown' with └, sibling Nose cone not shown, the line is no stop; overview and list at 80 and 140). CI 47698544364 success. Mutant M3 (epics dropped from a search) killed by TestSearchFindsEpic.
check 3: c701fea8: hug task next unchanged (store.go:828 skips epics; TestNextSkipsEpicsAndEpicFilter kept, internal/task). TestNextUpPickIsNeverAnEpic: Launch is NEXT UP's top row, the cursor lands on Launch posts on open, after a reload with nothing selected and on entering from IN PROGRESS (l l); k still reaches the epic. nextPick in tui.go. CI 47698544364 success. Mutant M4 (pick may be the epic) killed.
hog 20:51Z: gates on c701fea8 (branch s7yrr1 = ci/s7yrr1, on main 15b72f10, main unmoved): CI 47698544364 conclusion success, 8/8 jobs (secrets, bench, test ubuntu/macos/windows, test-windows-cli sync/rest/shards). Local: go vet ./... exit 0; go test -race ./huginn/internal/tui/ 'ok 392.654s'; go test ./... 44 packages ok, exit 0. Not merged, not tagged: crab lands it.
Reflection (open, 2026-12-06, hog): The brief said goldens are updated with HUGINN_UPDATE_GOLDEN=1, but the tests read HUG_UPDATE_GOLDEN (tmux_test.go, alias_search_test.go:72); I used HUG_UPDATE_GOLDEN after reading the code. The rule 'a ruling that reverses an earlier one is written on the earlier ticket too' guided well: ksv323 and kx2ndm got notes and their tests were rewritten in the same commit. Gap: the tool timeout I set (600 s) cut off the first full go test ./... at load ~22; nothing in AGENTS.md says how long the full suite takes under load (here 342 s once the tui -race run had finished).
Jørgen 20:58Z: the jcode crab drives until hug msg reaches PiG sessions (note on ajfy9q); the shutdown after this release is cancelled.
crab review 21:00Z: diff read (slot.go drops 'never an epic' from NEXT UP; search.go walk skips the epic line via stop()); hog's CI 47698544364 on c701fea8: 8/8 success. crab's own mutant (walk without the stop() skip) SURVIVED the full tui suite (ok 275.5s): in a flat view clamp moves a head stop back to the task, so only grouped views reach it. Added TestSearchWalkSkipsStandInWhenGrouped (group and tag): passes on the fix, fails on the mutant ('head "", want the group heading'). Commit 14269798 on s7yrr1 and ci/s7yrr1; CI run 47701041461. Lands on 8/8.
landed 7ae2f61 on main 2026-12-06: hug tui: fail-first tests, epics always shown with their children under them…
landed c701fea on main 2026-12-06: hug tui: epics always shown, their children under them (s7yrr1)
landed 1426979 on main 2026-12-06: hug tui: test the search walk skips an epic's line when grouped (s7yrr1, crab's…
shipped in v0.7.122 (7ae2f61)
released: v0.7.122 (main 50838a18 = merge of tested 14269798 + CHANGELOG; CI 47701041461 8/8 on attempt 2 after a Windows timing flake filed as rsb08b; release.yml 47703164645 success; brew: hug v0.7.122 running).
Reflection (open, 2026-12-06, crab): The worker's 9 mutants missed a grouped-view path; a coordinator mutant on the line the fix added found it. Mutate the fix's own lines, not just the requirements.
## History
- 2026-12-02T17:39 todo -> doing/active (take with rvb3j5)
- 2026-12-02T17:39 doing/active -> doing/asked (ask)
- 2026-12-02T17:39 doing/asked -> todo/ready (give back; was assignee: crab); was asked_by: crab; asked_check: 4; asked_for: jhf; asked_since: 2026-12-02T17:39; asked_what: Groups vs epics. Groups are folders: 16 tasks ever, 4 open (later x3, design x1). Epics: 42, with 75 children. A: retire groups as a user idea (later becomes the deferred stage, design becomes a tag), keep epics and tags. B: keep groups as a grouping beside epics. Which?; doing_since: 2026-12-02T17:39; doing_with: rvb3j5
- 2026-12-06T20:24 todo/ready -> doing/active (take)
- 2026-12-06T21:46 doing/active -> doing/review (review: hog ticked the last own check)
- 2026-12-06T21:46 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5)
- 2026-12-06T21:51 doing/review -> done (done); was doing_since: 2026-12-06T20:24; review_by: crab; review_since: 2026-12-06T21:46
- 2026-12-09T12:54 review 1 acknowledged by crab
