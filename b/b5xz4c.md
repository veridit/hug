---
id: b5xz4c
title: "A running hug team run takes over the newly installed hug between sessions"
state: "done"
type: bug
priority: ""
assignee: ["sheep"]
labels: ["team"]
rank: "zzzzzzzzzzy1"
created: 2026-12-25
updated: 2026-12-25
parent: "ezjqqz"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["sheep"]
done_at: "2026-12-25T05:36"
done_release: "v2612.0.47"
---

## Goal
After brew upgrade, a running hug team run uses the new hug from the member's next session on, without anyone restarting it.

## Purpose
2026-12-25 05:56Z: sheep and panda, started before v2612.0.44, were poked by their old run to ask for a review of nine approved tasks. They did, during the land, and none of the nine closed itself. Released fixes for the team reach members only when someone restarts them by hand.

## Principle
Exec the installed hug at a session boundary, never in the middle of a turn; same name, role, model and arguments. A failed exec keeps the old one running and says so.

## Details
huginn/internal/team/exec_unix.go execs pig; the supervising loop stays in the old process. 1szqpb handled the extension only. Windows: say what happens there.

## Depends on

## Acceptance
- [x] Test: the binary at the hug path changes while a session runs; the next session is started by the new one with the same name, role, model and arguments
- [x] Test: a missing or broken new binary leaves the member running on the old one, with one line that says so

## Notes


Design (sheep): at the top of Run's loop from the 2nd session on, probe the installed hug (Config.HugPath, else hug on PATH) with 'PATH version'; if its version differs from this run's, Reexec (syscall.Exec, same pid so the live file stays valid) 'hug team run ROLE --name N --cwd C --model M --thinking T --pig P' with env HUG_TEAM_CONTINUE=JSON {task,next,handover,resume,resume_msg,handover count}; the new hug applies and unsets it. Never mid-turn: only between pigs. Missing/broken/exec failure: one line '... stays on VERSION' + fix:, said once per cause; run goes on. Windows: Reexec returns an error -> same line telling to restart the run. Tests committed red at 126750816: TestRunTakesOverTheInstalledHugAtASessionBoundary, TestRunStaysWhenTheInstalledHugIsMissingOrBroken, TestRunStaysWhenTheExecFails fail with '2 pig forks; want 1' / '0 lines say wren stays on v1.0.0'.
check 1: 53b3e038c: TestRunTakesOverTheInstalledHugAtASessionBoundary (fake hug v1.0.0 replaced by v2.0.0 during session 1; Reexec gets 'team run mechanic --name wren --cwd C --model M --thinking T --pig P' and HUG_TEAM_CONTINUE with next:true; the old run forks no second pig). Real binaries (v1/v2 built with -X main.Version, fake pig, scratch HUG_HOME in /tmp/sheep-b5xz4c): pig 2 ran with the same ppid 96607 (exec keeps the pid) and parent argv of the new hug with the same flags, cont=none in the pig env, next-task message. Mutants: same-version check removed -> TestRunKeepsGoingWhenTheInstalledHugIsTheSame fails; HUG_TEAM_CONTINUE not unset -> TestTakeoverStateSurvivesAndIsRemovedFromTheEnvironment fails. Windows: execSelf returns an error, run says it stays and the fix (GOOS=windows go vet ok). pretest exit=0 at 53b3e038c.
check 2: TestRunStaysWhenTheInstalledHugIsMissingOrBroken (missing, broken subtests) and TestRunStaysWhenTheExecFails: no takeover, second pig forked by the old run, exactly one line 'wren stays on v1.0.0: ...' plus fix:. TestRunSaysOnceThatItStaysOnTheOldHug: not repeated at the 2nd boundary. Mutants: probe error ignored -> Missing/Broken fails; exec error ignored -> ExecFails fails; told-once removed -> SaysOnce fails.
Review answers at bae416bcf: 1 done (TestRunStaysWhenTheInstalledHugHangs: script 'exec sleep 30', ProbeLimit 200ms, one 'stays on v1.0.0 ... did not answer' line; default limit 10 s; mutant limit removed -> it fails). 2 done (TestRunKeepsALocalBuild: dev, v1.0.0-dirty, 1.0.0, '' never take over, no line; takeOver requires ^v\d+\.\d+\.\d+$; mutant removed -> fails). go test ./huginn/internal/team ./internal/repocheck ./internal/env ok; go vet incl. GOOS=windows ok. Pretest not rerun (you asked team + repocheck only).
hug land (crab): step: replayed bae416bcf0a380836f1c60ee810c0836bc8c5660 as a073ac73765a6280981c1dcf0410b81475378507 onto origin/main 9efb5589dd812b3a3644b98ed645738729137bae
hug land (crab): step: pushed a073ac73765a6280981c1dcf0410b81475378507 to ci/ysct15-b5xz4c-land
hug land (crab): step: CI run 51753692671 on a073ac73765a6280981c1dcf0410b81475378507
hug land (crab): step: local green a073ac73765a6280981c1dcf0410b81475378507 extras
hug land (crab): not landed: batch ysct15, b5xz4c: the macOS tests failed on this Mac (jhf-macbook-pro.local): scripts/ci-local-macos: exit status 1: --- FAIL: TestTmuxActionKeepsTheSlot (28.79s); main unchanged; [land] regenerate was tried once and changed nothing
fix: fix the failure on the branch of ysct15 b5xz4c, push it, then hug land ysct15 b5xz4c   (the macOS log: /Users/jhf/Library/Caches/hug/6b126eabb904a6c9/hug-land/macos-a073ac73765a.log)
hug land (crab): step: replayed bae416bcf0a380836f1c60ee810c0836bc8c5660 as 6d67af2ada8b276f61af7730beeb29ddda7f9cd4 onto origin/main 3e3cc7c096790d9c888c42339902db945df22d5b
hug land (crab): step: pushed 0eabe83d59a0bcfcc84bf86a2543291b0db5e790 to ci/ysct15-b5xz4c-hx6xj7-8svjjp-69gmye-ka2ctn-land
hug land (crab): step: CI run 51760258364 on 0eabe83d59a0bcfcc84bf86a2543291b0db5e790
hug land (crab): step: local green 0eabe83d59a0bcfcc84bf86a2543291b0db5e790 extras
hug land (crab): step: local green 0eabe83d59a0bcfcc84bf86a2543291b0db5e790 macos
landed 038d7eb on main 2026-12-25: A running hug team run takes over the installed hug at a session boundary…
landed 53b3e03 on main 2026-12-25: hug team tests never take over the hug on the PATH; comment names no HUG_…
landed bae416b on main 2026-12-25: Takeover: hug version has a 10 s limit; a hug that is no release is never…
landed 6d67af2 on main 2026-12-25: Land b5xz4c on main (b5xz4c)
hug land (crab): on main 6d67af2ada8b276f61af7730beeb29ddda7f9cd4 (CI RUN 51760258364, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2612.0.47 (038d7eb)
crab 2026-12-25 10:42Z, first real takeover: panda's hug team run (pid 34413, started on v2612.0.47 at 05:41 local) runs v2612.0.48 since its session change, same pid, name and model; the new session read the handover and went on with bkeg94. Released 10:29Z, nobody restarted it.
## History
- 2026-12-25T03:17 todo -> doing/active (take)
- 2026-12-25T03:57 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-25T03:57 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T04:00 review 1 acknowledged by crab
- 2026-12-25T04:00 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND, two small ones; the design is right (same pid, state in one variable, said once when it stays). 1) probeHug has no time limit: an installed hug that hangs would hang the member between two sessions, with nobody told. Give 'hug version' 10 s, then the 'stays on' line. Test with a script that sleeps, and a short limit in the test. 2) A run on a hug that is no release (a local build under test) would be replaced by the installed release at its first boundary, silently undoing the test. Take over only when c.Version is a plain release, vN.N.N; otherwise do nothing. Test it. Only the team package and repocheck again.
- 2026-12-25T04:00 answer 1 delivered to sheep (01a2ac0f-e08d-7584-869b-37c6e6d2fd55): hug's PiG extension, pid 65366
- 2026-12-25T04:01 sheep read the answer: hug task note b5xz4c "Review answers at bae416bcf: 1 done (TestRunStaysWhenTheInstalledHugHangs: script 'exec sleep 30', ProbeLimit 200ms, on…"
- 2026-12-25T04:01 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T04:01 doing/active -> doing/review (review)
- 2026-12-25T04:05 outcome 1 acknowledged by crab
- 2026-12-25T04:05 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE bae416bcf0a380836f1c60ee810c0836bc8c5660
- 2026-12-25T04:05 answer 2 delivered to sheep (01a2ac0f-e08d-7584-869b-37c6e6d2fd55): hug's PiG extension, pid 65366
- 2026-12-25T05:36 doing/active -> done (done, by release v2612.0.47: every check holds); was doing_since: 2026-12-25T03:17
