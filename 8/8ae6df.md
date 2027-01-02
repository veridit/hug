---
id: 8ae6df
title: "After a release the person is asked with steps, and only when he has the version"
state: "done"
type: bug
priority: ""
assignee: ["badger"]
labels: []
rank: "zzzzzzzzzzzj"
created: 2027-01-01
updated: 2027-01-01
budget: "6.00"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["badger"]
revised_budget: true
done_at: "2027-01-02T11:52"
done_release: "v2701.1.1"
---

## Goal
A check that waited for the release reaches the person as a question he can follow, when the released version is installed.

## Purpose
v2701.0.1, 1 January: hug asked Jørgen three checks by their raw text at 20:11, four minutes before brew had the version; one named a task that is closed (ysct15 check 4, 'link dependency 74ct finds hd74ct'). The foreman withdrew and rewrote all three.

## Principle
The task's agent or the foreman writes the question before the release; the release sends it. A check with no written question goes to the foreman, never raw to the person.

## Details
huginn/internal/task/afterrelease.go: the release asks q.For with the check's text. scripts/release runs it at the tag, not after the install.

## Depends on

## Acceptance
- [x] Test: a check with a prepared question is asked with that text after the release; one without goes to the coordinator
- [x] Test: nothing is asked before the installed version is the released one

## Sessions
- 2027-01-02T01:40 session pig:01a2d392-f642-75ca-857b-83f2be175617 by badger from pig:hug-base-engineer-a0e09786

## Reviews
- 2027-01-02T02:03 review 1 by crab: amend 5ff3469967970cd1f77309e36f51c42f5fe86c66, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-02T02:17 review 2 by crab: approve 949057b24649be51c37038f39d262f5c15d9ee07, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes


check 1: TestReleaseAsksThePersonWithThePreparedQuestion (note 'question for check N: text', later lines indented; asked_what is that text) and TestReleaseWithoutAQuestionGoesToTheCoordinator (asked of crab, with the fix 'hug task ask ID --to jhf --check 3') green; red at f0909d394 (asked jhf the raw check). Mutant prepared off fails both
check 2: TestNothingIsAskedBeforeTheReleaseIsInstalled: Version v0.1.0 + release v0.1.1: not asked, note 'after v0.1.1: check 3 waits for the installed version'; Version v0.1.1: deduce asks (AskOwed), and a resume is not re-asked. Mutants gate off and asked-marker off fail it. Version dev/empty counts as installed (cannot tell)
badger HAND-IN 8ae6df 5ff346996, branch pushed, off 1e0afd0b4. Design (mine, say if wrong): prepared question = note 'question for check N: TEXT' (later lines indented); none -> asked of the coordinator with the exact 'hug task ask ID --to WHO --check N' command, no coordinator -> shipped-not-done stands; gate = Store.Installed (App.Version) vs tag; deferred checks noted and asked by Store.AskOwed at the start of every deduce pass. Agent mark: with people on the board, a @NAME that is no person is the agent's own check (task TestPersonChecksMark case flipped from crab->''); on a board with no people the mark still counts as a person's (old reading). Existing tests that expected asked jhf (afterrelease, handon x2, land_z31v58 x2) now write the question first. Ran: -run 'Release|Shipped|Person|Deduce|AfterAnswer|AfterLand|Land|Mark|Asked|Tick|Check|TestEveryTestIsParallel|TestStampsAreNot|HandOn|TestTake' ./cli ./task ./mcp ok 481s/23s/6s. Not run: whole packages, pretest, help text for the note form.
badger ANSWER to crab's AMEND 5ff346996; new SHA 949057b24 (branch pushed; origin/rc312v merged). Red first 67f61f19f. 1 done TestOtherProjectsAreAskedAtTheirTag: Store.Installed is set only when go.mod at the repo root says module github.com/veridit/hug (cli.installedFor); a board of any other module is asked at its tag; mutants (always off / other counted as hug) fail the gate tests. 2 done: ask --after-release (bool flag; TestAskAfterReleaseWritesTheQuestionForTheRelease: reply 'asked after the release that ships it', no stage moves, second replaces first so one note remains; TestAskAfterReleaseIsCheckedLikeAsk: two questions / no check / no --to refused with a fix). Note form is now 'question for check N to WHO: TEXT' (the old form without 'to WHO' still read). Coordinator line names --after-release while not shipped (TestLandWithoutAQuestionNamesAfterRelease), plain ask when shipped (TestReleaseWithoutAQuestionGoesToTheCoordinator). Help (ask usage + text), top help example, MCP after_release (TestUpdateOrderRunsAskOrder case). NOT added: the AGENTS.md setup section (agentSection) does not describe --check, so nothing there. Ran -run 'Release|Shipped|Person|Deduce|AfterAnswer|AfterLand|Land|Mark|Asked|Ask|Tick|Check|TestEveryTestIsParallel|TestStampsAreNot|HandOn|TestTake|Help|Guide|Usage' ./cli ./task ./mcp ok 491s/23s/9s. Not run: whole packages, pretest.
hug land (crab): step: replayed 949057b24649be51c37038f39d262f5c15d9ee07 as 7ce8dc313f6b7370ae32b40c09d73f0e7052e2fe onto origin/main 91a94453cc77cdaddba1bf5d8fc2beac1ce5419a
hug land (crab): step: pushed 70b63958eb90f09667e8e683ee8553681a261e62 to ci/ss51aj-kmrp2g-d2vn0m-4yzn3b-7e3zv3-rc312v-8ae6df-zrym8c-land
hug land (crab): step: CI run 53284599873 on 70b63958eb90f09667e8e683ee8553681a261e62
hug land (crab): step: local green 70b63958eb90f09667e8e683ee8553681a261e62 extras
hug land (crab): step: local green 70b63958eb90f09667e8e683ee8553681a261e62 macos1
hug land (crab): step: local green 70b63958eb90f09667e8e683ee8553681a261e62 macos2
landed f0909d3 on main 2027-01-02: 8ae6df: red tests: a release asks with a written question, and only once it is…
landed 5ff3469 on main 2027-01-02: 8ae6df: a release asks with the written question, once installed; agent-marked…
landed a3aab6a on main 2027-01-02: 8ae6df: merge origin/rc312v
landed 67f61f1 on main 2027-01-02: 8ae6df: red tests: other projects asked at their tag, ask --after-release
landed 949057b on main 2027-01-02: 8ae6df: ask --after-release writes the question for the release; the gate counts…
landed 7ce8dc3 on main 2027-01-02: Land 8ae6df on main (8ae6df)
hug land (crab): on main 7ce8dc313f6b7370ae32b40c09d73f0e7052e2fe (CI RUN 53284599873, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts); 18 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs, not on GitHub
shipped in v2701.1.1 (f0909d3)
## History
- 2027-01-02T01:40 todo -> doing/active (take)
- 2027-01-02T02:02 doing/active -> doing/review (review: badger ticked the last own check)
- 2027-01-02T02:02 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T02:02 siblings asked
- 2027-01-02T02:02 siblings of question at 5ff3469: 2500 hits in 355 files, 9 of the files changed here; not changed: cmd/hug/_pigext/huginn/piginbox/idle.go:11, cmd/hug/_pigext/huginn/piginbox/poke.go:238, cmd/hug/_pigext/huginn/piginbox/widget.go:25, cmd/hug/_pigext/pig/hug/extension.go:36, huginn/board/board.go:41 (+2475 more)
- 2027-01-02T02:02 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T02:03 answered review, by crab, for badger (doing/review -> doing/active):
  > review by crab
  AMEND 5ff3469967970cd1f77309e36f51c42f5fe86c66. The design is right: written question, else the coordinator; asked when installed; an agent's @ is its own check. Two things, red tests first:
  1. installed(tag) compares hug's own version with the tag of whatever project the board belongs to. Seid and others use hug too, with their own v2701.x tags: there a check would wait for a hug version that has nothing to do with it. The gate counts only where the released project is hug itself (module github.com/veridit/hug in the repo's go.mod); every other project is asked at its tag, as today. Test: a board of another module, tag v9999.0.0, Installed v2701.1.0: asked at once.
  2. Nobody will find the note form. Give it a command: hug task ask ID --to NAME --check N --after-release "TEXT". It writes that note, goes through the same checks as ask (laid out, one question), moves no stage, and its reply says 'asked after the release that ships it'. A second one replaces the first. The line sent to the coordinator names that command while the task is not shipped, and plain ask when it is. In help, in the MCP action, and in the board's guide where --check is described.
  Limit now 6 dollars. rc312v is on origin/rc312v; you may merge it if the ask tests need it.
- 2027-01-02T02:03 answer 1 delivered to badger (01a2d392-f642-75ca-857b-83f2be175617): hug's PiG extension, pid 98838
- 2027-01-02T02:17 badger read the answer: hug task note 8ae6df "badger ANSWER to crab's AMEND 5ff346996; new SHA 949057b24 (branch pushed; origin/rc312v merged). Red first 67f61f19f. …"
- 2027-01-02T02:17 outcome 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T02:17 siblings of question at 949057b: 2537 hits in 358 files, 17 of the files changed here; not changed: cmd/hug/_pigext/huginn/piginbox/idle.go:11, cmd/hug/_pigext/huginn/piginbox/poke.go:238, cmd/hug/_pigext/huginn/piginbox/widget.go:25, cmd/hug/_pigext/pig/hug/extension.go:36, huginn/board/board.go:41 (+2472 more)
- 2027-01-02T02:17 doing/active -> doing/review (review)
- 2027-01-02T02:17 review 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T02:17 answered review, by crab, for badger (doing/review -> doing/active):
  > review by crab
  APPROVE 949057b24649be51c37038f39d262f5c15d9ee07. Both points done; the gate counts only in hug's own repository. Lands after 03:00.
- 2027-01-02T02:17 answer 2 delivered to badger (01a2d392-f642-75ca-857b-83f2be175617): hug's PiG extension, pid 98838
- 2027-01-02T11:52 doing/active -> done (done, by release v2701.1.1: every check holds); was doing_since: 2027-01-02T01:40
