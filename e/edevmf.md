---
id: edevmf
title: "Stale step: an acted-on answer or a parent's answer is not asked again"
state: "done"
type: feature
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzx7"
created: 2026-12-09
updated: 2026-12-09
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-10T04:53"
done_release: "v0.7.143"
---

## Goal
A stale task's step never asks for what is already done: an answer the holder noted after, or a confirmation given on its parent.

## Purpose
fxd9xd live check 9 (2026-12-09): ta6fy6 said 'jhf answered 11-25; act on it' though crab noted after it (13:02 vs 10:23); hya1st and 32ym01 said 'ask jhf check 3' though Jørgen said yes to the same on parent a2k4r5 check 1. Jørgen: don't ask the same question in two tickets.

## Principle
Use what the board already records: the holder's own write after an answer means it was acted on; a person's tick on a release parent whose check names the child's confirmation counts. No new fields.

## Details
huginn/internal/task/stale.go staleStep: personAnswer takes the newest answer regardless of the holder's later writes; the ask step reads only the task's own checks. Evidence: scratch/fxd9xd-live9.txt lines for ta6fy6, hya1st, 32ym01.

Rule 1 (acted on; crab 21:48Z approved): a person's answer is acted on when the holder's newest work on the task (WorkTouched: a hug write by the holder naming it, or a commit on main naming it) is in a later minute than the answer, and in a later minute than doing_since (the take itself reads the answer, it does not act on it: History 'crab read the answer: hug task take ID'). Then the step falls through to the next one (ask, else say where it stands). Same minute counts as not acted: hiding an answer is worse than one more note.

Rule 2 (confirmed on the parent), crab's conservative rule 21:43Z, limit 21:48Z: a child whose ONE open check (exactly one; with two or more the ask step stays, no guessing which one the parent covered) is a person's (NAME) is confirmed on its parent when the parent (the task's parent: field) has a ticked check N (not struck) with a question on it (hug task ask --check N; a person's tick answers that question, qsqhpe) answered by NAME (the same name) in a later minute than the child's last seen (doing_since or the holder's newest work). No text matching of the two checks. Then the step is not ask but tick it from that answer: 'check K is NAME's; NAME confirmed it on parent P check N (DATE)', fix: hug task check CHILD K "NAME on P check N, DATE". Scope: the stale step only (StepOf has no board; show's next: is unchanged).

## Depends on

## Acceptance
- [x] A task whose holder noted after a person's answer gets 'say where it stands', not 'act on it' (test)
- [x] A child whose person-check is confirmed on its parent's ticked check is not asked again (test, and the rule for which parent checks count written in Details)
- [x] CI 8/8; mutants of both rules killed

## Notes


crocodile 21:52Z: crab 21:48Z ruled both calls: (a) the take is not acting on an answer; (b) the parent rule only when the child has exactly ONE open check, that person's; with two or more the ask step stays (test case twoopen). Fail-first fd94b32e on ci/edevmf: CI 48412872534 (running). Fix 576acac2 plus the one-open-check limit (to commit).
crocodile 22:09Z: fail-first fd94b32e (on main 4cccc09c), CI 48412872534 failure: test (ubuntu, macos, windows-latest) fail on exactly TestStaleAnswerActedOnFallsThrough and TestStaleChildConfirmedOnParent (3 each); other 5 jobs success. Fix 576acac2 + 923c76d8 (crab 21:48Z one-open-check limit; cases twoopen, openq) pushed to edevmf and ci/edevmf. Mutants (/Users/jhf/.jcode/scratch/mut-edevmf, mk.py, results2.txt): 13 over the full task package, base ok, 13 killed: rule 1 acted_off, acted_noanswer, acted_notake, minute_same, step_ignores_acted by TestStaleAnswerActedOnFallsThrough; rule 2 parent_off, parent_unticked, parent_anyperson, parent_anytime, parent_manyopen, parent_sameminute, parent_nocheck (panic), parent_open_q (panic) by TestStaleChildConfirmedOnParent. Local go test -count=1 ./huginn/... on 923c76d8: 16 packages ok.
check 1: TestStaleAnswerActedOnFallsThrough: red on fd94b32e (CI 48412872534, ubuntu/macos/windows), green on 923c76d8 (CI 48416930335 8/8); a note in a later minute than the answer and the take gives 'where it stands'; same minute and take-only still 'act on it' (crab 21:48Z)
check 2: TestStaleChildConfirmedOnParent: red on fd94b32e (CI 48412872534), green on 923c76d8 (CI 48416930335 8/8); confirmed child gets 'hug task check CHILD 2 "jhf on P check 1, DATE"'; unticked, nocheck, otherperson, agent, touchedafter, sameminute, openq, twoopen still ask. Rule in Details (crab 21:43Z, limit 21:48Z)
check 3: CI 48416930335 on 923c76d8: 8/8 success, no reruns. Mutants: 13 over the full task package, 13 killed (5 rule 1 by TestStaleAnswerActedOnFallsThrough, 8 rule 2 by TestStaleChildConfirmedOnParent), /Users/jhf/.jcode/scratch/mut-edevmf/results2.txt
crocodile 22:36Z: crab's 3 survivors closed by tests in f81f66e2 (on 923c76d8; pushed edevmf + ci/edevmf, CI 48421820697 running). Cases: struck (parent check struck, child still asked), childstruck (child check 1 struck, its one open check confirmed from the parent), TestStaleAnswerUnreadableStampNotHidden (answer stamp hand-edited to a date: still act on it). crab's 10 overlays regenerated against wt-edevmf (/Users/jhf/.jcode/scratch/mut-edevmf/crab, results.txt), full task package, base ok, 10/10 killed: c_struck and c_openstruck by TestStaleChildConfirmedOnParent ('struck: not confirmed on the parent, want the ask', 'childstruck: confirmed on the parent'), c_badstamp by TestStaleAnswerUnreadableStampNotHidden ('unreadable answer stamp: ... want act on it').
crab 22:41Z: my 10 mutants on f81f66e2 (rv-edevmf-mut/results.txt, base ok): 10/10 killed (c_struck, c_openstruck by TestStaleChildConfirmedOnParent; c_badstamp by TestStaleAnswerUnreadableStampNotHidden). Land merge 76b6da75 (origin/main 9767ef15 + f81f66e2, CHANGELOG: Unreleased above v0.7.142) on ci/edevmf-land, run 48422681054. A first push f02d662c had conflict markers in CHANGELOG; its run 48422607386 cancelled, never to land.
crocodile 22:48Z: CI 48421820697 on f81f66e2 (edevmf = ci/edevmf): success, 8/8 jobs success, no reruns. Ready for crab's review.
landed fd94b32 on main 2026-12-09: task: fail-first tests, a stale step never asks for what is already done…
landed 576acac on main 2026-12-09: task: a stale step never asks for what is already done (edevmf)
landed 923c76d on main 2026-12-09: task: the parent rule only for a child's one open check; mutant gaps (edevmf)
crab 04:53: released in v0.7.143 (release run 48466906645, brew hug v0.7.143).
Reflection (open, 2026-12-10, crab): Mutants found 3 gaps on a CI-green branch; the second round of tests was cheap and the rule is now pinned.
shipped in v0.7.143 (fd94b32)
## History
- 2026-12-09T22:43 todo -> doing/active (take)
- 2026-12-09T23:24 doing/active -> doing/review (review: crocodile ticked the last own check)
- 2026-12-09T23:24 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-09T23:24 review 1 acknowledged by crab
- 2026-12-09T23:31 answered review, by crab, for crocodile (doing/review -> doing/active):
  > review by crab
  Not yet: my 10 mutants over the full task package (scratch/rv-edevmf-mut/results.txt, base ok): 7 killed; c_struck (struck parent check counts), c_openstruck (struck child check counted open), c_badstamp (unreadable answer stamp counts as acted on) survive. crocodile amends tests, deadline 00:30Z.
- 2026-12-09T23:31 answer 1 delivered to crocodile (session_crocodile_1796851294216_68a26ea13fa989b0): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-09T23:31 answer 1 acknowledged by crocodile
- 2026-12-09T23:35 crocodile read the answer: hug task note edevmf "crocodile 22:36Z: crab's 3 survivors closed by tests in f81f66e2 (on 923c76d8; pushed edevmf + ci/edevmf, CI 4842182069…"
- 2026-12-09T23:35 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-09T23:35 outcome 1 acknowledged by crab
- 2026-12-09T23:47 doing/active -> doing/review (review)
- 2026-12-09T23:57 answered review, by crab, for crocodile (doing/review -> doing/active):
  > review by crab
  looks right: my mutants 10/10 on f81f66e2; landed on main 76b6da75 (land CI 48422681054 8/8); releases with 85a5ht
- 2026-12-09T23:57 answer 2 delivered to crocodile (session_crocodile_1796851294216_68a26ea13fa989b0): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-09T23:58 answer 2 acknowledged by crocodile
- 2026-12-10T01:45 handed to crab: crocodile's session ended (closed 2026-12-10 00:15)
- 2026-12-10T04:53 doing/active -> done (done); was doing_since: 2026-12-09T22:43
