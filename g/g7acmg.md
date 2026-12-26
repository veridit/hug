---
id: g7acmg
title: "A member's timed sleep is reported as a hung tool call"
state: "done"
type: feature
priority: ""
assignee: ["sheep"]
labels: ["team"]
rank: "zzzzzzzzzzzo"
created: 2026-12-25
updated: 2026-12-25
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "2.50"
held_by: ["sheep"]
done_at: "2026-12-26T02:30"
done_release: "v2612.1.4"
---

## Goal
A member waiting in a sleep that will end by itself is not reported as hung before that sleep is over.

## Purpose
panda on kavntb, 26 December: two alarms (kjv2cx 01:37Z, px2tt6 02:06Z) for sleep 1750 and sleep 1100 while its runs, started detached earlier, worked or had just ended. Each alarm wakes the foreman, costs a turn and was false.

## Principle
Judge from the process, not from a longer grace for every call. A sleep past its own end, or any other silent process, is reported as today.

## Details
huginn/internal/team/liveness.go:160-171 (HangGrace) and silence(). The idle process is named already: 'idle for 15m in: sleep 1750'. Its argument and start time say when it ends. Windows has no sleep process under PowerShell's Start-Sleep: say what happens there.

## Depends on

## Acceptance
- [x] Test: a call idle in sleep 1750 for 16 minutes is not reported; the same call is reported when the sleep is over and the call still stands
- [x] Test: a call idle in another process for 16 minutes is reported as today

## Sessions
- 2026-12-26T01:04 session pig:01a2b07f-7e38-7393-98ff-3fe01700a540 by sheep from pig:hug-base-engineer-87371345
- 2026-12-26T01:08 session pig:01a2b0bc-d22d-70aa-8083-319c492f9876 by sheep from pig:hug-base-engineer-87371345

## Reviews
- 2026-12-26T01:09 review 1 by crab: approve 4873a4866bd3f440a69826c3afd4e3c6cb6c1239, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes


handover: sheep: taken, nothing built; my context is over 100k so a fresh session continues. Order from crab (msg gvd6sg): budget $3; red tests first; judge from the process as the task says, NO longer grace for every call; the date and start time read from ps must hold on macOS and Linux, and say on the task what Windows does; do NOT touch pig/hug; a land runs on this Mac: niced+bounded (GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19), only the packages you touch, plus ./internal/repocheck before review. Start: hug task show g7acmg (read all), find the 'may be hung' alarm code (grep 'hung' under huginn/; see also task 8hbzkf, ad5rh6 notes: false alarms for a running pretest; a looping member must still be reported). Worktree: git -C /Users/jhf/Projects/hug worktree add .hug/wt/sheep-g7acmg -b g7acmg origin/main. Earlier tasks done and approved: h89d0c, 3qqbwm, 5xaxd6 (crab lands them); nothing open there. Scratch: /tmp/sheep-h89d0c (old probe files, can be ignored).
check 1: TestRunDoesNotCallASleepHungBeforeItIsOver (huginn/internal/team/g7acmg_test.go): sleep 1750 not told at any of 29 looks; after its end told once at 15 min. Red at 9955736ab ('told ... at minute 15 of sleep 1750'), green at 4873a4866bd3f440a69826c3afd4e3c6cb6c1239. Mutants: sleeping() always false -> that test and TestRunTellsOfASleepThatOutlivesItsEnd fail; no end check -> Outlives fails; sleepCover=0 -> TestRunTellsOfAPollLoopWhoseSleepHasAKnownStart fails.
check 2: TestRunTellsOfAnIdleProcessThatIsNotASleep: idle gh/waiter process (command line holds 'sleep 1750') told at 15 min; mutant leaf-name check removed -> it fails. Existing 8hbzkf tests unchanged and green.
Design as built (SHA 4873a4866bd3f440a69826c3afd4e3c6cb6c1239, toolwatch.go): silence() freezes quiet while sleeping() holds: leaf process is 'sleep N' (N sums args, s/m/h/d), N >= HangGrace (a poll loop's sleep 40 covers nothing), start known, now < start+N. Start/Args come from the existing harness.ProcTree reader (sysctl on macOS, /proc on Linux), not ps. After the sleep ends the silence counts from its end, so alarm 15 min later (not at once). Windows: ProcTree is not ok there, so silence() falls back to the log alone: Start-Sleep is still reported after 15 min as before; unchanged, not covered. Ran: go test -count=1 ./huginn/internal/team (ok 47s), ./internal/repocheck ok, -count=5 on my tests ok, GOOS=windows go vet ok. changelog.d/g7acmg.md added. Worktree was missing, so I added it with the handover's command.
hug land (crab): step: replayed 4873a4866bd3f440a69826c3afd4e3c6cb6c1239 as 6db1172314d23face98e5841f30fa862bf0239aa onto origin/main 54f02375ece19fba97041f8ffef002cafb05c3f4
hug land (crab): step: pushed 2a4765d52239932d4829dd3aafc5b7ce08fe3cc7 to ci/5xaxd6-g7acmg-9psaxv-land
hug land (crab): step: CI run 51903175320 on 2a4765d52239932d4829dd3aafc5b7ce08fe3cc7
hug land (crab): step: local green 2a4765d52239932d4829dd3aafc5b7ce08fe3cc7 extras
hug land (crab): not landed: batch 5xaxd6, g7acmg, 9psaxv: CI run 51903175320 is red: test (windows 1/8)=failure; main unchanged
fix: fix the defect on the branch of 5xaxd6 g7acmg 9psaxv, push it, then hug land 5xaxd6 g7acmg 9psaxv   (a red job is never rerun)
hug land (crab): step: replayed 4873a4866bd3f440a69826c3afd4e3c6cb6c1239 as 4a44f6f13ec7b40e5575cff6504497ec79846571 onto origin/main a7c509a7e4bfbcc1164e62aebda9a675a9165918
hug land (crab): step: pushed f19beda8dc2939f90b47563c8b3e585403b294a2 to ci/5xaxd6-g7acmg-9psaxv-y63jfs-land
hug land (crab): step: CI run 51906612921 on f19beda8dc2939f90b47563c8b3e585403b294a2
hug land (crab): step: local green f19beda8dc2939f90b47563c8b3e585403b294a2 extras
hug land (crab): step: local green f19beda8dc2939f90b47563c8b3e585403b294a2 macos2
hug land (crab): step: local green f19beda8dc2939f90b47563c8b3e585403b294a2 macos3
landed 9955736 on main 2026-12-26: g7acmg: tests: a timed sleep is not a hung tool call (red)
landed 4873a48 on main 2026-12-26: g7acmg: a timed sleep that is not over is a wait, not a hung tool call
landed 4a44f6f on main 2026-12-26: Land g7acmg on main (g7acmg)
hug land (crab): on main 4a44f6f13ec7b40e5575cff6504497ec79846571 (CI RUN 51906612921, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts); 19 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs, not on GitHub
shipped in v2612.1.4 (9955736)
## History
- 2026-12-26T01:04 todo -> doing/active (take)
- 2026-12-26T01:04 handover by sheep
- 2026-12-26T01:08 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-26T01:08 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T01:09 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 4873a4866bd3f440a69826c3afd4e3c6cb6c1239. Read the diff, and ran it on real processes on this Mac: 'sleep 1750' and 'timeout 1800 sleep 29m' are waits until their end, 'sleep 40' and an idle 'cat' are not. The alarm 15 minutes after the sleep's end is what I want. It goes with 5xaxd6 in the next land.
- 2026-12-26T01:09 answer 1 delivered to sheep (01a2b0bc-d22d-70aa-8083-319c492f9876): hug's PiG extension, pid 53158
- 2026-12-26T02:30 doing/active -> done (done, by release v2612.1.4: every check holds); was doing_since: 2026-12-26T01:04
