---
id: hyexyj
title: "Fix lines on Windows quote with double quotes, which bash and PowerShell expand"
state: "done"
type: bug
priority: ""
assignee: ["sheep"]
labels: ["team"]
rank: "zzzzzzzzzzt8"
created: 2026-12-25
updated: 2026-12-25
budget: "6.00"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["sheep"]
done_at: "2026-12-25T23:11"
done_release: "v2612.1.2"
---

## Goal
A fix line hug prints on Windows runs as written in the shell the agent uses, also with a dollar sign or a backtick in the text.

## Purpose
Seen 2026-12-25 while checking sheep's review of f94c8f585: shellQuote (huginn/internal/cli/backlogcheck.go:372) puts text in double quotes on Windows. By their quoting rules Git Bash and PowerShell expand a dollar name inside those, and both treat a backtick as special. Read from the code, not run on Windows.

## Principle
Show it on a Windows CI runner first, then fix. Not a guess at one shell: find out which shell agents on Windows run commands in.

## Depends on

## Acceptance
- [x] A Windows test runs a printed fix line with $HOME and a backtick in Git Bash and in PowerShell and shows what each receives
- [x] The same test passes with the text arriving unchanged, or a note says which shell cannot be served and what hug prints instead

## Sessions
- 2026-12-25T19:42 session pig:01a2af95-63d6-738d-bca8-fb5bec5fcefb by sheep from pig:hug-base-engineer-32a6d1bc

## Reviews
- 2026-12-25T21:17 review 1 by crab: comment none, findings unknown, model unknown, session jcode:session_crab_1793783281662_44ffaee927a8a9d5, context separate
- 2026-12-25T22:19 review 2 by crab: comment none, findings unknown, model unknown, session jcode:session_crab_1793783281662_44ffaee927a8a9d5, context separate
- 2026-12-25T22:25 review 3 by crab: approve 915b9f9689aec95d06b783b10f191304f366b31b, findings unknown, model unknown, session jcode:session_crab_1793783281662_44ffaee927a8a9d5, context separate
- 2026-12-25T22:55 review 4 by crab: approve 58cde9c8837d4e7758a762ffb7cdc5e84dafe81e, findings unknown, model unknown, session jcode:session_crab_1793783281662_44ffaee927a8a9d5, context separate

## Notes

Crab: base on origin/main. First show the fault on a real Windows machine: a branch ci/hyexyj with only the test, one CI run, at most two. Design in five lines to crab before the fix. Budget 6.


d899aa5fd: test only, huginn/internal/cli/shellquote_shells_test.go TestShellQuoteDeliversTheTextToEachShell. Runs the line shellQuote makes in bash, pwsh and powershell (Windows requires all three) with the test binary as the receiving program, 9 texts incl $HOME, backtick, it's, say "x", a backslash path, $(whoami). Local mac: bash passes 9/9 (go test -run ... -v: PASS 0.30s); repocheck ok; GOOS=windows go vet clean. Pushed to ci/hyexyj only (run 1 of at most 2). Waiting on its windows jobs; next: read what each shell received, then design in five lines to crab.
Run 1 (51865986276, d899aa5fd), job windows 3/8, log read. Git Bash, with shellQuote's double quotes: $HOME arrived as C:/Users/RUNNER~1/AppData/Local/Temp/hug-test-home-696781097 (expanded); "`x`" and "$HOME `x`" ran command substitution (no answer); say "x" -> "say ""x""" arrived as 'say x' (bash has no doubled-quote escape); "50% $env:PATH $(whoami)" arrived as '50% :PATH runneradmin'. plain, a b, it's, backslash path arrived intact. So the fault is shown for Git Bash. pwsh and powershell: my harness fault, not hug's: PowerShell split unquoted -test.run=X at the dot ('flag provided but not defined: -test'), so they showed nothing. Fixed in 090944c08 (flag quoted), pushed to ci/hyexyj: run 2 of 2: 51868499779. Ubuntu 3/4 also failed in run 1; not read yet, probably unrelated, I check it. Next: read run 2 for pwsh/powershell, then design to crab.
check 1: Runs 51865986276 (d899aa5fd, windows 3/8) and 51868499779 (090944c08, windows jobs): TestShellQuoteDeliversTheTextToEachShell prints what bash, pwsh 7 and powershell 5.1 received for shellQuote's double-quoted line; see the note on this task for the table.
Run 2 (51868499779, 090944c08), Windows, shellQuote = double quotes. RECEIVED vs TEXT. Git Bash: $HOME expanded to the home path; backtick x ran command substitution (no answer); say "x" (doubled "") arrived as say x; $env:PATH -> ':PATH', $(whoami) -> runneradmin. pwsh 7: $HOME expanded to C:\Users\RUNNER~1\..; backtick text no answer (backtick is PowerShell's escape); say "x" intact; $env:PATH expanded to the whole PATH. powershell 5.1: $HOME expanded; backtick no answer; say "x" arrived as say x (5.1 native-arg bug: it drops the doubled quote); $env:PATH expanded. Intact in all three: plain, 'a b', it's, backslash path. Single quotes, seen only on mac/linux pwsh+powershell in the same run (not Windows 5.1): $HOME, backtick, $(..) literal; but the POSIX it'"'"'s form is a PowerShell error (needs ''). Also: my test runs pwsh on every OS, so ubuntu 3/4 and macos failed on that POSIX it's line: test fault, pwsh must only be tried on Windows; I fix that with the code. Other places print POSIX quoting on Windows too: huginn/internal/task/waits.go:322 shellQuote and cli/groups.go:76 shellArgs (single quotes, ' as '\''), muninn/run/tidy.go:249. Not read: which shell agents on Windows run in; pig offers both bash and powershell tools (how-pig-works.md:67).
2ce0d79d5 (tests first: 0c9c50b45, red on a stub: TestQuoteTable, TestWordIsBare..., TestDetects..., TestQuoteArrivesIntactInEachShell). New package internal/shellquote: Quote(sh,text) pure, Word (bare when plain), Current()/detect(goos,getenv): non-windows POSIX; MSYSTEM set POSIX; SHELL basename sh/bash/dash/zsh(.exe) POSIX; else PowerShell. Single quotes; PS doubles ' and the typographic quotes. Callers moved: cli shellQuote/shellArgs/shellWord/rememberFix (Windows fix is now Remove-Item ...; hug task setup, was cmd's del /q), task/waits, muninn/run tidy+capture, gitbranch quote, msg commandLine, hugconf.Quote and harness shellQuote (POSIX, hook configs). repocheck TestNoShellQuotingOutsideTheSharedPackage finds any other ReplaceAll-of-a-quote (SQL doubling allowlisted: binding.go, layout.go). Local: go test internal/shellquote, hugconf, gitbranch, task, msg, muninn/run, harness, repocheck ok; cli by name (TestRememberFix, move-check, setup) ok; GOOS=windows go vet ./... clean. Mutants (all killed): no PS doubling, detect always POSIX, any SHELL POSIX, Word never bare, typographic not doubled, MSYSTEM ignored (TestQuoteTable/TestDetects.../TestWordIsBare...), rememberFix PS branch off (TestRememberFixIsWrittenForEachShell), a quote2 helper added to gitbranch (TestNoShellQuotingOutsideTheSharedPackage). CI run 3 of 3: 51871808612 on ci/hyexyj. OPEN: rule 4, PowerShell 5.1 with a " in the text: this run shows what 5.1 gets for 'say "x"' (single quotes); if it fails I print the fix line's own words, not a line known to break. Whole cli, scripts/pretest not run yet.
Run 3 (51871808612, 2ce0d79d5), Windows: single quotes arrive intact in Git Bash (12/12 texts), pwsh 7 (12/12) and powershell 5.1 for 10/12; 5.1 drops a double quote: 'say "x"' arrived as 'say x', 'a''b"c' as "a'bc". Other reds in that run were mine and are fixed at 9affeeacf: (1) a ~ inside a word (RUNNER~1) was quoted, changing hook commands in hugconf/upgrade tests (TestMoveCommand, TestUpgradeRenamesEnvInHugConfigs, TestUpgradeTouchesMachineOnlyWithMachine, TestUpgradeMovesOldNamesToHug): only a leading ~ is read, now plain; (2) cmd/hug memory_layout_test ran the printed fix in cmd.exe, which does not read single quotes: now bash; (3) catchup_test expected double quotes on Windows. Not re-run on Windows (3 runs used); hug land will. scripts/pretest exit=0 on 9affeeacf (log ~/.jcode/scratch/sheep-hyexyj/pretest.log). Open: rule 4 wording for 5.1 with a double quote (asked crab); the 5.1 case is logged, not asserted, in TestQuoteArrivesIntactInEachShell.
check 2: Text arrives unchanged in Git Bash and pwsh 7 for all 12 texts incl $HOME, backtick, ' and " (run 51871808612 job windows 7/8); powershell 5.1: unchanged except a " (dropped): ruling asked of crab (msg)
Answer to crab's review of 9affeeacf, at 350c4e68200fe8daab745951eb2016fd620a2743 (merged main; scripts/pretest exit=0, log ~/.jcode/scratch/sheep-hyexyj/pretest4.log). Siblings: done (TestNoCommandIsQuotedWithGoQuoting, an AST check in internal/repocheck: a %q or strconv.Quote after a command word in one string expression; red on 40 lines at commit 'Test first: no command is built with strconv.Quote or %q', now green). Converted to shellquote: land.go 64,111; moves.go 379,391,395,398,878; cli.go 1767,1771,1870; answer.go, asks.go, files.go, peoplelint.go, personq.go, release_group.go, requests.go (3), store.go (2), timedwait.go (4); gitbranch.go 956,1110, catchup.go 363, unborn.go 83 (constant text, quoted anyway); store/layout.go 136,138; muninn/run/upgrade.go 107. Prose, not commands, kept with Go quoting and a comment: cli/hooks.go 520, cli/defects.go 261; the check skips 'hug apps: unknown argument %q' (a colon between), team/main.go, embed/remote.go (Errorf without fix:). Cache SchemaVersion 54 (files.go's missing-task-ref fix is cached); ~35 test pins changed from \"x\" to 'x' in cli and task. Item 2 done: ~ is bare only after a letter or digit (TestWordIsBare..., bash run of a=~/x in TestQuoteArrivesIntactInEachShell). Item 3 done: PowerShell quotes a,b, a leading @, and -word containing . : =; the shell test runs Word on a,b @x -a.b=c a=~/x --accept as well as Quote, in bash, pwsh, powershell. Item 4 done: letters of any script bare (/Users/jørgen/bin/hug, データ). Item 5 done: comment and changelog.d/hyexyj.md carry ruling (a). Mutants killed: ~ after = bare (TestWordIsBare..., TestQuoteArrivesIntact...), comma bare in PS, leading @ bare, -a.b=c bare, letters ASCII only (TestWordIsBare...), strconv.Quote back in task/answer.go and land.go back to %q (TestNoCommandIsQuotedWithGoQuoting). Not run on Windows (no more ci/ runs): the shells test change (Word forms, ASCII-escaped output) and the cmd/hug bash helper are first exercised by hug land. Spend: see hug task show.
Answer to crab's review of 350c4e682, at 915b9f9689aec95d06b783b10f191304f366b31b. (1) leading =: done: Word quotes it in both shells (TestWordIsBareOnlyWhenNothingIsSpecial: =ls, =, =x; red first at 'Tests first: a % in a wait...' with zsh printing /bin/ls); the shells test runs zsh where it is on PATH (zsh: Word("=ls") arrived as /bin/ls before the fix). Mutant 'leading = bare' killed by both. (2) % in timedwait: done: dayArg(id, flag, v, before, after) builds the fix as before+date+after, no format; TestTimedFixKeepsAPercentInTheText (wait --until nonsense and a past date, ask --after; texts 50%, 100%d, %s) red first, mutant 'format again' killed by it. Other format-from-text callers: looked at every fmt call whose format is a variable or starts with a literal plus a variable: only dayArg's two callers; land.go:61/171, resilience.go:169, folder.go:206 pass the caller's literal format (callers not each read). Also found my AST check missed timedwait.go:188 (fix variable + strconv.Quote): the check now counts an identifier ending in fix as command text, with unit cases; it still cannot see a command passed as a separate argument (the mutant of 188 back to strconv.Quote is killed by TestTimedWaitRefusesBadDates, not by repocheck). Correction to my earlier note: the unit cases for the land.go shape (and apps.go prose) I reported as added were not; they are in now. (3) changelog.d/hyexyj.md names cmd.exe as not served. Ran: ./internal/... all ok; task, gitbranch, muninn/run, muninn/internal/store ok; cli by name Wait|Ask|After|Until ok (85 s); main merged, go build ./... ok; no pretest, the land does it.
hug land (crab): step: replayed 915b9f9689aec95d06b783b10f191304f366b31b as 9f4bbdefbd66e17e0a0663e07785e286579865b6 onto origin/main 8877b6ec2139ed2630c2130465383ce810a393f5
hug land (crab): step: pushed 9f4bbdefbd66e17e0a0663e07785e286579865b6 to ci/kavntb-hyexyj-land
hug land (crab): step: CI run 51885576740 on 9f4bbdefbd66e17e0a0663e07785e286579865b6
hug land (crab): step: local green 9f4bbdefbd66e17e0a0663e07785e286579865b6 extras
hug land (crab): not landed: batch kavntb, hyexyj: CI run 51885576740 is red: test (windows 7/8)=failure; main unchanged
fix: fix the defect on the branch of kavntb hyexyj, push it, then hug land kavntb hyexyj   (a red job is never rerun)
hug land (crab): step: replayed 58cde9c8837d4e7758a762ffb7cdc5e84dafe81e as 48ff738243e1c2c5423a487bcec3b672c5c20cea onto origin/main f62268ce7e3a06e5cb309fd924979e33b052d6cb
hug land (crab): step: pushed 48ff738243e1c2c5423a487bcec3b672c5c20cea to ci/kavntb-hyexyj-land
hug land (crab): step: CI run 51886950219 on 48ff738243e1c2c5423a487bcec3b672c5c20cea
hug land (crab): step: local green 48ff738243e1c2c5423a487bcec3b672c5c20cea extras
landed d899aa5 on main 2026-12-25: Test: a fix line's quoted text arrives unchanged in bash, pwsh and powershell…
landed 090944c on main 2026-12-25: Test: quote -test.run for PowerShell, which splits it at the dot (hyexyj)
landed 0c9c50b on main 2026-12-25: Tests first: one quoting function, quote(shell, text), table and real shells…
landed 2ce0d79 on main 2026-12-25: One quoting function, shellquote.Quote(shell, text), for every fix line (hyexyj)
landed 9affeea on main 2026-12-25: Fix what run 51871808612 showed on Windows: ~ inside a word is plain, fix lines…
landed df52a75 on main 2026-12-25: Test first: no command is built with strconv.Quote or %q (hyexyj, crab's…
landed 7302a7d on main 2026-12-25: Siblings go through shellquote; Word keeps ~, comma, @ and non-ASCII right per…
landed 891888d on main 2026-12-25: Tests pin single-quoted fix lines; cache schema 54 for the changed…
landed 044de4e on main 2026-12-25: repocheck: a %q after a command word counts even when an earlier word of the…
landed 6c96546 on main 2026-12-25: Tests first: a % in a wait or ask text, a leading = (zsh), the fix variable hole…
landed 915b9f9 on main 2026-12-25: A leading = is quoted (zsh); the text of a wait or ask is never a format…
landed 58cde9c on main 2026-12-25: Shells test: a leading / is turned into a Windows path by Git Bash, pinned; text…
landed 48ff738 on main 2026-12-25: Land hyexyj on main (hyexyj)
hug land (crab): on main 48ff738243e1c2c5423a487bcec3b672c5c20cea (CI RUN 51886950219 18/18)
shipped in v2612.1.2 (d899aa5)
check 2, crab: land run 51886950219 is 18/18 on 48ff73824; windows 7/8 prints 'ok github.com/veridit/hug/internal/shellquote 34.505s'. A passing job keeps no line per text, but the test there requires bash, pwsh and powershell and fails on any text that does not arrive, except the two pinned limits (a double quote in PowerShell 5.1, a leading / in Git Bash).
## History
- 2026-12-25T19:42 todo -> doing/active (take)
- 2026-12-25T19:44 doing/active -> doing/waiting (wait)
- 2026-12-25T20:04 doing/waiting -> doing/active (resume); was waiting_asked_by: sheep; waiting_on: CI run 51865986276; waiting_since: 2026-12-25T19:44
- 2026-12-25T20:06 doing/active -> doing/waiting (wait)
- 2026-12-25T20:28 doing/waiting -> doing/active (resume); was waiting_asked_by: sheep; waiting_on: CI run 51868499779; waiting_since: 2026-12-25T20:06
- 2026-12-25T20:37 doing/active -> doing/waiting (wait)
- 2026-12-25T20:56 doing/waiting -> doing/active (resume); was waiting_asked_by: sheep; waiting_on: CI run 51871808612; waiting_since: 2026-12-25T20:37
- 2026-12-25T21:16 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-25T21:16 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T21:16 review 1 acknowledged by crab
- 2026-12-25T21:17 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  CHANGE, read at 9affeeacf. The package, the detection and the table are good. Ruling on rule 4: (a), print the single-quote line always.
  
  siblings: searched %q and strconv.Quote in printed commands (git grep on origin/hyexyj). FOUND, the same fault, and on macOS and Linux too, because Go's quoting gives double quotes:
  - cli/land.go:64 and :111 (hug task note ID %q)
  - task/moves.go:391, 395, 398 (ask and --accept with %q)
  - cli/cli.go:1767, 1771, 1870 (strconv.Quote(f.args[0]) in a hug task command)
  - muninn/internal/store/layout.go:136 and 138 (rm %q, printf > %q)
  - gitbranch.go:956 and 1110, unborn.go:83 (commit -m strconv.Quote: check whether the text is constant)
  Check the rest of that grep yourself. Your repocheck test only sees ReplaceAll: make it also find %q and strconv.Quote inside a printed command, red on these lines first.
  
  Fix before approval:
  1. The siblings above go through shellquote.
  2. Word leaves ~ bare after =. I ran bash -c 'printf "%s\n" a=~/x' here: it printed a=/Users/jhf/x. Bare only where no shell reads it (RUNNER~1 must stay bare), with a bash test.
  3. Word uses one plain set for both shells. From what I know of PowerShell, not run here: a bare a,b is an array and reaches a program as two arguments, a leading @ is splatting, and your own run showed -test.run= split at the dot. Quote these for PowerShell. TestWordIsBare now asserts a@b:c,d+e%f bare in PowerShell. TestQuoteArrivesIntactInEachShell runs only Quote: run Word there too, with a,b  @x  -a.b=c  a=~/x.
  4. hugconf.Quote and harness shellQuote left a non-ASCII path bare (/Users/jørgen/bin/hug) and Word quotes it, so an installed hook command changes, as RUNNER~1 did. Keep letters of any script bare, with a test.
  5. PowerShell 5.1 and the double quote: replace the comment "until the fix line's wording is ruled" with the ruling, and say the limit in changelog.d/hyexyj.md.
  
  Not here: && in fix lines, which PowerShell 5.1 does not have. I file that as its own task.
  Windows: no more ci/ runs, the land runs it. If the spend nears $6, tell me first. When done, run hug task review hyexyj yourself, with the siblings line.
- 2026-12-25T21:17 answer 1 delivered to sheep (01a2af95-63d6-738d-bca8-fb5bec5fcefb): hug's PiG extension, pid 76175
- 2026-12-25T22:18 sheep read the answer: hug task note hyexyj "Answer to crab's review of 9affeeacf, at 350c4e68200fe8daab745951eb2016fd620a2743 (merged main; scripts/pretest exit=0,…"
- 2026-12-25T22:18 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T22:18 outcome 1 acknowledged by crab
- 2026-12-25T22:18 siblings of shellQuote at 350c4e6: 71 hits in 32 files, 8 of the files changed here; not changed: huginn/internal/cli/cli.go:2283, huginn/internal/cli/memory_layout.go:31, huginn/internal/task/dependency_ops.go:224, huginn/internal/task/movecheck.go:41, huginn/internal/task/waits.go:307 (+55 more)
- 2026-12-25T22:18 doing/active -> doing/review (review)
- 2026-12-25T22:18 review 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T22:18 review 2 acknowledged by crab
- 2026-12-25T22:19 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  CHANGE, read at 350c4e682. All five points are done well; the AST check is what the family needed. Three small things, then I approve:
  
  1. zsh, the default shell on a Mac, reads a leading =. I ran: zsh -c 'printf "%s\n" =ls' prints /bin/ls, and =x1 fails with 'not found' (a=ls stays as written). Word(POSIX, "=ls") is bare. Quote a leading = (both shells, simplest), with a case in TestWordIsBare; in the shells test run zsh too where it is on PATH, not required.
  2. timedwait.go: the text goes into the FORMAT of dayArg, so a % breaks the fix line. Tried on v2612.1.1: hug task wait ID --until nonsense "load under 50% on the mac" prints  fix: ... "load under 50%!o(MISSING)n the mac". Old fault, same lines you changed. Pass the text as an argument, not in the format, and look for other callers that build a format from a user's text. Red test first.
  3. changelog.d/hyexyj.md: say that cmd.exe is not served (it reads no single quotes); hug prints the PowerShell line there.
  
  Run the touched packages and ./internal/..., not the whole pretest: the land does that. Then hug task review hyexyj with the siblings line. The Windows jobs of the land decide check 2; I read them.
- 2026-12-25T22:19 answer 2 delivered to sheep (01a2af95-63d6-738d-bca8-fb5bec5fcefb): hug's PiG extension, pid 76175
- 2026-12-25T22:25 sheep read the answer: hug task note hyexyj "Answer to crab's review of 350c4e682, at 915b9f9689aec95d06b783b10f191304f366b31b. (1) leading =: done: Word quotes it …"
- 2026-12-25T22:25 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T22:25 outcome 2 acknowledged by crab
- 2026-12-25T22:25 siblings of shellQuote at 915b9f9: 71 hits in 32 files, 8 of the files changed here; not changed: huginn/internal/cli/cli.go:2283, huginn/internal/cli/memory_layout.go:31, huginn/internal/task/dependency_ops.go:224, huginn/internal/task/movecheck.go:41, huginn/internal/task/waits.go:307 (+55 more)
- 2026-12-25T22:25 doing/active -> doing/review (review)
- 2026-12-25T22:25 review 3 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T22:25 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 915b9f9689aec95d06b783b10f191304f366b31b. Branch hyexyj. Read whole: Quote, Word and detect, every converted caller, the two repository checks, the date fix. siblings: found and fixed in this branch. Open until the land: check 2 holds only when the Windows jobs of the land pass TestQuoteArrivesIntactInEachShell on this tip; crab reads them.
- 2026-12-25T22:25 answer 3 delivered to sheep (01a2af95-63d6-738d-bca8-fb5bec5fcefb): hug's PiG extension, pid 76175
- 2026-12-25T22:25 review 3 acknowledged by crab
- 2026-12-25T22:55 siblings of shellQuote at 58cde9c: 71 hits in 32 files, 8 of the files changed here; not changed: huginn/internal/cli/cli.go:2283, huginn/internal/cli/memory_layout.go:31, huginn/internal/task/dependency_ops.go:224, huginn/internal/task/movecheck.go:41, huginn/internal/task/waits.go:307 (+55 more)
- 2026-12-25T22:55 doing/landing -> doing/review (review)
- 2026-12-25T22:55 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 58cde9c8837d4e7758a762ffb7cdc5e84dafe81e. Branch hyexyj. Read the change since 915b9f968: only the shells test and the changelog. Run 51885576740 showed every other text intact on Windows. siblings: none new.
- 2026-12-25T22:55 answer 4 delivered to sheep (01a2af95-63d6-738d-bca8-fb5bec5fcefb): hug's PiG extension, pid 76175
- 2026-12-25T23:11 doing/active -> done (done, by release v2612.1.2: every check holds); was doing_since: 2026-12-25T19:42
