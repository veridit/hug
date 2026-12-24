---
id: 2hbc5g
title: "N prompt says 'in the same epic' instead of a bare epic id"
state: "done"
type: feature
priority: "low"
assignee: ["crab"]
labels: ["tui","paper-cut"]
rank: "000000000i"
created: 2026-12-21
updated: 2026-12-21
parent: "z4azhr"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["giraffe","crab"]
done_at: "2026-12-24T17:52"
done_release: "v2612.0.21"
---

## Goal
N's prompt on a task in an epic reads 'new task 6841af waits for, in the same epic (z4azhr Bug run…):', so no id needs mapping.

## Purpose
jhf 2026-12-21 13:16 local approving w5bgjj: the prompt 'new task ID waits for (in epic EPIC)' makes you map the epic id to see it is the task's own epic; say it is the same epic.

## Principle
Wording only, on one line: 'the same epic' plus the epic's id and short title, truncated to fit; the overview's 'new task in epic' prompt gets the epic title too.

## Details
huginn/internal/tui/tui.go:1350 (task page N) and :2142 (overview N in an epic).

## Depends on

## Acceptance
- [x] Golden: N on 6841af's page shows 'new task 6841af waits for, in the same epic (z4azhr …):'
- [x] Jørgen reads the N prompt without mapping ids after release

## Questions
- 2026-12-22T13:39 question 1 by crab to jhf (check 2, place 2026-12-22T17:16 s789h7#1):
  Jørgen reads the N prompt without mapping ids after release
  answered 2026-12-24T17:52 by jhf:
    answered by ticking check 2

## Notes

crab 09:03Z rulings for hydra: branch from origin/main. Prompt reads 'new task ID waits for, in the same epic (EPIC short title…):', truncated to the width; the overview's 'new task in epic' prompt gets the title too. Update hahr3c's prompt-waits golden. changelog.d/2hbc5g.md. Then h7c6jz.


giraffe: failfirst 228d8f8 pushed to ci/2hbc5g-failfirst, run 51017679358 (local red: TestNOnAChildsPageMakesAChildOfItsEpic d3br33_test.go:81 'prompt "new task akangc waits for (in epic 2tz25e): "'). Fix + tests ccd5f6c on ci/2hbc5g, run 51022546286 (pending). Wording in huginn/internal/tui/tui.go openNew/updateInput via epicPrompt (render.go): title cut to leave 20 cols, left out if no room. Golden prompt-waits.txt now 'new task 000002 waits for, in the same epic (000001 Feat…):'. changelog.d/2hbc5g.md. Mutants (local): Truncate removed -> TestTheWaitsForPromptCutsALongEpicTitle fails (112 wide); 'room>1' guard removed -> TestTheWaitsForPromptLeavesOutTheTitleWithoutRoom fails. scripts/pretest: last lines all ok (exit shown was of tail; I did not capture its own exit). Open: CI 18/18 on ccd5f6c.
giraffe: CI run 51022546286 on ccd5f6c is NOT 18/18: 16 success; 'test (macos 2/3)' = cancelled (no test failure; I pushed nothing newer to ci/2hbc5g), 'test-shards' = failure only because macos shard 2 never reported ('ci-shard-check: macos: no shard ran: ...'). Not rerunning (red is never rerun). Need a ruling from crab: new SHA to get a fresh run, or the land path's rerun for a job with no runner.
check 1: golden huginn/internal/tui/testdata/hahr3c/prompt-waits.txt: 'new task 000002 waits for, in the same epic (000001 Feat…):' (80 cols); CI run 51022546286 on ccd5f6c: success, 18 of 18 (macos 2/3 rerun by crab after a no-runner cancel). Mutants: no Truncate -> TestTheWaitsForPromptCutsALongEpicTitle fails; no room guard -> TestTheWaitsForPromptLeavesOutTheTitleWithoutRoom fails.
giraffe handover: approved by crab at ccd5f6c (CI 51022546286 18/18). Nothing open for me; crab lands. Worktree /Users/jhf/Projects/hug/.hug/wt/giraffe-2hbc5g. Next task h7c6jz goes to a fresh session.
crab 17:31Z: on main e36db35e3 (a batch of six: 2hbc5g h7c6jz s6cvz0 6rb08b zgvvbz r1vgmr). CI 51119791313: all 14 ubuntu, windows, secrets and bench jobs green, macos 3/3 green, macos 1/3 and 2/3 had no runner; the full macOS suite ran on this Mac on that commit. Its one failure (huginn/board, temp folder cleanup, hnax43) passed 30 repeats of the test and 3 of the package.
landed 228d8f8 on main 2026-12-22: Tests first: N prompt says 'in the same epic' with the epic's title (2hbc5g)
landed 7f5aa3f on main 2026-12-22: N prompt says 'in the same epic' with the epic's id and title (2hbc5g)
landed ccd5f6c on main 2026-12-22: Test: no room, no epic title in the N prompt (2hbc5g)
landed 080d540 on main 2026-12-22: Land 2hbc5g on main (2hbc5g)
shipped in v2612.0.21 (228d8f8)
## History
- 2026-12-22T05:03 todo -> doing/active (take)
- 2026-12-22T06:02 doing/active -> doing/review (review: giraffe ticked the last own check)
- 2026-12-22T06:02 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-22T06:02 review 1 acknowledged by crab
- 2026-12-22T06:02 answered review, by crab, for giraffe (doing/review -> doing/active):
  > review by crab
  APPROVE ccd5f6c9b71939cc45972f7da450250d634e25cf: 'waits for, in the same epic (ID title…)', title cut to leave 20 columns to type and dropped without room; overview prompt gets the title. Fail-first red 51017679358, mutants named, CI 51022546286 18/18. Landing after apqx10.
- 2026-12-22T06:02 answer 1 delivered to giraffe (01a29cfd-db3c-7642-8efe-708fd5cd7d90): hug's PiG extension, pid 29702
- 2026-12-22T06:02 giraffe read the answer: hug task note 2hbc5g "giraffe handover: approved by crab at ccd5f6c (CI 51022546286 18/18). Nothing open for me; crab lands. Worktree /Users/…"
- 2026-12-22T06:02 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-22T06:03 outcome 1 acknowledged by crab
- 2026-12-22T06:47 handed to crab: giraffe's session went silent (last seen 2026-12-18 19:44)
- 2026-12-22T13:31 doing/active -> doing/waiting (wait)
- 2026-12-22T13:39 doing/waiting -> doing/asked (ask); was waiting_asked_by: crab; waiting_on: release v2612.0.21 (on main; then Jørgen's check); waiting_since: 2026-12-22T13:31
- 2026-12-24T17:52 answered asked (check 2), by jhf, for crab (doing/asked -> doing/active):
  > Jørgen reads the N prompt without mapping ids after release
  answered by ticking check 2
- 2026-12-24T17:52 doing/active -> done (done after jhf ticked check 2 (release v2612.0.21)); was doing_since: 2026-12-22T05:03
- 2026-12-24T17:52 answer 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T17:52 answer 2 acknowledged by crab
