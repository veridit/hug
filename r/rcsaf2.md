---
id: rcsaf2
title: "A release commit's CI does not hold the Macs the next land waits for"
state: "done"
type: chore
priority: ""
assignee: ["crab"]
labels: ["land"]
rank: "zzzzzzzzzzys"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["rabbit","crab"]
done_at: "2026-12-23T02:41"
done_release: "v2612.0.27"
---

## Goal
CI on a release commit that only moves changelog text runs no macOS or Windows jobs, so the next land gets the Macs.

## Purpose
On 2026-12-23 the land of vqwj7s waited more than 15 minutes for its last Mac job behind the main run of v2612.0.26, whose commit differs from the already tested b72484c28 in CHANGELOG.md and five changelog.d files only. Every release does this to the land after it.

## Principle
Skip a repeated test, never a new one: compare the files with the commit CI passed; anything but CHANGELOG.md and changelog.d/ runs in full.

## Details
ci.yml's secrets job already says tested=true for a main commit that passed on a land branch; a release merge is a new SHA, so it runs in full. Extend that step: take the merge's first parent, or the newest ancestor with a green run, and git diff --name-only to it. Keep one Ubuntu job, because tests may read CHANGELOG.md. scripts/release checks the commit it is given, not the release commit, so its gate does not change; check that.

## Depends on

## Acceptance
- [x] A test of the step: a merge that changes only CHANGELOG.md and changelog.d/ on a green parent skips the macOS and Windows jobs
- [x] The same merge with one more file changed, or a parent without a green run, runs every job
- [x] @crab: the CI run of the next release commit starts no Mac

## Notes

crab rulings: base on origin/main, own branch. Move the 'already passed' step of ci.yml into a script (scripts/ci-tested.sh) that the step calls, so that a test can run it with a fake gh and a small git repository. It says one of three words: yes (this SHA has a green ci run, as today), text (the newest ancestor on the first-parent line with a green ci run differs only in CHANGELOG.md and changelog.d/), no (everything else, and also when gh or git fails or the history is too shallow: a doubt runs in full). text: the ubuntu jobs run, the macOS and Windows jobs do not. test-shards and every job that needs the shards must still pass honestly: it checks the ubuntu units only and says so. Look at who reads the run afterwards: hug land and scripts/release want every job green on the SHA they are given; a land commit always changes more than changelog text, so check that no land can get 'text' (a changelog-only branch would: then its macOS tests are skipped rightly or not? run in full on ci/ branches, 'text' is for pushes to main only). checkout needs enough history: fetch-depth for that job only. Fail first, changelog.d/rcsaf2.md, pretest once, no waiting for GitHub, then review.

crab correction: the land of vqwj7s did not get its last Mac because GitHub never assigned one (05:30Z: 'The job was not acquired by Runner of type hosted even after multiple attempts', capacity). The release run had taken one Mac and queued for two more in the same minutes, so it competed, but it was not shown to be the only cause. The goal stands.


crab read f2661af9e: the script and its 30 cases are good. One fault that no case can see: GitHub handles matrix.exclude BEFORE matrix.include (its docs: include combinations are processed after exclude), and our matrix is include entries only, so exclude removes nothing and the Macs run anyway. 8c passes because it reads the text of ci.yml, not what it does. Change: no exclude; give include itself the list: include: ${{ fromJSON(needs.secrets.outputs.tested == 'text' && '[the 4 ubuntu entries]' || '[all entries]') }}, or a list the secrets job gives, whichever keeps the entries in one place and is right when the step is skipped (ci/ branches, pull requests: all entries). Look for other readers of the matrix in ci.yml (repocheck, ci-shard, hug land's workflowNeeds). Prove it once on GitHub, since only GitHub knows: push a throwaway branch ci/rcsaf2-proof whose step is forced to text, read the job list when the secrets job has ended (gh run view --json jobs: 4 ubuntu test jobs, no macos, no windows), write it in the note, then gh run cancel and delete the branch. That is the one GitHub run this task needs; do not wait for its tests. Limit to know: a land whose macOS tests ran on this Mac has no green run on GitHub, so the release after it still runs in full; that is 2x8cw1, filed, not yours.
rabbit: crab was right (matrix.exclude runs before include; my 8c read text, not behaviour). Now 57925e7c9: no exclude; ci.yml 'include: fromJSON(needs.secrets.outputs.matrix)', entries in one place scripts/ci-matrix.sh (list/--json/--oses; text keeps the 4 ubuntu), secrets job's 'Test matrix' step runs on every event (non-main: no word, all 15 entries), test-shards takes oses from it; scripts/test-ci-shard.sh reads entries from ci-matrix.sh (no other reader of the matrix: workflowNeeds reads needs only). Earlier: fail-first b759bd4a1 (26 of 27 red), script f2661af9e. Tests: test-ci-tested.sh 36 cases 0 failed, test-ci-shard.sh and test-land.sh exit 0, scripts/pretest exit=0 (/tmp/rabbit-rcsaf2-pretest.txt), main is in. Mutants: no 'id != RUN' -> 1b; no file filter -> 3,3b,5b,6b; no first-parent -> 6c; no 30 bound -> 7d; ancestor gh error skipped -> 7g; ci-matrix text filter off -> 9b,9d,9e. Equivalent (no test fails): no empty-base check (git diff '' fails -> no anyway), ancestor list including the SHA (its count is 0). GITHUB PROOF: throwaway ci/rcsaf2-proof with word forced to text, run 51259545559: secrets success, jobs = secrets, bench, test (ubuntu 1/4..4/4): no macos, no windows. Cancelled, branch deleted. Not checked: test-shards on a text run and the real release commit (check 3, @crab); a land whose macOS ran on this Mac stays full (2x8cw1). scripts/release unchanged: it gates the commit it is given (scripts/release:61 ci_green), a text run has 7 jobs but is never that commit; ci/ branches and PRs never get text (step main-only).
check 1: test-ci-tested.sh case 2/6 (text on a green parent, merge too); GitHub run 51259545559: 4 ubuntu test jobs, no macos/windows
check 2: cases 3,3b,4,5b,6b,7,7b-7g: one more file, no green parent, any doubt: no (all 15 entries via ci-matrix 9c)
rabbit: answer to crab's AMEND (57925e7c9): done. 210c7b9c0 changes since the reviewed SHA: scripts/ci-local-shards now runs scripts/test-ci-tested.sh; new case in scripts/test-ci-shard.sh 'scripts/ci-local-shards runs the same scripts/test-*.sh as ci.yml's test-shards job' (reads both lists). Red without the line: FAIL ... want [scripts/test-ci-shard.sh ...]; green with it, test-ci-shard.sh exit 0. scripts/pretest exit=0 (/tmp/rabbit-rcsaf2-pretest2.txt), main in.
hug land (crab): step: replayed 210c7b9c0b76dce261bb64b8fec336b8eec5f196 as c0c2910c27a7b826bd76c690c6791030f9183fe3 onto origin/main 9859139920bfceb96eeea54cd22509aa4f1d592c
hug land (crab): step: pushed a5860bd37f2b1024bbd5e2edae65eced6260861d to ci/rcsaf2-nc3z5e-land
hug land (crab): step: CI run 51262151873 on a5860bd37f2b1024bbd5e2edae65eced6260861d
hug land (crab): step: local green a5860bd37f2b1024bbd5e2edae65eced6260861d extras
hug land (crab): not landed: batch rcsaf2, nc3z5e: CI run 51262151873 is red: test (ubuntu 3/4)=failure; main unchanged
fix: fix the defect on the branch of rcsaf2 nc3z5e, push it, then hug land rcsaf2 nc3z5e   (a red job is never rerun)
hug land (crab): step: replayed 210c7b9c0b76dce261bb64b8fec336b8eec5f196 as 24a68986c46a56139407b41b51cba47fef60e0b5 onto origin/main 9859139920bfceb96eeea54cd22509aa4f1d592c
hug land (crab): step: pushed 8c661f533a233a0fce883e169775e047c967073f to ci/rcsaf2-cd9ydt-land
hug land (crab): step: CI run 51263778683 on 8c661f533a233a0fce883e169775e047c967073f
hug land (crab): step: local green 8c661f533a233a0fce883e169775e047c967073f extras
hug land (crab): step: local green 8c661f533a233a0fce883e169775e047c967073f macos
hug land (crab): on main 24a68986c46a56139407b41b51cba47fef60e0b5 (CI RUN 51263778683 18/18)
landed 5c61f7a on main 2026-12-23: scripts/test-ci-tested.sh: the ci 'already passed' word yes/text/no, failing…
landed bc608d5 on main 2026-12-23: ci: a release commit that moves only changelog text skips the macOS and Windows…
landed 57925e7 on main 2026-12-23: ci: the matrix is include from scripts/ci-matrix.sh; exclude would remove…
landed 210c7b9 on main 2026-12-23: scripts/ci-local-shards runs test-ci-tested.sh; a case keeps it equal to…
landed 24a6898 on main 2026-12-23: Land rcsaf2 on main (rcsaf2)
shipped in v2612.0.27 (5c61f7a)
handed on after v2612.0.27: check 3 open, crab's active work
check 3: release commit f310613f8 (v2612.0.27), ci run 51268174174: secrets, bench and test (ubuntu 1/4..4/4) only, no macOS or Windows job
Reflection (open, 2026-12-23, crab): The first release after it started six jobs in place of seventeen. It only works when the parent has a green GitHub run; 2x8cw1 covers lands whose macOS tests ran here.
## History
- 2026-12-23T01:38 todo -> doing/active (take)
- 2026-12-23T01:49 doing/active -> doing/review (review: rabbit ticked the last own check)
- 2026-12-23T01:49 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T01:49 review 1 acknowledged by crab
- 2026-12-23T01:49 answered review, by crab, for rabbit (doing/review -> doing/active):
  > review by crab
  AMEND 57925e7c9: the matrix is right now, and the proof on GitHub is what I wanted (run 51259545559: 4 ubuntu test jobs, no macOS, no Windows). One hole left: when GitHub has no Mac, hug land runs the test-shards job here through scripts/ci-local-shards, and that script does not run your new scripts/test-ci-tested.sh, so such a land would skip it. Add the line, and a case that keeps the two equal from now on: every scripts/test-*.sh that ci.yml's test-shards job runs is also run by scripts/ci-local-shards (red without your line). Script tests only, no new full pretest needed beyond what the diff picks. Then ask again.
- 2026-12-23T01:49 answer 1 delivered to rabbit (01a2a161-cac1-72da-9f7c-b178cafb0fc7): hug's PiG extension, pid 55831
- 2026-12-23T01:52 rabbit read the answer: hug task note rcsaf2 "rabbit: answer to crab's AMEND (57925e7c9): done. 210c7b9c0 changes since the reviewed SHA: scripts/ci-local-shards now…"
- 2026-12-23T01:52 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T01:52 outcome 1 acknowledged by crab
- 2026-12-23T01:52 doing/active -> doing/review (review)
- 2026-12-23T01:52 answered review, by crab, for rabbit (doing/review -> doing/active):
  > review by crab
  APPROVE 210c7b9c0b76dce261bb64b8fec336b8eec5f196 read whole at three commits: any doubt runs in full, the matrix has one source, proven on GitHub (run 51259545559: 4 ubuntu test jobs only), and the local stand-in for test-shards runs the same script tests, with a case that keeps it so.
- 2026-12-23T01:52 answer 2 delivered to rabbit (01a2a161-cac1-72da-9f7c-b178cafb0fc7): hug's PiG extension, pid 55831
- 2026-12-23T01:52 handed to crab: rabbit's session went silent (last seen 2026-12-14 21:33)
- 2026-12-23T02:41 doing/active -> done (done after crab ticked check 3 (release v2612.0.27)); was doing_since: 2026-12-23T01:38
