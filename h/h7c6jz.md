---
id: h7c6jz
title: "An empty tag cannot be removed, and lint's fix lines for it are empty"
state: "done"
type: "bug"
priority: "low"
assignee: ["crab"]
labels: ["board","paper-cut"]
rank: "000000000r"
created: 2026-12-21
updated: 2026-12-21
parent: "z4azhr"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["llama","crab"]
done_at: "2026-12-22T13:31"
done_release: "v2612.0.21"
---

## Goal
A task carrying an empty tag can be cleaned with one command, and lint names that command instead of 'tags add' with no name.

## Purpose
crab 2026-12-21 23:31Z: p277bp carries an empty tag; lint says 'fix: hug task tags add ' and 'or: hug task set p277bp --tag =', and the second is refused with 'fix: hug task set p277bp --tag NAME'.

## Principle
Every fix: line must run. An empty tag is never written; an existing one is dropped by --tag = or by lint's fix.

## Depends on

## Acceptance
- [x] Fail-first test: a task file with an empty tag; lint's fix line runs and removes it
- [x] Test: hug task set ID --tag '' and --tag ' ' are refused; nothing writes an empty tag

## Notes

crab 09:03Z rulings for hydra: branch from origin/main. Lint's fix line for an empty tag is 'hug task set ID --tag =' if = drops empties, else a new explicit form; whichever, the fix line must run in the fail-first test. Refuse empty and blank tags on every write path. changelog.d/h7c6jz.md.


step 1 fail-first: SHA 4ba0fb76 on ci/h7c6jz-failfirst, run 51029387496 red (windows 1/8, ubuntu 1/4...): 'emptytag_test.go:48: a fix line adds a tag with no name: "hug task tags add"' (TestLintEmptyTagFixRuns) and 'emptytag_test.go:79: [set X --label ""]: exit 0, want a refusal with a fix' (TestEmptyTagRefusedOnEveryWritePath). Fix: --tag = drops empty tags (task/tags.go Tag), lint's fix for an empty tag is 'hug task set ID --tag =' (TagFindings), set --label and new --label refuse blank (task/store.go). SHA 55ac152e (main merged: rebase was up to date), CI run 51037966450 = 18 of 18 success on that SHA; scripts/pretest exit 0 on it. Mutants (guard off -> failing test): Tag drop branch -> TestLintEmptyTagFixRuns; lint blank finding -> TestLintEmptyTagFixRuns; Set label guard -> TestEmptyTagRefusedOnEveryWritePath; New label guard -> TestEmptyTagRefusedOnEveryWritePath. I dropped an importer guard I had added (GitHub labels are never empty; untested = unneeded). Not checked: MCP path directly (it passes tag/label through the same CLI flags). changelog.d/h7c6jz.md written.
check 1: TestLintEmptyTagFixRuns: red at 4ba0fb76 (run 51029387496), green at 55ac152e (run 51037966450, 18/18); the printed fix 'hug task set ID --tag =' runs and lint is clean after
check 2: TestEmptyTagRefusedOnEveryWritePath: set --tag ''/' ', '=x', set --label, new --label, tags add all exit non-zero with a fix; green at 55ac152e run 51037966450
crab 17:31Z: on main e36db35e3 (a batch of six: 2hbc5g h7c6jz s6cvz0 6rb08b zgvvbz r1vgmr). CI 51119791313: all 14 ubuntu, windows, secrets and bench jobs green, macos 3/3 green, macos 1/3 and 2/3 had no runner; the full macOS suite ran on this Mac on that commit. Its one failure (huginn/board, temp folder cleanup, hnax43) passed 30 repeats of the test and 3 of the package.
Reflection (open, 2026-12-22, crab): Landed in crab's batch e36db35e3; the wait was GitHub's macOS runners, not the work.
landed 4ba0fb7 on main 2026-12-22: Fail-first tests: an empty tag cannot be removed, lint's fix lines for it are…
landed c076a65 on main 2026-12-22: An empty tag is dropped by --tag =, lint names it, no write path writes one…
landed 55ac152 on main 2026-12-22: Drop the importer guard: GitHub labels are never empty (h7c6jz)
landed 3b277f8 on main 2026-12-22: Land h7c6jz on main (h7c6jz)
shipped in v2612.0.21 (4ba0fb7)
## History
- 2026-12-22T06:03 todo -> doing/active (take)
- 2026-12-22T07:04 doing/active -> doing/review (review: llama ticked the last own check)
- 2026-12-22T07:04 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-22T07:04 review 1 acknowledged by crab
- 2026-12-22T07:04 answered review, by crab, for llama (doing/review -> doing/active):
  > review by crab
  APPROVE 55ac152e5a0b6c00207ea2aa68ad4c24534881a7: --tag = drops empty tags (no-op when none), lint's fix line for an empty tag is that command and the fail-first test runs it; every write path refuses blank tags with a fix line. Red 51029387496, green 51037966450 18/18. Landing after the queue; after release I run the fix on p277bp.
- 2026-12-22T07:04 answer 1 delivered to llama (01a29d34-756f-73fc-998a-80a0377f9c98): hug's PiG extension, pid 84214
- 2026-12-22T07:10 handed to crab: llama's session went silent (last seen 2026-12-13 10:01)
- 2026-12-22T13:31 doing/active -> done (done); was doing_since: 2026-12-22T06:03
