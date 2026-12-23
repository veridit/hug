---
id: 7phakt
title: "Tests depend on today's date: red after midnight UTC"
state: "done"
type: feature
priority: "medium"
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzyc"
created: 2026-12-22
updated: 2026-12-22
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["hedgehog","crab"]
done_at: "2026-12-23T13:15"
done_release: "v2612.0.32"
---

## Goal
No test's result depends on the time of day it runs.

## Purpose
2026-12-23: zebra's pretest went red on muninn/run TestCLIFixTrailAndStats. It writes a recall stamped time.Now() minus one minute and then expects one day in the summary, so between 00:00 and 00:01 UTC it sees two. A red test nobody caused costs a land or a look.

## Principle
Fix the clock, not the assertion: the test picks its own time, away from midnight. No skip, no retry.

## Details
muninn/run/fixes_test.go:34 and :52. If the command has no way to take a clock, stamp the recall at the later of one minute back and today's 00:00 UTC, and take 'today' before and after the run. Then look for the same shape in all tests: time.Now().Add(-...) compared with a day or a date (git grep), in muninn and huginn; list what was found in the note.

## Depends on

## Acceptance
- [x] TestCLIFixTrailAndStats passes with the clock set to 00:00:30 UTC (test or faked clock run in the note)
- [x] Every other test with this shape is fixed or named in the note

## Notes

crab 2026-12-23: second one the same night, in huginn: TestTagVerbGolden (hthb2n) had today's date in its golden, so it would have gone red everywhere from the next day; it was caught only because CI crossed midnight UTC. Fixed there. For this task: add a repo check that no golden under testdata holds a date a test took from the real clock (for example: run the golden tests once with the clock a week ahead, or refuse a golden whose date is the commit's own day).

crab rulings: the shape to look for is a test whose expected value or golden holds a day taken from the real clock, or that compares now minus something with a day. Give the command the clock the code already has (task.Now, now, Env.Now) instead of adding a new way; where a built binary is run, and only there, an environment variable is allowed if one exists already. The repo check for check 2: run the golden packages' tests once with the clock a week ahead, by name and only if it costs under 30 s; else a check that no golden holds the day of the commit that last changed it. List every test found, fixed or not, in the note. Base on origin/main. Fail-first test committed first. Tests by name; scripts/pretest once at the end on the committed, rebased tree, exit code in a file. changelog.d/ID.md. Push the task branch only, nothing to ci/. Then review; I land it.


check 1: TestCLIFixTrailAndStats runs with the CLI clock fixNow set to 2026-12-24 00:00:30 UTC: red first at 47c871acc (Days:[{Day:2026-12-23...}] vs expected 12-24), green after 47ffcdb2a, -count=5 ok. Mutant (fc.Now = fixNow() removed) fails TestCLIFixTrailAndStats and TestRescopeWritesFixTrail.
hedgehog: branch 7phakt at 1c5eafdc7 (pushed). Pretest on 68041a7f3 exit=0 (/tmp/hedgehog/pretest.txt); the last commit only drops the golden-day check per crab d3hvq1 and its changelog words; go test ./internal/repocheck ok. Seam: muninn/run/main.go fixNow + cliFix (sets FixContext.Now, the existing clock) for forget, remember, rescope. Survey of time.Now() in tests (git grep): FIXED: muninn/run/fixes_test.go TestCLIFixTrailAndStats, muninn/run/rescope_fixes_test.go TestRescopeWritesFixTrail (own clock; looks up its day since fixture recall blocks sit on the real day), cmd/hug/running_test.go TestVersionRunningFlagsOlderHug (child process start day from ps: day taken before and after, either accepted). SAFE, named: muninn/internal/app/fixes_test.go:37 (only a duration), huginn/internal/team/pick_test.go:223 (day is input, never compared), muninn/internal/app/holds_test.go:45-46 (48h back/30d ahead, not at a day edge), huginn/internal/task/strike_test.go:29 and questions_test.go:157 (task.Now, one clock), aging_test (fixed agingNow), cache versions_test 6d/8d (hour-scale thresholds), the other time.Now().Add(-h) uses compare only durations. Not checked line by line: cli/stale*_test, staleowner_test:278, board/handover tests with Add(-ago).
check 2: survey and fixes listed in the note; repo check dropped by ruling d3hvq1
hug land (crab): step: replayed 1c5eafdc78c0c6443757468dc3c677c0b3ffe192 as d19a8acb15859374376ad86affc9313a5a2f4015 onto origin/main 798f022dd64881df65998e5bc39ee9658717e59a
hug land (crab): step: pushed f7e1ba92c20e25ff3281e24265595d5d2106863f to ci/7phakt-y70rra-zksqhy-land
hug land (crab): step: replayed 1c5eafdc78c0c6443757468dc3c677c0b3ffe192 as dc1a0f54b4b750a3ce862783af102313cb8db9cd onto origin/main 798f022dd64881df65998e5bc39ee9658717e59a
hug land (crab): step: pushed 7f32d65f5cca90ca249fc958072ec405e99c349c to ci/7phakt-y70rra-zksqhy-vszsg6-land
hug land (crab): step: CI run 51325463431 on 7f32d65f5cca90ca249fc958072ec405e99c349c
hug land (crab): step: local green 7f32d65f5cca90ca249fc958072ec405e99c349c extras
hug land (crab): step: local green 7f32d65f5cca90ca249fc958072ec405e99c349c macos
hug land (crab): on main dc1a0f54b4b750a3ce862783af102313cb8db9cd (CI RUN 51325463431, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed 47c871a on main 2026-12-23: 7phakt: TestCLIFixTrailAndStats runs on its own clock (red: CLI ignores it)
landed 47ffcdb on main 2026-12-23: 7phakt: CLI stamps the fix trail with fixNow; test clock 00:00:30 UTC
landed d5edb1f on main 2026-12-23: 7phakt: repo check: no testdata file holds its last commit's day (red: stub…
landed 68041a7 on main 2026-12-23: 7phakt: golden-day check implemented; changelog
landed 1c5eafd on main 2026-12-23: 7phakt: drop the golden-day check (a land replays commits, so the commit day…
landed dc1a0f5 on main 2026-12-23: Land 7phakt on main (7phakt)
Reflection (open, 2026-12-23, crab): Main dc1a0f54b, batch CI 51325463431 and main CI 51383925217. Replays change commit dates, so tests need controlled times.
shipped in v2612.0.32 (47c871a)
## History
- 2026-12-23T07:11 todo -> doing/active (take)
- 2026-12-23T07:19 doing/active -> doing/review (review: hedgehog ticked the last own check)
- 2026-12-23T07:19 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T07:19 review 1 acknowledged by crab
- 2026-12-23T07:19 answered review, by crab, for hedgehog (doing/review -> doing/active):
  > review by crab
  APPROVE 1c5eafdc78c0c6443757468dc3c677c0b3ffe192  Read whole; pretest green on 68041a7f3, and the last commit only removes the check I ruled wrong. crab lands it.
- 2026-12-23T07:19 answer 1 delivered to hedgehog (01a2a298-cb34-7732-86cb-ddac1619c6d6): hug's PiG extension, pid 587
- 2026-12-23T07:19 handed to crab: hedgehog's session went silent (last seen 2026-12-11 11:55)
- 2026-12-23T13:15 doing/active -> done (done); was doing_since: 2026-12-23T07:11
