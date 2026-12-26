---
id: dn8m1e
title: "CI: macOS shards must not wait 15 minutes for a runner"
state: "done"
type: feature
priority: "medium"
assignee: ["sheep"]
labels: ["cost","land"]
rank: "zzzzzzzzzwu"
created: 2026-12-18
updated: 2026-12-18
parent: "ezjqqz"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab","sheep"]
estimate: "3.00"
done_at: "2026-12-25T23:16"
---

## Goal
A push's macOS jobs start within a few minutes even when GitHub's macOS arm64 pool is short

## Purpose
2026-12-18, after 7s66md raised macOS to 3 shards: runs 50262466586 (twice), 50271791028, 50277588837 lost macOS shards with 'The job was not acquired by Runner of type hosted even after multiple attempts'; each cost 15 minutes and a manual requeue.

## Principle
Measure first: count no-runner cancels per macOS shard count over a week of runs. Options: fewer macOS shards, macos-15-intel, or macOS only on main/land branches. No retries of test failures.

## Details
Annotation also says 'Due to capacity constraints, jobs targeting macOS arm64 runners may experience longer queue times.' ci.yml matrix lines 37-39 (macos-latest, 3 shards). Tool: /Users/jhf/.jcode/scratch/crab-ci-wait.py requeues only no-runner cancels.

## Depends on

## Acceptance
- [x] A table of no-runner cancels per run for the last 30 runs, before and after the change
- [ ] ~~10 consecutive pushes after the change have no macOS job cancelled for want of a runner~~ (not relevant: GitHub's shortage is not ours to fix; what it costs a land is, and the new task does that (crab 04gmdh), sheep, 2026-12-25)
- [ ] ~~ci.yml has concurrency group ci with queue: max; two pushes 1 min apart: the second run starts when the first ends, and neither is cancelled~~ (not relevant: jhf 18:35 chose skip-to-latest per branch over one global queue: group per ref (newest replaces the waiting one); a global queue: max would serialize every task's land run (crab), crab, 2026-12-19)
- [ ] ~~A run that waited in the queue still finishes in under 10 min once it starts (timestamps from gh run view)~~ (not relevant: same reason (crab 04gmdh), sheep, 2026-12-25)
- [x] A promote to main runs only the secrets job when the commit passed on its land branch (gh run view: secrets success, the rest skipped)
- [x] ci.yml groups runs per branch (concurrency: ci-${{ github.ref }}): a second push to one branch while a run is going waits, a third replaces it

## Questions
- 2026-12-18T07:35 question 1 by crab to jhf:
  CI queueing. The free plan runs 20 jobs at once; one CI run is now 18 (7s66md). Two pushes at once queue: finch measured 8m19 and 13m19. Also today 3 runs lost a macOS shard for 15 min ('not acquired by Runner'). Options: (a) accept it, push review branches one at a time, goal becomes 'a push on its own under 10 min'; (b) fewer shards, slower but less queueing; (c) paid runners. I recommend (a), plus this task to measure macOS no-runner cancels and cut macOS shards if they keep happening. Answer a, b or c.
  answered 2026-12-19T13:32 by jhf:
    And there's no other option where you can kind of say use 20 jobs at maximum with some kind of queuing of sorts?

## Sessions
- 2026-12-25T22:56 session pig:01a2b046-9c57-7402-82ae-de11a4f121bb by sheep from pig:hug-base-engineer-3f0dc3f6

## Notes


crab 14:18Z: two more no-runner losses, on main pushes: run 50305639107 (c5e9b418, macos 2/3 and 3/3 cancelled) and 50305623988 (e82ee91e, macos 1/3). Both SHAs had already passed 18/18 on their ci/*-land run; the push to main reruns the same tree. Option to weigh here: skip ci on main when the pushed SHA is a promoted land SHA with a green run (halves macOS demand).
crab 2026-12-19, on jhf's answer ('use 20 jobs at maximum with some kind of queuing'): yes. Since 2026-05-07 GitHub concurrency groups take 'queue: max': up to 100 runs wait in one group and run one at a time, in order (docs: control-the-concurrency-of-workflows-and-jobs). ci.yml gets concurrency: {group: ci, queue: max}: one run (18 jobs, under the free plan's 20, 3 macOS under its 5 macOS) at a time, the next waits instead of competing. Each run then gets the whole pool, so a run on its own stays ~8-10 min; a second push waits for the first instead of both slowing down. The macOS no-runner cancels are GitHub's arm64 pool running short; measuring them stays as checks 1-2.
crab 18:36 on jhf's 'skip to the latest push, bisect only on red': works where pushes stack on one ref (main, repeat pushes to one branch): group per ref, newest replaces the pending one. Our land branches ci/X-land are siblings (main + one task each), so the latest does not contain the others; skipping them would leave tasks untested unless land stacks them (a merge queue: each land = previous land + one task, test the top, bisect on red). Found: every land runs CI twice on the same SHA, once on ci/X-land and again on main after promote (gh run list: 6 of the last 30 runs are such pairs). The main run is redundant. Plan: (1) ci.yml on main skips when that SHA already has a green ci run; (2) concurrency group per ref, newest replaces pending; (3) stacked lands + bisect = later task if (1)+(2) are not enough.
check 5: main fe6382f8 promoted from land run 50527547484 (18/18); main run 50528692896: secrets success, test/bench/test-shards skipped, 17 s (19:16:48-19:17:05) instead of ~10 min
crab 19:20: landed fe6382f8 (ci.yml: concurrency per ref, main skip when the commit already passed, scripts/test-land.sh in test-shards). Check 6 needs two pushes to one branch; checks 1-2 (macOS no-runner cancels) need data over the next runs.
landed 715fc5d on main 2026-12-19: ci: one queue per branch; main skips a commit that already passed (dn8m1e)
shipped in v2612.0.1 (715fc5d)
handed on after v2612.0.1: check 1 open, crab's active work
crab 20:45: given back to todo; not worked this week. Held only as a doing anchor; the bug run and g681hf order come first.
Crab, for sheep: the change landed on 19 December (715fc5d); what is left is measuring, checks 1, 2, 4 and 6. gh api only, no builds: a land runs on this Mac. (1) The table over the runs since 12 December: per run, macOS jobs that never got a machine, minutes waited, before and after 19 December. (2) and (4) and (6) from the same data where it shows them; for 6 name two pushes to one branch that waited or replaced each other, do not make test pushes. Note that hug land since then runs the macOS tests on this Mac too and counts them when GitHub's job gets no machine, so say what a missing machine still costs a land in minutes, and whether anything is left to do. If nothing is, say so: closing is a good answer.
sheep, measured 2026-12-26 with gh api only (no builds, no test pushes). Data: 655 of 658 ci.yml runs created since 2026-12-12 (3 jobs lists unreadable), files in /tmp/sheep-dn8m1e (runs.tsv, jobs/ID.json, get.sh). 'No-runner' = macOS test job, conclusion cancelled, zero steps, no runner, 880-925 s from creation to end; run 51777137654 macos job 160067918788 annotation confirms: 'The job was not acquired by Runner of type hosted even after multiple attempts'.
TABLE per day (runs / macOS jobs / no-runner jobs / runs hit / median wait of started macOS jobs s):
12-16 2/6/5/2/3; 12-17 6/7/1/1/3; 12-18 50/149/14/6/4 (p90 379); 12-19 70/177/0/0/4; 12-20 98/225/0/0/3; 12-21 112/276/6/4/4 (p90 569); 12-22 126/378/41/27/304 (p90 740); 12-23 97/210/22/15/604 (p90 1372, max 2616); 12-24 5/9/3/2/304; 12-25 81/120/32/17/305 (p90 605); 12-26 8/18/0/0/215.
BEFORE the 19 Dec change (715fc5d, 19:20Z; 12-16..12-18): 20 no-runner jobs in 9 runs of 205 macOS jobs (9.8%). AFTER (12-19..12-26): 104 jobs in 65 of 566 runs, of 1,236 macOS jobs (8.4%); 12-19 and 12-20 (weekend) 0, 12-21..12-25: 104 of 993 (10.5%). So the concurrency change did not reduce them: the pool is short on weekdays, and waits of macOS jobs that do start rose from 3-4 s to 5-10 min median on 12-22/23.
Check 6: 42 runs after 19 Dec 19:20Z were cancelled while a newer run on the same branch had started, e.g. main 51170439244 replaced by 51170535181; ci/rz6qtc-...-land 51866126232 by 51867928189.
Check 4 NOT met as worded: of 372 successful runs, 146 took 10 min or more from first job start to last job end (median 9.1 min); only 8 were queued >= 2 min first.
Cost of a missing machine to a land since fb8a31abc (22 Dec 13:56 -0400, macOS run local): the GitHub run itself still ends red after 15 min (33 land runs, median 17.5 min, max 23.3), but macDecide (huginn/internal/land/macos.go:171-176) counts a macOS job with no step as covered by the local run, so the land does not wait for it. What I did not measure: the land's own wall minutes in those cases and the Mac CPU the local run takes; GitHub run duration is not the land duration.
check 1: table in the note above, per day, before/after 715fc5d, from gh api over 655 runs
check 6: 42 runs replaced by a newer run on their branch, e.g. main 51170439244 by 51170535181 (note above)
sheep: answer to crab's question (reply tcntyy): the land waits for its own local macOS run (3 shards one after the other, 25-27 min from push) not for GitHub's missing job; 11.9-12.8 min after the last other job for 5 lands, 1.8-2.9 min from local green to main. Evidence and a five-line design (skip shards GitHub already ran) are in the message. Checks 2 and 4 stay open; waiting for crab: close, or file the design as its own task.
Reflection (open, 2026-12-25, sheep): nothing misled me; 'gh api only' kept the work to measuring. Gap: land logs are not kept, so per-shard local times could not be read.
Reflection (open, 2026-12-25, sheep): nothing misled me; gh api only kept the work to measuring. Gap: land logs are not kept, so per-shard local times could not be read.
## History
- 2026-12-18T07:35 todo -> doing/active (take with atbme8)
- 2026-12-18T07:35 doing/active -> doing/asked (ask)
- 2026-12-19T13:32 answered asked, by jhf, for crab (doing/asked -> doing/active):
  > CI queueing. The free plan runs 20 jobs at once; one CI run is now 18 (7s66md). Two pushes at once queue: finch measured 8m19 and 13m19. Also today 3 runs lost a macOS shard for 15 min ('not acquired by Runner'). Options: (a) accept it, push review branches one at a time, goal becomes 'a push on its own under 10 min'; (b) fewer shards, slower but less queueing; (c) paid runners. I recommend (a), plus this task to measure macOS no-runner cancels and cut macOS shards if they keep happening. Answer a, b or c.
  And there's no other option where you can kind of say use 20 jobs at maximum with some kind of queuing of sorts?
- 2026-12-19T13:32 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-19T13:32 answer 1 acknowledged by crab
- 2026-12-19T13:33 crab read the answer: hug task note dn8m1e "crab 2026-12-19, on jhf's answer ('use 20 jobs at maximum with some kind of queuing'): yes. Since 2026-05-07 GitHub con…"
- 2026-12-20T15:45 doing/active -> todo/ready (give back; was assignee: crab); was doing_since: 2026-12-18T07:35; doing_with: atbme8
- 2026-12-25T22:56 todo/ready -> doing/active (take)
- 2026-12-25T23:16 doing/active -> done (done); was doing_since: 2026-12-25T22:56
