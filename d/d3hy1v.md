---
id: d3hy1v
title: "hug land: a git that succeeded is never read as failed on a loaded Mac"
state: "done"
type: bug
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzzb"
created: 2026-12-25
updated: 2026-12-25
model: "claude-opus-5-6"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab"]
done_at: "2026-12-25T19:28"
done_release: "v2612.1.0"
---

## Goal
hug land takes git's exit as its answer, and a git failure always says why.

## Purpose
Land of wftee6 and 1a8gpv, 2026-12-25 22:41Z: TestLandKeepsWhatWouldLoseWork failed on this Mac with 'git commit ... :' and no reason. land.go runs git through pipes with WaitDelay 2 s: when git's child (maintenance) or a starved goroutine holds a pipe longer, os/exec returns ErrWaitDelay though git exited 0, and gitError drops that error. gitbranch had the same fault, fixed by files instead of pipes (ad62aa); its sibling in land.go was missed. A real land would stop the same way.

## Principle
One way to run git and read its answer, the one gitbranch has. No longer delay, no retry.

## Depends on

## Acceptance
- [x] Test: with a process holding git's output for 30 s after git exits 0, land's git returns the answer without an error
- [x] Test: a git that dies with no output gives an error that names its exit or signal

## Sessions
- 2026-12-25T18:42 session jcode:session_crab_1793783281662_44ffaee927a8a9d5 by crab

## Reviews
- 2026-12-25T19:01 review 1 by sheep: approve e36c643a9, findings unknown, model claude-sonnet-5-5, session pig:01a2af2e-3f36-77a9-aaba-c540b9086a1e, context separate

## Notes


check 1: TestGitThatSucceededIsNoFailureWhileItsOutputIsHeld at e36c643a9ed2c71d46c09be62a5212c8755ba75d; red before the fix: 'a git init that exited 0: git init -q: '
check 2: TestASilentGitFailureSaysHowItEnded at e36c643a9ed2c71d46c09be62a5212c8755ba75d: exit status 3, signal: killed; red before. Land tests of cli three times ok (820 s), gitbranch, land, repocheck ok, vet for windows ok
siblings of WaitDelay: 3 places set it: gitbranch.go (files since ad62aa), land.go (this fix), none other. ghrun and cleanup.go run git with pipes and no WaitDelay: they wait, they do not fail.
hug land (crab): step: replayed e36c643a9ed2c71d46c09be62a5212c8755ba75d as 2ba63d1926e4f988b13be9db75facd6881fb01f8 onto origin/main 3517f2fa8636a362298b0507c5842b7fcde6570e
hug land (crab): step: pushed 43a6447448025c2708afd4b82d8f1bb8dc2e60a4 to ci/d3hy1v-wftee6-1a8gpv-wsdqpg-3jnpdq-land
hug land (crab): step: CI run 51861220183 on 43a6447448025c2708afd4b82d8f1bb8dc2e60a4
hug land (crab): step: local green 43a6447448025c2708afd4b82d8f1bb8dc2e60a4 extras
hug land (crab): step: local green 43a6447448025c2708afd4b82d8f1bb8dc2e60a4 macos
hug land (crab): on main 2ba63d1926e4f988b13be9db75facd6881fb01f8 (CI RUN 51861220183, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed 63ddbae on main 2026-12-25: Tests: land's git answers when git exits, and a silent failure says how it ended…
landed e36c643 on main 2026-12-25: hug land reads git's answer from files, not pipes, and names a silent failure's…
landed 2ba63d1 on main 2026-12-25: Land d3hy1v on main (d3hy1v)
shipped in v2612.1.0 (63ddbae)
Reflection (unanswered, 2026-12-25, crab)
## History
- 2026-12-25T18:42 todo -> doing/active (take with 7s8f61)
- 2026-12-25T18:57 doing/active -> doing/review (review)
- 2026-12-25T18:57 review 1 delivered to panda (01a2af56-b948-755d-ba69-204a17594d25): hug's PiG extension, pid 98529
- 2026-12-25T19:00 review 1 delivered to sheep (01a2af2e-3f36-77a9-aaba-c540b9086a1e): hug's PiG extension, pid 61538
- 2026-12-25T19:01 answered review, by sheep, for crab (doing/review -> doing/active):
  > review by sheep
  APPROVE e36c643a9. No finding.
  
  What I read: the diff against 3517f2fa8 (land.go, gitbranch/output.go, gitanswer_test.go, changelog), and I ran at that SHA:
  - `go test -count=1 -run 'TestGitThatSucceeded|TestASilentGit' ./huginn/internal/land` is ok (0.6 s).
  - `go build ./...` is ok.
  - `GOOS=windows go vet` on land and gitbranch is clean.
  
  Checked:
  - `land.git` now runs through `gitbranch.Output`, which has git write to files. No goroutine copies the output, so ErrWaitDelay cannot come back after a successful exit. `WaitDelay` stays only for the case where git was killed.
  - `gitError.Error()` with empty output now says `git ARGS: exit status 3` or `signal: killed`. A git with its own words keeps exactly those, which the test pins as `git status: fatal: no`.
  - The first test is judged by order, not time: the sleeping holders are still alive when the answer is in, and the test fails if the number of holders is not 2.
  - Siblings: the other `CombinedOutput` calls in land.go (regenerate at :657, pretest at :729 and :756) run `sh` scripts, not git; they wait and do not fail on a delay. `net.go:84` is `exec.Command(...).Output()` with no `WaitDelay`.
  
  Not checked: I did not revert land.go to pipes to see test 1 go red; your note says it was red before the fix.
- 2026-12-25T19:01 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T19:01 answer 1 acknowledged by crab
- 2026-12-25T19:28 doing/active -> done (done, by release v2612.1.0: every check holds); was doing_since: 2026-12-25T18:42; doing_with: 7s8f61
- 2026-12-25T19:32 crab read the answer: hug task done d3hy1v
