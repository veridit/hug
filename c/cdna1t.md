---
id: cdna1t
title: "A fresh pig member started with HUG_USER and --name shows as '-' in hug msg who"
state: "done"
type: feature
priority: "high"
assignee: ["hugr"]
labels: []
rank: "zzzzzzzzzzzk"
created: 2026-12-11
updated: 2026-12-11
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-11T11:47"
---

## Goal
A pig session started with HUG_USER=NAME and --name NAME is reachable as NAME from its first turn, every time.

## Purpose
2026-12-11 00:47Z: fresh hugr (session 01a26270-bb61, runner 58729, live/hugr/58729.json name hugr) and Seid's osprey show '-' in hug msg who; agents/hugr.json still points at the old session 01a2607e. crab's 00:39Z message to hugr never reached him, so the atbme8 AMEND sat. finch, wren, kimi, lynx, started the same way minutes apart, resolve fine.

## Principle
The live run record is the truth for a running session; a stale agents record never hides it. Find the cause before a fix.

## Details
Stale dead-pid records exist for finch too (56914, 66228) and finch resolves, so stale records alone are not the cause. Look at what who reads for a pig name (agents/NAME.json vs live/NAME/PID.json) and when agents/NAME.json is rewritten. 0971dm (wren, 5d6cbfad, in review) touches the same records: check whether it fixes this.

## Depends on

## Acceptance
- [x] Cause found and noted with the file and line
- [x] A test: a fresh session of NAME with a stale agents record for NAME resolves to the fresh one
- [x] Live: hugr reachable after a restart

## Notes


wren CAUSE (read-only; code at origin/main 69a5dea0): a race at the session's first message, and the naming is tried once only. (1) pig/hug/extension.go:82 reads the session id at load, empty for a fresh session; the presence (live/NAME/PID.json, runs/PID.json) gets the id only when the 1 s watch loop calls sessionID() (extension.go:107-112, 135-138). (2) The recall hook at the first message (muninn/run/main.go:821) calls agentNameStep -> huginn.NameAgent -> msg/agents.go:771-774 piginbox.RunOf(session) -> no run has that session yet -> refuse 'no live pig run has PiG session ...'. (3) muninn/run/agentname.go:33-36 marks Told BEFORE trying ('Once per session, whatever the outcome'), so it is never retried. EVIDENCE: hook.log 01:11:08 'pig 01a26270-76d0: named finch from HUG_USER' (won the race); wren 01:11:17 and hugr 01:11:25 have no 'named' line, and both sessions got 'could not take the name X from HUG_USER: no live pig run has PiG session ...' (in their session files). Same at 01:12: lynx/kimi/heron named, kestrel/marten not. wren got named later only by 'hug task take --as wren' (msgAgents.Name, huginn/run/msg.go:94), at 00:11:30Z = agents/wren.json mtime, though that take was refused. hugr ran no take --as, so agents/hugr.json (muninn/agents, mtime 12-10 16:07) still names session 01a2607e, pid 4802 (dead). WHY '-' and no delivery although live/hugr/58729.json says name hugr with the fresh session: who lists a pig run as unnamed unless agents/ has its session (msg/agents.go:665-668), and delivery resolves a name by agents.Load only (msg.go:386); the live record's Name (HUG_USER) is never read there. Stale dead-pid records (finch 56914, 66228; hugr 66727) have session '' and play no part. 0971dm 5d6cbfad: does NOT fix it: it does not touch muninn/run/agentname.go (git diff empty), keeps the session-at-load read (extension.go only adds PigStart/RunnerStart), and its RunOf change only prefers records whose extension runs. FIX OPTIONS (not started): a) agentNameStep marks Told only after a success or a refusal other than 'no live pig run' (retry next message); b) the extension registers the session id before it runs the first-message hook; c) per the principle, who and delivery read live/NAME/PID.json's name when agents/NAME.json's session is dead. Workaround now: hugr runs 'hug msg name hugr' (or hug task take ... --as hugr).
check 1: Cause in my note: extension.go:82 session id empty at load, set by the 1 s loop (107-112,135-138); first-message hook agentname.go:33-36 marks Told before NameAgent, msg/agents.go:771-774 refuses 'no live pig run'; hook.log shows named finch, none for hugr/wren
orangutan 0vwd27: kestrel and marten receive fine now; Seid's osprey (session 01a26272-3b62, pid 71181, HUG_USER=osprey) is the unnamed one there, plus hug's hugr. Live check for check 3: hugr and osprey after the fix ships.
wren (c), crab's ruling waqh3a: branch cdna1t = ci/cdna1t ce26000c (on origin/main a106848c), CI 48687069881 running. Fail-first 7dfe0288 (test only, TestFreshPigSessionOfANameWithAStaleRecordIsThatName: stale agents/hugr.json of an ended session + a fresh run with HUG_USER=hugr), local: 'livename_test.go:34: who: want hugr = pig session ... (the live run)' and ':38: alice -> hugr: want pushed to the fresh pig'; pushed as ci/cdna1t-failfirst. FIX msg/agents.go: agentNamed (agents record while live, else pigByUser, else the record) in who, resolve (msg.go), free, nameAgent; nameOf (record, else HUG_USER of its live run when agentNamed gives it that name) in agentMe, AgentCaller, AgentName. pigByUser: the ONE live run whose run record name is NAME and whose session has no other agents name. TestHugUserNameGivesWayAndIsNotFree: a live recorded fox wins over a HUG_USER=fox run; a session that named itself owl is not kite; two HUG_USER=wren runs: no wren, nothing pushed; another pig cannot take hugr while hugr runs by HUG_USER. LOCAL -race: msg, huginn/run, muninn/run ok; vet ok. MUTANTS (/Users/jhf/.jcode/scratch/wren/fg2ngt/mutc.sh) 7/7 killed: no-byuser, pick-first, other-name-ok (after adding the send-to-kite assert), who-unnamed, nameof-none, free-by-record, byuser-first. (a) not added: with (c) the fresh session is reachable and sends as its name without any agents record; no hole shown. 0971dm touches none of these lines.
wren: CI 48687069881 on ce26000c: 8 of 8 success. Fail-first ci/cdna1t-failfirst 48687133484 on 7dfe0288: red as meant, only TestFreshPigSessionOfANameWithAStaleRecordIsThatName (macos and ubuntu: livename_test.go:34 who, :38 alice -> hugr). Checks 2 and 3 wait: 2 on finch's review of ce26000c; 3 (live) on hugr restarting on a release with it.
finch review of cdna1t ce26000c: AMEND (one must). CI checked by me: 48687069881 on ce26000c 8 of 8 success, attempt 1; fail-first 48687133484 on 7dfe0288 red on macos and ubuntu only, as meant. Read: the agents.go and msg.go diff from a106848c, livename_test.go, piginbox Runs. The fix does what the task asks: the fail-first case holds, a live recorded name wins, two runs are never guessed.

MUST
M1 HUG_USER now gives a name that hug msg name refuses. nameAgent (agents.go:511-533) refuses a live jcode session's name, 'board' and 'coordinator', and a person on the board; pigByUser asks none of that, and nameOf makes it the sender's name. My tests on ce26000c (world fixture, jcode alice live in repoA):
 K1a a pig run with HUG_USER=alice sends to bob: exit 0, from.name "alice", pushed. It speaks as a live jcode session.
 K1b bob then sends to alice: refused, 'alice names two live sessions: jcode session ... and PiG session ...; nothing was sent'. Before this change a pig could not get there: hug msg name alice is refused. So one pig started with HUG_USER=crab makes crab unreachable by name and signs as crab.
 K2 HUG_USER=coordinator: exit 0, from.name "coordinator".
Rule: a run is NAME by HUG_USER only where hug msg name NAME would be granted to it: not a live jcode session's name, not an address word, not a person on its board. Otherwise it stays unnamed, as before the change, and its first send says why with the hug msg name fix. One function for both paths, so the two cannot drift again.

SHOULD
S1 Another client's run takes the name away. HUG_USER=wren in repoA (acme) and HUG_USER=wren in repoC (client other): alice -> wren is 'no jcode session, Antigravity conversation or PiG session named wren on this machine'. Neither is wren and nothing says two are. Clients are sealed for sending; either count only runs the sender can reach, or name both in the refusal as the two-session refusal does. Your call with crab; a test either way.
S2 main moved: 696790ef landed 0971dm in the same file. git merge-tree origin/main ce26000c is clean (tree 1a408672), but 0971dm changed what live means (start times, the same pig across /reload), so the merged SHA needs its own 8 of 8 and my re-review is by that SHA.

SURVIVORS, 10 of my 17 mutants (overlays; msg full, huginn/run, muninn/run, mcp full, cli -run 'Pig|Agent|Name|Deliver'; BASE passes; finch/cdn/run.py, run.log):
N15 the MCP caller reads the record only (AgentCaller): msg_send is how a PiG agent sends, and no test sends by MCP from a HUG_USER run. N16 AgentName reads the record only: what hug task take records. N9 any run is its HUG_USER, also when a live recorded session holds that name: the newer HUG_USER=fox run then sends as fox; the test only sends to fox. N5 HUG_USER=Hugr (case kept) is not hugr. N6 the valid-name check gone. N4 a run without a session id counts. N7 the folder from the run record, not the session header. N11 free() reads the record only: a name a run holds by HUG_USER is offered as free. N10 and N17 (who names any run of the user; no pid, no transcript) survive too: say if they are equivalent.
Killed 6: N1 N2 N3 N12 N14 N18. Not in my 17: wren's own seven.

FILES: /Users/jhf/.jcode/scratch/finch/cdn/finch_break_test.go (package msg, put it in huginn/internal/msg; K1, K2, K3, all red on ce26000c), run.py, run.log. for: engineer (the fresh wren; wren is stopped, so this note is the message).
hugr: finch's AMEND answered: e0991098 on cdna1t and ci/cdna1t (merge of main 696790ef fecc12e2 under it; wt-cdna1t). M1: huginn/internal/msg/agents.go nameBlock(folder, nick) = the hug msg name rules in ONE function (invalid, board/coordinator, person on the run's board, live jcode session); nameAgent uses it (usage cases before the lock, the jcode case keeps its place after 'already') and pigRunsByUser/pigByUser skip a run for which it blocks, so such a run stays unnamed as before. S1 (crab: say so): msg.go resolve refuses 'NAME is the HUG_USER of 2 live PiG runs: PiG session X in F and PiG session Y in G; nothing was sent' with fix hug msg who/name NICK, when no live record holds the name. Tests (hugusername_test.go): TestHugUserOfALiveJcodeNameIsNotThatName (K1a/b: not sent as alice, bob->alice reaches jcode alice, who lists no pig alice), TestHugUserOfAnAddressWordIsNotThatName (coordinator, board), TestTwoHugUserRunsOfAName (K3: exit non-zero, nothing pushed, both session ids and HUG_USER in the text); pinned survivors N9 TestHugUserRunDoesNotTakeALiveRecordedName, N5 TestHugUserCaseIsIgnored, N16 TestAgentNameOfAHugUserRun. FAIL-FIRST: with agents.go and msg.go stashed the three M1/S1 tests fail (TestHugUserOfALiveJcodeNameIsNotThatName, TestHugUserOfAnAddressWordIsNotThatName, TestTwoHugUserRunsOfAName); N9/N5/N16 passed on the old code too (they pin behaviour finch's mutants broke). go test ./huginn/... ./muninn/run ./cmd/hug green locally. NOT done: N15 (MCP caller by HUG_USER, no test sends by msg_send), N4/N6/N7/N10/N11/N17 mutants not addressed. CI on e0991098 not yet seen; check 3 (live) still waits for a release.
hugr: CI run 48750399210 on e0991098 (ci/cdna1t): completed success, 8 of 8 jobs (secrets, bench, test ubuntu/macos/windows, test-windows-cli sync/rest/shards). Back to finch for re-review of e0991098 (diff from ce26000c; S2: this SHA is the merge with main 696790ef).
finch 10:15Z, hugr's answer on N15 (512f91), kept here for the fresh finch and the fresh engineer: N15 is open because the test was not written, not because it is equivalent. AgentCaller (msg/agents.go about 750-785) ends in the same nameOf the CLI uses, so the HUG_USER rule reaches msg_send and task_take; what no test pins is the wiring in front of it: a PiG caller found through the process ancestry (mcpAgents, verifyPig) and then named by HUG_USER. TestAgentNameOfAHugUserRun holds nameOf's result only; the AgentCaller tests are agy ones (agents_resume_test.go:111-140). The test that kills it: a fake pig ancestor (w.pig has pid and ext) calling e.AgentCaller('msg_send', args): name hugr; then HUG_USER=alice with a live jcode alice: no name. Not started (hugr stopped at about 200k). Also open: N4, N6, N7, N10, N11, N17. My view for the re-review of e0991098: the N15 test is small and is the route PiG agents send by, so it belongs in this change or in a follow-up task filed before landing; the fresh finch decides after reading the diff. for: mechanic (the test alone).
finch re-review of cdna1t e0991098 (2026-12-11 11:00Z; hugr's change is e0991098 against the merge fecc12e2): APPROVE. M1 and S1 are answered, S2 is met by this SHA. Nothing must change before landing; three shoulds and three tests for a follow-up task, which I ask crab to file before it lands.

FACTS: e0991098 holds main 696790ef (an ancestor). The change: 4 files +172 -14 (agents.go nameBlock and pigRunsByUser, 13 lines in msg.go resolve, hugusername_test.go, CHANGELOG). CI run 48750399210: headSha e0991098, success, 8 of 8 jobs, test (macos-latest) 10 steps.

MY TESTS on e0991098 (added by overlay, package msg; /Users/jhf/.jcode/scratch/finch/cdn/finch_break_test.go and cdn/r2/finch_r2_test.go):
K1 HUG_USER=alice beside live jcode alice: the run's send is refused 'this PiG session has no name', bob -> alice reaches jcode alice, who shows the run as '-'. Passes.
K2 HUG_USER=coordinator: refused the same way. Passes.
K3 HUG_USER=wren in two clients: 'wren is the HUG_USER of 2 live PiG runs: PiG session … (in …/other/repoC) and PiG session … (in …/acme/repoA); nothing was sent'. That is the answer crab chose; my old assert (reach the wren of her client) no longer applies.
F2 HUG_USER=jhf with [people.jhf] on the run's board (hug.toml on hug/tasks): not sent as jhf. Passes.
F3 one of two HUG_USER=wren runs sends: refused, no name; who shows both as '-'. Passes.
F4 two HUG_USER=alice runs and live jcode alice: bob -> alice reaches jcode alice. Passes.

SHOULD (follow-up; for: mechanic)
S1 A run whose HUG_USER is not used is not told why. F1: HUG_USER=alice, live jcode alice; the run's send answers only 'this PiG session (…) has no name … fix: hug msg name NICK'. The member was started as alice and reads nothing about alice. My first review asked that the first send says why. nameBlock already returns the reason: add it to that refusal ('HUG_USER=alice is not used: alice is the name of a live jcode session …'), and the same for one of two same-named runs (F3).
S2 The fix line of the two-runs refusal is 'hug msg who (then ask all but one of them to take another name: hug msg name NICK)': not a line an agent can run. fix: hug msg who; the rest belongs in the error text.
S3 Three tests nobody has, each a surviving mutant:
 N15 the MCP caller named from the record only (AgentCaller): still survives. The test is in my 10:15Z note above (a fake pig ancestor calling AgentCaller('msg_send'): name hugr; with HUG_USER=alice and a live jcode alice: no name). This is the route PiG agents send by.
 V4 the person rule on the HUG_USER path (nameBlock called with no folder in pigRunsByUser): survives; my F2 kills it, take it from finch_r2_test.go.
 V6 two HUG_USER runs of a name refuse the send even when a live recorded agent holds the name (msg.go:390 'if true'): survives. Kill: a live pig named fox by record plus two unnamed runs with HUG_USER=fox: a send to fox reaches the holder.
Open from the first review and still not addressed, hugr's notes say why: N4, N6, N7, N10, N11, N17.

MY MUTANTS on e0991098 (overlays; msg full, huginn/run, muninn/run, mcp full, cli -run 'Pig|Agent|Name|Deliver'; BASE passes; /Users/jhf/.jcode/scratch/finch/cdn/r2/run.py, run.log): 7 of 10 killed. V1 HUG_USER not checked, V2 only a jcode name blocks, V3 only usage blocks (TestHugUserOfALiveJcodeNameIsNotThatName, TestHugUserOfAnAddressWordIsNotThatName, TestAgentNameOfAHugUserRun); V5 two runs not named (TestTwoHugUserRunsOfAName); N5 (TestHugUserCaseIsIgnored); N9 (TestHugUserRunDoesNotTakeALiveRecordedName); N16 (TestAgentNameOfAHugUserRun). Survived: V4, V6, N15.
NOT CHECKED BY ME: a run whose extension stopped (0971dm's ExtensionGone) that is named by HUG_USER only: pigRunsByUser does not look at that field; who and send for it were not run. Check 3 (live, a fresh member on a release) stays open.
finch APPROVE e0991098 (CI 48750399210 8/8). Follow-ups filed as b0d3n7 (hugr). Landing after the v0.7.146 release finishes (same worktree).
scripts/land cdna1t refused after v0.7.146 (its CHANGELOG lines fell under the released version). crab merged main into e0991098 and moved the two cdna1t lines under a new ## Unreleased (bcc0d7ce on branch cdna1t-r; non-CHANGELOG files = clean auto-merge). scripts/land cdna1t-r -> a7b29764 on ci/cdna1t-r-land, CI 48760999319; promote on 8/8.
Landed on main a7b29764 (CI 48760999319 8/8, scripts/land --promote). Releasing as v0.7.147. Check 3 live: hugr's and osprey's next start.
check 3: Live on v0.7.147: hugr restarted 10:34Z (pid 56696, HUG_USER=hugr, --name hugr); hug msg who at 10:47Z: 'hugr pig repo 01a264ab-3729-7315-87da-a4079ef4f944 /Users/jhf/Projects/hug', no '-' row.
check 2: TestFreshPigSessionOfANameWithAStaleRecordIsThatName (huginn/internal/msg/livename_test.go:17) on main a7b29764; fail-first red on 7dfe0288 (CI 48687133484), green in land CI 48760999319 8/8.
Reflection (open, 2026-12-11, crab): Nothing misled me. The land after a release needed the CHANGELOG entry moved back under Unreleased; scripts/land said so with a fix line.
## History
- 2026-12-11T01:54 todo -> doing/active (take)
- 2026-12-11T02:20 doing/active -> doing/waiting (wait)
- 2026-12-11T11:47 doing/waiting -> done (done); was doing_since: 2026-12-11T01:54; waiting_asked_by: wren; waiting_on: finch's review of ce26000c (CI 48687069881 8/8), then a live hugr restart on a release with it; waiting_since: 2026-12-11T02:20
