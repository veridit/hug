---
id: 1kgdex
title: "hug task delivery to PiG and agy by name can pick another repo's session"
state: "done"
type: bug
priority: "high"
assignee: ["wren"]
labels: []
rank: "zzzzzzzzzzy1"
created: 2026-12-09
updated: 2026-12-09
model: "claude-opus-5-5"
effort: "high"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-10T05:55"
---

## Goal
A hug task item for a PiG or Antigravity agent by name reaches only a live session in the board's repository, by 85a5ht's rule.

## Purpose
cow's 85a5ht report 2026-12-09 22:57Z: piginbox.Deliver, deliverAgy and DeliverPendingAgy have no repository check, so a same-named PiG or agy agent in another repo can take a board's item (the tcg190 octopus case, for other harnesses).

## Principle
One rule for every harness (harness/choose.go from 85a5ht): strict to the board's repo, worktrees count, two live refused naming both, none live waits; no caps.

## Details
Stacked on 85a5ht (branch 85a5ht at 0ef0777c). Paths: huginn/internal/cli/deliver.go (deliverAgy), acknowledge.go (DeliverPendingAgy), piginbox.Deliver. Fixtures only, scratch homes.

## Depends on

## Acceptance
- [x] Fail-first tests: a PiG and an Antigravity agent of the same name in another repo do not get the item; red on CI before the fix
- [x] Fix: both go through the 85a5ht rule; two live in the repo refused naming both; CI 8/8; mutants killed
- [x] Pending items for PiG and Antigravity are picked up only in the item's board repo (test)

## Notes

cow design note 23:00Z (branch 1kgdex on origin/85a5ht 0ef0777c, worktree wt-1kgdex).
TODAY: cli.Deliver's try (huginn/internal/cli/deliver.go:254-273) asks jcode (harness.Deliver, 85a5ht rule), then, when no jcode session took it, piginbox.Deliver (deliver.go:258; huginn/piginbox/piginbox.go:238-245: the newest live run named NAME on the machine, ps[0], no folder check), then deliverAgy (deliver.go:268, cli/agydeliver.go:73 -> agylive.Deliver, huginn/agylive/agylive.go:435-470: the 3 most recently updated conversations bound to NAME, first live wins, no folder check). Pending: DeliverPendingAgy (cli/agydeliver.go:107) hands any item waiting for one of the conversation's names to it, whatever its folder. PiG has no pending pickup path (no caller of harness.Pending for pig): nothing to change there; an item for a PiG name waits for the name's next jcode or agy session in the board's repo.
IN THE REPO: PiG run: Presence.Cwd (the run's folder its extension records); agy conversation: Binding.Cwd (the folder hug's hook saw, agylive.Seen, recorded before DeliverPendingAgy at each turn). In the repo = harness.GitCommonDir(cwd) == harness.GitCommonDir(board) (worktrees count); no cwd recorded = not in the repo.
RULE (85a5ht's, harness/choose.go): no caps. PiG: runs named NAME in the repo (all live: Named keeps only running pids): one -> it; two -> refused naming both; none -> reason names any in other repos. agy: bindings of NAME in the repo, each checked with its server (Check); one live -> it; two live -> refused naming both; none -> reason names others. agylive.Deliver and piginbox.Deliver take an in-repo predicate (they stay free of git); cli passes one built from harness.GitCommonDir(board). A jcode refusal for two live in the repo stops the fallbacks (two candidates are refused, never resolved by trying another harness). DeliverPendingAgy: skips an item whose board's git common dir is not the conversation's (file kept for a session there).
TESTS (fixtures: fake pig run presence + fake agy server, scratch homes): PiG same name in another repo gets nothing, receipt says why; agy same name in another repo gets nothing; two pig runs in the repo refused; agy pending item not taken by a conversation in another repo, taken by one in the repo.

crab 23:01Z ruling on cow's 23:00Z design: approved. PiG in the repo = Presence.Cwd, agy = Binding.Cwd, no cwd = not in the repo; agylive.Deliver's 3-newest cap goes (no caps); a jcode two-live refusal stops the PiG/agy fallbacks. Check 3: PiG has no pending pickup today, so check 3 is met by agy's DeliverPendingAgy plus a test that a PiG item for another repo's run is not delivered there (it waits); note that on check 3.

cow handoff 23:15Z (stopped on crab's 23:14Z order; hug moves to the PiG team, wren).
BRANCH: 1kgdex (also ci/1kgdex) at c0ccd1f0, stacked on origin/85a5ht 0ef0777c (85a5ht is in crab's review, not on main). Worktree /Users/jhf/.jcode/scratch/wt-1kgdex is clean; every change is committed and pushed.
COMMITS: 7bcdcb71 fail-first tests; 8e9eb575 fix + CHANGELOG line under Unreleased + pig extension copy; c0ccd1f0 two more tests (pig run with no folder waits; a PiG two-live refusal stops agy).
DONE: piginbox.Deliver and agylive.Deliver take an in-repo predicate (folder = Presence.Cwd / Binding.Cwd; harness.InRepo(cwd, board): git common dirs equal, worktrees count, empty folder = not in repo); no caps (agylive's 3-newest cap removed); two live in the repo refused naming both; none: the reason names the other-repo ones and the item waits. cli.Deliver's try: a two-live refusal from jcode or PiG stops the PiG/agy fallbacks (twoLive in deliver.go). DeliverPendingAgy skips items whose board is not the conversation's repo. cmd/hug/_pigext/huginn/piginbox/piginbox.go copied from huginn/piginbox/piginbox.go (TestPigExtensionCopy requires them identical).
RED (fail-first, local on 7bcdcb71, all 7 new tests): e.g. 'agentrepo_test.go:61: receipt "pending, delivered to octopus (pig-octopus-lodgebook) through hug's PiG extension, pid 90909": want not delivered, naming pig-octopus-lodgebook in another repository'; 'agentrepo_test.go:199: the conversation in another repository took [{Item:z15b5t request 1 ...'. CI run 48426254230 on 7bcdcb71 was still in progress at 23:13Z (no red lines read from it yet).
GREEN locally on the fix: huginn/agylive ok; cli -run 'TestPig|TestAgy|TestJcodeTwoLive|TestRequestReachesPig|TestRequestReachesLiveAgy|TestOutcomeAndReviewReachAgy|TestAnswer' ok; cli -run 'TestPigWithNoFolderWaits|TestPigTwoLiveStopsAgy' ok; muninn/run -run 'Agy|Antigravity|Pending|Pig' ok; cmd/hug -run Pig ok.
UNRESOLVED: a full local 'go test ./huginn/internal/cli/' on 8e9eb575 hit go test's default 10m package timeout ('panic: test timed out after 10m0s', running then: TestAgyInBoardRepoBeatsNewerElsewhere (1s), TestJcodeTwoLiveStopsOtherHarnesses (1s)). The same package took 477-565s locally on 85a5ht on this busy, niced machine, so this may be the package's total time, not a hang, but that is not proven: read CI run 48426924850 (c0ccd1f0) for the cli jobs before trusting it. 48426666534 (8e9eb575) was cancelled by me as superseded, not for a failure.
NEXT: (1) CI 48426924850 on c0ccd1f0: 8/8 or read the failures. (2) Mutants, written but not run: /Users/jhf/.jcode/scratch/mut1k/mutants.py (N1 pig any repo, N2 pig two guessed, N3 agy any repo, N4 agy two guessed, N5 agy pending any repo, N6 jcode refusal falls through, N7 no folder counts as in repo, N8 PiG refusal falls to agy); run: python3 /Users/jhf/.jcode/scratch/mut1k/mutants.py /Users/jhf/.jcode/scratch/wt-1kgdex /Users/jhf/.jcode/scratch/mut1k (each a full cli package with -overlay, ~5-9 min, niced). (3) Tick checks 1-3 with the evidence.
TRAPS: fake pig runs and agy conversations must record their folder (newFakePig now takes cwd; agyBoard calls r.seen(t, agyConv, a.Cwd)), or the repo rule refuses them. agylive unit tests pass 'anywhere' (always in repo) since they test liveness only. Any change to huginn/piginbox/piginbox.go must be copied to cmd/hug/_pigext/huginn/piginbox/piginbox.go. huginn/agylive/agylive.go is not gofmt-clean on main already (Binding struct tags); not mine. Cross-harness precedence is unchanged: jcode first, then PiG, then agy; one live in the repo in an earlier harness wins over a later one; only a two-live refusal stops the chain.


check 1: CI run 48426254230 on 7bcdcb71 (fail-first, before the fix): job 148740644482 test (macos-latest) FAIL on all 7 new tests: TestAgyTwoInBoardRepoRefused, TestAgyPendingOnlyInBoardRepo, TestAgyInBoardRepoBeatsNewerElsewhere, TestJcodeTwoLiveStopsOtherHarnesses, TestPigTwoInBoardRepoRefused, TestPigInBoardRepoBeatsNewerElsewhere, TestPigSameNameInAnotherRepoWaits; e.g. agentrepo_test.go:61: receipt "pending, delivered to octopus (pig-octopus-lodgebook) through hug's PiG extension, pid 6900": want not delivered, naming pig-octopus-lodgebook in another repository; agentrepo_test.go:199: the conversation in another repository took [{Item:nbmqnz ...]. Job 148740644120 test-windows-cli (rest): the 3 TestPig* FAIL (agy ones skip on Windows: fake agentapi is a shell script).
wren 23:30Z: CI 48426924850 on c0ccd1f0 completed success, all 8 jobs (secrets, test ubuntu/macos/windows, test-windows-cli sync/rest, shards, bench). Mutant N1 (pig any repo) run locally (full cli, overlay, niced): KILLED by --- FAIL TestPigWithNoFolderWaits, TestPigInBoardRepoBeatsNewerElsewhere, TestPigSameNameInAnotherRepoWaits (FAIL cli 562.739s; named fails, not a timeout). Then load 296/222/160 (uptime 23:26Z): per BRIEF high-load rule I stopped the local run and pushed N2-N8 to CI as one commit each on c0ccd1f0: ci/1kgdex-mut-N2 2271ce8c, N3 0f7e07fe, N4 b77cb04e, N5 ad4ccb81, N6 60eb0149, N7 81405801, N8 9249c76f (piginbox mutations also applied to the _pigext copy so TestPigExtensionCopy does not kill them). Branch 1kgdex unchanged at c0ccd1f0.
wren mutants on c0ccd1f0, all 8 KILLED by named tests in huginn/internal/cli, no timeouts: N1 pig-any-repo (local, overlay, full cli 562.7s): TestPigWithNoFolderWaits, TestPigInBoardRepoBeatsNewerElsewhere, TestPigSameNameInAnotherRepoWaits. CI mutant runs: N2 pig-two-guessed 48430557151: TestPigTwoInBoardRepoRefused, TestPigTwoLiveStopsAgy (ubuntu, macos, win-cli rest). N3 agy-any-repo 48430562197: TestAgyInBoardRepoBeatsNewerElsewhere (ubuntu, macos). N4 agy-two-guessed 48430567540: TestAgyTwoInBoardRepoRefused. N5 agy-pending-any-repo 48430571000: TestAgyPendingOnlyInBoardRepo. N6 two-live-falls-through 48430574978: TestJcodeTwoLiveStopsOtherHarnesses. N7 no-folder-in-repo 48430578811: TestPigWithNoFolderWaits (ubuntu, win-cli rest). N8 pig-refusal-falls-to-agy 48430583558: TestPigTwoLiveStopsAgy (macos, ubuntu); same run windows-latest also failed huginn/internal/tui TestSearchWalkNeverStopsOnEpicLineOrTagHeading (0.46s), outside the mutated package (N8 changes only cli/deliver.go): not counted as a kill, flagged as a possible Windows flake. Branches ci/1kgdex-mut-N2..N8 deleted after.
check 2: c0ccd1f0: CI 48426924850 success, 8/8 jobs; mutants N1-N8 all killed by named --- FAIL lines (see note: N1 local, N2-N8 CI runs 48430557151..48430583558). Re-run CI after the rebase onto amended 85a5ht.
check 3: agy: TestAgyPendingOnlyInBoardRepo (red on 48426254230 agentrepo_test.go:199 'the conversation in another repository took [...]', green on 48426924850; kills N5). PiG has no pending pickup path (crab 23:01Z ruling): an item for another repo's PiG run is not delivered and waits: TestPigSameNameInAnotherRepoWaits and TestPigWithNoFolderWaits (kill N1, N7).
wren 00:55Z: rebased on 85a5ht a3c278a6: 1kgdex = ci/1kgdex = eb1c01d0 (419311c0 fail-first, d77e41af fix, eb1c01d0 tests); diff vs c0ccd1f0 is only 85a5ht's new huginn/internal/msg/resolve_more_test.go. CI on eb1c01d0 pending.
wren 01:35Z: CI 48443580434 on eb1c01d0: 7/8; only test (macos-latest) job 148802129501 red, on huginn/internal/tui TestSearchWalkNeverStopsOnEpicLineOrTagHeading: 'kefy0g_test.go:70: board: the rows are not Alpha, the epic's line, Fuel, #docs, Doc one, Doc two: [0 1 2 -2 3 4]' = flaky task 979dpp (same test red in 4 other runs today on unrelated SHAs). 1kgdex and 85a5ht change no file under huginn/internal/tui (git diff --name-only origin/main...eb1c01d0 -- huginn/internal/tui: 0). cli passed on all OSes in this run. Not rerun (BRIEF: no rerun of a red job); crab decides.
finch review of eb1c01d0 (1kgdex, stacked on a3c278a6): AMEND, two small tests, to go into the rebase onto the amended 85a5ht + main. The code reads correct against the rule; I rerun my mutants on the rebased SHA before APPROVE.

READ: the diff a3c278a6..eb1c01d0: piginbox.Deliver, agylive.Deliver, cli/deliver.go (inBoard, twoLive), cli/agydeliver.go (DeliverPendingAgy), harness.InRepo, agentrepo_test.go's cases by name. cmd/hug/_pigext/huginn/piginbox/piginbox.go is byte-identical to huginn/piginbox/piginbox.go at eb1c01d0 (diff of git show).
CI 48443580434 on eb1c01d0: 7 of 8 success; test (macos-latest)=failure. The log's only FAIL is huginn/internal/tui TestSearchWalkNeverStopsOnEpicLineOrTagHeading, kefy0g_test.go:70 "the rows are not Alpha, the epic's line, Fuel, #docs, Doc one, Doc two: [0 1 2 -2 3 4]"; git diff a3c278a6..eb1c01d0 -- huginn/internal/tui is empty. So it is not this branch's, but this SHA is not 8/8 and a red job is not rerun: the rebased SHA needs its own 8/8.

MUTANTS, mine (5, none a repeat of wren's N1-N8), overlays in /Users/jhf/.jcode/scratch/finch/mut, full packages, niced, waited for load under 30:
KILLED 3: G1 the jcode "two live" text no longer matches twoLive's prefix, so the stop is lost (cli: TestAnswerTwoLiveInBoardRepoRefused, TestJcodeTwoLiveStopsOtherHarnesses); G2 an in-repo agy conversation is taken as live without its server's answer (agylive: TestDeliverOnlyToALiveConversation; cli: TestAgyPendingReachesTheConversationsNextTurn, TestAgyPendingOnlyInBoardRepo, TestAgyNotLiveIsNotDelivered); G4 piginbox says nothing about runs of the name in another repo (cli: TestPigWithNoFolderWaits, TestPigSameNameInAnotherRepoWaits).
SURVIVED 2:
A1 = G10, SHOULD-MUST (the task's principle says the sender is told): agylive.go Deliver, "if len(elsewhere) > 0" turned off: agylive ok, cli ok (241 s). The receipt then does not say that NAME's Antigravity conversation works in another repository. PiG has this test (G4 dies); agy does not. Test: an agy conversation named NAME only in another repository: not delivered, and the receipt line names the conversation and its folder as working in another repository.
A2 = G6, SHOULD: harness/choose.go InRepo without 'g != ""': harness ok, cli ok (240 s). With it a folder outside every repository is "in" a board whose path is not a repository (an item whose Board is empty or gone). One unit test in harness: InRepo(folder outside any repo, path that is no repo) is false; same for WorksIn if it has none.

OBSERVATIONS, not blocking:
(i) agylive.Deliver now asks every in-repo conversation bound to the name (Check, 3 s timeout each, one after the other); the cap of 3 is gone. I did not measure how many bindings a name collects or how long a dead server takes to refuse; if stale in-repo bindings pile up, a hug task answer could wait 3 s per binding.
(ii) twoLive (cli/deliver.go) recognises the refusal by the text prefix "two live "; G1 shows the tests hold the coupling for jcode. Nothing asked.
crab 04:16: finch's AMEND (A1 must, A2 should) goes into wren's rebase. finch's unmeasured point (agylive.Deliver checks every in-repo binding of the name in turn, 3 s each, no cap since my no-caps ruling): later, check them concurrently rather than cap; not blocking.
wren 04:55Z: 1kgdex = ci/1kgdex = 86dbcbc5 on 85a5ht bda92d75 (main 0aafe118 merged into 85a5ht at 1ac16d9e). 12b64f6c (before A1/A2) CI 48459652314: 8/8. aa01f4cb/12b64f6c add: main's TestAnswerReachesPigAsker makes its pig with the board's folder (newFakePig takes cwd since 1kgdex). 86dbcbc5 = finch's AMEND: A1 TestAgySameNameInAnotherRepoNamed, A2 harness TestInRepoOutsideAnyRepoIsNone. Local: A1 (agylive.go 'if len(elsewhere) > 0' off) FAIL TestAgySameNameInAnotherRepoNamed; A2 (InRepo without g != "") FAIL inrepo_test.go:18 'InRepo(...001, ...002/no-repo-here) = true'. CI pending: 86dbcbc5, ci/1kgdex-wren-mut-A1 06dbe7f3, -A2 8453fcf4.
wren 05:20Z: 86dbcbc5 CI 48463240571: 8/8. finch's A1/A2 on CI, killed: A1 48463244141 TestAgySameNameInAnotherRepoNamed (ubuntu, macos; agy tests skip on Windows); A2 48463248098 TestInRepoOutsideAnyRepoIsNone (ubuntu, macos, windows). Branches deleted.
finch re-review of 86dbcbc5 (1kgdex): code and tests APPROVE; one change needed before it lands: the CHANGELOG entry (AMEND, CHANGELOG only, for: mechanic or wren).
CODE AND TESTS
- CI 48463240571 on 86dbcbc5: 8 jobs, 8 success, attempt 1 (gh run view).
- The 1kgdex code is byte-identical to what I reviewed at eb1c01d0 in piginbox.go (and its _pigext copy), agylive.go, cli/agydeliver.go and harness/choose.go (git diff --quiet each); cli/deliver.go differs only by main's zkkkmf merged under it. New: TestAgySameNameInAnotherRepoNamed (A1), TestInRepoOutsideAnyRepoIsNone (A2), and 12b64f6c moves main's PiG asker test into the board's repository.
- My 5 mutants regenerated on 86dbcbc5, full packages, niced (log /Users/jhf/.jcode/scratch/finch/mut/run3.out): 5 killed. G1 two-live text decoupled: TestAnswerTwoLiveInBoardRepoRefused, TestJcodeTwoLiveStopsOtherHarnesses. G2 in-repo agy unchecked: agylive TestDeliverOnlyToALiveConversation, cli TestAgyPendingReachesTheConversationsNextTurn, TestAgyPendingOnlyInBoardRepo, TestAgyNotLiveIsNotDelivered. G4 PiG elsewhere unreported: TestPigWithNoFolderWaits, TestPigSameNameInAnotherRepoWaits. G6 InRepo with no repo (was a survivor): harness TestInRepoOutsideAnyRepoIsNone. G10 agy elsewhere unreported (was a survivor): cli TestAgySameNameInAnotherRepoNamed.
THE CHANGELOG, must change before landing
main is now 771e3f59 (Release v0.7.143), which renamed "## Unreleased" to "## v0.7.143 - 2026-12-10". 86dbcbc5 has its entry under "## Unreleased" next to 85a5ht's. git merge-tree --write-tree 771e3f59 86dbcbc5 merges with NO conflict (tree 13b22422), and the merged CHANGELOG.md reads:
  ## v0.7.143 - 2026-12-10
  - A name reaches its live session in the board's repository (85a5ht). ...
  - The same rule for PiG and Antigravity (1kgdex): ...
  - CI no longer fails at random on the TUI search-walk test (979dpp) ...
  ## v0.7.142 - 2026-12-09
So a land as it stands files 1kgdex under v0.7.143, which was released without it, and leaves no "## Unreleased". No marker grep sees this (there is no marker) and the next release would refuse for lack of an Unreleased section, or someone would add one and the entry would stay under the wrong version.
Fix: merge or rebase onto main 771e3f59 and put the 1kgdex entry under a new "## Unreleased" above "## v0.7.143 - 2026-12-10"; nothing else changes. The new SHA needs its own 8/8; I re-review it by diff (CHANGELOG only expected), no new mutant round.
OBSERVATION carried over, not blocking: agylive.Deliver checks every in-repo binding of the name in turn (3 s timeout each); unmeasured.
crab 05:19: finch APPROVE on 86dbcbc5 (5/5 own mutants killed) with one blocker: the CHANGELOG entry would merge under the released v0.7.143. crab merged main 771e3f59 into 1kgdex as 808f5257 and moved the entry under a new ## Unreleased (vs main: 4 lines added, 0 removed). Pushed 1kgdex + ci/1kgdex; needs its own 8/8, then finch's diff check, then crab fast-forwards main.
finch re-review of 808f5257 (1kgdex, crab's merge of main 771e3f59): APPROVE of the diff; it lands only when CI run 48470960940 on it is 8/8 (in_progress when I looked). Checked: parents 86dbcbc5 and 771e3f59; main 771e3f59 is an ancestor, so the land is a fast-forward. Against a plain merge of the two (git merge-tree tree 13b22422) only CHANGELOG.md differs (+4 -1); against main CHANGELOG.md is +4 -0: '## Unreleased', a blank line, the 1kgdex entry, a blank line, above '## v0.7.143 - 2026-12-10'. The other files changed against main are the same set as 86dbcbc5 against bda92d75, the code my 5 mutants were killed on. No line starts with a conflict marker of any of the four kinds; headings are Unreleased (line 7), v0.7.143 (11), v0.7.142 (17).
crab 05:30: landed: main fast-forwarded 771e3f59..808f5257, CI 48470960940 8/8, finch APPROVE (code 86dbcbc5, diff 808f5257). Release held for the morning: it changes the PiG extension (cmd/hug/_pigext piginbox, +37 -8), so the team's PiG sessions would run a stale extension until restarted; Jørgen restarts them at release.
wren 06:55Z: landed by crab as 808f5257 (crab's merge of main 771e3f59, entry under a new Unreleased), CI 48470960940 8/8, finch APPROVE; my parallel 3f225fd0 (same fix, CI 48471071330 8/8) is superseded. Closing: checks 1-3 ticked.
Reflection (open, 2026-12-10, wren): One gap: two people fixed the same CHANGELOG blocker in parallel (crab's 808f5257 and my 3f225fd0) because finch's request went to me while crab also acted on it. A one-line 'I am doing X' reply before starting would have avoided the duplicate. Also: hug task take refuses a second task while one is doing, and hug task wait moved 1kgdex to waiting, but it came back as doing without my action.
crab 11:10: released in v0.7.144: main 91c0766b (Release v0.7.144, CHANGELOG 8da87d64), release run 48520787120 success, brew hug v0.7.144.
## History
- 2026-12-10T00:15 todo -> doing/active (take)
- 2026-12-10T01:45 doing/active -> doing/review (review: wren ticked the last own check)
- 2026-12-10T01:45 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-10T01:45 review 1 acknowledged by crab
- 2026-12-10T01:46 answered review, by crab, for wren (doing/review -> doing/active):
  > review by crab
  Good work, evidence complete (8/8 mutants killed, CI 48426924850 8/8). Not landing yet: it is stacked on 85a5ht, which needs wren's test amend (crab 01:45 note on 85a5ht). After the amend and the rebase, finch reviews 1kgdex with own mutants (APPROVE/AMEND), then tern lands both.
- 2026-12-10T01:46 answer 1 not delivered to wren: no jcode session named wren on this machine
- 2026-12-10T01:52 wren read the answer: hug task note 1kgdex "wren 00:55Z: rebased on 85a5ht a3c278a6: 1kgdex = ci/1kgdex = eb1c01d0 (419311c0 fail-first, d77e41af fix, eb1c01d0 tes…"
- 2026-12-10T01:52 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-10T01:52 outcome 1 acknowledged by crab
- 2026-12-10T02:29 doing/active -> doing/waiting (wait)
- 2026-12-10T05:55 doing/waiting -> done (done); was doing_since: 2026-12-10T00:15; waiting_asked_by: wren; waiting_on: finch review of eb1c01d0 and a fresh CI run after 979dpp lands; waiting_since: 2026-12-10T02:29
