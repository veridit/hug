---
id: qs6xxh
title: "Task page: H and L jump between headings; a section folds by its size"
state: "doing"
type: feature
priority: "high"
assignee: ["dove"]
labels: ["tui"]
rank: "000i"
created: 2026-11-25
updated: 2026-11-25
doing_since: "2026-12-22T21:39"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["dove"]
---

## Goal
On a task's page, H and L jump to the next or previous heading, and only a section taller than the screen folds, opening as you jump to it.

## Purpose
Jørgen 2026-11-25 on 9a479v: folding is hard coded (his 8a0ybb Acceptance was large but should not fold, Notes did), and he has no key to reach the big sections.

## Principle
Fold by size, not by name; one key pair for headings, the lower-case pair stays for the next stop.

## Details
Today (v0.7.112): Details folds when over 6 wrapped lines (hya1st); answered Questions, Notes and History always fold (8a0ybb); Acceptance never folds. h/l and Tab step through every stop (ids, checks, links). Jørgen 2026-11-25: 'I would like for maybe uppercase H and L to jump to the next major headline heading and for each heading if it is bigger than the whole screen to start off as compacted when I scroll down but when I jump to it maybe open up as I jump to it.' Proposal: a section folds when its text is taller than the page area (not at a fixed count); H/L move the view to the next or previous heading and open it if folded; scrolling past (j/k) leaves it folded. H/L already mean 'mark column' in lists (hktdgs); on a task page they are free. Keys provisional until bfxq93. Check with frames before building, since this changes the page.

## Depends on

## Acceptance
- [ ] ~~Jørgen picks from ANSI frames of 8a0ybb at 100x30: which sections fold, and where H and L land~~ (not relevant: jhf chose H/L on 2026-12-20 and said on 2025-11-25 which sections fold (taller than the screen) and that a jump opens them; he looks after release instead of picking from frames, crab, 2026-12-22)
- [ ] H and L on a task's page jump to the next and previous heading and open it if folded; j and k scroll past a folded section without opening it (tmux test)
- [ ] A section folds only when taller than the page area, whatever its name; Acceptance of 8a0ybb shows open at 100x30 (golden)
- [x] Jørgen picks the jump keys from the frames: comma and period, or H and L
- [ ] Jørgen, after release: H and L reach every heading of a long task, and the folding is right

## Requests
- 2026-12-20T11:48 request 1 by crab:
  jhf 2026-12-20 on zq6pwa: I still didn't get my wish of being able to jump between the headlines. h/l jumps between anything linkable, and H/L jumps between the headlines only. Then j/k goes down/up and J/K goes page down/page up (as now)
  resolved 2026-12-20T12:00 by crab:
    Key map written as a crab note on qs6xxh: h/l anything focusable, H/L headings only, j/k lines, J/K pages.

## Notes

Jørgen 2026-11-25 10:42 (request 1 on 9a479v): 'a bit like when I jump to the active section in the overview, it expands' (a section opens when you land on it). 10:43 (request 2): 'I do wonder if we should use dot like comma and period to jump ... to different sections instead of uppercase H and uppercase L ... maybe those uppercase things are free'. On v0.7.112: comma and period are unbound everywhere in hug tui; H and L are bound only in lists (mark a column, tui.go:1936), free on a task page. Frames show both key pairs for him to pick; keys stay provisional until bfxq93.


crab: jhf's key map (zq6pwa answer 2026-12-20): h/l = next/previous focusable thing (link, question, check); H/L = next/previous heading only (Goal, Purpose, Principle, Details, Acceptance, Notes...); j/k = line down/up; J/K = page down/up. This is the next TUI task after the bug run's TUI items.
check 4: jhf 2026-12-20 on zq6pwa: H/L jumps between the headlines only, h/l between anything linkable, j/k lines, J/K pages
crab 2026-12-23: goes right after zq6pwa, same code; wished for twice, 11-25 and 12-20.
crab rulings: base on origin/zq6pwa (approved, lands soon), rebase on main once it is there. (1) H and L on a task's page go to the previous / next heading: Goal, Purpose, Principle, Details, Questions, Acceptance, Dependencies, Children, Links, Files, other sections, Notes, History, those that are drawn. The heading comes to the top of the page area (or as high as the end of the page allows) and takes the focus as headings do today (focusFold where it exists); then h/l go on from there (focusFromView's order). From inside a section H goes to its own heading first, then the one before. At the ends nothing moves and nothing wraps. (2) Fold by size, not by name: a section folds when its wrapped text is taller than the page area at the present size, whatever its name; answered Questions, Notes and History get the same rule (they fold always today), Details loses its 6 lines rule. Never folded at open: the section that holds the opening focus (the question asked, the first open check). A resize does not fold a section the reader is in. (3) A jump opens a folded section; the next H or L away from it folds it again if only the jump had opened it (as the active section in the overview); Enter's own open stays open. The line under the reader's eye must not jump when something above folds: keep the heading they land on at its place. j, k, J, K and the wheel never open or fold. (4) Use focusPlaces (zq6pwa) and one list of headings with their page lines; no second parser. (5) ? help, the key bar's page row (only if there is room, lean: jhf) and docs name H/L once. In lists H/L keep marking a column. Goldens at 100x30: 8a0ybb's shape with a long Acceptance, a jump to a folded Notes, and the way back; no real dates. Fail-first; changelog.d/qs6xxh.md; commit before mutants; run named tests while you work and scripts/pretest once at the end; ask review, do not wait for CI.
crab: the strike reason on check 1 says 2025-11-25; the right date is 2026-11-25.
dove 2026-12-23 plan (worktree .hug/wt/dove-qs6xxh, branch qs6xxh reset to origin/zq6pwa 89cc9704b; zq6pwa is NOT on main yet). crab answered my question (msg kbbhqf): B = one size rule for EVERY section with a heading, no names list; safeguards: section with the opening focus stays open; a section with an open question to a person or a check carrying one never folds; folded heading keeps its count/progress mark/file mark; items are no stops while folded; h/l land on the folded heading, Enter or H/L opens it. Order: A first (H/L + size rule on the 4 existing folds: Details, Questions, Notes, History), B on top, same task. Design: headings recorded at draw time as marker-only lines in detailText (U+E001+key), stripped after wrapPage/withInline into one list {key,line,fold}; fold open state tri-state (m.unfolded explicit else open iff body lines <= viewport.Height); jump-opened set so the next H/L refolds; H/L jump target uses last-jump line so the end-of-page case does not stick; resize pins open the section the view is in.
dove step 1 fail-first: c6d9e0183 on ci/qs6xxh-failfirst (CI run 51220958396, result not yet looked at). File huginn/internal/tui/qs6xxh_test.go (no t.Parallel: fileBoard sets env/clock). Local red: TestSectionFoldsBySizeNotName 'want "⌄ DETAILS (8)" (short, so open)'; TestLJumpsToEachHeadingAndOpensAFoldedOne 'L number 1 ... PURPOSE is not at the top of the view (offset 0, line 3)'; TestJumpOpensTheFoldedSectionAndTheNextJumpFoldsItAgain 'a jump to the folded NOTES did not open it'; TestEnterOpenStaysOpenAfterAJump 'Enter did not open NOTES'. Pass today (guard tests for after): TestScrollNeverOpensOrFolds, TestHAtTheTopAndLAtTheEndMoveNothing. Code read so far (detail.go at 89cc9704b): fold sections = folds() ~l.1274, detailsShort/detailsOpenLines l.1250, foldAt in detailText, toggleSection, focusRing places focusFold stops; open state m.unfolded[key] used also in find.go:269-299, idstops.go:199,250, place.go, actions.go:518, tests 1tjq11_memo_test.go:375. H/L in lists: tui.go:2094 (list-only, mark column); the task-page key handler is near tui.go:2040-2095 (switch on k in detail). Existing test 8a0ybb_test.go TestPageReadsShortToLong pins the old by-name rule (Notes/History/Questions/Details folded at 100x30): rewrite with the change. Next: implement (A then B), goldens, help/keybar/docs, changelog.d/qs6xxh.md.
## History
- 2026-12-20T11:48 request 1 by crab
- 2026-12-20T12:00 resolved request 1 by crab
- 2026-12-22T21:39 todo -> doing/active (take)
