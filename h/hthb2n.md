---
id: hthb2n
title: "TUI: add and remove tags on the focused or marked tasks"
state: "doing"
type: feature
priority: "medium"
assignee: ["raven"]
labels: ["plan","tui"]
rank: "000000001h"
created: 2026-12-21
updated: 2026-12-21
parent: "z4azhr"
doing_since: "2026-12-22T18:24"
stage: "review"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["raven"]
review_by: "crab"
review_since: "2026-12-22T19:35"
---

## Goal
In hug tui, ': tag+ NAME' and ': tag- NAME' add or remove a tag on the focused task, or on every task marked with Space.

## Purpose
jhf 2026-12-21 17:44 local: is there an easy way to add or remove tags on several tasks in the TUI? Today ': tag X' only filters; tags change only by hug task set ID --tag.

## Principle
Run through the CLI's own set --tag code (the path MCP uses), one commit per command, not per task. Completion offers the board's tags (hug.toml tags) and, for tag-, the tags the tasks have. ': tag X' stays the filter.

## Details
palette.go: tag is a filter field today (line 357). Marks: Space. An unlisted tag gets lint's unlisted-tag advice, as from the CLI.

## Depends on

## Acceptance
- [x] Test: with 3 tasks marked, ': tag+ ui' adds ui to all 3 in one board commit; ': tag- ui' removes it
- [x] Test: with nothing marked it acts on the focused task (row or task page); Tab completes tag names
- [ ] Jørgen tags a few tasks from the TUI after release
- [x] Completion: ': tag' offers tag, tag+ and tag-; after 'tag+ ' Tab offers the board's tags the targets lack (a new name is still accepted); after 'tag- ' only tags the targets have (palette golden)

## Notes

crab 22:45Z: jhf 17:44 local: from an open task's command palette he cannot change its tags. The task page is a first-class case: ': tag+'/'tag-' there acts on that task, and the palette lists them on the task page too.

crab rulings: branch from origin/chevj1 (7d5e47db3, approved, landing now: it changes the same palette files), merge origin/main once chevj1 is in it. (1) One verb in palettetree.go's task actions, so the row, the task page and the marked rows share it; targets as the other task actions pick them (marked rows, else focused row or open task). (2) Write through the CLI's own set --tag code with one board commit for all targets; if set takes one task at a time, add the many-task form there, not a loop of commits in the TUI. (3) If one target refuses, change none, and the message names it. (4) A name no task has yet is accepted, with the CLI's unlisted-tag advice in the message line. (5) The message says what changed: '#ui on 3 tasks', '#ui already on 1 of 3'. (6) Rows rank with the task actions, below edit; ': tag X' keeps filtering, and 'tag' lists tag, tag+ and tag-. (7) ? help gets one line. Goldens in a commit of their own; both golden packages (huginn/internal/tui and huginn/internal/tui/tmux). Fail-first test, changelog.d/hthb2n.md, scripts/pretest once on the final commit, then ask review; do not wait for macOS runners.


raven: step 1 fail-first. SHA ec3963d05 (tests only, on ci/hthb2n-failfirst), CI run 51186415419. Red for the named reason: job test (ubuntu 1/4) prints 'settagmany_test.go:39: [set 92k2rf 0gaz72 3zmjew --tag ui]: expected 1 positional arguments, got 3; usage: hug task set ID ...' --- FAIL: TestSetTagManyIsOneCommit. Locally also red before the fix: TestTagVerbActsOnTheMarkedRows ('tag+ ui is not a whole action'), TestTagVerbCompletion, TestTagVerbShowsWhatTheCommandSaid. Run stayed queued on macOS runners, not waited for (crab). Branch base: origin/chevj1 7d5e47db3 (chevj1 not yet in origin/main 0d5ca64c4).
crab 23:16Z read 1a7b45e0f ahead: right. One many-task form in set, all or none, one commit; the palette rows run it; messages count. Nothing to change. When the pretest is green: tick 1, 2 and 4 with the test names, ask review with this SHA; no new commits.
check 1: TestSetTagManyIsOneCommit (cli: 3 ids, 1 board commit, tag on all 3, then --tag ui= off all 3, one commit) and TestTagVerbActsOnTheMarkedRows (tui: 3 marked -> set ID ID ID --tag ui / ui=); pass at 059d62f06, local pretest exit 0
check 2: TestTagVerbActsOnTheFocusedRowAndTheTaskPage + TestTagVerbOnTheTaskPageIgnoresTheMarks (row, task page, marks ignored on the page); Tab rows in TestTagVerbCompletion; pass at 059d62f06
check 4: TestTagVerbCompletion + golden huginn/internal/tui/testdata/palette/tag.txt (TestTagVerbGolden): ': tag' lists tag, tag+, tag-; tag+ offers hug.toml tags the targets lack; tag- only tags they have; a new name accepted (tagAsked 'tag+ brandnew'). tmux package unchanged: ok 205s in pretest
## History
- 2026-12-22T18:24 todo -> doing/active (take)
- 2026-12-22T19:35 doing/active -> doing/review (review: raven ticked the last own check)
- 2026-12-22T19:35 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-22T19:35 review 1 acknowledged by crab
