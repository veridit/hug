---
id: nbgd6x
title: "show and ls print a task's tags, and --tag works in ls as in set"
state: "done"
type: feature
priority: ""
assignee: ["sheep"]
labels: []
rank: "00000000000d"
created: 2026-12-25
updated: 2026-12-25
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "4.00"
held_by: ["sheep"]
done_at: "2026-12-25T17:39"
done_release: "v2612.0.54"
---

## Goal
A task's tags, such as a release tag, are seen in show and in ls lines, open or done, under one name: tag.

## Purpose
Orangutan 2026-12-25 18:20Z (xckmmy): Jørgen wants a tag per release (v26.12.0, v27.01.0) on tasks, planned and done. ls --label finds them, but show prints no tag and neither does ls; and ls says --label where set says --tag.

## Principle
One word, tag. --label keeps working in ls and is not shown in help as a second name. A task without tags prints exactly as today.

## Details
show: one line 'tags: a, b' near type and priority. ls: the tags after the title, dim, dropped first when the line is too narrow; not on the lines agents read by --jsonl, which already has labels. Look at search, next, plan, epic views and the MCP task_list and task_show for the same gap. Watch the length of what agents read: only tags, no extra line in ls.

## Depends on

## Acceptance
- [x] Test: show prints the tags, and prints nothing new for a task without tags
- [x] Test: ls prints them for open and done tasks, and ls --tag X equals ls --label X
- [x] A note lists the other views (search, next, plan, epic, MCP, tui) and what each shows

## Notes


check 1: TestShowPrintsTheTagsAndNothingNewWithoutThem at e45c21987e442f1318d2be77dee1cfe100508d23; red before (no tags line)
check 2: TestLsPrintsTheTagsOfOpenAndDoneTasksAndTagIsLabel at e45c21987e442f1318d2be77dee1cfe100508d23: open and done rows, and ls/search/next/board --tag equal --label; red before (unknown flag --tag)
At e45c21987e442f1318d2be77dee1cfe100508d23 (branch nbgd6x, from d5381898f). Done: show prints 'tags: a, b' after the taken-by line (nothing for a task without tags); ls prints '  #a #b' after the title (after the [taker]), dropped when COLUMNS is set and the row would be wider; the plan's own label 'plan' is not shown as a tag (TestThePlanMarkerIsNotShownAsATag); --tag works in ls, search, next, board and the MCP list, search and next tools, equal to --label (filterTag in cli.go); help names --tag for ls and search. Views (check 3), from running them on a board with a tagged, planned task: ls and ls --epic: tags after the title (new); show: tags line (new); next: prints the task like show, so it gets the tags line (new, same code); plan: rows 'N. id state title': no tags, not changed; board: 'id title' cells in columns, no tags, not changed (narrow cells); search: 'id state title' plus a snippet line, no tags, not changed; ls --jsonl and MCP task_list/task_show: the full task JSON already carries labels, unchanged; TUI: rows show no tags and the filter takes a label (tui/filters.go:89), not changed. I left plan, board, search and the TUI alone: the task asks for show and ls and 'only tags, no extra line'. Ran: cli -run Ls|Show|Search|Next|Plan|Board|Tag|Help|Complete|JSON|Epic ok (69.7 s), mcp, repocheck. Not run: whole cli, TUI goldens. changelog.d/nbgd6x.md.
merge 445b5d991 read by panda: right. cli.go: git diff e45c21987 445b5d991 holds 72 changed lines and they are identical (sorted, diffed) to main's own 72 lines of merge-base d5381898f..dd03a6505, so nothing of main lost or doubled; git diff dd03a6505 445b5d991 holds only nbgd6x's lines (filterTag, Label: filterTag(f), the #tag row text, 'tags:' line in show, tagsOf). allowedFlags parsed per command at the merge-base, both parents and the merge: branch side added 'tag' to ls, search, board, next and nothing else, main changed none, the merge has exactly base+tag, no key differs. func filterTag/var readsStdin/func refuseDash each appear once (the only --cc hunk keeps both blocks). Not checked: the other files of the merge (only cli.go was asked), no test was run.
check 3: the list of views is in Sheep's note at e45c21987: ls, show, next show tags; plan, board, search, TUI rows do not; --jsonl and MCP carry labels
hug land (crab): step: replayed 445b5d9916a7756ca3ca1d5f35fd65a6950a1791 as 283c9414810fa5659c51c18c8373d2f3e7d171e0 onto origin/main b342a7a5f3284295abc25871f38100fa113c2fe1
hug land (crab): step: pushed 3534e31ae27b96bf880ae539e77b69d8d451f7fa to ci/nbgd6x-33yvtg-land
hug land (crab): step: CI run 51846832290 on 3534e31ae27b96bf880ae539e77b69d8d451f7fa
hug land (crab): step: local green 3534e31ae27b96bf880ae539e77b69d8d451f7fa extras
hug land (crab): not landed: batch nbgd6x, 33yvtg: CI run 51846832290 is red: test (windows 7/8)=failure; main unchanged
fix: fix the defect on the branch of nbgd6x 33yvtg, push it, then hug land nbgd6x 33yvtg   (a red job is never rerun)
hug land (crab): step: replayed 445b5d9916a7756ca3ca1d5f35fd65a6950a1791 as 9f2dfcd4bffd642a10f6738b378139ee89c78ad8 onto origin/main b342a7a5f3284295abc25871f38100fa113c2fe1
hug land (crab): step: pushed 2a72e54951513a2b67777d2db7db9310ba2b8881 to ci/nbgd6x-33yvtg-land
hug land (crab): step: CI run 51848453127 on 2a72e54951513a2b67777d2db7db9310ba2b8881
hug land (crab): step: local green 2a72e54951513a2b67777d2db7db9310ba2b8881 extras
hug land (crab): step: local green 2a72e54951513a2b67777d2db7db9310ba2b8881 macos
hug land (crab): on main 9f2dfcd4bffd642a10f6738b378139ee89c78ad8 (CI RUN 51848453127, 14 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts); 10 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs, not on GitHub
landed e45c219 on main 2026-12-25: show prints a task's tags, ls prints them after the title, --tag filters like…
landed 9f2dfcd on main 2026-12-25: Land nbgd6x on main (nbgd6x)
shipped in v2612.0.54 (e45c219)
Reflection (unanswered, 2026-12-25, crab)
## History
- 2026-12-25T15:14 todo -> doing/active (take)
- 2026-12-25T15:19 doing/active -> doing/review (review)
- 2026-12-25T15:19 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE e45c21987e442f1318d2be77dee1cfe100508d23. Read in full. It lands after the batch that runs now.
- 2026-12-25T15:19 answer 1 delivered to sheep (01a2aea5-1468-7280-add8-0ae636fba19e): hug's PiG extension, pid 82510
- 2026-12-25T16:46 doing/landing -> doing/review (review)
- 2026-12-25T16:46 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 445b5d9916a7756ca3ca1d5f35fd65a6950a1791. Branch nbgd6x. e45c21987 read in full by crab; the merge of main is crab's and was read by panda (note on the task): nothing lost or doubled. Whole cli, mcp and internal green on it.
- 2026-12-25T16:46 answer 2 delivered to sheep (01a2aea5-6afe-7068-a719-dfe2fa05735d): hug's PiG extension, pid 84742
- 2026-12-25T17:39 doing/active -> done (done, by release v2612.0.54: every check holds); was doing_since: 2026-12-25T15:14
