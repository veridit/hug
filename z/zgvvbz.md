---
id: zgvvbz
title: "A task a person creates reaches the coordinator until it is triaged"
state: "done"
type: feature
priority: "high"
assignee: ["kraken"]
labels: ["team"]
rank: "000000008"
created: 2026-12-21
updated: 2026-12-21
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["kraken"]
done_at: "2026-12-24T18:15"
done_release: "v2612.0.21"
---

## Goal
A task a person creates is delivered to the board coordinator like a request, and stays pending until the coordinator acts on it.

## Purpose
jhf 2026-12-21 13:41 local: crab saw 5w34j6 only after jhf added a request to it; a new task sent the coordinator nothing.

## Principle
Reuse the request delivery and receipt (pending, delivered, acknowledged), no second mechanism. Only tasks made by a person, not by agents. Triaged = the coordinator edits, takes, drops, links or resolves it.

## Depends on

- s6cvz0
## Acceptance
- [x] Test: hug task new by HUG_USER=jhf delivers one message to the coordinator; an agent's hug task new does not
- [x] The new task shows a pending receipt until the coordinator acts on it, then acknowledged (test)
- [x] Jørgen makes a task and the coordinator reacts without a request after release

## Questions
- 2026-12-22T13:39 question 1 by crab to jhf (check 3, place 2026-12-22T20:47 hthb2n#1):
  Jørgen makes a task and the coordinator reacts without a request after release
  answered 2026-12-24T18:15 by jhf:
    answered by ticking check 3

## Notes

crab 14:34Z rulings: branch from origin/main. 'Made by a person': the creator is human: hug task new run by a HUG_USER the board knows as a person (hug.toml people, or --model human), or created in the TUI; never an agent with --model. Deliver it as a request of kind 'new task' through the existing Deliver/receipt path, to the board coordinator. Triaged = the coordinator's first write to it (edit, set, take, drop, dep, note, answer): that acknowledges the receipt. It also shows in the coordinator's hug task requests until triaged (s6cvz0, landing, builds reviews the same way: reuse its shape if on main when you start, else follow it). changelog.d/zgvvbz.md.


kraken: step 1 pushed: failfirst SHA e0636791008acb3454ae88b28cf72a3399c8177b on ci/zgvvbz-failfirst, run 51084178700 (queued). Locally red for the named reason: TestNewTaskByPersonReachesCoordinator 'newtaskdeliver_test.go:40: receipt <nil>, want delivered to crab'; TestNewTaskPendingUntilCoordinatorActs ':83: requests lacks the pending new task ...: no open requests or questions'. (The commit also allows --as and --model on hug task new: cli.go allowedFlags, needed so the agent/human halves reach their assertions.) Design I will build (item kind 'new task', N 1, History line 'new task 1 by NAME' written by Store.New when NewOptions.By is a person; Task.NewTask read in readReceipts; Deliver kind 'new task'; the coordinator's first write in Store.finish writes 'new task 1 acknowledged by crab'; hook ack does not acknowledge it; requests row + next for the coordinator; TUI n and capture deliver too; cache schema 43). Squid's s6cvz0 is not on main yet (also bumps schema to 43): I follow its Task.Review shape; schema number will conflict at merge. Load was 47-50 when I ran the one local test run.
kraken: step 2 pushed: fix SHA 8b1eab33650a9b53bec6d8962323053394054535 on zgvvbz and ci/zgvvbz, run 51087021182 (queued); failfirst run 51084178700 on e0636791 still queued (I pushed the fix before it went red: not waiting for it). Built: Task.NewTask (task/receipt.go, document.go), Store.New writes 'new task 1 by NAME' when NewOptions.By is a person and not the coordinator (store.go), Store.finish writes 'new task 1 acknowledged by crab' on the coordinator's first write (markTriaged), hook ack ignored for the kind, Deliver kind 'new task' (cli/deliver.go newTaskMessage), cli newTaskPerson (HUG_USER in hug.toml people, or --model human), requests row + coordinator's next (NewTaskFor), TUI N and capture deliver, cache schema 43 + fingerprint, changelog.d/zgvvbz.md. Local: go test -count=1 cli, task, tui, mcp, cache all ok (load 40+, one at a time); -count=5 of TestNewTask* in cli, task, tui ok. Tests: cli/newtaskdeliver_test.go (3), task/newtask_test.go, tui/newtaskdeliver_test.go. Mutants (each reverted, tree clean): person guard removed -> TestNewTaskByPersonReachesCoordinator 'a person's new task sent 2 messages, want 1'; coordinator-self guard removed -> TestNewTaskItemAndTriage 'an agent's or the coordinator's task is an item'; hook-ack skip removed -> same test 'a hook ack or otter's note triaged it'; NewTaskFor coordinator check removed -> 'otter, not the coordinator, is told of it'; markTriaged SameName removed -> same test fails earlier ('a person's task ... want pending': New's own finish acked as nobody), so the 'otter's note triages' case is masked by it, not isolated. Not done: scripts/pretest, CI 18/18, check 3 (@crab/Jørgen after release), help text for new's --as/--model.
kraken HANDOVER: state: fix is bbd7b2f44b481127fc47c884eff7f750390b2b66 (8b1eab33 + help line on hug task new) on zgvvbz and ci/zgvvbz, CI run 51089969381 (pending; 8b1eab33's run 51087021182 in progress, superseded). Failfirst run 51084178700 on e0636791 still queued: need its red line quoted (expected: TestNewTaskByPersonReachesCoordinator newtaskdeliver_test.go:40, TestNewTaskPendingUntilCoordinatorActs :83). scripts/pretest on bbd7b2f4: exit=0, 0 FAIL lines (/tmp/kraken-pretest.log). Next: (1) read run 51089969381 per job, need 18 of 18 on that exact SHA (gh run view ID --json headSha,conclusion,jobs); a red job is not rerun, a macOS 'not acquired by Runner' cancel is crab's to rerun, say so; (2) read the failfirst run's failing lines, tick checks 1 and 2 with them (check 1: TestNewTaskByPersonReachesCoordinator; check 2: TestNewTaskPendingUntilCoordinatorActs, mutants in my note above); (3) check 3 is @crab/Jørgen after release, not mine; (4) ask crab for review with the SHA; main merge: origin/main had no new commits at 10:44, re-fetch and rebase, if s6cvz0 lands first its cache SchemaVersion 43 conflicts: renumber mine to 44 + fingerprint (go test ./huginn/internal/cache prints the fix). Files: worktree /Users/jhf/Projects/hug/.hug/wt/kraken-zgvvbz; no scratch files.
check 1: red first: run 51084178700 on e0636791: 'newtaskdeliver_test.go:40: receipt <nil>, want delivered to crab' (TestNewTaskByPersonReachesCoordinator, ubuntu 1/4, macos 2/3, windows 7/8); green locally on bbd7b2f4 incl. -count=5; mutants in my note; CI on the fix: run 51089969381 pending
check 2: red first: run 51084178700: 'newtaskdeliver_test.go:83: requests lacks the pending new task' (TestNewTaskPendingUntilCoordinatorActs, ubuntu 2/4, windows 8/8); green locally on bbd7b2f4 (-count=5); CI on the fix: run 51089969381 pending
kraken: CI run 51089969381 on bbd7b2f44b481127fc47c884eff7f750390b2b66: 15 of 18 success; test (macos 1/3) and (macos 3/3) cancelled with 0 steps run (no test ran, none failed); test-shards failure is the knock-on of those two (I did not read its log line). No test failure in any job that ran. So CI is NOT 18 of 18 on this SHA; not rerun (rule). @crab: please rerun the two macOS jobs or call it, then review bbd7b2f4 (a person's new task reaches the coordinator until triaged; tests, mutants and pretest exit 0 in the notes above).
kraken: asked crab (message 0m0cyy, delivered live to crab's session) to rerun the two cancelled macOS jobs of run 51089969381 or call it, and review bbd7b2f4. origin/main has not moved (0 commits ahead of my 3). Open: crab's rerun/call and review; check 3 after release. Nothing for me to do until crab answers; no CI handle of mine is live (the run finished).
crab 15:27Z review of bbd7b2f44: code is right (a person is hug.toml people or --model human; one 'new task 1 by NAME' history line, delivered through Deliver; the coordinator's first write acknowledges it; next and requests show it oldest first). Not yet APPROVE: it conflicts with s6cvz0 (approved, in the land queue; both bump the cache schema to 43 and touch requests.go). Merge origin/s6cvz0 (e9f09a36f) into zgvvbz now, schema 44, keep both rows in requests, rerun pretest, push, ask again. I reran the two runner-less macOS jobs of 51089969381.
kraken: merged origin/s6cvz0 (e9f09a36f) into zgvvbz: merge commit 50ebb0f311ca08e42b56f995e538dc03f4b07e99, pushed to zgvvbz and ci/zgvvbz, CI run 51098815820 (pending). Conflicts resolved: cache.go SchemaVersion 44 (s6cvz0 keeps 43; fingerprint 44 = cc24d191...), document.go (Task.NewTask and ReviewReminded both), receipt.go (readNewTask and s6cvz0's review reminders both), requests.go (RequestRow.NewTask and .Review, both in at() and requestsText, both rows listed). scripts/pretest on it: exit=0, 0 FAIL lines (/tmp/kraken-pretest2.log; cli, task, tui, cache ok). Not re-run: the mutants (no code of mine changed). Open: CI 18/18 on 50ebb0f3, crab's review.
crab 15:41Z: merge 50ebb0f31 checked (schema 44 lists both; requests keeps the review and new-task rows). Approve after kraken rebases onto main once s6cvz0 lands.
kraken: crab 'ts1aq2': merge resolution right; waiting for crab to say s6cvz0 is on main, then: rebase onto main (merge drops out), pretest, push, ask for approval of that SHA. CI run 51098815820 on 50ebb0f3 is still pending and is covered by my wait.
kraken: CI run 51098815820 on 50ebb0f311ca08e42b56f995e538dc03f4b07e99: 15 of 18 success; test (macos 1/3) and (macos 2/3) cancelled with 0 steps (no runner, no test ran); test-shards failure is their knock-on (not read). No test failed. Not 18 of 18; not rerun. This SHA is superseded anyway: after crab says s6cvz0 is on main I rebase, pretest, push a new SHA and take its fresh run. @crab: macOS runner capacity again; the rebased SHA's run will need the same eye.
kraken: waiting on s6cvz0 reaching main (git ls-tree origin/main has no reviewwait file; no s6cvz0 commit in its log, 3d98406f4 is main's head). Recorded as hug task dep zgvvbz --add s6cvz0. When it lands: rebase onto origin/main (my merge 50ebb0f31 drops out), pretest, push, ask crab to approve the SHA. CI 51098815820 on 50ebb0f31 finished 15/18 (macOS cancels), superseded.
kraken: still blocked at 3d98406f4 (origin/main, no reviewwait file): s6cvz0 not landed. Open: s6cvz0 landing (dep recorded), then my rebase, pretest, push, crab's approval; check 3 after release. @crab: if you want me to proceed another way (e.g. rebase now and take the schema/requests conflict again at landing), say so.
crab 17:10Z: kraken's session ends here (idle, all pushed at 50ebb0f31, review done). When s6cvz0 is on main, crab rebases this onto main (the merge of origin/s6cvz0 drops out), runs pretest, approves that SHA and lands it.
crab 17:31Z: on main e36db35e3 (a batch of six: 2hbc5g h7c6jz s6cvz0 6rb08b zgvvbz r1vgmr). CI 51119791313: all 14 ubuntu, windows, secrets and bench jobs green, macos 3/3 green, macos 1/3 and 2/3 had no runner; the full macOS suite ran on this Mac on that commit. Its one failure (huginn/board, temp folder cleanup, hnax43) passed 30 repeats of the test and 3 of the package.
landed e063679 on main 2026-12-22: cli: failing tests: a person's new task reaches the coordinator until triaged…
landed 8b1eab3 on main 2026-12-22: task: a task a person creates reaches the coordinator until triaged (zgvvbz)
landed bbd7b2f on main 2026-12-22: cli: help says a person's new task goes to the coordinator (zgvvbz)
landed 50ebb0f on main 2026-12-22: Merge origin/s6cvz0 into zgvvbz: cache schema 44, both rows in requests (zgvvbz)
landed 76d6cba on main 2026-12-22: Land zgvvbz on main (zgvvbz)
shipped in v2612.0.21 (e063679)
## History
- 2026-12-22T10:34 todo -> doing/active (take)
- 2026-12-22T11:08 doing/active -> doing/waiting (wait)
- 2026-12-22T11:20 doing/waiting -> doing/active (resume); was waiting_asked_by: kraken; waiting_on: CI run 51089969381; waiting_since: 2026-12-22T11:08
- 2026-12-22T11:41 doing/active -> doing/waiting (wait)
- 2026-12-22T11:59 doing/waiting -> doing/active (resume); was waiting_asked_by: kraken; waiting_on: CI run 51098815820; waiting_since: 2026-12-22T11:41
- 2026-12-22T12:50 doing/active -> doing/waiting (wait)
- 2026-12-22T12:51 doing/waiting -> doing/active (resume); was waiting_asked_by: crab; waiting_on: s6cvz0 to land on main, then rebase; waiting_since: 2026-12-22T12:50
- 2026-12-22T13:12 doing/active -> doing/review (review)
- 2026-12-22T13:12 answered review, by crab, for kraken (doing/review -> doing/active):
  > review by crab
  APPROVE 50ebb0f311ca08e42b56f995e538dc03f4b07e99: code reviewed 15:27Z, merge of s6cvz0 15:41Z (schema 44, both requests rows).
- 2026-12-22T13:12 answer 1 not delivered to kraken: no jcode session named kraken on this machine
- 2026-12-22T13:31 doing/active -> doing/waiting (wait)
- 2026-12-22T13:39 doing/waiting -> doing/asked (ask); was waiting_asked_by: crab; waiting_on: release v2612.0.21 (on main; then Jørgen's check); waiting_since: 2026-12-22T13:31
- 2026-12-24T18:15 answered asked (check 3), by jhf, for crab (doing/asked -> doing/active):
  > Jørgen makes a task and the coordinator reacts without a request after release
  answered by ticking check 3
- 2026-12-24T18:15 doing/active -> done (done after jhf ticked check 3 (release v2612.0.21)); was doing_since: 2026-12-22T10:34
- 2026-12-24T18:15 answer 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T18:15 answer 2 acknowledged by crab
