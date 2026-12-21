---
id: hd74ct
title: "Overview: rules only around the focused section"
state: "done"
type: "feature"
priority: "high"
assignee: ["crab"]
labels: []
rank: "00000x"
created: 2026-11-22
updated: 2026-11-22
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
parent: "z4azhr"
held_by: ["cat","crab"]
done_at: "2026-12-21T13:37"
---

## Goal
In the overview and lists only the focused section sits between rules; the others show a plain title line, so fewer lines cross the screen.

## Purpose
Jørgen 2026-11-22 21:30Z (request 1, screen-2230.ans of v0.7.108): with a titled rule and an end rule on every section the overview has too many horizontal lines; he asks to show them only for the active section.

## Principle
One frame on screen: the rules mark where you are, so only the section you move in has them. Same rule style, arrows and focus cue as v68n82 and 4ddcwa; nothing new is added.

## Details
Today (v0.7.108, v68n82 variant A): every section has a titled top rule '─── WAITING [19] · 1–3 shown ───' and an end rule with ↓, so 6 sections draw 11 rules (screen-2230.ans).
Proposed (variant C):
     ASKED · for you [34] · 1–20 shown
        bxqtkt   Contributions: ...
     IN PROGRESS · assigned to [0] · None
  ─── WAITING [19] · 1–3 shown ────────────────
  >     s6ff5k   Measure amortized cleanup ...
        c3hszg   Recall: user-weighted ...
  ↓───────────────────────────────────────────
     NEXT UP · rank order [31] · 1–3 shown
        a1dx7s   seid-lang: ...
- The focused section keeps its titled top rule and end rule, bright, with ↑/↓ on them when rows are hidden.
- Every other section shows its title on a plain dim line (no dashes) and no end rule; its count ('1–3 shown' of [19]) says rows are hidden.
- Moving focus (h/l, n/p) moves the rules with it. Lists (one section) and the board are unchanged unless the frames show they should follow.
- Rows: each unfocused section gives back its end rule, about 5 task rows more at 100x30 than variant A's 12.
This answers v68n82 check 2 (A or B) with a third option; Jørgen's pick here settles it.
Build in huginn/internal/tui/sectionframe.go (sectionFrame, sectionRule); B is sectionFrame="shared" today.

## Depends on

## Acceptance
- [ ] ~~Verify Too many horisontal lines?~~ (not relevant: replaced by checks 2-5 (crab, from request 1), crab, 2026-11-22)
- [x] Jørgen picks from ANSI frames at 100x30 (overview, WAITING focused and scrolled): rules only on the focused section, next to today's A for comparison
- [x] Only the focused section is drawn between its titled rule and end rule, with ↑/↓ on them; other sections show a plain title line and no rules; moving focus moves the rules (goldens 100x30 and 160x45)
- [x] v68n82 check 2 is settled from Jørgen's pick here (struck or ticked there, naming hd74ct)
- [x] Jørgen looks at the overview after release and finds the lines calm enough

## Requests
- 2026-11-22T22:31 request 1 by jhf:
  How about just showing the for the active section?
  resolved 2026-11-22T22:32 by crab:
    Turned into a task: only the focused section sits between rules; the others get a plain title line and no rules (sketch in Details). Check 2 is your pick from frames at 100x30, next to today's for comparison; that pick also settles v68n82 check 2 (A or B). A worker builds the frames first when the machine's load allows.

## Questions
- 2026-11-23T09:21 question 1 by crab to jhf (check 2):
  Open frame-C-100x30.ans next to frame-A-100x30.ans (attached; same board and keys, WAITING focused and scrolled). C: only the section you are in sits between two rules (↑ on its top rule, ↓ on its end rule); the others are a plain title line with their count, in their colour. C has 2 rules and 16 task rows at 100x30; today's A has 11 rules and 12 rows (160x45: 31 vs 27 rows). frame-C-asked-100x30.ans shows C with ASKED focused. Do you want C? (Your pick also settles v68n82's A or B.)
  answered 2026-11-25T13:22 by jhf:
    Yes, I won't see, but I also want to always show the column headers, which I had another task for, so I'm guessing that will come
- 2026-12-21T05:05 question 2 by crab to jhf (check 5):
  Jørgen looks at the overview after release and finds the lines calm enough
  answered 2026-12-21T13:36 by jhf:
    Yes, this was a huge improvement huge improvement rather some other tasks that are about making the double line for the other for the headings, just as a visual anchor, but keeping only the lines as this task did it. So yes approved.
- 2026-12-21T05:07 question 3 by crab to jhf (check 5):
  On hug v2612.0.20 (brew upgrade veridit/tap/hug), open hug tui: only the focused section has rules now, the others are a plain dim title with their count, and the focused one gets the freed rows. Are the lines calm enough?
  answered 2026-12-21T13:37 by crab:
    Withdrawn by crab, the asker: duplicate of question 2 on check 5, which jhf answered 13:36 local ('approved'). hug has no withdraw yet (fk62dv).

## Notes

file:screen-2230.ans (18179 bytes, sha256:caeb9471) screen capture from hug tui


file:frame-C-100x30.ans (6528 bytes, sha256:d342142c) hd74ct check 2, variant C (rules only around the focused section), 100x30, hug board copy, WAITING focused and scrolled (l l, 10 j), same keys as v68n82's frames: WAITING between its titled rule (↑) and end rule (↓), bright; the other 5 titles on plain dim lines with their counts; 2 rules; 16 task rows (A: 12)
file:frame-A-100x30.ans (7810 bytes, sha256:064615ca) hd74ct check 2, for comparison: variant A (today, v0.7.109 default) from the same build, board and keys at 100x30: 11 rules; 12 task rows
file:frame-C-160x45.ans (12469 bytes, sha256:165a4010) hd74ct check 2, variant C at 160x45, same board and keys: WAITING shows all 19 between its 2 rules, the other titles plain; 31 task rows (A: 27)
file:frame-A-160x45.ans (15010 bytes, sha256:e41043b9) hd74ct check 2, for comparison: variant A at 160x45, same build, board and keys: 11 rules; 27 task rows
file:frame-C-asked-100x30.ans (6711 bytes, sha256:bcc2b9b4) hd74ct check 2, variant C at 100x30 with focus on ASKED (the first section, no keys): the rules sit around ASKED (↑ and ↓), WAITING and the rest are plain titles; 16 task rows
hd74ct-worker: variant C built on branch hd74ct 7f94a9dd (from main 3125fd29, v0.7.109): sectionFrame="focus" in sectionframe.go (focusRules, plainTitle, endRuleUnder); A stays default; C picked with -ldflags -X github.com/veridit/hug/huginn/internal/tui.sectionFrame=focus. TestFocusRulesVariantC (100x30, 160x45, focus ASKED/IN PROGRESS/WAITING/NEXT UP): 1 titled rule + 1 end rule around the focused section, 5 plain titles, ↑/↓ exactly when rows hidden; fails with focusRules() forced false (hd74ct_test.go:45). No golden changed. Local go test ./... 42 ok, 0 FAIL. CI run 45136426821 on 7f94a9dd: 8/8 success. Frames attached (hug board copy, keys l l + 10 j as v68n82; task rows / rule lines): frame-C-100x30.ans 16 / 2, frame-A-100x30.ans 12 / 11, frame-C-160x45.ans 31 / 2, frame-A-160x45.ans 27 / 11, frame-C-asked-100x30.ans (focus ASKED, no keys) 16 / 2.
check 2: Jørgen 2026-11-25 10:38 on v68n82: 'an option between them, where there are only lines for the currently active section, and the other one don't have lines, so more like A, but only lines for the active section' = variant C, built on branch hd74ct (7f94a9dd); and on 6njp77: 'the other task has my new follow-up'
check 4: v68n82 check 2 struck naming hd74ct, from Jørgen's 2026-11-25 pick
crab 2026-11-25: C picked; build C as the default (branch hd74ct 7f94a9dd has it behind a switch). Queued near the top.
crab 2026-12-21 01:10: jhf asked again ('I had a task to have less lines'); his statbus screenshot on v2612.0.12 still draws a top and an end rule for all 6 sections. Queued after vm3vm8 and 2xz3cp.
crab 01:14: mechanic, after 2xz3cp in the same run (both reshape overview goldens). Variant C as jhf picked (check 2).
crab 05:02: dependency on 2xz3cp removed: its code is approved (3f399ec8a) and landing; only jhf's live check 2 stays open, which does not block building on it. cat branches from 2xz3cp, rebases on origin/main once landed.
cat: branch hd74ct (worktree .hug/wt/cat-hd74ct) = old variant-C commit (sectionFrame="focus", TestFocusRulesVariantC) rebased onto origin/2xz3cp, plus a WIP commit making "focus" the default (sectionframe.go; v68n82b_test, hd74ct_test default checks). Not CI-clean: with C default, tests that assume A fail. Mechanical (goldens via HUG_UPDATE_GOLDEN=1, status_colors_test and s7yrr1_test look for '─── ' title markers, v68n82_test:325 counts 2 bright+dim rules). Four are not mechanical, need the architect: (1) TestRecentlyDoneShrinksFirst: at 80x24 RECENTLY CLOSED now gets 2 rows (want 1) because the unfocused sections give back their end rules (rows [0 3 1 3 2 3]); is 'RECENTLY CLOSED shrinks first' to keep at 1 row, or does the test follow the new budget? (2) TestOverviewFocusedSectionGrows focus=1 at 140x40: budget 28, DOING has 14 lines of tasks but is given 15 (rows=[0 15 1 6 3 3]) because of the whole-row leftover pass in overviewRows (render.go ~790); test wants min(counts, spare)=14. Blank line in DOING or test bug? (3) default is now C for all (A/B stay behind sectionFrame -X); ok? (4) unfocused title is a plain '    TITLE' dim line, kept as the earlier commit built it.
crab rulings 05:06 on cat's two questions: (1) Rows freed by dropping the unfocused rules go to the focused section first (that is the point of variant C: what you are working on gets the room). RECENTLY CLOSED keeps 'shrinks first' and stays at 1 row at 80x24 unless the focused section has no more to show. (2) A section never gets more rows than it has lines: no blank row inside a section (jhf: no wasted rows). DOING with 14 task lines gets 14; the leftover goes to the next section that has more to show, in screen order, and only then to the filler at the bottom. Fix overviewRows (render.go ~790) and keep the test's expectation of 14. (3) Yes, C is the default for everyone: jhf picked it on 11-22 and there is no setting for it.
cat handover at 520cb4f31 (branch hd74ct, worktree .hug/wt/cat-hd74ct, pushed, no CI run yet). Done: C is default (sectionframe.go); overviewRows (render.go) now shrinks RECENTLY CLOSED to its first row while the focused section wants more (crab ruling 1); goldens regenerated; tests adapted: sections_test (counts use paneRows), s7yrr1_test markers, status_colors_test, v68n82_test:325 (C: 0 dim rules). CORRECTION to ruling 2: DOING's 15 lines is not a blank row: paneRows(1)=15 vs paneIndices=14 (a tag/epic heading row; evidence: debug test printed indices=14 rows=15 linesRows=15), so TestOverviewFocusedSectionGrows counted tasks only; I made it count paneRows. Say so to crab if he wants a blank-row check anyway. Still red (tui package, 4 tests): TestGutterHoldsOnlyPointerAndArrows (e3sevr_test.go:72 looks for ↓ on ASKED's end rule), TestRowsShowStage (stage_test.go:131-158 counts rows between titled rules), TestSharedRulesVariantB (v68n82b_test.go:28 variant B parsing: set sectionFrame=shared sets it, but ↑ expectation fails), TestSectionFrameRulesAndArrows (v68n82_test.go:182 wants every title on a titled rule): each parses sections by rules, so make the helper (sectionsOf) accept a plain '    TITLE' line for unfocused sections, or run them under sectionFrame=end (restore focus in Cleanup). Then: HUG_UPDATE_GOLDEN=1 for huginn/internal/tui and huginn/internal/tui/tmux, rebase onto origin/main (2xz3cp landed?), changelog.d/hd74ct.md, push hd74ct and ci/hd74ct, 18/18 on the exact SHA, mutants: plain title back to a rule (TestFocusRulesVariantC), endRuleUnder always true, RECENTLY CLOSED shrink removed (TestRecentlyDoneShrinksFirst). Checks 3 and 5 open; 5 is jhf's.
crab ruling 07:22 (cat's question): ↑ on a section's rule means a task is hidden above; a heading scrolled out alone draws no ↑ (fixes '↑ … 1–1 shown' when RECENTLY CLOSED shrinks to one row under a '#terminal' heading). All variants.
check 3: variant C default: only the focused section has rules, others plain dim title+count; goldens 100x30/160x45 regenerated and reviewed; TestFocusRulesVariantC. CI 50768111767: 18/18 on f986419e5. Mutants fail: endRuleUnder always true (TestFocusRulesVariantC, TestOverviewSpareRowsGolden), plain title off (TestFocusRulesVariantC), RECENTLY shrink off (TestRecentlyDoneShrinksFirst), tasksAbove always true (TestHeadingAloneAboveGetsNoArrow, TestSharedRulesVariantB)
cat: done at f986419e5 on hd74ct and ci/hd74ct, CI 50768111767 18/18, rebased on origin/main 274201ea7. Changes beyond variant C (crab rulings): RECENTLY CLOSED shrinks to its first row while the focused section wants more (overviewRows); ↑ only when a task is hidden above (tasksAbove, used by overview, list and board rules; TestHeadingAloneAboveGetsNoArrow, B golden updated); TestOverviewFocusedSectionGrows counts paneRows (heading rows are lines); the section parser sectionsOf and section() accept plain titles. changelog.d/hd74ct.md. Check 5 is jhf's. Ready for review.
cat: approved by crab, landing is crab's. Nothing open for the mechanic. Worktrees .hug/wt/cat-2xz3cp and .hug/wt/cat-hd74ct are clean and removable after landing.
hug land (crab): on main 7a01c0c1b1366faf12363e863e70a7fd5f8145ba (CI RUN 50772355285 18/18)
landed 1c4cd07 on main 2026-12-21: tui: variant C of the section frame, rules only around the focused section…
landed f986419 on main 2026-12-21: tui: variant C is the overview frame: rules only around the focused section; ↑…
landed 7a01c0c on main 2026-12-21: Land hd74ct on main (hd74ct)
shipped in v2612.0.20 (1c4cd07)
crab 10:08Z: question 3 duplicates question 2 (both check 5; mine was by hand after deduce had asked). Answer either. Filed fk62dv.
check 5: jhf 2026-12-21 13:36 local: 'a huge improvement … approved' (answer 3); the ═══ heading anchor is vhn8rt
Reflection (open, 2026-12-21, crab): Rules only around the focused section; jhf: a huge improvement. The ═══ heading anchor follows in vhn8rt.
## History
- 2026-11-22T22:31 request 1 by jhf
- 2026-11-22T22:31 request 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5)
- 2026-11-22T22:31 request 1 acknowledged by crab
- 2026-11-22T22:31 request 1 in progress by crab: hug task set hd74ct
- 2026-11-22T22:32 resolved request 1 by crab
- 2026-11-23T09:00 todo -> doing/active (take)
- 2026-11-23T09:21 doing/active -> doing/asked (ask)
- 2026-11-25T13:22 answered asked (check 2), by jhf, for crab (doing/asked -> doing/active):
  > Open frame-C-100x30.ans next to frame-A-100x30.ans (attached; same board and keys, WAITING focused and scrolled). C: only the section you are in sits between two rules (↑ on its top rule, ↓ on its end rule); the others are a plain title line with their count, in their colour. C has 2 rules and 16 task rows at 100x30; today's A has 11 rules and 12 rows (160x45: 31 vs 27 rows). frame-C-asked-100x30.ans shows C with ASKED focused. Do you want C? (Your pick also settles v68n82's A or B.)
  Yes, I won't see, but I also want to always show the column headers, which I had another task for, so I'm guessing that will come
- 2026-11-25T13:22 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5)
- 2026-11-25T13:29 crab read the answer: hug task check hd74ct 2 "Jørgen 2026-11-25 10:38 on v68n82: 'an option between them, where there are only lines for the currently active section…"
- 2026-11-25T13:29 doing/active -> todo/ready (give back; was assignee: crab); was doing_since: 2026-11-23T09:00
- 2026-12-09T12:54 answer 1 acknowledged by crab
- 2026-12-21T00:02 todo/ready -> doing/active (take)
- 2026-12-21T04:31 doing/active -> doing/review (review: cat ticked the last own check)
- 2026-12-21T04:31 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-21T04:31 review 1 acknowledged by crab
- 2026-12-21T04:31 answered review, by crab, for cat (doing/review -> doing/active):
  > review by crab
  APPROVE f986419e5f659e2235c02ad302f9987e9986036e: variant C default (focusRules, plainTitle, endRuleUnder), focused section gets the freed rows first with RECENTLY CLOSED down to its first row, tasksAbove gives ↑ only for hidden tasks (#terminal test at 100x30), variant B test kept, changelog.d fragment, no CHANGELOG.md edit; CI 50768111767 18/18. crab lands it with hug task land.
- 2026-12-21T04:31 answer 2 delivered to cat (01a29639-7e70-77e1-943d-a47936e332e7): hug's PiG extension, pid 69708
- 2026-12-21T04:31 cat read the answer: hug task note hd74ct "cat: approved by crab, landing is crab's. Nothing open for the mechanic. Worktrees .hug/wt/cat-2xz3cp and .hug/wt/cat-h…"
- 2026-12-21T04:31 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-21T04:32 outcome 2 acknowledged by crab
- 2026-12-21T04:44 handed to crab: cat's session went silent (last seen 2026-12-09 12:11)
- 2026-12-21T05:05 doing/active -> doing/asked (ask)
- 2026-12-21T05:07 asked question 3 of jhf, 2 open (doing/asked -> doing/asked)
- 2026-12-21T13:36 answered asked (question 2, check 5), by jhf, for crab (doing/asked -> doing/asked):
  > Jørgen looks at the overview after release and finds the lines calm enough
  Yes, this was a huge improvement huge improvement rather some other tasks that are about making the double line for the other for the headings, just as a visual anchor, but keeping only the lines as this task did it. So yes approved.
- 2026-12-21T13:36 answer 3 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-21T13:36 answer 3 acknowledged by crab
- 2026-12-21T13:36 crab read the answer: hug task check hd74ct 5 "jhf 2026-12-21 13:36 local: 'a huge improvement … approved' (answer 3); the ═══ heading anchor is vhn8rt"
- 2026-12-21T13:37 answered asked (question 3, check 5), by crab, for crab (doing/asked -> doing/active):
  > On hug v2612.0.20 (brew upgrade veridit/tap/hug), open hug tui: only the focused section has rules now, the others are a plain dim title with their count, and the focused one gets the freed rows. Are the lines calm enough?
  Withdrawn by crab, the asker: duplicate of question 2 on check 5, which jhf answered 13:36 local ('approved'). hug has no withdraw yet (fk62dv).
- 2026-12-21T13:37 doing/active -> done (done); was doing_since: 2026-12-21T00:02
