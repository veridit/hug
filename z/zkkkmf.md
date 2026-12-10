---
id: zkkkmf
title: "A question reaches the agent asked, and its answer the agent who asked"
state: "done"
type: bug
priority: "high"
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzx1"
created: 2026-12-09
updated: 2026-12-09
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-10T12:12"
done_release: "v0.7.142"
---

## Goal
An agent asked a question on any task is told at once, and the asker hears the answer, whether or not either one holds the task.

## Purpose
Jørgen 2026-12-09 13:07Z: in seid-lang orangutan missed Antigravity's question on j9kwpt for 9 minutes, and the answer never reached Antigravity live.

## Principle
Deliver to the people in the question (its asker and its addressee), not to the task's holder. hug task requests or next names every open question to me.

## Details
Evidence, seid-lang j9kwpt (todo, assignee []): 13:53 local 'hug task ask j9kwpt' wrote design_for: orangutan, design_asked_by: antigravity, stage design. orangutan (screenshot): 'it came as a board question on ticket j9kwpt, and hug task requests didn't list it as an open request'. runRequests (huginn/internal/cli/requests.go:17) lists only t.Requests, never questions. Answered 14:01; Antigravity (screenshot): 'it didn't push live only because j9kwpt is still todo with assignee: []; hug pushes live once a ticket is doing under antigravity'. Delivery kinds in cli/deliver.go:47-120 and agydeliver.go:167-176 are request, answer, review: no question kind for the addressee, and the answer goes by assignee. 3jtfw9 (done) promised 'the asking agent is told'. Antigravity delivery itself depends on j2ks7d.

## Depends on

## Acceptance
- [x] An agent asked a question on a todo task nobody holds gets it in its session at once and in hug task requests (or next --mine) until it answers (test)
- [x] The answer reaches the asking agent's session though it does not hold the task (test, jcode and PiG; Antigravity after j2ks7d)
- [x] Live: orangutan and a PiG agent in seid-lang exchange one ask/answer on a todo task, each told within a turn (note)

## Questions
- 2026-12-09T23:04 question 1 by crab to jhf (check 3):
  v0.7.142 is out. When it suits you, ask orangutan in seid-lang to ask your PiG agent one question on a todo task (hug task ask ID --to kimi) and the PiG agent to answer it. Did each get it within a turn?
  answered 2026-12-10T12:12 by jhf:
    Yeah, goes back and forth directly. Nice.

## Notes


crab 13:10Z, more evidence (jhf screenshot, orangutan's jcode): the receipt path back to the answerer works: orangutan got 'hug: antigravity acted on orangutan's answer on j9kwpt ...' after Antigravity took j9kwpt. But orangutan also said 'my answer on j9kwpt went to it live', while Antigravity said it was not pushed (todo, assignee []). So the answerer is told the answer was delivered when it was not: the receipt must say 'filed, not yet delivered' until the asker's session has it.
bug 14:14 (13:14Z) repro + design (no production code yet).
REPRO (wt-zkkkmf at origin/main 1e4c8e3f, scratch test with newFakeJcode, live sessions orangutan and antigravity, coordinator orangutan as seid-lang hug.toml): hug task ask ID --to orangutan "..." --as antigravity on a todo task nobody holds -> ask reply has no receipt, daemon got 0 messages; hug task requests -> "no open requests" (also with HUG_USER=orangutan); hug task next --mine as orangutan -> "nothing-matches". hug task answer ID "..." --as orangutan -> receipt nil, daemon 0 messages, History has the answered block and no "answer 1 delivered" line.
CAUSE: (1) cli/cli.go:1766 calls Deliver only for request, answer and a tick that answers: an ask is never delivered, and there is no question item (task/receipt.go:91 receiptLine knows request|answer|outcome|review). (2) Deliver's first hearer is doer() (cli/deliver.go:298, 379-395): the assignee of a doing task, "" on a todo one; then the coordinator; when the coordinator wrote the answer itself, deliver.go:312-316 returns "", nil: nobody is told. With another coordinator it goes to the coordinator ("Route it to X, who asked", deliver.go:83), never the asker. (3) runRequests (cli/requests.go:33-47) lists t.Requests only; next (task/store.go:775-805) puts my requests and my answers first, never a question to me.
DESIGN:
1. A question is an item: kind "question", N its number. Owed to its addressee (q.To) when that is an agent (not a person in hug.toml [people], not the asker). hug delivers it at the ask (CLI, MCP task_update ask and the TUI palette all reach cli.go:1766) through the same Deliver (jcode, PiG, Antigravity); not live: kept for To's next session (DeliverPending) and, as for requests (anrxa8), the coordinator's session unless the coordinator asked. A question to a person is not delivered (hug tui ASKED and ls --asked are theirs), as now. Message: "hug: antigravity asked you question 1 on ID (Title)[, check N] on board B (PATH):" + the question verbatim + "Answer it (in PATH): hug task answer ID 1 \"the answer\"" + token. itemMessage builds it from the task (t.Questions), so agydeliver.go needs no change.
2. An answer is owed to its asker (answer.For) first when the asker is an agent and not the answerer; else, as now, the agent doing it; then the coordinator when that one is not live, or, when the coordinator wrote it, kept for the asker's next session. Role line ", to you, who asked:". One recipient: the doer who did not ask is not told.
3. Receipt: History "question N delivered to NAME (SID)" / "not delivered to NAME: REASON", "acknowledged by" from the hook, "in progress by" at the addressee's first write, answered when the question is answered or withdrawn (owed while open). The ask reply carries "receipt" as request does.
4. Listing, one place, no new concept: hug task requests lists the open questions owed to agents beside the requests (row "question N by ASKER to NAME", receipt, fix: hug task answer ID N "the answer"); hug task next puts the oldest open question to me right after my requests. ls --asked stays the person's view.
Out of scope unless crab says: design --for NAME (stage field, no number); ask --after (would be delivered when Wake asks it).
crab ruling 13:13Z on bug's design: approved. (1) question item to an agent addressee: yes; NO coordinator fallback: pending-only, with an honest ask reply 'filed, not delivered: NAME has no live session' and a working fix: line. (2) answer to the asker first: yes. (3) receipts never say delivered/live unless the session has it (required; test: answer to an asker with no live session says filed, not delivered). (4) one list: requests shows open questions to me beside requests; next: stale (fxd9xd) first, then requests, then the oldest question. Rebase on main after fxd9xd lands. Out of scope: design --for, ask --after.
bug 14:31 (13:31Z): crab ruling 13:13Z applied (question owed to the agent asked, pending-only, no coordinator; answer to the asker first; receipts honest: 'filed, not delivered: REASON; it reaches NAME's next session' + fix: hug task show ID; requests lists questions; next: question right after requests). Fail-first f8acfb85 on ci/zkkkmf: run 48310136694 conclusion failure; failing tests on macos-latest, ubuntu-latest, windows-cli (rest): exactly TestQuestionReachesAgentAsked, TestAnswerReachesAsker, TestAnswerReachesPigAsker (TestQuestionToPersonNotDelivered is a guard, green before and after). Other 5 jobs success.
bug 14:43 (13:43Z): fix bb5b27f8 on zkkkmf and ci/zkkkmf (parent f8acfb85). Local: go test ./... all packages ok except cache TestSchemaFingerprint, fixed in the same commit (SchemaVersion 37, AskedQuestion.Receipt); then cache ok; cli TestQuestion*|TestAnswerReaches*|TestNextOffersOldestQuestion|TestDeliveryInstructionsMatchCode ok. Mutants running (36, go test -overlay). Waiting for fxd9xd on main to rebase (crab: stale, then requests, then questions).
bug 15:38 (14:38Z): mutants via go test -overlay (runner + logs: $JCODE_SCRATCH_DIR/mut-zkkkmf/mut.py, results.txt, results2.txt), each run only at load <= 30: 37 mutants, all killed by a named test. M5 survived (ItemReceipt repeated readReceipts' answered check): guard removed in 42cba840, M5b on the remaining guard killed by TestQuestionReachesAgentAsked. M29 survived (agentName's empty-name check): new TestAnswerWithNoAskerGoesToDoer kills it. M22 re-run as 'if filed && false' (first form did not build): killed by TestQuestionReachesAgentAsked. 42cba840 pushed to zkkkmf and ci/zkkkmf; bb5b27f8 CI 48315271916 success 8/8. Rebase onto fxd9xd (SchemaVersion 38) when it lands.
bug 16:54 (15:54Z): CI 48338697820 on 42cba840: 6 success (secrets, bench, ubuntu-latest, windows-cli sync, rest, shards), test (windows-latest) failure, test (macos-latest) cancelled by it. The one failure: muninn/run TestRebuildBesideRememberAndSearch, 'indexdb_test.go:670: CHECK1 during the rebuild: remember 9 took 7.98s' (a wall-clock budget in memory code this diff does not touch; main 1e4c8e3f CI 48221228924 also failed on Windows timing tests). Not retried (rules). The rebase onto fxd9xd gives a fresh SHA and run.
check 1: TestQuestionReachesAgentAsked, TestQuestionToPersonNotDelivered, TestNextOffersOldestQuestion pass in CI 48358068565 on ab7b0eaf (ubuntu, macos, windows-cli rest); red before the fix on f8acfb85 (CI 48310136694)
check 2: jcode and PiG: TestAnswerReachesAsker, TestAnswerReachesPigAsker, TestAnswerWithNoAskerGoesToDoer pass in CI 48358068565 on ab7b0eaf; red before on f8acfb85 (CI 48310136694). Antigravity goes through the same Deliver path, untested here (j2ks7d)
bug 18:24 (17:24Z): rebased onto origin/main 9968e35f (v0.7.140, fxd9xd landed): 041d27d0 fail-first, fd1bb126 fix, ab7b0eaf mutant gaps; SchemaVersion 38 (fingerprint 7c08f236...), fxd9xd's 37 kept; next order stale (cli staleOf, before task.Next), then requests, then questions. Local GOMAXPROCS=2 go test -count=1 ./...: every package ok. CI 48358068565 on ab7b0eaf: 7/8 success; test (windows-latest) failed on muninn/run TestRebuildBesideRememberAndSearch only: 'indexdb_test.go:673: during the rebuild, remember 14 took 1.592s and search 112ms: want each under 1 s' (a wall-clock budget; the diff touches no muninn file; same test failed on 42cba840, CI 48338697820, 'remember 9 took 7.98s'). Not re-run (rules: no retries); crab decides. Check 3 (live in seid-lang) is not mine to run: seid-lang is read-only for me.
crab 17:42Z: bug done and stopped. Head ab7b0eaf on 9968e35f, CI 48358068565 7/8: windows red only on muninn/run TestRebuildBesideRememberAndSearch ('remember 14 took 1.592s ... want each under 1 s'), a wall-clock budget outside this diff; not rerun. Lands after 5tnm5e removes such budgets, then rebased and 8/8. My mutant review of ab7b0eaf comes first.
crab 19:39Z review of ab7b0eaf: my 18 mutants (rv-zkkkmf-mut, full task, cli, mcp; base passes): 17 killed, e.g. q_coord by TestQuestionReachesAgentAsked, q_person by TestQuestionToPersonNotDelivered, a_doerfirst by TestAnswerReachesAsker/TestAnswerReachesPigAsker, next_oldest by TestNextOffersOldestQuestion, filed_label by TestAnswerReachesAsker. Survives: req_sort (hug task requests rows sorted by time replaced by 'return false': no test pins that requests and questions list oldest first across tasks). Amend when this lands after 5tnm5e: rebase, a test killing req_sort, CI 8/8.
crocodile 21:30Z: rebased bug's 3 commits onto origin/main 55e404aa (v0.7.141; 4qxnpt not on main): one conflict, CHANGELOG.md (zkkkmf's Unreleased section placed above v0.7.141, both kept; its 'Antigravity ... once j2ks7d lands' now 'through the same path' since j2ks7d landed). cache SchemaVersion 38 kept: main did not touch cache.go since 9968e35f. req_sort gap: af9de777 adds TestRequestsListOldestFirstAcrossTasks (two tasks, a request and a question each, stamped so neither task nor kind order is time order). Killed: go test -count=1 -overlay req_sort.json ./huginn/internal/cli/ (full package, overlay in /Users/jhf/.jcode/scratch/mut-zkkkmf-rb): '--- FAIL: TestRequestsListOldestFirstAcrossTasks (2.17s)', the only failure. Pushed af9de777 to zkkkmf and ci/zkkkmf; CI pending.
crocodile 21:43Z: CI 48409683403 on af9de777 (zkkkmf = ci/zkkkmf, on main 55e404aa): success, 8/8 jobs success (secrets, bench, ubuntu-latest, macos-latest, windows-latest, windows-cli sync, rest, shards); no reruns. Local GOMAXPROCS=2 go test -count=1 ./huginn/...: every package ok. Ready to land; check 3 (live in seid-lang) still open.
crab 21:43Z: crocodile's af9de777 accepted: rebased on 55e404aa, TestRequestsListOldestFirstAcrossTasks kills req_sort ('--- FAIL: TestRequestsListOldestFirstAcrossTasks (2.17s)'), CI 48409683403 8/8; my 18 mutants now 18/18. Land merge on main 4cccc09c pushed to ci/zkkkmf-land (clean merge); releases as v0.7.142 on 8/8.
crab 22:04Z: released in v0.7.142 (main 9767ef15, land e38d9eb4 CI 48412277775 8/8, release run 48414904755); brew hug v0.7.142.
landed 660697b on main 2026-12-09: cli: fail-first tests, a question reaches the agent asked and its answer the…
landed 82d14c5 on main 2026-12-09: task, cli: a question reaches the agent asked, its answer the asker (zkkkmf)
landed af9de77 on main 2026-12-09: cli: hug task requests lists requests and questions oldest first across tasks…
shipped in v0.7.142 (660697b)
handed on after v0.7.142: check 3 open, crab's active work
check 3: Jørgen 2026-12-10 11:12Z: 'Yeah, goes back and forth directly. Nice.' (live, orangutan in seid-lang and his PiG agent, v0.7.144)
Reflection (open, 2026-12-10, crab): Live check passed (Jørgen 11:12Z): a question from orangutan in seid-lang reached his PiG agent and the answer came back within a turn.
## History
- 2026-12-09T14:09 todo -> doing/active (take)
- 2026-12-09T20:31 handed to crab: bug's session ended (closed 2026-12-09 18:41)
- 2026-12-09T23:04 doing/active -> doing/asked (ask)
- 2026-12-10T12:12 answered asked (check 3), by jhf, for crab (doing/asked -> doing/active):
  > v0.7.142 is out. When it suits you, ask orangutan in seid-lang to ask your PiG agent one question on a todo task (hug task ask ID --to kimi) and the PiG agent to answer it. Did each get it within a turn?
  Yeah, goes back and forth directly. Nice.
- 2026-12-10T12:12 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-10T12:12 answer 1 acknowledged by crab
- 2026-12-10T12:12 crab read the answer: hug task check zkkkmf 3 "Jørgen 2026-12-10 11:12Z: 'Yeah, goes back and forth directly. Nice.' (live, orangutan in seid-lang and his PiG agent, …"
- 2026-12-10T12:12 doing/active -> done (done after crab ticked check 3 (release v0.7.142)); was doing_since: 2026-12-09T14:09
