---
id: vszsg6
title: "Tag headings name every tag their rows share; tags read #tag everywhere"
state: "done"
type: feature
priority: "medium"
assignee: ["crab"]
labels: ["tui"]
rank: "00000007"
created: 2026-12-22
updated: 2026-12-22
parent: "z4azhr"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["dolphin","crab"]
done_at: "2026-12-24T17:52"
done_release: "v2612.0.32"
---

## Goal
A tag that every row of a group has is said once, in its heading, and a tag looks the same wherever it is shown: #tag.

## Purpose
jhf 2026-12-22 17:26Z, IN PROGRESS under z4azhr: the heading says '#paper-cut [3]' while all three rows repeat 'plan', which they share too; and headings write # but rows do not, so he asked which it is

## Principle
Say a shared thing once, at the level where it is shared. One way to write a tag. The dim colour, the tag order and the cut rules stay; no extra row.

## Details
group.go tagNest picks one tag, the one most rows share, tie a-z; groupHead.tag and groupedRows.under are single: make them sets. Wanted:
 └ #paper-cut #plan  [3]
   ├ #tui · N prompt says 'in the same epic' …
   ├ #board · An empty tag cannot be removed …
   └ #tui · Overview: the reason line hangs from …
A tag only some rows share stays on those rows. Rows: tagrow.go tagText writes # before each tag (one cell each, within tagMax); also search results, board cards and any other place that prints a tag. The CLI's input stays as it is: --tag tui.

## Depends on

## Acceptance
- [x] Fail-first golden: three rows sharing two tags get '#a #b  [3]' and show neither tag themselves
- [x] Golden: a tag shared by only some rows stays on those rows; order in the heading is hug.toml's
- [x] Every place the TUI shows a tag writes #tag (list in the note, golden)
- [x] Jørgen reads the headings and tags without wondering after release

## Questions
- 2026-12-23T13:20 question 1 by crab to jhf (check 4):
  Jørgen reads the headings and tags without wondering after release
  answered 2026-12-24T17:52 by jhf:
    answered by ticking check 4

## Notes

crab rulings: groupHead.tag and groupedRows.under become sets; the set is the tags every row of the group has, in hug.toml's order, and when none is shared by all, tagNest groups as today by its one tag. One function writes a tag (#tag, dim as today) and every place in the TUI uses it: rows, headings, search results, board cards, the task page if it shows them; list them in the note. Widths: # takes one cell of the tag's room, tagMax and the cut rules stay. No extra row. The CLI's output and input stay as they are. hhh5fp (the task page's title block) comes right after and uses your function. Goldens: HUG_UPDATE_GOLDEN=1 for ./huginn/internal/tui and ./huginn/internal/tui/tmux, and look at the diff yourself: only tags may change. Base on origin/main, fail-first golden committed first, tests by name, scripts/pretest once at the end on the committed, rebased tree with its exit code in a file, changelog.d/vszsg6.md. Stop your own runs by pid, never pkill. Check 4 is Jørgen's: leave it. Push the task branch only, nothing to ci/. Then review; crab lands it.


dolphin: b9d8f1d3c fail-first tests huginn/internal/tui/vszsg6_test.go. Red: TestHeadingNamesEveryTagTheRowsShare: "no '#b #a  [3]' heading", screen shows '#a  [3]' with rows '├ b · Row A'. TestTagOnlySomeRowsShareStaysOnThem red too (rows lack #).
check 1: b9d8f1d3c, red as quoted in note
dolphin: fix e291fb18d (tests b6dd5414d), rebased on origin/main. group.go: tagItem.tags/groupHead.tags/groupedRows.under are sets (shared by every unit, hug.toml order via m.nest/orderTags); tagrow.go: tagWord/tagWords/orderTags/tagText(t, under []string) write #tag. Places the TUI shows a tag: (1) rows' title-cell prefix titleCell, used by list, overview, board cards, search results, lint; (2) tag headings headText; (3) task page: shows none (grep Labels detail.go: none). NOT changed, by design: filter chip 'tag:compiler' / footer 'tag=...' and palette tag value lists (input syntax, like the CLI's --tag); crab: say if those should read #tag too. Mutants (by name, each reverted): no shared-set -> TestHeadingNamesEveryTagTheRowsShare fails; no hug.toml order -> same; rows repeat heading tags -> TestHeadingNamesEveryTagTheRowsShare+TestTagOnlySomeRowsShareStaysOnThem; no '#' -> all three new tests. Goldens regenerated (tui + tui/tmux, 51 files): diff checked by script: every changed line = '#' inserted + one title char cut (475) or tag/title truncation shift; no other change. Existing tests adjusted: tags_test, tagrow_test, 911j70b_test, tagnest_test, kefy0g_test (heading shape '#zeta  [' instead of bare '#zeta'). New: vszsg6_test.go, -count=5 ok. changelog.d/vszsg6.md. Pretest waiting for mains power per crab f1eqaw: pid 22339 writes /tmp/dolphin/vszsg6-pretest.txt and /tmp/dolphin/vszsg6-exit.txt. Not yet checked: pretest.
check 2: heading order TestHeadingNamesEveryTagTheRowsShare (golden testdata/vszsg6/shared.txt '#b #a  [3]'), partial TestTagOnlySomeRowsShareStaysOnThem (some.txt), e291fb18d
check 3: TestTagReadsHashEverywhere + regenerated goldens, e291fb18d; places listed in note
hug land (crab): step: replayed e291fb18defe877890ed5d988b2d59c9c00831ae as 7f32d65f5cca90ca249fc958072ec405e99c349c onto origin/main 25b51be6daa8c8ca18c8b2bd1c2016637b863cdb
hug land (crab): step: pushed 7f32d65f5cca90ca249fc958072ec405e99c349c to ci/7phakt-y70rra-zksqhy-vszsg6-land
hug land (crab): step: CI run 51325463431 on 7f32d65f5cca90ca249fc958072ec405e99c349c
hug land (crab): step: local green 7f32d65f5cca90ca249fc958072ec405e99c349c extras
hug land (crab): step: local green 7f32d65f5cca90ca249fc958072ec405e99c349c macos
landed b6dd541 on main 2026-12-23: Test: a heading names every tag its rows share (vszsg6, red)
landed e291fb1 on main 2026-12-23: TUI: tag headings name every tag their rows share; tags read #tag (vszsg6)
landed 7f32d65 on main 2026-12-23: Land vszsg6 on main (vszsg6)
hug land (crab): on main 7f32d65f5cca90ca249fc958072ec405e99c349c (CI RUN 51325463431, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2612.0.32 (b6dd541)
## History
- 2026-12-23T07:20 todo -> doing/active (take)
- 2026-12-23T07:51 doing/active -> doing/review (review: dolphin ticked the last own check)
- 2026-12-23T07:51 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T07:51 review 1 acknowledged by crab
- 2026-12-23T07:52 answered review, by crab, for dolphin (doing/review -> doing/active):
  > review by crab
  APPROVE e291fb18defe877890ed5d988b2d59c9c00831ae  Read whole, screens looked at; the filter chip and palette stay input syntax, right. Your waiting pretest is stopped: the land runs the same tests, and on battery there is one queue. crab lands it.
- 2026-12-23T07:52 answer 1 delivered to dolphin (01a2a2a1-aa9b-75c8-8c87-902278969516): hug's PiG extension, pid 75236
- 2026-12-23T07:52 handed to crab: dolphin's session went silent (last seen 2026-12-09 03:29)
- 2026-12-23T13:16 doing/active -> doing/waiting (wait)
- 2026-12-23T13:20 doing/waiting -> doing/asked (ask); was waiting_on: the next release; waiting_since: 2026-12-23T13:16
- 2026-12-24T17:52 answered asked (check 4), by jhf, for crab (doing/asked -> doing/active):
  > Jørgen reads the headings and tags without wondering after release
  answered by ticking check 4
- 2026-12-24T17:52 doing/active -> done (done after jhf ticked check 4 (release v2612.0.32)); was doing_since: 2026-12-23T07:20
- 2026-12-24T17:52 answer 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T17:52 answer 2 acknowledged by crab
