---
id: hthb2n
title: "TUI: add and remove tags on the focused or marked tasks"
state: "done"
type: feature
priority: "medium"
assignee: ["raven"]
labels: ["tui"]
rank: "000000001h"
created: 2026-12-21
updated: 2026-12-21
parent: "z4azhr"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["raven"]
done_at: "2026-12-24T17:47"
done_release: "v2612.0.24"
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
- [x] Jørgen tags a few tasks from the TUI after release
- [x] Completion: ': tag' offers tag, tag+ and tag-; after 'tag+ ' Tab offers the board's tags the targets lack (a new name is still accepted); after 'tag- ' only tags the targets have (palette golden)

## Questions
- 2026-12-22T20:47 question 1 by crab to jhf (check 3, place 2026-12-22T13:39 apqx10#1):
  Jørgen tags a few tasks from the TUI after release
  answered 2026-12-24T17:47 by jhf:
    answered by ticking check 3

## Notes

crab 22:45Z: jhf 17:44 local: from an open task's command palette he cannot change its tags. The task page is a first-class case: ': tag+'/'tag-' there acts on that task, and the palette lists them on the task page too.

crab rulings: branch from origin/chevj1 (7d5e47db3, approved, landing now: it changes the same palette files), merge origin/main once chevj1 is in it. (1) One verb in palettetree.go's task actions, so the row, the task page and the marked rows share it; targets as the other task actions pick them (marked rows, else focused row or open task). (2) Write through the CLI's own set --tag code with one board commit for all targets; if set takes one task at a time, add the many-task form there, not a loop of commits in the TUI. (3) If one target refuses, change none, and the message names it. (4) A name no task has yet is accepted, with the CLI's unlisted-tag advice in the message line. (5) The message says what changed: '#ui on 3 tasks', '#ui already on 1 of 3'. (6) Rows rank with the task actions, below edit; ': tag X' keeps filtering, and 'tag' lists tag, tag+ and tag-. (7) ? help gets one line. Goldens in a commit of their own; both golden packages (huginn/internal/tui and huginn/internal/tui/tmux). Fail-first test, changelog.d/hthb2n.md, scripts/pretest once on the final commit, then ask review; do not wait for macOS runners.


raven: step 1 fail-first. SHA ec3963d05 (tests only, on ci/hthb2n-failfirst), CI run 51186415419. Red for the named reason: job test (ubuntu 1/4) prints 'settagmany_test.go:39: [set 92k2rf 0gaz72 3zmjew --tag ui]: expected 1 positional arguments, got 3; usage: hug task set ID ...' --- FAIL: TestSetTagManyIsOneCommit. Locally also red before the fix: TestTagVerbActsOnTheMarkedRows ('tag+ ui is not a whole action'), TestTagVerbCompletion, TestTagVerbShowsWhatTheCommandSaid. Run stayed queued on macOS runners, not waited for (crab). Branch base: origin/chevj1 7d5e47db3 (chevj1 not yet in origin/main 0d5ca64c4).
crab 23:16Z read 1a7b45e0f ahead: right. One many-task form in set, all or none, one commit; the palette rows run it; messages count. Nothing to change. When the pretest is green: tick 1, 2 and 4 with the test names, ask review with this SHA; no new commits.
check 1: TestSetTagManyIsOneCommit (cli: 3 ids, 1 board commit, tag on all 3, then --tag ui= off all 3, one commit) and TestTagVerbActsOnTheMarkedRows (tui: 3 marked -> set ID ID ID --tag ui / ui=); pass at 059d62f06, local pretest exit 0
check 2: TestTagVerbActsOnTheFocusedRowAndTheTaskPage + TestTagVerbOnTheTaskPageIgnoresTheMarks (row, task page, marks ignored on the page); Tab rows in TestTagVerbCompletion; pass at 059d62f06
check 4: TestTagVerbCompletion + golden huginn/internal/tui/testdata/palette/tag.txt (TestTagVerbGolden): ': tag' lists tag, tag+, tag-; tag+ offers hug.toml tags the targets lack; tag- only tags they have; a new name accepted (tagAsked 'tag+ brandnew'). tmux package unchanged: ok 205s in pretest
raven handover/review request. FINAL SHA 059d62f06a6220f2fd448dd612692a453e81dc6b on hthb2n and ci/hthb2n; CI run 51196784606: at last look 14 jobs success, 0 failed, 3 macOS shards queued (not waited for, per crab); 18 of 18 not yet seen, so green is NOT claimed. scripts/pretest on this SHA: exit 0 (cli 507s, tui 126s, tui/tmux 205s ok). Earlier SHA 1a7b45e0f went red (run 51189221337: macos 1/3, windows 3/8, ubuntu 3/4, test-shards) on TestWrongArgCountNamesTheCommand: my many-id set swallowed 'set ID 1 x y ... ' without --tag; fixed in 059d62f06 (many-id form only when --tag is given; otherwise the old wrong-count usage). Not rerun; new SHA.
WHAT: task.Store.TagMany (all-or-none, one commit by the caller) + tagChange split out of Store.Tag; cli set ID ID... --tag SPEC... (settags.go; only --tag, else 'set with several ids takes only --tag' + fix; one commit; message '#ui on 3 tasks' / '#ui already on 1 of 3' / '#ui on 2 tasks; already on 1 of 3' / '#ui off 3 tasks' / '#ui not on 1 of 3'; unlisted-tag advice as reply lint); single-id set --tag now also says that message; TUI items tag+ and tag- in palettetree.go (verb set), targets = marked rows in a list, else focused row or open task (page ignores marks); help line; runSummary shows the message plus advice+fix line. Commits: tests ec3963d05, code 673223c4a, golden test, goldens 3a89baf87 (own commit), changelog 2acc2aec0, 1a7b45e0f, 059d62f06. changelog.d/hthb2n.md written.
MUTANTS (each guard removed -> named test fails, run locally): M1 TagMany writes before checking all -> TestSetTagManyRefusesAllOrNone; M2 many-id accepts other fields -> TestSetManyIdsTakesOnlyTags; M3 no commit -> TestSetTagManyIsOneCommit; M4a marks beat the task page -> TestTagVerbOnTheTaskPageIgnoresTheMarks; M4b marks never targets -> TestTagVerbActsOnTheMarkedRows,TestTagVerbCompletion; M5 tag+ offers tags all targets have -> TestTagVerbCompletion,TestTagVerbGolden; M6 tag- offers board tags -> same two; M7 any text a tag name -> TestTagVerbNeedsAName; M8 advice for every unlisted tag -> TestSetTagManyUnlistedAdvice; M9 TUI line ignores message -> TestSetTagManyUnlistedAdvice; M10 single id says nothing -> TestSetTagManySaysWhatChanged; M11 tag- does not remove -> TestTagVerbActsOnTheMarkedRows,TestTagVerbActsOnTheFocusedRowAndTheTaskPage. Script /tmp/raven/mutants.py.
CHOICES THE DESIGN LEFT OPEN (crab to rule): (a) marks stay after tag+/tag- (bulk actions unmark; here the user may add a second tag to the same rows); (b) tag+ completion lists hug.toml tags only (not tags merely in use), in hug.toml order; no list, no rows (a typed name still works); (c) wording of the remove/partial messages ('#ui off 3 tasks', '#ui not on 1 of 3', '#ui on 2 tasks; already on 1 of 3'); (d) ': tag' shows tag+ and tag- plus the existing 'f l filter tag' row. Check 3 (Jørgen after release) is open and is @crab's. Merge: branch is on origin/chevj1 7d5e47db3, not in origin/main yet: merge origin/main once it is in.
hug land (crab): step: replayed 059d62f06a6220f2fd448dd612692a453e81dc6b as efa810b23dd56412a406ec451b16e60549b636b7 onto origin/main a24ab534d39561a538d24f0788c665dc998d83af (pretest ok)
hug land (crab): step: pushed efa810b23dd56412a406ec451b16e60549b636b7 to ci/awqd2c-hthb2n-land
hug land (crab): step: CI run 51201600049 on efa810b23dd56412a406ec451b16e60549b636b7
hug land (crab): not landed: batch awqd2c, hthb2n: CI run 51201600049 is red: test (windows 2/8)=failure; main unchanged
fix: fix the defect on the branch of awqd2c hthb2n, push it, then hug land awqd2c hthb2n   (a red job is never rerun)
hug land (crab): step: replayed 00a0d50ed7ba44d85aef39fbceb5768032bf5390 as 324d54215df2bcd156793cd26387ab14e3aa0c78 onto origin/main af32895e3fb89c36149138f8154acd4c29b387eb (pretest ok)
hug land (crab): step: pushed 658cbd787cf4bea15b92a5b25a35c50ac375d4b5 to ci/awqd2c-hthb2n-k2kvm6-land
hug land (crab): step: CI run 51207220095 on 658cbd787cf4bea15b92a5b25a35c50ac375d4b5
hug land (crab): not landed: batch awqd2c, hthb2n, k2kvm6: the macOS tests failed on this Mac (jhf-macbook-pro.local): scripts/ci-local-macos: exit status 127: sh: scripts/ci-local-macos: No such file or directory; main unchanged
fix: fix the failure on the branch of awqd2c hthb2n k2kvm6, push it, then hug land awqd2c hthb2n k2kvm6   (the macOS log: /Users/jhf/Projects/hug/.git/hug-land/macos-658cbd787cf4.log)
hug land (crab): on main 324d54215df2bcd156793cd26387ab14e3aa0c78 (CI RUN 51207220095, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed bb7e110 on main 2026-12-22: tests: set takes several ids for --tag; the palette's tag+ and tag- (hthb2n)
landed ec3963d on main 2026-12-22: tests: several ids refused for another field names --tag only (hthb2n)
landed 673223c on main 2026-12-22: tui, cli: set takes several ids for --tag; palette tag+ and tag- on the marked…
landed 071ba18 on main 2026-12-22: tui: a golden test for the tag rows of the palette (hthb2n)
landed 3a89baf on main 2026-12-22: tui: goldens for the tag rows and the palette help line (hthb2n)
landed 2acc2ae on main 2026-12-22: changelog: tag+ and tag- in the TUI (hthb2n)
landed 1a7b45e on main 2026-12-22: tui: tag+ on a task page ignores the marks; a tag name is one word (tests)…
landed 059d62f on main 2026-12-22: cli: set with several ids and no --tag stays a wrong count (hthb2n)
landed 00a0d50 on main 2026-12-22: hthb2n: the tag palette golden has a fixed day
landed 324d542 on main 2026-12-22: Land hthb2n on main (hthb2n)
shipped in v2612.0.24 (bb7e110)
crab: how to try check 3 in v2612.0.24: in hug tui mark a few tasks with Space, type ': tag+ NAME' (Tab offers the board's tags), then ': tag- NAME' takes it off again; with nothing marked it acts on the focused task.
## History
- 2026-12-22T18:24 todo -> doing/active (take)
- 2026-12-22T19:35 doing/active -> doing/review (review: raven ticked the last own check)
- 2026-12-22T19:35 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-22T19:35 review 1 acknowledged by crab
- 2026-12-22T19:35 answered review, by crab, for raven (doing/review -> doing/active):
  > review by crab
  APPROVE 059d62f06a6220f2fd448dd612692a453e81dc6b: one many-task form of set --tag, all tasks or none, one commit; the palette's tag+ and tag- run it on the marked rows, the focused row or the open task; Tab offers the right tags; the last commit keeps 'set ID ID' without --tag a wrong count. Pretest exit 0; CI: all 14 non-macOS jobs green, the land runs macOS here.
- 2026-12-22T19:35 answer 1 delivered to raven (01a29fda-ee11-70da-b8e2-27763eb5fb88): hug's PiG extension, pid 97305
- 2026-12-22T20:07 doing/active -> doing/review (review)
- 2026-12-22T20:07 answered review, by crab, for raven (doing/review -> doing/active):
  > review by crab
  APPROVE 00a0d50ed7ba44d85aef39fbceb5768032bf5390: 059d62f06 as reviewed, plus one test-only commit of mine: TestTagVerbGolden took today's date into its golden and went red after midnight UTC (CI 51201600049, windows 2/8). It now sets the day; it also passes in a zone where it is already tomorrow. No product code changed.
- 2026-12-22T20:07 answer 2 not delivered to raven: no jcode session named raven on this machine
- 2026-12-22T20:42 doing/active -> doing/waiting (wait)
- 2026-12-22T20:47 doing/waiting -> doing/asked (ask); was waiting_on: the next release; waiting_since: 2026-12-22T20:42
- 2026-12-24T17:47 answered asked (check 3), by jhf, for crab (doing/asked -> doing/active):
  > Jørgen tags a few tasks from the TUI after release
  answered by ticking check 3
- 2026-12-24T17:47 doing/active -> done (done after jhf ticked check 3 (release v2612.0.24)); was doing_since: 2026-12-22T18:24
- 2026-12-24T17:47 answer 3 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T17:47 answer 3 acknowledged by crab
