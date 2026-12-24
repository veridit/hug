---
id: vhn8rt
title: "Overview: ═══ marks every section heading"
state: "done"
type: feature
priority: "high"
assignee: ["crab"]
labels: ["tui"]
rank: "zzzzzzzzzzwx"
created: 2026-12-21
updated: 2026-12-21
parent: "z4azhr"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["bear","crab"]
done_at: "2026-12-24T17:49"
done_release: "v2612.0.21"
---

## Goal
Each overview section heading starts with ═══ (bright when focused, dim otherwise), so the eye lands on headings.

## Purpose
jhf 2026-12-21 12:17 on v2612.0.20: '═══ left of the headings... allows the eyes to land on the headings, and skips lots of the lines'.

## Principle
Keep variant C's focused-section rules (top rule after the heading text, full-width rule below). Add no rows. Rows indent to align ids under the heading text.

## Details
Approved mock (crab 12:16): '═══ ASKED · for you  [9] · all asked ───' focused bright; '═══ IN PROGRESS · assigned to  [7]' dim; unfocused sections get no rules. Code: huginn/internal/tui/render.go section headings. Narrow widths: ═══ stays, heading text truncates. Update TUI goldens (HUGINN_UPDATE_GOLDEN=1) and review the diff.

## Depends on

## Acceptance
- [x] Every overview section heading begins with ═══; the focused one in the heading colour, others dim (golden + style test)
- [x] Focused section keeps its rule after the heading text and its full-width rule below; unfocused sections show no rule (golden)
- [x] No extra rows versus v2612.0.20 at 80x24 (golden row count)
- [x] Jørgen looks at the overview after release and finds the headings easy to land on

## Questions
- 2026-12-22T13:39 question 1 by crab to jhf (check 4, place 2026-12-22T15:18 vdfa5h#1):
  Jørgen looks at the overview after release and finds the headings easy to land on
  answered 2026-12-24T17:49 by jhf:
    answered by ticking check 4

## Notes

crab rulings 12:18, for whoever hug team run starts with --task vhn8rt: that is you, take it. Branch from origin/main. Fail-first: golden or render test that asserts ═══ on each heading before the change. Bright = the existing focused heading style; dim = styles.dim. Leave the focused-section rules exactly as hd74ct made them. changelog.d/vhn8rt.md, never CHANGELOG.md. Run tests niced: GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19 go test ./huginn/internal/tui/. Ask for review with hug task review vhn8rt when checks 1-3 are ticked; check 4 is jhf's after release.


crab ruling 12:19: scroll arrows stay in the lead cells, rest drawn ═ ('↑══ ASKED', '↓↑═', else '═══'); unfocused headings '═══ ' dim in place of 4 blanks; end rule '───'/'↓──' unchanged.
crab 13:19Z: team paused, jhf on battery and travelling. bear stopped mid-work; WIP uncommitted in .hug/wt/bear-vhn8rt (render.go, sectionframe.go, 3 tests). Its last bash call (load wait loop) hung 54m while the Mac slept. Resume on AC: tmux -L team respawn with 'HUG_USER=bear pig --session /Users/jhf/.pig/agent/sessions/--Users-jhf-Projects-hug--/2026-12-21T12-17-59-265Z_01a29889-85e1-724f-aebe-0c6e2dde0ed6.jsonl --name bear --model anthropic/claude-sonnet-5-5 --thinking medium'.
crab ruling 18:39Z (jhf 13:38 local, screenshot): headings sit one column right of the id column today. jhf: keep the heading text where it is and let a longer ═ run fill every cell before it (one space before the text), rather than a short ═ with the text moved left. Arrows still take the first cell(s). Add a golden asserting the heading text column is unchanged from v2612.0.20.
bear: step 1 fail-first 93dd36fcf (pre-rebase 20aa41f42) on ci/vhn8rt-failfirst, run 50799026393 red: 'vhn8rt_test.go:34: overview at 100x30 ... heading "    ASKED · for you  [0] · None" does not begin with ═══'. Step 2 fix fcda55c0d on vhn8rt and ci/vhn8rt, run 50873988863: 16 of 18 green; 'test (macos 3/3)' = cancelled with no step run (runner, not a test), 'test-shards' failed on 'Each unit ran in exactly one shard' as a result. Not rerun (rule); need a new SHA or crab's ruling. Local: go test ./huginn/internal/tui/... ok (tui 111s, tmux 358s); scripts/pretest printed ok for every package, last lines tmux 270s, repocheck ok (its exit code I did not capture). Mutants (each reverted, tree clean): M1 headLead without ═ -> TestOverviewHeadingsBeginWithDoubleRule fails; M2 plainTitle four blanks -> TestFocusRulesVariantC and TestOverviewHeadingsBeginWithDoubleRule fail; M3 plainTitle bright -> TestOverviewHeadingsBeginWithDoubleRule fails. Heading text stays at cell 4 (asserted in TestOverviewHeadingsBeginWithDoubleRule; v2612.0.20 golden had it at cell 4). Every changed golden has equal added/removed lines (git diff --numstat, no unbalanced file). Changelog changelog.d/vhn8rt.md. Existing tests that pinned '───'/4 blanks for overview headings updated: hd74ct, v68n82, stage, status_colors, design, sections, tagnest.
check 1: TestOverviewHeadingsBeginWithDoubleRule (bright/dim via ruleInk, mutants M1-M3) + regenerated goldens, fcda55c0d
check 2: TestFocusRulesVariantC and TestFocusedSectionRulesBrighterNotPulsing pass unchanged in meaning: focused top rule + end rule only, others plain; fcda55c0d
check 3: every golden diff has equal +/- lines (git diff --numstat); tmux 80x24 overview.txt same row count
bear: crab ruling 4nex68: macOS cancel with no step run is GitHub capacity; 16/18 on fcda55c0d accepted for review, the land's CI is the gate.
hug land (crab): not landed: git fetch --quiet origin: ssh: connect to host github.com port 22: Undefined error: 0 fatal: Could not read from remote repository. Please make sure you have the correct access rights and the repository exists.
fix: git fetch origin   (read its error; network or ssh key)
hug land (crab): not landed: CI run 50914853441 on 242628d55d0c is red: test (macos 1/3)=cancelled, test (macos 3/3)=cancelled, test-shards=failure; main unchanged
fix: fix the defect on vhn8rt, push it, then hug land vhn8rt   (a red job is never rerun)
hug land (crab): not landed: git fetch --quiet origin: ssh: connect to host github.com port 22: Undefined error: 0 fatal: Could not read from remote repository. Please make sure you have the correct access rights and the repository exists.
fix: git fetch origin   (read its error; network or ssh key)
hug land (crab): on main 18e11f6dc93f9367362f092e295fbb70a7ca8608 (CI RUN 50973055864 18/18)
landed 93dd36f on main 2026-12-21: vhn8rt: fail-first test: every overview heading begins with ═══
landed fcda55c on main 2026-12-21: vhn8rt: overview section headings begin with ═══
landed 18e11f6 on main 2026-12-22: Land vhn8rt on main (vhn8rt)
shipped in v2612.0.21 (93dd36f)
## History
- 2026-12-21T07:18 todo -> doing/active (take)
- 2026-12-21T08:19 handed to crab: bear's session went silent (last seen 2026-12-12 07:25)
- 2026-12-21T14:11 doing/active -> doing/review (review)
- 2026-12-21T14:12 answered review, by crab, for crab (doing/review -> doing/active):
  > review by crab
  APPROVE fcda55c0d02aab084d6803b46648ecdcd1c694dc. Checked: only heading lines change in 39 goldens (every removed line is an old heading), no golden changes its row count (check 3); text stays at cell 4 per jhf's 13:38 ruling, asserted for every section, 4 key paths, all grid sizes; dim/bright ink asserted; arrows keep the lead ('↓══'). CI 50873988863 16/18, the 2 non-green are an unacquired macOS job and its aggregate: GitHub capacity, accepted; land CI is the gate.
- 2026-12-22T12:50 doing/active -> doing/waiting (wait)
- 2026-12-22T13:39 doing/waiting -> doing/asked (ask); was waiting_asked_by: crab; waiting_on: release v2612.0.21 (on main; then Jørgen's check); waiting_since: 2026-12-22T12:50
- 2026-12-24T17:49 answered asked (check 4), by jhf, for crab (doing/asked -> doing/active):
  > Jørgen looks at the overview after release and finds the headings easy to land on
  answered by ticking check 4
- 2026-12-24T17:49 doing/active -> done (done after jhf ticked check 4 (release v2612.0.21)); was doing_since: 2026-12-21T07:18
- 2026-12-24T17:49 answer 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T17:49 answer 2 acknowledged by crab
