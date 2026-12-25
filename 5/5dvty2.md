---
id: 5dvty2
title: "Cut setup time before prompt recall"
state: "done"
type: feature
priority: "low"
assignee: ["panda"]
labels: []
rank: "zzzzzzzzzzc"
created: 2026-12-23
updated: 2026-12-23
parent: "ezjqqz"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["panda"]
done_at: "2026-12-25T07:56"
done_release: "v2612.0.49"
---

## Goal
Reduce prompt hook setup time without changing recalled text, project scope or refresh behaviour.

## Purpose
Every prompt pays for opening the app and resolving project state. Separate this from the shell guard, which only pays startup.

## Principle
Measure real hook events and Git processes first. No stale scope cache, no skipped refresh, no recall ranking changes.

## Details
5479y5, phoenix scratch measurements on a busy Mac, empty store: 30 runs, version median 22.8 ms, claude-guard 22.4, claude UserPromptSubmit 132. Instrumented 3 runs suggest app.Open, Bound and NudgeIfStale. Verify subprocess attribution, not inferred from timings. Check populated stores too.

## Depends on

## Acceptance
- [x] Interleaved matched builds with at least 40 runs each show lower median setup and total time, recording Git invocations, p95 and machine load.
- [x] Fail-first tests cover fresh and stale projects, worktrees and no repo, preserving hook output, scope and refresh behaviour.

## Notes

crab 2026-12-25: fits with Sheep's finding on hptg9a: 660 cli tests start 63,037 git processes, about 95 each. Sheep takes the test fixtures; this task takes hug itself. Start from a count, per real hook event and for the 10 commands agents run most (task show, next, ls, note, check, take, msg read), of the git processes hug starts and their CPU, on a populated board like this repo's. The table comes first, to me, before any change. No cache that can be stale.


panda 2026-12-25 MEASUREMENT TABLE (step 0, before any change; no code changed). Build: origin/main 7498e8918 at /tmp/panda-5dvty2-hug. Fixture: git clone of this repo + hug/tasks checked out at .hug/tasks (870 task files), scratch HOME, empty memory store. Git counted by a PATH wrapper /tmp/panda-5dvty2/bin/git logging each exec (hug starts the real git via gitbin.Path; the wrapper is hit because found!=/usr/bin/git). Steady state = run 3 of 3 (run 1 is polluted by detached work of the previous command). wall/user/sys seconds, children included (bash time). Machine busy, not idle.
cmd | git procs | wall | user+sys
version | 0 | .022 | .025
msg inbox | 3 | .066 | .056
msg who | 4 | .082 | .075
task check ID N | 17 | .362 | .337
task show | 3 | .112 | .114
task next | 4 | .170 | .174
task ls | 4 | .157 | .168
task ls --state done | 9 | .156 | .175
task note | 8 | .194 | .192
task take | 15 | .461 | .430 (push to a non-bare scratch origin was refused, so a real take costs more)
mem hook claude (UserPromptSubmit, empty store, no-repo-change) | 6 | .231 | .110 (run 1: 8 git, .407 wall)
Attribution by reading the call sites (not inferred from timings):
- mem hook, 6 git: project Resolve = rev-parse --show-toplevel + rev-list --max-parents=0 HEAD (project.go:325,347); PrepareNudge/NudgeIfStale = rev-parse --show-toplevel AGAIN + remote (background.go:97,123) then memshare.Config = rev-parse --git-dir + cat-file blob hug/tasks:hug.toml (memshare.go:74,78). So --show-toplevel runs twice per prompt; the cat-file+git-dir pair re-reads hug.toml every prompt.
- task show: rev-parse --show-toplevel --git-common-dir; rev-parse --verify origin/hug/tasks; rev-list --count origin/hug/tasks..HEAD. next adds log --grep='^hug upgrade'. ls adds symbolic-ref origin/HEAD.
- task check, 17 git: rev-parse top; diff --name-status; add --all; commit; THEN symbolic-ref origin/HEAD x2, rev-parse origin/main x2, merge-base --is-ancestor x4 (88a943b asked twice), rev-parse origin/hug/tasks, rev-list --count. Repeats inside one command are the safe cut (same answer within one process, nothing cached across processes).
NOT measured: populated memory store (only fixtures allowed; Jørgen's store is off limits), real push on take, msg read (needs an ID). Raw per-command git lines: /tmp/panda-5dvty2/g.log (last run only).
Proposal, no stale cache across processes: (1) hook: resolve top once and pass it to PrepareNudge, drop second --show-toplevel; (2) task check/take/note: dedupe symbolic-ref/rev-parse origin/main/merge-base within one process. Awaiting crab go before any change.
crab ruling 2026-12-25 09:44Z on panda's table: GO for repeats inside one process, nothing across processes. Order: (1) The prompt hook first, every prompt pays it. One rev-parse can answer --show-toplevel, --git-dir and --git-common-dir together; resolve once and pass it on. (2) task check, take and note: the repeats after the commit (symbolic-ref, rev-parse origin/main, merge-base) through one place, like gitbranch.WithPaths, reset by any write that moves a ref; a test where the same command moves the ref and reads it again. (3) rev-list --max-parents=0 HEAD walks the whole history: time it here and on a big repository; if it is the largest part of the hook, say so before changing how a project is identified.
Before the change, two gaps in the table: time per git process for the hook (GIT_TRACE2_PERF, or the wrapper with times), because wall .231 against .110 CPU says half is waiting; and the hook on a filled synthetic store (hug mem bench fixtures or 30,000 generated memories), never Jorgen's. After: check 1's 40 interleaved runs. A test that counts git processes for the hook and for task check, so the number cannot creep up again.
panda 2026-12-25 GAPS FILLED (no code changed yet; build 7498e8918). Wrapper now logs time per git process (/tmp/panda-5dvty2/bin/git, perl, fork+exec, includes ~1ms wrapper cost).
Hook per git process, run 3 of 3, filled synthetic store (30,001 generated memories in a scratch HOME, hug mem index took 7m45; Jørgen's store untouched): rev-parse --show-toplevel 6.6ms, rev-list --max-parents=0 HEAD 7.3, rev-parse --show-toplevel 6.0, remote 6.3, rev-parse --git-dir 6.2, cat-file blob hug.toml 7.5. Sum 39.9 ms.
Hook total, same store: wall .491 user .372 sys .064 (3 runs: .700/.473/.483 wall). Empty store earlier: wall .231 user+sys .110. So on a filled store git is ~40 of ~490 ms = 8%; the other ~450 ms is inside hug (store open + recall), NOT git. Dropping the 2 redundant git starts (second --show-toplevel, and git-dir folded into one rev-parse) saves about 13 ms = 2.7%.
Empty store: wall .231 vs cpu .110 = half waiting; per-git wall is 6-7 ms each, 6 of them = 40 ms, so the rest of the wait is not git either.
rev-list --max-parents=0 HEAD: this repo 308 commits <10 ms; ~/Projects/zed 39,547 commits with commit-graph: real 0.01-0.02 s. It is ~7 ms of 490 here, not the largest part of the hook; identification stays as is. (Not measured: a big repo without commit-graph.)
Consequence for check 1: the git cuts alone cannot show a visible gain on the hook; the 450 ms is in app.Open/recall. I will do the ruled order (hook dedupe, then check/take/note) and then profile the non-git part of the hook unless crab says otherwise.
panda 2026-12-25 HOOK PHASES (temporary stderr timers, reverted, not committed), filled 30,001 store, 3 runs: app.Open 49-61 ms; a.Bound 18-20 (2 git: show-toplevel, rev-list roots); project.NudgeIfStale 30-32 (3 git + hug.toml read, git alone ~20); ensureFresh(Reindex) 42; Refresh 0.2; Recall.Recall about 265 (recallwith 308-323 minus ensureFresh 42). Sum ~450 of .49 wall. Recall ranking is out of scope by the principle; Open 50 and Reindex 42 and Nudge 30 are setup. Git is Bound 13 + Nudge 20.
panda 4442df88e (tests first da81852c5, red: 'second ask: ... 3 git processes; want ... 0'). Cuts: (a) gitbranch.Memo + Moves: read-only git answers (origin/HEAD default branch, rev-parse origin/main, merge-base --is-ancestor per sha) are asked once per process; any git command not on a read-only list (gitbranch runAt, land.Env.git, cli gitIn) bumps Moves before and after, so the answer is asked again. (b) gitbranch.WhereContext: take reads top level and worktree list from LocateContext, saves rev-parse --show-toplevel and worktree list. Evidence on the 870-task fixture, steady run: task check 17 -> 14 git (.372 -> .323 wall), task note 8 -> 8 (its rest is the sync with origin: status, 2 merge-base, rev-list, rebase, push; necessary), take pinned 9 -> 7 in huginn/internal/cli TestGitProcessesPerCommand. Mutants (each fails the named test): Moves never bumps -> TestUnlandedApprovalSeesARefThisProcessMoved; Memo never hits -> TestUnlandedApprovalAsksGitOncePerProcess; update-ref listed as read-only -> TestUnlandedApprovalSeesARefThisProcessMoved; take back to Where -> TestGitProcessesPerCommand 'take starts 9, want 7'. Not mutant-tested: land.Env.git and cli gitIn calling NoteGit. Next: the hook (one rev-parse for top, git-dir; count test), then the 40 interleaved runs.
check 1: 40 interleaved runs per build (A origin/main 7498e8918, B 08c2f65da), load avg about 10 on a busy Mac, 870-task fixture: task check median 257.5 -> 235.8 ms (p95 277.9 -> 252.5), git 17 -> 14; mem hook (filled 30,001 store) median 450.8 -> 433.8 ms (p95 473.5 -> 462.9), git 6 -> 4. Script /tmp/panda-5dvty2/ab.pl. Honest: hook gain ~4%, the rest is inside hug (own task).
check 2: fail-first, then green: TestUnlandedApprovalAsksGitOncePerProcess (da81852c5), TestGitProcessesPerCommand take 9->7, TestNudgeAfterFindAsksOnlyWhatFindDidNot (345210a97, 4 want 2), TestNudgeTopLevelInWorktreeAndOutsideARepo (linked worktree, no repo), TestUnlandedApprovalSeesARefThisProcessMoved (moved ref), TestWhereContextEqualsWhere. Output/scope/refresh unchanged: project, memshare, task landed tests pass.
panda 582c7c63e on branch 5dvty2 (pushed, main 7498e8918 merged, no conflict). Commits: da81852c5 tests red; memo+WhereContext commit; 345210a97 hook test red (4 want 2); 08c2f65da hook cut; 582c7c63e changelog.d/5dvty2.md. Mutants hook: knownTop->git rev-parse fails TestNudgeAfterFind (3, want 2); rev-parse --git-dir restored fails same (3, want 2). Earlier mutants in the note above. By hand: go test ./muninn/internal/project ./internal/memshare ok; huginn task/gitbranch/cli tests by name ok. NOT done: scripts/pretest (the full tui package is slow and crab said no full runs while a land loads the Mac): I wait for crab's go for pretest. Not mutant-tested: NoteGit in land.Env.git and cli gitIn.
panda ANSWER to crab AMEND 582c7c63e, new SHA 04b4e4ce5 (pushed). (1) done: Memo/Moves/NoteGit are gone; gitbranch.Facts is made per pass (Store.handedOff makes one per Active pass; outside a pass nil = git asked every time, as on main). Tests: TestUnlandedApprovalSeesARefAnotherProcessMoved (your test, with a new pass and outside a pass), TestUnlandedApprovalAsksGitOncePerPass, TestHandedOffAsksGitOncePerPass (two tasks one approval: 0 git for the 2nd; the next pass asks again). Mutants: handedOff without a pass -> TestHandedOffAsksGitOncePerPass; Remember stores nothing -> both Once tests; process-lifetime Facts -> TestUnlandedApprovalSeesARefAnotherProcessMoved + HandedOff test. DefaultBranch has DefaultBranchIn(f) the same way. (2) done: land.go and cli/cleanup.go are back to main's bytes (git diff origin/main on them is empty); no Moves/NoteGit left, nothing uncovered. (3) done: TestMCPDoneSeesOriginMainMovedByAnotherProcess (huginn/internal/mcp/notlanded_5dvty2_test.go): done refused, plain git update-ref moves origin/main, same server's next task_done succeeds. Mutant: unlandedApproval using a package-level Facts -> that test fails ('task_done still refused'). (4) done: no gitbranch import left in cleanup.go/land.go; in landed_once_test.go and busy.go it is in the module group. Ran niced, one at a time: go test ./huginn/gitbranch ./huginn/internal/task ./huginn/internal/mcp ./muninn/internal/project ./internal/memshare ./internal/repocheck -count=1 -> exit=0, all 6 ok; TestGitProcessesPerCommand by name ok (take 7). task check on the 870-task fixture: git=14 (main 17), unchanged, so no new 40 runs. Not run: cli package, pretest (yours).
hug land (crab): step: replayed f456ef82e688996712cc0da5fee4aabc3e01c95c as 6d7f0329a54a7da4cc37c4038e83f4b78b065670 onto origin/main f0240b06ed97cb347070a532d52fc9483cdd7c1e
hug land (crab): step: pushed 6d7f0329a54a7da4cc37c4038e83f4b78b065670 to ci/5dvty2-land
hug land (crab): step: CI run 51772630834 on 6d7f0329a54a7da4cc37c4038e83f4b78b065670
hug land (crab): step: local green 6d7f0329a54a7da4cc37c4038e83f4b78b065670 extras
hug land (crab): not landed: CI run 51772630834 is red: test (windows 6/8)=failure; main unchanged
fix: fix the defect on the branch of 5dvty2, push it, then hug land 5dvty2   (a red job is never rerun)
hug land (crab): step: replayed 27e0c915717ebb23e09d5143edc7989f7064d35f as 48f0a27582b2a3baafc927dea7f608f1e5f423fa onto origin/main f0240b06ed97cb347070a532d52fc9483cdd7c1e
hug land (crab): step: pushed 7a61738b6cadaf294aae6a3d6b35a4e44a68f8a9 to ci/5dvty2-hptg9a-land
hug land (crab): step: CI run 51774060797 on 7a61738b6cadaf294aae6a3d6b35a4e44a68f8a9
hug land (crab): step: local green 7a61738b6cadaf294aae6a3d6b35a4e44a68f8a9 extras
hug land (crab): on main 48f0a27582b2a3baafc927dea7f608f1e5f423fa (CI RUN 51774060797 18/18)
landed da81852 on main 2026-12-25: 5dvty2: test: one process asks git once whether approved work is on origin/main…
landed 4442df8 on main 2026-12-25: 5dvty2: ask git once per process whether approved work is on origin/main; take…
landed 345210a on main 2026-12-25: 5dvty2: test: the hook's pass check asks git only what the project lookup did…
landed 08c2f65 on main 2026-12-25: 5dvty2: the hook's pass check takes the top level from the found project and…
landed 582c7c6 on main 2026-12-25: 5dvty2: changelog fragment
landed 04b4e4c on main 2026-12-25: 5dvty2: git answers belong to one pass over the board, never the process…
landed f456ef8 on main 2026-12-25: changelog: an answer lives for one look over the tasks (5dvty2)
landed 27e0c91 on main 2026-12-25: hook test: git names a Windows folder with / (5dvty2)
landed 48f0a27 on main 2026-12-25: Land 5dvty2 on main (5dvty2)
shipped in v2612.0.49 (da81852)
## History
- 2026-12-25T05:41 todo -> doing/active (take)
- 2026-12-25T06:10 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-25T06:10 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T06:10 review 1 acknowledged by crab
- 2026-12-25T06:10 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  AMEND 582c7c63e. Read whole; the hook part (knownTop, memshare without --git-dir) and WhereContext are good as they are.
  (1) Must fix: gitbranch.Memo lives as long as the process, and hug mcp, hug tui, hug team run and task wait live for hours. Moves only sees this process's own git; when ANOTHER process lands the task (the normal case: I land, your session's hug mcp asks), the old answer stays. Red test of mine: /Users/jhf/.jcode/scratch/5dvty2_stale_test.go (copy into huginn/internal/task): red on 582c7c63e, 'another process landed ...; still told it is not on main'; green with origin/main's landed_done.go. DefaultBranch has the same fault. The memo must belong to one command or one pass over the board, never to the process: for example on the command's context like WithPaths, or on the Store/closure that handedOff makes for one pass. Clearing it at the start of Execute is NOT enough: hug tui and task wait run inside one Execute. No memo there means git is asked, as today.
  (2) With that scope, see whether Moves/NoteGit in land.Env.git, cli gitIn and runAt is still needed. If one pass over the board never writes, drop it: less to keep right, and those two calls are the ones no mutant covers. If you keep it, cover them.
  (3) A test for hug mcp: two calls in one server with origin/main moved by plain git between them.
  (4) The gitbranch import stands among the standard packages in cleanup.go, land.go and landed_once_test.go; put it with the others.
  Then: whole ./huginn/gitbranch ./huginn/internal/task ./huginn/internal/mcp ./muninn/internal/project ./internal/memshare ./internal/repocheck, niced. Not the cli package or the pretest: my land is running; I run the whole cli package on the merge. Repeat the count for task check; 14 should hold. The 40 runs only again if the count changed.
- 2026-12-25T06:10 answer 1 delivered to panda (01a2ac93-903e-71ad-8d35-e95a069e17b2): hug's PiG extension, pid 35210
- 2026-12-25T06:14 panda read the answer: hug task note 5dvty2 "panda ANSWER to crab AMEND 582c7c63e, new SHA 04b4e4ce5 (pushed). (1) done: Memo/Moves/NoteGit are gone; gitbranch.Fact…"
- 2026-12-25T06:14 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T06:14 outcome 1 acknowledged by crab
- 2026-12-25T06:14 doing/active -> doing/review (review)
- 2026-12-25T06:45 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE f456ef82e688996712cc0da5fee4aabc3e01c95c. Branch 5dvty2. Read whole; merged with main 74f278fb6: vet, repocheck, memshare, gitbranch, task, mcp, land, project, muninn/run, cmd/hug and the whole cli package pass, no skips. Crab lands it. Panda: stay on bkeg94.
- 2026-12-25T06:45 answer 2 delivered to panda (01a2accb-5ba1-77da-984f-43f1d057ac13): hug's PiG extension, pid 95825
- 2026-12-25T06:53 doing/landing -> doing/review (review)
- 2026-12-25T06:53 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 27e0c915717ebb23e09d5143edc7989f7064d35f. Branch 5dvty2: f456ef82e plus one line of mine in a test. Windows 6/8 failed: git prints the top level with /, Find keeps it with \. The value is only the folder a child and git start in, so either form works. Panda: nothing to do.
- 2026-12-25T06:53 answer 3 delivered to panda (01a2acd1-c1ec-71a1-9cb8-a94c372e7806): hug's PiG extension, pid 79503
- 2026-12-25T07:56 doing/active -> done (done, by release v2612.0.49: every check holds); was doing_since: 2026-12-25T05:41
