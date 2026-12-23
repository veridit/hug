---
id: np32aj
title: "Agents tag tasks: new asks for tags, lint advises, instructions say how"
state: "done"
type: feature
priority: "high"
assignee: ["crab"]
labels: ["board","team"]
rank: "000000001l"
created: 2026-12-21
updated: 2026-12-21
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["mouse","crab"]
done_at: "2026-12-23T02:04"
done_release: "v2612.0.27"
---

## Goal
Agents organize work with tags: task new offers the board's tags, lint advises on untagged open tasks, instructions explain tags.

## Purpose
jhf 2026-12-21 18:26 local: statbus's board, after its cleanup, uses tags well (pr, half-done, release-check, branches, next-release, owner-decision, plus area tags); encourage that. hug's own board had 155 of 181 open tasks untagged and no tag list.

## Principle
Tags stay plain labels (system tags are 3p2eks). Two kinds in the advice: an area, and a workflow state the board cannot otherwise express (pr, half-done, owner-decision, next-release). Advice, never an error.

## Details
hug setup's AGENTS.md section and the role texts (huginn/internal/team/texts) gain two lines on tags. hug task new without --tag prints the board's tags as a next: line. crab tagged hug's 181 open tasks on 12-21 (tui, board, team, land, memory, cost, docs, paper-cut, owner-decision).

## Depends on

## Acceptance
- [x] Test: hug task new without --tag on a board with a tag list prints 'next: hug task set ID --tag …' naming the listed tags
- [x] Test: lint gives advice (not an error) for an open task with no tag when the board lists tags
- [x] The AGENTS.md section and role texts say how to tag: one area tag, plus a workflow tag when needed (golden)

## Notes

crab rulings: base on origin/main. (1) hug task new without --tag, on a board whose hug.toml has tags = [...]: one line, 'next: hug task set ID --tag NAME   (tags: tui, board, team, ...)', the most used first by count on open tasks, at most 8 names and then 'N more: hug task tags'. NAME stays a placeholder: hug does not guess a tag. A board with no list: nothing. The MCP task_new reply carries the same line. (2) hug task new takes --tag itself (repeatable, same checks as set --tag) if it does not already: a tag at birth is one command, not two; then the next: line is only for a new without it. (3) lint: advice, never error, code untagged, for an open task with no tag when the board has a list; one summary line on the board, not one per task (hug has about 180 open tasks). (4) hug setup's AGENTS.md section and texts/common.md: two short sentences: one area tag, plus a workflow tag (pr, half-done, owner-decision, next-release) when the board cannot say it otherwise; hug task tags lists them. The AGENTS.md section has goldens and a size people read every session: keep it to that. Fail first, changelog.d/np32aj.md, full scripts/pretest once at the end, do not wait for CI, no stops between steps, then ask me for review.


crab, read whole at 7363f7738: good, small and clear. Two points. (1) UntaggedFinding says how many open tasks lack a tag, but not which, and its fix ('hug task tags') does not help to find them: name the ids, the first 5 by rank and then 'N more', and make the fix a command that tags the first one: hug task set ID --tag NAME; if every id is wanted, say the command that lists them, if hug has one. (2) new --tag repeats the word check of set --tag by hand: one function for both, so that they cannot drift; same message, same fix shape. Let the running pretest finish if it is past the cli package, otherwise stop it; after the change scripts/pretest > FILE 2>&1; echo exit=$?, no waiting for GitHub, then ask review.
crab read 3152a3d09: both points are done well. One clash: xgnv9c is on main since 05:04Z and took cache version 46. Rebase on origin/main and make yours 47 (cache.go comment and fingerprint_test.go), keep xgnv9c's 46 as it is.
check 1: TestNewWithoutTagOffersTheBoardsTags (cli/untagged_test.go) and TestNewOverMCPOffersTags (mcp/newtags_test.go); red first at d530f8952 (local: next empty, unknown flag --tag; the CI run 51245412373 on that SHA did not finish when I looked, not checked), green at 3c197465e: scripts/pretest exit=0
check 2: TestLintAdvisesUntaggedOnce, TestLintUntaggedNamesFiveThenMore: one board row, code untagged, exit 0, ids named; green at 3c197465e, scripts/pretest exit=0
check 3: TestAgentSectionSaysHowToTag (cli) and TestCommonSaysHowToTag (team): one two-sentence line in setup.go agentSection and texts/common.md; green at 3c197465e
mouse: 3c197465e on np32aj and ci/np32aj. Rebased on origin/main; cache schema 47 (main's 46 kept), fingerprint 9f00fc0b. Done from review: untagged advice names the first 5 ids by rank then 'N more', fix 'hug task set FIRSTID --tag NAME' (TestLintAdvisesUntaggedOnce, TestLintUntaggedNamesFiveThenMore); one task.CheckTagWord for set --tag and new --tag (TestNewTakesTagAtBirth checks both messages). New without --tag replaces next: (take) with the tag line, as ruled. scripts/pretest exit=0 at 3c197465e (/tmp/mouse/pretest3.out). Not done: step 3 mutants (guards not removed one by one), CI 18/18 not checked (told not to wait); changelog.d/np32aj.md is in.
mouse: mutants on 3c197465e (each applied to a clean tree, then reverted; git status clean): (1) TagAsk without its no-list guard: TestNewOnBoardWithoutTagListSaysNothing fails. (2) UntaggedFinding without it: TestNewOnBoardWithoutTagListSaysNothing fails. (3) closed tasks counted as open: TestLintAdvisesUntaggedOnce and TestLintUntaggedNamesFiveThenMore fail. (4) CheckTagWord always passes: TestNewTakesTagAtBirth fails. (5) tag line also on a tagged new (!newWithTag removed): TestNewTakesTagAtBirth fails. (6) NameShown 8 to 9: TestNewWithoutTagOffersTheBoardsTags fails. Not mutated: the 5-ids cap (TestLintUntaggedNamesFiveThenMore pins the text but I did not remove the cap). CI 18/18 on 3c197465e not checked by me. Approved by crab; landing is not mine.
hug land (crab): step: replayed 3c197465e03618ce9957e1c4108eb77adac3f719 as 4c8bc1e8850d3eecb6f630e432b39318a86e0c6a onto origin/main b35468a1a3caa1ca50510bcbba2bc29795f0a4c7
hug land (crab): step: pushed 9859139920bfceb96eeea54cd22509aa4f1d592c to ci/np32aj-ed2rtb-land
hug land (crab): step: CI run 51258417604 on 9859139920bfceb96eeea54cd22509aa4f1d592c
hug land (crab): step: local green 9859139920bfceb96eeea54cd22509aa4f1d592c extras
hug land (crab): step: local green 9859139920bfceb96eeea54cd22509aa4f1d592c macos
hug land (crab): on main 4c8bc1e8850d3eecb6f630e432b39318a86e0c6a (CI RUN 51258417604, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed d530f89 on main 2026-12-23: np32aj: tests first: new offers the board's tags, lint advises untagged…
landed fa04aa9 on main 2026-12-23: np32aj: new asks for tags and takes --tag, lint advises untagged, instructions…
landed 3c19746 on main 2026-12-23: np32aj: untagged advice names the first five tasks and a fix that tags one; one…
landed 4c8bc1e on main 2026-12-23: Land np32aj on main (np32aj)
shipped in v2612.0.27 (d530f89)
## History
- 2026-12-23T00:14 todo -> doing/active (take)
- 2026-12-23T01:30 doing/active -> doing/review (review: mouse ticked the last own check)
- 2026-12-23T01:30 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T01:30 review 1 acknowledged by crab
- 2026-12-23T01:30 answered review, by crab, for mouse (doing/review -> doing/active):
  > review by crab
  APPROVE 3c197465e03618ce9957e1c4108eb77adac3f719 read whole at three commits, the last after the rebase: tags offered at birth, one advice line for the board that names five tasks and a runnable fix, one word check for both commands, cache version 47 beside xgnv9c's 46. Full pretest green on this commit.
- 2026-12-23T01:30 answer 1 delivered to mouse (01a2a11b-3623-7718-8844-d08ef8104784): hug's PiG extension, pid 75480
- 2026-12-23T01:32 mouse read the answer: hug task note np32aj "mouse: mutants on 3c197465e (each applied to a clean tree, then reverted; git status clean): (1) TagAsk without its no-…"
- 2026-12-23T01:32 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T01:32 outcome 1 acknowledged by crab
- 2026-12-23T01:33 handed to crab: mouse's session went silent (last seen 2026-12-03 10:55)
- 2026-12-23T02:04 doing/active -> done (done); was doing_since: 2026-12-23T00:14
