---
id: 33yvtg
title: "Finished work without a review marker is poked to a review"
state: "doing"
type: feature
priority: ""
assignee: ["panda"]
labels: ["team","plan"]
rank: "00000000000b"
created: 2026-12-25
updated: 2026-12-25
parent: "g681hf"
budget: "8.00"
doing_since: "2026-12-25T13:47"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda"]
---

## Goal
When the last piece of a task is done, hug asks for a review, unless the task clearly shows that one was made of this work.

## Purpose
Jørgen 2026-12-25 16:22Z: 'And certianly some poke's should be about code review or review in general - after the last piece of the task is done, unless there is a clear marker in the task review was done.'

## Principle
The marker is a fact on the task, read without a model: who reviewed, which commit, the verdict. The one who did the work cannot set it for their own work. A poke names the task, the commit and the next command. Reuse the review and answer commands; no second kind of review.

## Details
Exists: ticking the last own check moves a member's task to review by the coordinator (5yh7hr, autoreview.go), and an answer APPROVE SHA is the marker. Gaps: the coordinator's own tasks never enter review; a board without a coordinator has no reviewer; done does not ask for a marker; a commit made after the approval is not covered by it. Counted read-only 2026-12-25, tasks closed in December with no sign of a review in their text: hug 30 of 217 (23 of them with commits on main), Seid 25 of 203; a generous count, since any answered question counted as a sign. Proposal: (1) marker = the newest APPROVE, by another name than the assignee, naming a commit that contains the task's last code commit; for work without code, an answer by another name after the last tick. (2) Trigger: the last own check is ticked, or done is run, and the marker is missing or older than the work. (3) To whom: the coordinator; for the coordinator's own work another live member, else a fresh session that sees the goal, the checks and the diff, not the author's reasoning. (4) done by the owner of the board counts as the review. (5) What the reviewer is asked: is each check really met, what was passed over, are there sibling cases (d4tcja), is anything waived (8vw5fy).

## Depends on

## Acceptance
- [ ] A design note settles what the marker is, who reviews the coordinator's own work, and whether done refuses or only pokes; approved by the board's owner
- [ ] Test: last check ticked with no marker, one poke to the reviewer with task, commit and command; with a marker covering the last commit, none
- [ ] Test: a commit after the approval makes the marker too old, and the poke says so; the author's own approval does not count
- [ ] Live: a coordinator's own finished task got a review by another session through the poke

## Notes

Jørgen 2026-12-25 16:23Z: 'And possibly some strucured way of recording that it happened? And the review must probably not use the same context.' Then: 'And should probably be driven by the agent or foreman, but poked by hug.'
DESIGN from that (crab, draft; replaces points 1 to 4 of the details where they differ):
(1) RECORD. Today a review is free text in History that hug parses (APPROVE or AMEND, a SHA); reviewer's session, model and context are not in it. New: one line per review in a Reviews section, written by hug from the review and answer commands: number, reviewer, model, session, commit reviewed, verdict (approve or amend), number of findings, time, context (separate or same). hug fills in session, model and context; nobody types them. Append only, so two clones merge. Old APPROVE lines keep counting.
(2) SEPARATE CONTEXT. A review counts only when the reviewing session is neither a session that worked on the task nor a fork of one. The same agent name in a fresh session counts, the same session under another name does not. A same-context review is recorded as 'same' and does not satisfy the marker. A person's own review always counts. Session unknown: recorded as unknown, does not count, with a fix line.
(3) WHO DRIVES. hug never starts a reviewer and makes no model call. It pokes the holder when the last own check is ticked and no counting review covers the last commit; where the board has a coordinator, the coordinator. That one starts or asks a reviewer. The poke names the task, the commit and the command that prints the review packet: goal, checks, diff, evidence, without the author's reasoning.
(4) ONLY A POKE. done is not refused. A task closed without a counting review shows 'not reviewed' on its page and in hug task ls, so it can be counted.
(5) Limits as in 8vw5fy: at most 3 pokes, silent while the task waits on something, then the coordinator.

review of f94c8f585 by sheep: AMEND, 2 findings (read: git show f94c8f585, movecheck_test.go, movecheck_fuzz_test.go, shellQuote at cli/backlogcheck.go:372, the 7 golden files, tui/detail.go:2225). 1. TestTheMoveCheckFixLineIsShellSafe (cli/movecheck_test.go:84-90) no longer proves safety: it asserts the line contains shellQuote(text), the code's own function, so a broken shellQuote (say returning its input, or dropping the ReplaceAll of ') passes with the test green while the line is expanded by the shell. It proved before that $HOME and the backtick sit inside single quotes. Fix: keep a literal expectation per OS (non-windows: "'$HOME `x`'", windows: the double-quoted form) or test shellQuote itself in a table with ' $ backtick " inputs; the neighbouring tests that use shellQuote(... as expected value, if any, share it (git grep found only this one in cli tests). 2. The fuzz test lost HUG_FUZZ_SEEDS: the 5000-seed local run its comment promised is gone, fixed 250. Not wrong, but the 'run more, once, locally' check that found rare merge bugs now needs an edit; no other user of fuzzSeeds exists (git grep). Looked at and fine: the 7 golden files change only the ACCEPTANCE hint line to end with ' · m moves', matching tui/detail.go:2225 and focus_test.go:299; the strconv removal leaves imports consistent (it compiled on main). Cannot pass while the code is wrong: goldens (they are exact), fuzz (same 250 seeds). Commit trailer is 'Model: claude-opus-5-6' without the /effort part; the gate said the form is id/effort (checked in AGENTS.md of hug, not tested on that commit).

review of 59d40170b by sheep: AMEND, 1 finding (read: git show 59d40170b; grep of w.clock in huginn/internal/msg; wake.go RunWakes lines 380-392; goroutine users in msg tests). The mutex (fixture_test.go world.clockMu) guards only the Now closure. Other code writes or reads w.clock with no lock: fixture_test.go:136-141 (a session's creation), wake_test.go:33 pastDue, and the plain readers agents_guard_test.go:189, az7zxy_test.go:49/80, sent_test.go:121, resolve_more_test.go:110/246. Today they are test-goroutine only, and the goroutine users I found (agents_guard_test.go:224 WaitGroup, agynextturn_test.go:104, je6dqa_test.go:161, agents_test.go:414) are in other tests; if one of those calls Now() through an Env while the test goroutine calls pastDue or reads w.clock, -race reports it and the mutex does not help. Fix: one accessor on world (w.at() and w.advance(d)) taking clockMu, used by all of those; or a comment that only Now may be called from other goroutines. It does not weaken any assertion (no test text changed), cannot make a test pass wrongly, and I found no wake test that asserts on the exact value of successive Now() (so concurrent ordering does not change a result). Not run: I did not run the msg package with -race.


handover: panda, context full (stopping per the 100k rule), nothing built, no worktree yet. ORDER (crab x7zyt6): at most $8, two reviews. STEP A: (1) review record + (2) separate context + marker function 'a counting review covers the task's last commit'; STEP B: (3) poke, (4) 'not reviewed' on the task page and in ls, (5) limits (3 pokes, silent while waiting, then the coordinator). BEFORE CODE write in this task's notes: the exact line format of a review record; where hug gets session, model and context for jcode, pig, Claude Code and a person; how a fork is recognised; what is 'unknown'. Rules: hug makes no model call; no person's name in any text; old APPROVE lines keep counting; done is not refused; a Task struct change needs a SchemaVersion bump and whole cache and board tests; t.Parallel first in every new cli test (guard TestEveryTestIsParallelOrUsesASeam); no full pretest, whole touched packages plus ./internal/.... Known case to fit into step A if a few lines: the coordinator cannot approve a PARKED (waiting) task today (crab hit it 3 times): a review of a parked task must be possible without resuming it. WHAT I LEARNED (verified): the design is in this task's notes (DESIGN from that, points 1-5). Existing pieces: huginn/internal/task/answer.go (answer routes by stage: review uses review_by; line 234 'review by'), autoreview.go (ticking the last own check moves the task to doing/review with review_by = coordinator), moves.go:546 sets review_by/review_since (stamp() is LOCAL time, read with task.ParseStamp), cli/reviewwait.go (ResendReviews), cli/waitson.go (WaitsOn: reviews by a name, written by me in 3cxk52). The agent identity: cli.App.envName/whoTakes (cli.go ~430-510): --as, HUG_USER, else JCODE_SESSION_ID via harnessName; budget.go:108 'a session hug verifies as an agent' (find that verification: grep agentName and the agent flag in cli.go) is the place to start for 'session'; huginn/internal/msg has live session lookup for jcode, Antigravity and PiG (liveOf in msg/dupname.go, LiveSessionsOf(name, dir) I added), piginbox.RunOf for a pig run, team.Live files for hug team members; a pig fork is made by hug team (pig --fork SESSION, team.go forkArgs): its parent session is in the base record (team.Base.Session) so 'fork of a working session' can be read from the pig session log's parent field (check piginbox / piglog for it). Spend by session is in piglog (a.spends(s)). NEXT STEPS: (1) read the above, (2) write the format and sources note, (3) tests red first, (4) step A to review, (5) step B. Worktree: make one from origin/main: git worktree add -b 33yvtg ../panda-33yvtg origin/main in .hug/wt/panda-8vw5fy (any of my worktrees).
## History
- 2026-12-25T13:47 todo -> doing/active (take)
