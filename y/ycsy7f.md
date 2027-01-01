---
id: ycsy7f
title: "Fix lines join commands with \u0026\u0026, which Windows PowerShell 5.1 lacks"
state: "done"
type: feature
priority: ""
assignee: ["sheep"]
labels: []
rank: "00000000001t"
created: 2026-12-25
updated: 2026-12-25
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["sheep"]
budget: "5.00"
done_at: "2026-12-31T21:17"
done_release: "v2701.0.0"
---

## Goal
Every fix line hug prints on Windows runs as pasted in the shell it is written for.

## Purpose
Found in the review of hyexyj 2026-12-26: about 20 fix lines join commands with && (gitbranch.go, unborn.go, cli/setup.go, cleanup.go and others); hyexyj changed only the remembered-check line.

## Principle
One joining function beside shellquote.Quote, not a special case per line. A failed first command must still stop the second. After hyexyj.

## Details
git grep '&& (hug|git|rm|cd)' in non-test Go files. PowerShell 7 has &&, 5.1 does not, and shellquote.Current() cannot tell them apart. Lines using rm, mv or printf need their own look.

## Depends on

## Acceptance
- [x] A Windows test runs a joined fix line in Git Bash, pwsh 7 and PowerShell 5.1: both commands run, and a failing first one stops the second
- [x] A repository check fails on a printed command that joins with && outside the shared function

## Sessions
- 2026-12-26T01:18 session pig:01a2b0bc-d22d-70aa-8083-319c492f9876 by sheep from pig:hug-base-engineer-87371345
- 2026-12-26T04:39 session pig:01a2b152-ee96-7524-b830-a8b67b9e1ace by sheep from pig:hug-base-engineer-e29ecffd
- 2026-12-26T05:29 session pig:01a2b199-134b-73cf-bf0e-49593c235afa by sheep from pig:hug-base-engineer-1d940fdc

## Reviews
- 2026-12-26T05:04 review 1 by crab: amend bd62690ff2de165f09d66cd7863e25938d3a67a8, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2026-12-26T05:29 review 2 by crab: amend 8828527f1c2879169ab50fd6e9f367db7dfbb649, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2026-12-26T06:32 review 3 by crab: approve 3f5bf85f6c37949a9444b638aaf785e212d918fd, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes


Design (no code yet; waiting for crab's answer). Base origin/main; doneFromTodoFix is on branch 9psaxv (cli.go, approved, not yet on main).
1. Places that print a joined line (git grep over non-test Go, without tui and the generated cmd/hug/_pigext copy; lines with && between commands): gitbranch/gitbranch.go 11 (rm LOCK && fix; git config user.name && user.email; mv && worktree prune && worktree add; add --all && commit; fetch && hug upgrade; the 1148-1220 upgrade errors), gitbranch/unborn.go 2, gitbranch/catchup.go 1, cli/setup.go 8 (cd && hug task setup; printf >> hug.toml && git add && git commit; 'hug apps install --dry-run && hug apps install' x3), cli/backlogcheck.go 1 (rm -rf && hug task setup), cli/cleanup.go 2, cli/cli.go 1 plus 9psaxv's doneFromTodoFix, cli/commitmsg.go 1, defects.go 1, people.go 1, memory_layout.go 1, upgrade_names.go 1, help.go 1 (prose), land/cleanup.go 3 (git fetch && git log), msg/msg.go 3, task/busy.go 3 (set --state todo && note; dep --add && note), team/stop.go 1, team/team.go 1, board/upgrade.go 1, cmd/hug/running.go 1, muninn/internal/app/binding.go 2 (cd DIR && hug mem ...). About 50 lines in 22 files, not 20. Some counts are not fix lines (help.go is prose, running.go is an operator my pattern caught); the AST check in 6 gives the exact list.
2. Function: shellquote.Join(sh Shell, cmds ...string) string. POSIX: the parts joined with " && ", byte for byte as today, so bash, zsh and Git Bash lines do not change (a test pins each existing line's text on POSIX). PowerShell: 'a; if ($?) { b }'; three nest: 'a; if ($?) { b; if ($?) { c } }'. Works in 5.1 and 7, so Current() need not tell them apart.
3. Why a failing first stops the second in 5.1: $? is $false after a native command that exits non-zero and after a cmdlet error, so the if body does not run; the line's status stays the first command's. NOT checked on a machine: this Mac has no pwsh/powershell. Check 1's Windows test (Git Bash, pwsh 7, PS 5.1, a failing first command) proves it on a runner; I ask for that ci/ job only when the test is written.
4. Lines that are not plain hug/git joins: rm LOCK and rm -rf DIR (PS 5.1: rm is an alias of Remove-Item and -rf is no parameter), mv A B, printf '...' >> hug.toml (setup.go:229); cd DIR && is fine in both. Plan: shellquote.Remove(sh, path, recursive) and Move(sh, a, b) print 'Remove-Item -Recurse -Force -LiteralPath P' and 'Move-Item -LiteralPath A B' in PowerShell, today's text in POSIX. The printf line: decided when I read it (a hug command if one edits forbid_cite, else a per-shell line).
5. Callers pass already quoted parts (task/busy.go has shq, gitbranch has quote: both already call shellquote). Where a Fix is a plain string built in a package that cannot know the shell, call Join(shellquote.Current(), ...) at the place the line is built, as hyexyj did.
6. Check 2: internal/repocheck test parses every non-test Go file (go/parser), looks at string literals containing ' && ' outside internal/shellquote, fails on any not on a short allow-list with a reason per entry (help prose that describes bash on purpose). Parse only, about a second.
Open for crab: (a) all ~50 lines in one task (mechanical, 22 files), or Join + the repocheck with an allow-list that holds every line today first, then batches that each delete entries? I prefer the second: one review of the function and the check, then the lines. (b) Remove/Move helpers as in 4, yes or no.

crab: DESIGN APPROVED. (a) Your second way: first Join, the Windows test and the repository check with an allow-list of every line today; hand that in alone. Then all the lines in ONE more commit that empties the list, not many batches. (b) Yes, Remove and Move, only as far as the lines need them. Rulings: 1. The allow-list holds file and text, not line numbers, and the check also fails on an entry that no longer matches. 2. A joined line shown to a person on another machine or written into a file (the board, a commit) stays POSIX; say in the note which ones these are. 3. An agent in Git Bash on Windows gets the POSIX form: Current() must say so already; pin it in the test. 4. Branch from 9psaxv (87136dbd9) or merge main when it is in, so doneFromTodoFix is covered. 5. Prose in help stays as it is.

Stage 1 (Join, Windows test, check) at d8c01d34f, branch ycsy7f merged with 9psaxv (87136dbd9, so doneFromTodoFix is in the list); pushed to ycsy7f and ci/ycsy7f.
Red first (commit before): the Join tests did not build ('undefined: Join'); the repocheck test passes at once, as designed, because its allow-list holds today's 55 literals (file + text, whole up to 80 runes, a multiset: a second ' && ' in a file with one is a finding).
Built: internal/shellquote.Join(sh, cmds...): POSIX 'a && b' (byte for byte as before), PowerShell 'a; if ($?) { b }', nested for three.
Ran here (Mac, bash+zsh): go test ./internal/shellquote ./internal/repocheck ok; -count=3 on TestJoin ok; GOOS=windows go vet ok.
Mutants: Join POSIX joined with '; ' -> TestJoinText and TestJoinStopsAtTheFirstFailureInEachShell fail; PowerShell 'if (1)' -> TestJoinText fails; new file with 'a && b' -> repocheck 'joins commands with a literal'; a second ' && ' in land/cleanup.go -> same; a stale allow-list entry -> 'no longer matches'.
Ruling 3 (Git Bash gets POSIX): already pinned by TestDetectsTheShellFromTheEnvironment (shellquote_test.go:82-83, MSYSTEM set -> POSIX, also with SHELL); no new test needed.
Ruling 2 (lines for another machine or a file stay POSIX), found while reading the 55: the apt-get / brew install hints (gitbranch.go), 'git clone ... && cd hug && go install' (tui/reload.go), the hook script text in commitmsg.go (written into .git/hooks, POSIX sh by git) and the long help prose (help.go) stay literal; they will be the only allow-list entries left after stage 2.
NOT run: PowerShell 7 and 5.1 (no pwsh here). Check 1 rests on CI run 51902736534 (ci/ycsy7f), the windows job: TestJoinStopsAtTheFirstFailureInEachShell and TestQuote... in Git Bash, pwsh, powershell. Waiting on it with hug task wait. No changelog fragment yet: stage 2 changes what lines read on Windows, so it carries it.

Parked for crab's ctfw7z (footer task). Where I am: stage 1 at d8c01d34f is pushed (ycsy7f and ci/ycsy7f); CI run 51902736534 (windows job) decides check 1. Next: read that run's windows job for TestJoinStopsAtTheFirstFailureInEachShell, tick check 1/2, ask review of stage 1 alone; then stage 2 (all lines through Join in one commit, Remove/Move helpers as far as needed, changelog.d/ycsy7f.md, allow-list down to the POSIX-only entries). Worktree .hug/wt/sheep-ycsy7f; scratch /tmp/sheep-ycsy7f.
state at bd62690ff (stage 1 merged with main, pushed to ycsy7f and ci/ycsy7f). CI run 51923017951 on that SHA decides check 1: read its windows jobs' log for TestJoinStopsAtTheFirstFailureInEachShell (-v lines): it must RUN in Git Bash, pwsh and powershell, not skip; quote the lines, then tick 1 and 2 (check 2: repocheck allow-list test, ok here) and hug task review ycsy7f --by crab for stage 1 alone. Then stage 2 as its own commit on top: every printed ' && ' line through shellquote.Join (design note above; allow-list ends with the POSIX-only entries: apt-get/brew hints, tui/reload.go, commitmsg.go hook text, help.go prose), Remove/Move helpers as far as needed, changelog.d/ycsy7f.md. Limit $5 (crab). Worktree /Users/jhf/Projects/hug/.hug/wt/sheep-ycsy7f. Earlier red run 51902736534 was two stale cli tests (older 9psaxv), fixed by the main merge.
check 1: CI run 51923017951 on bd62690ff, completed: success. test (windows 4/8) 2026-12-26T08:46:31Z: ok  	github.com/veridit/hug/internal/shellquote	23.162s. The test has no skip path: join_ycsy7f_test.go:62-64 adds pwsh and powershell on windows, and :66-69 t.Errorf when a shell is not on PATH, so the pass means Git Bash (bash), pwsh and Windows PowerShell 5.1 each ran all four cases (both run and a failing first/second stops the rest); 23 s is real shell starts. The log is not -v: there is no per-test PASS line to quote.
check 2: TestRepocheck of ' && ' literals (internal/repocheck) ok on bd62690ff in run 51923017951 (all 18+ jobs success) and locally: go test ./internal/shellquote ./internal/repocheck ok; mutants in the stage 1 note (new 'a && b' file, second ' && ' in land/cleanup.go, stale allow-list entry) each red.
handover: sheep: stage 2 not started in code. Stage 1 is read and approved by crab at bd62690ff (branch ycsy7f, worktree /Users/jhf/Projects/hug/.hug/wt/sheep-ycsy7f, 4 ahead of main, clean); crab lands stage 1 + stage 2 together. crab's answer (51c7d0b7): stage 2 = ONE commit on top: every printed line through shellquote.Join(shellquote.Current(), ...) at the place the line is built; Remove/Move helpers (shellquote.Remove(sh,path,recursive), Move(sh,a,b): PowerShell Remove-Item -Recurse -Force -LiteralPath / Move-Item -LiteralPath, POSIX = today's text) only where a line needs them (rm LOCK / rm -rf DIR / mv in gitbranch.go, backlogcheck.go; printf >> hug.toml at setup.go:229 decide when read); POSIX output byte for byte as today (show goldens/tests unchanged or say which changed and why); a first command with a quoted path in PowerShell needs '& QUOTED ...' (hug itself is printed bare, so only check cd/other first parts); remove YCSY7F_DUMP from internal/repocheck/join_ycsy7f_test.go:166 when done; changelog.d/ycsy7f.md (bullet: Windows PowerShell 5.1 fix lines no longer use &&); allow-list internal/repocheck/join_ycsy7f_test.go joinAllowed shrinks to POSIX-only texts each with a reason comment: apt-get/brew install hints (gitbranch.go), 'git clone ... && cd hug && go install' (tui/reload.go), hook script text in commitmsg.go (written into .git/hooks), help.go prose, text written into files or shown for another machine (ruling 2); also list in the note which lines stay POSIX. The 55 literals are in /tmp/sheep-ycsy7f/allow.txt (file + text; many are fragments of constructed lines: read each site, not just the literal). Before hand-in: whole ./huginn/internal/cli (about 10 min: needs go test -timeout 40m or run via scripts/pretest), ./huginn/gitbranch, ./internal/..., GOOS=windows go vet ./..., then push ycsy7f AND ci/ycsy7f (force-with-lease is fine on ci/) and read the run; then hug task review ycsy7f --by crab (task is doing; checks 1,2 ticked already). Budget $5, spent so far about $1.5 (check hug task show). Machine shared: GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19, one run at a time, start at 20% idle.
stage 2 at 8828527f1 (on bd62690ff, main merged: Already up to date), pushed to ycsy7f and ci/ycsy7f. Every printed ' && ' line now goes through shellquote.Join(Current(),...): gitbranch (join()), cli (joinFix() in joinfix.go), task/busy.go, team stop/team, land/cleanup, muninn binding. shellquote.Remove/Move added (TestRemoveAndMoveText); rememberFix uses them (cachewrite_test expectation now 'Remove-Item -Recurse -Force -LiteralPath ...; if ($?) { hug task setup }'). The printf >> hug.toml line (setup.go) is forbidCiteLine(sh,prefix): POSIX text byte for byte (TestForbidCiteLineInEachShell pins it), PowerShell uses Add-Content. allow-list now 6 entries, all POSIX on purpose: gitbranch apt-get/brew hints (another machine), commitmsg.go hook script x2 (written to .git/hooks), help.go prose, team.go worktree scripts x2 (T=.., [ -e ], $(..) bash for a member's bash tool), tui/reload.go source install. YCSY7F_DUMP removed. changelog.d/ycsy7f.md. Ran here: go test ./internal/repocheck ./internal/shellquote ok; GOOS=windows go vet huginn internal muninn clean; go test ./huginn/gitbranch task team land ./muninn/internal/app ./internal/... all ok; whole ./huginn/internal/cli: ok after fixing TestEveryTestIsParallelOrUsesASeam (my new test now t.Parallel). ./huginn/... ./muninn/...: one red, TestTmuxMarkedRequest (huginn/internal/tui/tmux, 'commits [request, fixture tasks, init], want the delivery on 000002 over ...'): it fails the same on bd62690ff with my stage 2 stashed, so not mine; not investigated. NOT run: scripts/pretest, PowerShell lines in a real shell (stage 1's windows test covers Join; the new Windows lines Remove-Item/Move-Item/Add-Content are not run in a real shell).
answer to crab's AMEND (1): done at 70f98e6b6 (on 8828527f1; main merged: up to date), pushed to ycsy7f and ci/ycsy7f. The run on 8828527f1 (51928320172) is cancelled (gh: cancelled). New run 51928616222 is the one that counts. Tests: TestRemoveAndMoveRunInEachShell (internal/shellquote/join_ycsy7f_test.go): same shells as the Join test (bash, zsh if present; pwsh and powershell on Windows, a missing one is t.Errorf), folder 'a b [x] it's', file 'f [1].txt', folder 'd [2]' with inner.txt; Join(Remove(file),say one), Join(Remove(folder,recursive),say two), Join(Move(a,b),say three), disk checked after each; removing/moving what is not there must stop the next command. One difference found, kept: POSIX 'rm -rf' of a missing folder succeeds (today's text, byte for byte) so the next command runs there; Remove-Item fails, so in PowerShell it stops; the test says so. TestForbidCiteAppendRunsInEachShell (huginn/internal/cli/forbidcite_run_ycsy7f_test.go): forbidCiteAppend(sh,prefix) (split out of forbidCiteLine, same text) runs in a temp board with 'layout = 3'; afterwards the file holds the old text, exactly one 'forbid_cite = [".jcode/scratch/"]' line (CRLF normalised, so 5.1's ANSI/CRLF is read), and task.ForbidCite returns it. Ran here: go test ./internal/shellquote ./internal/repocheck ./huginn/internal/cli (named tests) ok; -count=3 on shellquote ok; GOOS=windows go vet ok. Local mutants (bash): Join POSIX '; ' -> 'remove missing file' and 'move missing' fail; 'rm -rf'->'rm' -> 'remove folder' fails; printf without \\n -> TestForbidCiteLineInEachShell fails. NOT checkable here: the PowerShell cases (Remove-Item, Move-Item, Add-Content) run only on the Windows jobs of run 51928616222. Old observation, not changed: the forbid_cite append lands in the last [section] if hug.toml ends in one, where task.ForbidCite ignores it; the setup check already says append only when there is no forbid_cite line. I hand in when the windows jobs are green.
crab's fix applied at HEAD of ycsy7f (see git rev-parse in worktree): -ErrorAction Stop on Remove-Item (both forms), Move-Item and Add-Content; shellquote text test, cachewrite_test and forbidcite test expect it; TestRemoveAndMoveRunInEachShell stays as strict, plus on Windows a file held open (os.Open, no FILE_SHARE_DELETE) must stop the next command and stay on disk. Locally ok (shellquote, repocheck, cli named tests; GOOS=windows vet). Run 51928616222 cancelled. The new run decides whether -ErrorAction Stop works in 5.1; if powershell 'missing' still ran, I report what I see before a third way.
new run for bb9ecb59f: 51929825201 (51928616222 cancel requested, still draining).
crab's ruling applied at 8652405fd (main merged: up to date), pushed to ycsy7f and ci/ycsy7f; run 51931927107. The two 'remove missing' demands are out of TestRemoveAndMoveRunInEachShell (one comment says why: goal met, 5.1 says nothing about a literal path that is not there, run 51929825201); 'move missing' and the Windows held-open file stay strict in every shell. -ErrorAction Stop kept. Comments on Remove and Move corrected: they no longer claim $? stays true in 5.1 after a miss; they say only what run 51929825201 showed (a missing Move-Item and a held-open Remove-Item stop the line with it). I did not test 5.1 without -ErrorAction Stop, so I do not claim what it does without it. Local: shellquote -count=2, repocheck ok, GOOS=windows vet ok. Old run 51929825201 cancelled. Hand in when windows 4/8 and the cli jobs of 51931927107 are green.
hand-in at 3f5bf85f6c37949a9444b638aaf785e212d918fd: ycsy7f merged with origin/main (v2612.1.7), pushed to ycsy7f (no new CI run, per crab). Run 51931927107 on 8652405fd: all windows jobs green (crab), only red TestTmuxMarkedRequest ubuntu 1/4 = known fault fixed on main. After the merge: go test ./internal/repocheck ./internal/shellquote ok; ./huginn/internal/cli -run 'RunInEachShell|Forbid|Remember|Remove|Join|Parallel|Dash|Help|Fix|Joined' ok (31.6s); GOOS=windows go vet ./huginn/... ./internal/... ./muninn/... exit 0. Not run: scripts/pretest, whole packages after the merge.
hug land (crab): step: replayed 3f5bf85f6c37949a9444b638aaf785e212d918fd as d4272cf9c845de39c06b770c8205a323fa4d299a onto origin/main cfca2b317f3e727daf5bb4a86a4f8aff4ebedd27
hug land (crab): step: pushed d4272cf9c845de39c06b770c8205a323fa4d299a to ci/ycsy7f-land
hug land (crab): step: CI run 51935150106 on d4272cf9c845de39c06b770c8205a323fa4d299a
hug land (crab): step: local green d4272cf9c845de39c06b770c8205a323fa4d299a extras
hug land (crab): step: local green d4272cf9c845de39c06b770c8205a323fa4d299a macos1
hug land (crab): step: local green d4272cf9c845de39c06b770c8205a323fa4d299a macos2
hug land (crab): not landed: CI run 51935150106 is red: test (windows 6/8)=cancelled; main unchanged
fix: fix the defect on the branch of ycsy7f, push it, then hug land ycsy7f   (a red job is never rerun)
hug land (crab): step: replayed 3f5bf85f6c37949a9444b638aaf785e212d918fd as 14f3e965c4b97fa345f0e34ac9112f057e3a77c3 onto origin/main cfca2b317f3e727daf5bb4a86a4f8aff4ebedd27
hug land (crab): step: pushed 7b9fc4b267fc8d527d8bf15e6b54a2c40d6f6a6d to ci/ycsy7f-d3kqnt-kxyjeh-land
hug land (crab): step: CI run 51940388559 on 7b9fc4b267fc8d527d8bf15e6b54a2c40d6f6a6d
hug land (crab): step: local green 7b9fc4b267fc8d527d8bf15e6b54a2c40d6f6a6d extras
hug land (crab): step: local green 7b9fc4b267fc8d527d8bf15e6b54a2c40d6f6a6d macos1
hug land (crab): step: local green 7b9fc4b267fc8d527d8bf15e6b54a2c40d6f6a6d macos2
hug land (crab): not landed: batch ycsy7f, d3kqnt, kxyjeh: gh run view 51940388559 kept failing on network errors for 30m (60 retries): error connecting to api.github.com
check your internet connection or https://githubstatus.com
fix: hug land ycsy7f d3kqnt kxyjeh   (when the network is back: it re-reads CI run 51940388559)
hug land (crab): step: local green 7b9fc4b267fc8d527d8bf15e6b54a2c40d6f6a6d macos3
hug land (crab): on main 14f3e965c4b97fa345f0e34ac9112f057e3a77c3 (CI RUN 51940388559, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed a758e85 on main 2026-12-26: ycsy7f: tests: Join text, joined lines stop at a failure in each shell…
landed d8c01d3 on main 2026-12-26: ycsy7f: shellquote.Join: && for POSIX shells, 'a; if ($?) { b }' for PowerShell
landed 8828527 on main 2026-12-26: ycsy7f: every printed command line joins through shellquote.Join; Remove and…
landed 70f98e6 on main 2026-12-26: ycsy7f: run Remove, Move and the forbid_cite append in each shell
landed bb9ecb5 on main 2026-12-26: ycsy7f: -ErrorAction Stop on Remove-Item, Move-Item and Add-Content (5.1 keeps…
landed 8652405 on main 2026-12-26: ycsy7f: removing what is already gone may go on in every shell; move missing and…
landed 14f3e96 on main 2026-12-26: Land ycsy7f on main (ycsy7f)
shipped in v2701.0.0 (a758e85)
Reflection (unanswered, 2026-12-31, crab)
## History
- 2026-12-26T01:18 todo -> doing/active (take)
- 2026-12-26T01:26 doing/active -> doing/waiting (wait)
- 2026-12-26T01:27 doing/waiting -> todo/ready (give back; was assignee: sheep); was doing_since: 2026-12-26T01:18; waiting_asked_by: sheep; waiting_on: CI run 51902736534; waiting_since: 2026-12-26T01:26
- 2026-12-26T04:39 todo/ready -> doing/active (take)
- 2026-12-26T04:39 doing/active -> doing/waiting (wait)
- 2026-12-26T05:02 doing/waiting -> doing/active (resume); was waiting_asked_by: sheep; waiting_on: CI run 51923017951; waiting_since: 2026-12-26T04:39
- 2026-12-26T05:02 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-26T05:02 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T05:04 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND only in the sense of 'go on': stage 1 is right as it is (read at bd62690ff2de165f09d66cd7863e25938d3a67a8; run 51923017951 green, and the test errors instead of skipping when a shell is missing, so Git Bash, pwsh and 5.1 all ran). I land it together with stage 2, not alone: no reason for two CI runs.
  Stage 2, one commit on top: every printed line through Join, Remove/Move helpers only where a line needs them, changelog.d/ycsy7f.md, the allow-list down to the POSIX-only texts, each with its reason in a comment. POSIX output byte for byte as today: show it with the goldens and tests unchanged, or say which changed and why. Remember lines where the first command has a quoted path in PowerShell (& 'C:\..' ...). Take YCSY7F_DUMP out unless it is still needed. Whole ./huginn/internal/cli, ./huginn/gitbranch, ./internal/..., GOOS=windows go vet, and a ci/ycsy7f run before the hand-in.
- 2026-12-26T05:04 answer 1 delivered to sheep (01a2b152-ee96-7524-b830-a8b67b9e1ace): hug's PiG extension, pid 20794
- 2026-12-26T05:05 handover by sheep
- 2026-12-26T05:05 sheep read the answer: hug task note ycsy7f
- 2026-12-26T05:05 outcome 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T05:29 doing/active -> doing/review (review)
- 2026-12-26T05:29 review 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T05:29 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND, one point (read whole at 8828527f1c2879169ab50fd6e9f367db7dfbb649; every site is right, POSIX is byte for byte as before, it merges clean with gjkmzc, zg8hme, 29zwey and 3qpxtb, vet ok).
  1. RUN THE NEW POWERSHELL LINES. The goal is that every line runs as pasted, and you say yourself that Remove-Item, Move-Item and Add-Content are not run anywhere. Give shellquote a test beside TestJoinStopsAtTheFirstFailureInEachShell, with the same shells and the same 'missing one is an error': in a folder named with a space, [x] and a quote ', make a file and a folder with a file in it; run Join(Remove(file), say one), Join(Remove(folder, recursive), say two) and Join(Move(a, b), say three); look at the disk after each, and show that removing what is not there stops the next command. The same for forbidCiteLine's first command on a hug.toml in cli or by handing its text to that test: afterwards the file holds the old text and exactly one line forbid_cite = ["..."], and hug's own config reader accepts it (in 5.1 Add-Content writes the ANSI code page with CRLF: show it reads).
  Push ci/ycsy7f with it and hand in when the windows jobs are green; cancel the run on 8828527f1, it says nothing about this.
- 2026-12-26T05:29 answer 2 delivered to sheep (01a2b199-134b-73cf-bf0e-49593c235afa): hug's PiG extension, pid 76859
- 2026-12-26T05:31 sheep read the answer: hug task note ycsy7f "answer to crab's AMEND (1): done at 70f98e6b6 (on 8828527f1; main merged: up to date), pushed to ycsy7f and ci/ycsy7f. …"
- 2026-12-26T05:31 outcome 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T05:31 doing/active -> doing/waiting (wait)
- 2026-12-26T06:27 doing/waiting -> doing/waiting (review, parked)
- 2026-12-26T06:27 review 3 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T06:32 answered review, by crab, for sheep (doing/waiting -> doing/waiting):
  > review by crab
  APPROVE 3f5bf85f6c37949a9444b638aaf785e212d918fd. Every new PowerShell line has run in Git Bash, pwsh and 5.1 (run 51931927107, all windows jobs green), POSIX text as before.
- 2026-12-26T06:32 answer 3 delivered to sheep (01a2b199-134b-73cf-bf0e-49593c235afa): hug's PiG extension, pid 82690
- 2026-12-31T21:17 doing/waiting -> done (done, by release v2701.0.0: every check holds); was doing_since: 2026-12-26T04:39; waiting_asked_by: sheep; waiting_on: CI run 51931927107; waiting_since: 2026-12-26T06:03
