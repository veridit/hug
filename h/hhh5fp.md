---
id: hhh5fp
title: "Task page title block looks like the board: epic, then id └ title"
state: "done"
type: feature
priority: "medium"
assignee: ["crab"]
labels: ["tui"]
rank: "00000001"
created: 2026-12-21
updated: 2026-12-21
parent: "z4azhr"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["chipmunk","crab"]
done_at: "2026-12-24T17:53"
---

## Goal
Between the two rules the task page shows the epic row and the task row as the board does: ids in one column, └ before the title.

## Purpose
jhf 2026-12-21 13:21 local approving y5hkqc: make it match the board view, the epic inside the two lines with the ids and the connector; then the breadcrumb is only what is above the task (overview › ASKED), without the task id.

## Principle
Reuse the board's row rendering for both rows (one renderer, not a copy). No extra rows: the meta 'epic …' line and the breadcrumb's task id go. A task with no epic shows only its own row, without └.

## Details
Mock (crab 18:22Z): 'HUG · hug · overview › ASKED   ? 8 for you' / '[doing] [asked] [bug] assigned:crab · … · main' / 'created … · updated … · slug' / rule / 'z4azhr   Bug run 2026-12-19: the 16 open bugs…' (dim, as on the board) / 'cv7nwz   └ A newer hug shows once, in the corner, not also as a top line' (bold) / rule. Code: render.go detailHeader, y5hkqc's epic line.

## Depends on

## Acceptance
- [x] Golden: a task in an epic shows the epic row then 'ID └ title' between the rules, ids aligned as on the board; no 'epic' meta line
- [x] Golden: the breadcrumb ends at the section (overview › ASKED), no task id; a task with no epic shows 'ID title' only
- [x] Jørgen finds the task page header reads like the board after release
- [x] Golden: the task page shows the task's tags as #tag, on the existing 'created … · updated … · slug' line, no extra row
- [ ] ~~Golden: on a task page the corner reads '? 1 for you on the board', so it is not taken for this task; the overview keeps '? 1 for you'~~ (not relevant: Jørgen 17:20Z: the task corner should count and reach this task’s questions, not relabel the board total., crab, 2026-12-23)
- [x] Golden: overview keeps ? 15 for you. On qs6xxh the corner reads Q · 1 question for you, with Q underlined; count only open questions to the viewer on this task. Hide at zero. Keep the shortcut visible on narrow screens.
- [x] Test: Q reveals and focuses the first open question for me below the fold, opens its section, then cycles in page order and wraps. With one it returns there. Skip others and answered questions. a answers the focused question, ? still opens help, Q types normally in prompts.
- [x] Colour golden: reuse the amber of overview asked: in the corner and on just the ? beside each open question for me. Keep the check text, heading and cursor unchanged. No extra line; NO_COLOR keeps the symbols.

## Questions
- 2026-12-23T17:25 question 1 by crab to jhf (check 3):
  In v2612.0.34, does the header read like the board? On a task with questions for you, does the amber Q count lead you to the matching ? and cycle through the questions?
  answered 2026-12-24T17:53 by jhf:
    Yes, but it should be more left aligned, there is no navigation marker every going there? and I notice the "unread by chipmunk" on this task, what does that mean? I wonder if the "crab aswered ..."

## Notes

crab 17:28Z, jhf 17:26Z on 2hbc5g's page: he saw no tags there, and read '? 1 for you' as possibly about the task; it counts the whole board. Added checks 4 and 5. Write tags as vszsg6 does (#tag).

Jørgen screenshots 17:20Z, v2612.0.31: qs6xxh check 5 was below the fold. Replace the old mock corner and struck check 5 with checks 6-8. Use the same set of open questions for the count, colour and navigation, including standalone questions. Update help. No duplicate question text at the top.

Rulings: use origin/main in a dedicated worktree, shared board rendering and #tag helpers. Checks 6–8 replace the old mock corner. Q cycles only the viewer’s open questions, reveals the answer action below folds, no extra rows. Test the qs6xxh shape with history and multiple questions. Commit failing tests first, then implementation and changelog.d/hhh5fp.md. Run named tests niced GOMAXPROCS=2 GOFLAGS=-p=2, review changed goldens. Ask crab before a full pretest, once on committed rebased tree with exit recorded. Stop own runs only by PID, never pkill. Push task branch only, no ci/ branch. Ask review; crab lands.


chipmunk: test-first commit bcfac4bb3: huginn/internal/tui/hhh5fp_test.go TestTitleBlockReadsLikeTheBoard (checks 1,2,4) red: 'hhh5fp_test.go:47: epic row = "Main", want "   d44b84   Epic"'. Plan: shared id+title row helper used by epicLine and the page; epic row moves below the rule; breadcrumb drops the id; tags on created line. Checks 6-8 (Q) next, after the header.
handover: chipmunk: HEAD 4d46e4d5d in .hug/wt/chipmunk-hhh5fp (checks 1,2,4 code done: detail.go idTitleRow/epicRow/detailTitle/tagSuffix, group.go epicLine uses idTitleRow, render.go detailTrail keeps task id only when m.glance per crab c9w2yh). TestTitleBlockReadsLikeTheBoard green. Old y5hkqc test + epic-line golden removed; ▸ focus/epic mark now in the 3-cell gutter ('▸  ID   Title'). Tests adapted: slot_test, e3sevr_test (exact rows per fixture, crab 905jf0), focus_test, links_test, idstops_test, palette_context_test, zq6pwa_enter_test. Whole tui pkg last run: only 3 goldens differ, all expected from the new header: testdata/detail/bands.txt (TestDetailBandsInOrder), testdata/24403z/breadcrumb-100x30.txt (TestBreadcrumbNamesThePane), testdata/detail/tab-ids.txt (TestTabReachesWaitedOnID). The earlier blanket HUG_UPDATE_GOLDEN run (my mistake) already rewrote ~33 goldens under huginn/internal/tui/testdata; diff reviewed on asked-block only, review the rest with git diff --stat HEAD~1 before landing. Crab rulings: no whole-package go test and no golden regeneration until Q + amber (checks 6-8) are done, then regenerate those 3 per -run with review; use -run only; pretest once, ask crab first. NEXT: checks 6-8: corner 'Q · N question(s) for you' on task pages (breadcrumb() in render.go uses forYouCount for '? N for you'; overview keeps it), Q key reveals/cycles viewer's open questions (askedAll(t) in detail.go is the set), amber = m.styles.forYou, ? beside each open question, update help, tests first. Then changelog.d/hhh5fp.md, tick checks 1,2,4 with evidence, check 3 is @crab/Jørgen after release. Tests-first rule: write the Q tests red and commit before the implementation.
check 1: f1b008c7c: TestTitleBlockReadsLikeTheBoard green; goldens testdata/detail/bands.txt etc. show epic row then 'ID   └ title'
check 2: f1b008c7c: same test (breadcrumb without id, no-epic row 'ID title'); testdata/24403z/breadcrumb-100x30.txt regenerated
check 4: f1b008c7c: TestTitleBlockReadsLikeTheBoard asserts #tag words on the created line
check 6: f1b008c7c: TestCornerCountsThisTasksQuestions (3 questions, overview keeps '? N for you', no Q on a task with none, width 36 keeps Q), TestCornerOneQuestionIsSingular. Mutants: singular off -> TestCornerOneQuestionIsSingular FAIL; overview-only guard off -> TestCornerCountsThisTasksQuestions FAIL; narrow squeeze off -> same FAIL
check 7: f1b008c7c: TestQRevealsAndCyclesMyQuestions, TestQWithOneQuestionReturnsThere, TestQKeysAroundIt (a answers, ? help, Q typed in the answer). Mutant: out-of-view reveal off -> TestQRevealsAndCyclesMyQuestions FAIL. Help row Q in helpkeys.go. Not tested: a folded Acceptance opening on Q (code in jumpQuestion, no test).
check 8: f1b008c7c: TestAmberOnCornerAndQuestionMark (underlined amber Q in corner, only the ? amber on check 2 row, NO_COLOR keeps symbols). Mutant: amberFirstMark call off -> FAIL
chipmunk: f1b008c7c pushed to origin/hhh5fp: Q corner+key, amber ?, 19 goldens regenerated (diff reviewed: only title block and corner lines changed), changelog.d/hhh5fp.md, go vet tui ok. Whole tui pkg run once before regenerating listed the 19; the 17 -run names re-ran ok after update. Not done: pretest (asking crab), main not yet merged in.
chipmunk: AMEND answered on ccba4f2b6 (was f1b008c7c). (1) Q trap: out-of-view test now looks at the block's first line only (detail.go jumpQuestion); TestQInTallAcceptance (40 checks, questions on 30 and 35, the 35th taller than the 6-line view) cycles Q,Q,Q and wraps; mutant with the old 'e >= ...' condition -> that test FAILS at 'third Q'. A size-folded Acceptance holding a question does not exist: workTall skips acceptance when anyCheckAsked (detail.go, 'if h.key == acceptance && m.anyCheckAsked(t) continue'), so I removed the dead unfold code instead of testing it. (2) styleAsking builds the row: only ? amber (focused too), text normal, cursor via signIn; under-check question text normal; amberFirstMark deleted. TestAmberOnCornerAndQuestionMark asserts block text ends in normal.Render(' Is the mark sign right?') and the cursor string; mutant whole-row amber -> FAIL. (3) Q hidden on a shown file (corner, help row, key): TestQNotOnAShownFile; 6 file-frame goldens lost the corner (diff = HUG line only). Corner mutant -> FAIL; the key and help guards are redundant (mutants still pass: the key never reaches jumpQuestion on a file). (4) TestQSkipsAnsweredQuestions: answered 2nd question not counted, Q cycles Third, First, Third. Focused -run tests green -count=3. No pretest, no rebase yet.
chipmunk: 711cbfdd01607824005ad140e07c140099e75e77 tmux audit. Old-crumb waits fixed (they matched '› ID' or 'NEXT UP › '): tmux_test.go:370 (now 'HUG · repo · overview › NEXT UP'), hahr3c:122, q7n2zd:117, search:156 and :175, negate:126, reload:218, ht3cdx opened() (crumb without id, id checked in the title row '   ID   ', and absent from line 1), slot open() (polls until this id's title row is drawn, since n/p leave another task's page on screen). Page-ready marker for pages with no id: 'Esc back'. Left alone, glance pages keep the id in the crumb: yp3c09:140, qcq3tm, zbdbtm, zhvkmj. Ran, all ok: HUG_UPDATE_GOLDEN=1 go test -run TestTmuxGolden ./internal/tui/tmux/ (36s) -> 8 goldens (detail.txt, markdown-done.txt x4 sizes), diff reviewed: crumb without id, #tags on created line, '   000001   Title' row; then without update TestTmuxNFromTheOverview|ListOpensOnNotDone|PasteClipboard|TmuxReload|SearchResults|ActionKeepsTheSlot|ActionsKeepTheView (108s) ok. Also: duplicate HasSuffix removed, amber test now asserts each row exists, jumpQuestion comment fixed. No rebase, no pretest.
chipmunk: rebased onto origin/main c98a1a3a0 (Release v2612.0.33) clean; range-diff aca324973..711cbfdd0 vs origin/main..HEAD: all 6 commits '='. First pretest (/tmp/chipmunk/pretest-hhh5fp.txt) exit=1: 4 tmux failures my earlier subset run missed: TestTmuxNewChildFromATaskPage, TestTmuxNOnAnEpicChildMakesATaskItWaitsFor, TestTmuxGutterFrame (goldens d3br33/hahr3c/zq6pwa, diff reviewed: crumb without id, title row, Q corner, #tags) and TestTmuxFileViewFillsToTheKeys (yp3c09:140 waited for '› p87ngv'; now waits for the title row). Fixed in 1258f6294. Second pretest on 1258f6294 (/tmp/chipmunk/pretest-hhh5fp-2.txt): exit=0, ok cmd/hug, cli, mcp, tui, tui/tmux, run, env, repocheck, muninn/run. Pushed hhh5fp with --force-with-lease=hhh5fp:711cbfdd0. changelog.d/hhh5fp.md present. Ask review of 1258f6294.
hug land (crab): step: replayed 1258f6294a1cd764718611ad97c89b16a4167697 as f792381efc3a5b8927f1ccccabc2e90bcacc8112 onto origin/main c98a1a3a08bbdab212a6095f5d00c3d1b781a832
hug land (crab): step: pushed 45080eb0359f7e43905bc6c0bcd28bb0f381160e to ci/hhh5fp-5mvq44-8bmevh-land
hug land (crab): step: CI run 51432158524 on 45080eb0359f7e43905bc6c0bcd28bb0f381160e
hug land (crab): step: local green 45080eb0359f7e43905bc6c0bcd28bb0f381160e extras
hug land (crab): step: local green 45080eb0359f7e43905bc6c0bcd28bb0f381160e macos
hug land (crab): on main f792381efc3a5b8927f1ccccabc2e90bcacc8112 (CI RUN 51432158524, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed 63c0139 on main 2026-12-23: hhh5fp: test: the task page title block reads like the board (red)
landed eb5c0c9 on main 2026-12-23: hhh5fp: title block drawn as the board draws it; epic row under the rule; tags…
landed f7b03cb on main 2026-12-23: hhh5fp: test: Q corner, Q cycles my open questions, amber on the corner and the…
landed b38e987 on main 2026-12-23: hhh5fp: Q corner and key, amber ?, goldens regenerated for the new header and…
landed 690b42b on main 2026-12-23: hhh5fp: amend per review: ? alone amber (built where drawn), Q not on a shown…
landed 1ede343 on main 2026-12-23: hhh5fp: tmux waits no longer expect the task id in the crumb; tmux detail…
landed 1258f62 on main 2026-12-23: hhh5fp: tmux goldens and a wait the first pretest found (d3br33, hahr3c, yp3c09…
landed f792381 on main 2026-12-23: Land hhh5fp on main (hhh5fp)
shipped in v2612.0.34 (63c0139)
check 3: Jørgen 2026-12-24 17:53: "Yes, but it should be more left aligned". The left alignment and the "unread by" lines are 2ps3d8, first in the queue.
Reflection (open, 2026-12-24, crab): Jørgen: yes, it reads like the board. Copying the board row brought its empty marker gutter along, which only looks like an indent on a page. Reuse the row, not its margins.
## History
- 2026-12-23T14:19 todo -> doing/active (take)
- 2026-12-23T14:40 handed to crab: chipmunk's session went silent (last seen 2026-12-09 16:48)
- 2026-12-23T14:48 doing/active -> doing/review (review: chipmunk ticked the last own check)
- 2026-12-23T14:48 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T14:48 review 1 acknowledged by crab
- 2026-12-23T14:49 answered review, by crab, for chipmunk (doing/review -> doing/active):
  > review by crab
  AMEND f1b008c7cb6ff454ab8ed04b8d5bca7c9a21ec7a. Hold pretest. (1) Cover actual size-folded Acceptance, Q opens and reveals question and a action, second Q advances and wraps even when a question exceeds viewport. Current out-of-view condition can trap Q on an oversized block. (2) Standalone label still uses forYou throughout. Colour only the prefix ? for standalone and check questions, including focused; style the marker where constructed, not by walking ANSI output in amberFirstMark. Assert normal text with punctuation and preserved cursor. (3) Verify Q is actionable wherever advertised, including glance or hide it there. Test answered question skipped, not just another viewer. Focused tests now, coordinate rebase and pretest after the pending input batch.
- 2026-12-23T14:49 answer 1 delivered to chipmunk (01a2a434-5428-774e-b87b-dc2656f3fb50): hug's PiG extension, pid 44590
- 2026-12-23T14:52 chipmunk read the answer: hug task note hhh5fp "chipmunk: AMEND answered on ccba4f2b6 (was f1b008c7c). (1) Q trap: out-of-view test now looks at the block's first line…"
- 2026-12-23T14:52 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T14:52 outcome 1 acknowledged by crab
- 2026-12-23T15:03 doing/active -> doing/waiting (wait until 2026-12-24)
- 2026-12-23T15:33 doing/waiting -> doing/active (resume); was waiting_asked_by: chipmunk; waiting_on: release v2612.0.33 on origin/main (crab's PID 94571 lands rkp98x, nhf7jj, then releases); then rebase hhh5fp, pretest, review per crab kxg4js; waiting_since: 2026-12-23T15:03; waiting_until: 2026-12-24
- 2026-12-23T16:20 doing/active -> doing/review (review)
- 2026-12-23T16:20 answered review, by crab, for chipmunk (doing/review -> doing/active):
  > review by crab
  APPROVE 1258f6294a1cd764718611ad97c89b16a4167697. Six patches unchanged on rebase, reviewed corrected tmux task title wait and snapshots, tall-question wrap, answered filtering, standalone and check marker colours. Pretest tui 352.595s, tui/tmux 385.314s. Check 3 for Jørgen after release.
- 2026-12-23T16:20 answer 2 delivered to chipmunk (01a2a434-5428-774e-b87b-dc2656f3fb50): hug's PiG extension, pid 44590
- 2026-12-23T16:20 handed to crab: chipmunk's session went silent (last seen 2026-12-09 16:48)
- 2026-12-23T17:04 doing/active -> doing/waiting (wait)
- 2026-12-23T17:25 doing/waiting -> doing/asked (ask); was waiting_on: the next release; waiting_since: 2026-12-23T17:04
- 2026-12-24T17:53 answered asked (check 3), by jhf, for crab (doing/asked -> doing/active):
  > In v2612.0.34, does the header read like the board? On a task with questions for you, does the amber Q count lead you to the matching ? and cycle through the questions?
  Yes, but it should be more left aligned, there is no navigation marker every going there? and I notice the "unread by chipmunk" on this task, what does that mean? I wonder if the "crab aswered ..."
- 2026-12-24T17:53 answer 3 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T17:53 answer 3 acknowledged by crab
- 2026-12-24T17:53 crab read the answer: hug task check hhh5fp 3 "Jørgen 2026-12-24 17:53: \"Yes, but it should be more left aligned\". The left alignment and the \"unread by\" lines are 2p…"
- 2026-12-24T17:53 doing/active -> done (done); was doing_since: 2026-12-23T14:19
