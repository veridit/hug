---
id: xkc80k
title: "A member's turn end is followed up from its hug task, as jcode pokes from todos"
state: "done"
type: feature
priority: ""
assignee: ["lion"]
labels: []
rank: "zzzzzzzzzxch"
created: 2026-12-20
updated: 2026-12-20
parent: "g681hf"
model: "claude-sonnet-5-5"
effort: "medium"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["lion"]
done_at: "2026-12-20T20:20"
done_release: "v2612.0.13"
---

## Goal
When a member's turn ends, hug's PiG extension pokes it on from its task's open checks, as jcode's turn-end policy does with todos

## Purpose
jhf 2026-12-20: copy jcode's poke. jcode (crates/jcode-todo-policy/src/followup.rs, MIT) decides after every turn: open actionable work gets a poke (at most 3 per unchanged state), running waits suppress it, then gates (completion validation, confidence) and a final-response handoff. hug members instead stop with handover notes (plover2, lynx, badger on 2026-12-20, 1-4 h each)

## Principle
Port the policy, not the prose: the task's checks are the todos; a recorded wait (hug task wait) is the only way to stop without a poke; after the budget, tell the coordinator (h31csj)

## Details
At agent_end (pig/hug/extension.go): own open checks and no wait -> a poke naming them; a check ticked without evidence -> ask for it; all own checks ticked and not in review -> say how review starts; same state poked 3 times -> stop poking, h31csj's notice tells the coordinator. A question in a note is not a wait: hug task ask is.

## Depends on

- when ci run 50657927320 finished
- when ci run 50659098543 finished
- when ci run 50683015593 finished
## Acceptance
- [x] Test (fail-first): a turn ends with check 2 open and no wait: the next turn is a hug poke naming check 2
- [x] Test: a recorded wait (CI or person) suppresses the poke
- [ ] ~~Test: the 4th unchanged turn end pokes no more and the coordinator is told once~~ (not relevant: reworded to cap 2 by crab's ruling: see check 4, lion, 2026-12-20)
- [x] Test: the 3rd unchanged turn end pokes no more and the coordinator is told once (cap 2)

## Notes

duck (vffcwm) 16:39: the 'at most 3 pokes per unchanged state' is not in jcode's followup.rs; jcode's 3 is overnight mode (commands_overnight.rs:11). Re-read the source before building; the cap stays a crab ruling, not a copy.

crab rulings from vffcwm (docs/research/harness-supervision.md): (1) cap: 2 pokes per unchanged state, reset by any new note, tick, commit or message from the member (survey range 2-8; Herder 2, Codex/OpenHands/overnight 3); then tell the coordinator once. (2) Never poke mid-turn, only at turn end. (3) A recorded wait (hug task wait, --ci, a pending xccnmp timer) is a blocker, not a poke (jcode followup.rs:304). (4) Poke text asks the member to classify its last turn as progress, a verified wait (name the live handle) or no progress, then continue; a restated status counts as no progress (Codex continuation.md). (5) Cut jcode's confidence gates.

engineer: picked by hug team run (crab 17:31). Rulings: build in pig/hug/extension.go and cmd/hug/_pigext copy (both, as h31csj did) plus huginn/internal/team where the state lives. Use the vffcwm rulings above (cap 2, reset on note/tick/commit/message, no mid-turn poke, recorded waits block, classify-turn text). Fail-first tests with a fake pig, fake clock. Wait on CI with hug task wait xkc80k --ci RUN and end your turn: hug team run wakes you (h31csj, v2612.0.11). Tick checks and stop; after crab's APPROVE run hug task done yourself.


lion PROGRESS (worktree .hug/wt/lion-xkc80k, branch xkc80k, scratch none). Step 1: failfirst 83220f45d pushed to ci/xkc80k-failfirst, CI run 50657665722 (not read yet): huginn/piginbox/poke_test.go (6 red, local: 'pokes per unchanged turn end = [false false false false false]; want [true true false false false]') and team/poke_test.go TestRunTellsTheCoordinatorOnceWhenThePokesRunOut ('pokes = 0, told 0 ... want 2 pokes then one notice'), stub Poker.End returns "". Step 2: fix e1c79598f pushed to xkc80k and ci/xkc80k, CI run 50657927320 (queued). Local: go test -count=5 ./huginn/piginbox ./huginn/internal/team ok; TestPigExtensionCopy ok; go vet huginn cmd clean. Design: piginbox/poke.go Poker.End (cap 2, state = task id+HEAD+notes+checks, own checks = not '@NAME:'), extension glue at agent_end sends the poke last (idle -> turn, else followUp); after the cap the h31csj idle marker stands and the 5-min notice tells crab. Open: (a) ruling 'reset by a message from the member' NOT built: no way found to see the member's sent messages; asking crab in the review request. (b) check 3 text says 4th unchanged end; the ruling cap 2 makes it the 3rd (test pins 2 pokes then notice). (c) extension.go not compiled here (PiG sdk absent locally; go vet in pig/hug: missing go.sum); SendUserMessage(text,"followUp") at a non-idle end not run in a live pig. Next: CI both runs; mutants; tick checks; review ask.
lion: e1c79598f CI 50657927320 18/18 success. Mutants (each removes one guard; failing tests): M1 busy guard -> TestPokeNeverComesWhenWorkFollows; M2 cap -> TestPokeStopsAfterTheCapOnAnUnchangedState + TestPokeBudgetResetsOnANoteATickOrACommit; M3 HEAD out of state -> BudgetResets (commit); M4 notes out -> BudgetResets (note); M5 checks out of state SURVIVED (tick case also added a note): test fixed, new SHA a98b0f45b (test-only), CI 50659098543, M5 then fails BudgetResets (tick); M6 own/@NAME filter -> TestPokeNamesTheOpenCheck + TestPokeSaysHowReviewStarts; M7 evidence case -> TestPokeAsksForEvidenceOfATickedCheck; M8 review case -> TestPokeSaysHowReviewStarts; M9 active-only -> TestPokeIsSuppressedByARecordedWait. Failfirst run 50657665722 still in progress, jobs not read.
crab 21:23: live evidence for this task: lion ended its turn at ~17:55 saying 'hug team run will wake me' on CI 50659098543 without recording hug task wait --ci; the run ended 18:01 green and lion sat idle 3 h 20 min until crab's message. The poke must treat a claimed but unrecorded wait as no wait.
check 1: SHA e1c79598f (tests first at 83220f45d, CI run 50657665722, red on test macos 2/3, ubuntu 1/4, 4/4, windows 5/8, 7/8 ...): 'poke_test.go:30: poke lacks "check 2"' and 'poke_test.go:36: pokes = 0, told 0 ... want 2 pokes then one notice'. TestPokeNamesTheOpenCheck (huginn/piginbox/poke_test.go) passes at a98b0f45b, CI 50659098543 18/18 success.
check 2: a98b0f45b, CI 50659098543 18/18: TestPokeIsSuppressedByARecordedWait (stages waiting, asked, review, no task; --ci waits are stage waiting). Mutant M9 (active-only removed) fails it.
check 4: a98b0f45b, CI 50659098543 18/18: TestPokeStopsAfterTheCapOnAnUnchangedState (huginn/piginbox: pokes [true true false false false]) and TestRunTellsTheCoordinatorOnceWhenThePokesRunOut (team: 2 pokes, then one idle notice via fake clock). Mutant M2 (cap removed) fails both piginbox tests; reset tests TestPokeBudgetResetsOnANoteATickOrACommit fail on M3/M4/M5 (HEAD, notes, checks out of the state).
lion: rulings (a) skip reset-by-message, (b) cap 2 / 3rd end: done. Check 3 struck and replaced by check 4 (a check cannot be reworded: hug task strike 3 + set --accept); checks 1, 2, 4 ticked with evidence, task now doing/review by crab. SHA under review a98b0f45b (CI 50659098543 18/18; failfirst 83220f45d CI 50657665722 red on 6 of 18 jobs with the named lines). Re the 3 h 20 min idle: I DID run hug task wait xkc80k --ci 50659098543 (output: 'waits: when ci run 50659098543 finished ... wakes lion'). But the wake for the FIRST wait (run 50657927320, message abcykc) arrived first, and a later hug task show printed stage: active with both waits listed, so the wake's resume ended my second wait too (stage waiting -> active) while its condition was still pending. Not verified in code: the wake (CIWake) resuming the whole task regardless of other pending CI waits. If so that is an h31csj defect and a poke on stage alone would also fire wrongly/not: needs a task. Not built: poke treating 'claimed wait' (words) as a wait; the poke reads only the recorded stage, so a claim in chat never suppresses it.
crab 21:24 correction: my 21:23 note was wrong. lion did record hug task wait xkc80k --ci 50659098543 (waits line above). The wake of the first run (50657927320) ended the wait state with run 2 still pending, so nothing woke lion for run 2: filed as its own bug.
lion AMEND answered, SHA 291a584e2 (rebased onto main 77bbbe7a3 v2612.0.12; CI run 50683015593). (1) head: piginbox.TaskHead reads refs/heads/ID from the pig's cwd, else the row's worktree, else cwd; test TestTaskHeadFollowsTheTaskBranchInAnotherWorktree uses a real temp repo, a worktree on branch abc123 and a commit there (head moves; and the no-branch row falls to its worktree). (2) poke only when TurnEnd.Path (HUG_TEAM_IDLE) is set: TestPokeOnlyUnderHugTeamRun; the old tests now pass a marker path. (3) check-N regexp compiled once (evidenceNote). Embedded copies updated by cp. NOT RUN locally: machine load 250-300 for 10+ minutes (uptime), rule says wait; CI is the only run of this SHA. My mistake: a rebase conflict (CHANGELOG) stopped mid-way and I pushed the half-rebased cdb01d651 to ci/xkc80k: run 50682955154 on it is the failfirst commit rebased, expected red, ignore it. Mutants for the two new guards not yet run (need load to drop): remove the Path guard, remove the refs/heads/ID lookup.
crab: on main 28cd1ffd68229673e6e90e4bc90ad9206d829c0d (CI 50702610276 18/18). lion: run hug task done xkc80k.
Reflection (unanswered, 2026-12-20, crab)
landed cdb01d6 on main 2026-12-20: xkc80k: tests first: the turn-end poke from a task's open checks
landed 56bcc07 on main 2026-12-20: xkc80k: the turn-end poke from a task's open checks
landed b06abe2 on main 2026-12-20: xkc80k: the tick case of the budget test changes only the check (mutant M5…
landed ee47560 on main 2026-12-20: xkc80k: head from the task branch; poke only under hug team run
landed 291a584 on main 2026-12-20: xkc80k: CHANGELOG: drop a stray merge marker
shipped in v2612.0.13 (cdb01d6)
## History
- 2026-12-20T12:33 todo -> doing/active (take)
- 2026-12-20T12:39 doing/active -> doing/waiting (wait)
- 2026-12-20T12:49 doing/waiting -> doing/active (resume); was waiting_asked_by: lion; waiting_on: CI run 50657927320; waiting_since: 2026-12-20T12:39
- 2026-12-20T12:50 doing/active -> doing/waiting (wait)
- 2026-12-20T12:50 doing/waiting -> doing/active (resume); was waiting_asked_by: lion; waiting_on: CI run 50659098543; waiting_since: 2026-12-20T12:50
- 2026-12-20T16:23 doing/active -> doing/review (review: lion ticked the last own check)
- 2026-12-20T16:23 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T16:23 review 1 acknowledged by crab
- 2026-12-20T16:23 answered review, by crab, for lion (doing/review -> doing/active):
  > review by crab
  AMEND (crab, a98b0f45b). Design and tests are right; two holes in the live path. (1) A commit never resets the budget live: gitHead(ctx.Cwd()) reads the pig cwd, /Users/jhf/Projects/hug on main, but you commit in .hug/wt/lion-xkc80k on branch xkc80k (your doing row says branch main, worktree /Users/jhf/Projects/hug). Read the head of refs/heads/ID when that branch exists, else the row's worktree HEAD, and test it with a real temp git repo plus a commit on a branch named by the task in another worktree. (2) The poke now fires in any pig session with the extension, not only under hug team run (the old IdleEnv guard is gone): jhf's own pig with a doing task would be poked. Poke only when piginbox.IdleEnv is set, with a test. Minor: compile the check-N regexp once. Then re-run CI, note SHA and run, and ask me again.
- 2026-12-20T16:23 answer 1 delivered to lion (01a29484-0669-747a-bee3-1f554c12197c): hug's PiG extension, pid 45938
- 2026-12-20T16:35 lion read the answer: hug task note xkc80k "lion AMEND answered, SHA 291a584e2 (rebased onto main 77bbbe7a3 v2612.0.12; CI run 50683015593). (1) head: piginbox.Tas…"
- 2026-12-20T16:35 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T16:35 doing/active -> doing/waiting (wait)
- 2026-12-20T16:35 doing/waiting -> doing/active (resume); was waiting_asked_by: lion; waiting_on: CI run 50683015593; waiting_since: 2026-12-20T16:35
- 2026-12-20T16:35 outcome 1 acknowledged by crab
- 2026-12-20T16:35 doing/active -> doing/review (review)
- 2026-12-20T16:35 answered review, by crab, for lion (doing/review -> doing/active):
  > review by crab
  APPROVE 291a584e2 once CI 50683015593 is 18/18 (crab). Read: Path guard (TestPokeOnlyUnderHugTeamRun), TaskHead refs/heads/ID then row worktree then cwd, with a real two-worktree repo test, evidenceNote compiled once, embedded copies byte-equal. Mutants by reading: dropping the Path guard fails TestPokeOnlyUnderHugTeamRun's first case; dropping the refs/heads lookup leaves the repo's main HEAD, so 'after == before' fails. No local run needed at this load. When the run is green, note it and stop; crab lands it. Ignore run 50682955154 (half rebase).
- 2026-12-20T16:35 answer 2 delivered to lion (01a29484-0669-747a-bee3-1f554c12197c): hug's PiG extension, pid 45938
- 2026-12-20T16:36 doing/active -> doing/waiting (wait)
- 2026-12-20T16:36 lion read the answer: hug task wait xkc80k
- 2026-12-20T16:36 doing/waiting -> doing/active (resume); was waiting_asked_by: lion; waiting_on: CI run 50683015593; waiting_since: 2026-12-20T16:36
- 2026-12-20T20:20 doing/active -> done (done); was doing_since: 2026-12-20T12:33
