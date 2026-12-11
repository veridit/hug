---
id: cdna1t
title: "A fresh pig member started with HUG_USER and --name shows as '-' in hug msg who"
state: "doing"
type: feature
priority: "high"
assignee: ["wren"]
labels: []
rank: "zzzzzzzzzzzx"
created: 2026-12-11
updated: 2026-12-11
doing_since: "2026-12-11T01:54"
stage: "waiting"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
waiting_on: "finch's review of ce26000c (CI 48687069881 8/8), then a live hugr restart on a release with it"
waiting_since: "2026-12-11T02:20"
waiting_asked_by: "wren"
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
- [ ] A test: a fresh session of NAME with a stale agents record for NAME resolves to the fresh one
- [ ] Live: hugr reachable after a restart

## Notes


wren CAUSE (read-only; code at origin/main 69a5dea0): a race at the session's first message, and the naming is tried once only. (1) pig/hug/extension.go:82 reads the session id at load, empty for a fresh session; the presence (live/NAME/PID.json, runs/PID.json) gets the id only when the 1 s watch loop calls sessionID() (extension.go:107-112, 135-138). (2) The recall hook at the first message (muninn/run/main.go:821) calls agentNameStep -> huginn.NameAgent -> msg/agents.go:771-774 piginbox.RunOf(session) -> no run has that session yet -> refuse 'no live pig run has PiG session ...'. (3) muninn/run/agentname.go:33-36 marks Told BEFORE trying ('Once per session, whatever the outcome'), so it is never retried. EVIDENCE: hook.log 01:11:08 'pig 01a26270-76d0: named finch from HUG_USER' (won the race); wren 01:11:17 and hugr 01:11:25 have no 'named' line, and both sessions got 'could not take the name X from HUG_USER: no live pig run has PiG session ...' (in their session files). Same at 01:12: lynx/kimi/heron named, kestrel/marten not. wren got named later only by 'hug task take --as wren' (msgAgents.Name, huginn/run/msg.go:94), at 00:11:30Z = agents/wren.json mtime, though that take was refused. hugr ran no take --as, so agents/hugr.json (muninn/agents, mtime 12-10 16:07) still names session 01a2607e, pid 4802 (dead). WHY '-' and no delivery although live/hugr/58729.json says name hugr with the fresh session: who lists a pig run as unnamed unless agents/ has its session (msg/agents.go:665-668), and delivery resolves a name by agents.Load only (msg.go:386); the live record's Name (HUG_USER) is never read there. Stale dead-pid records (finch 56914, 66228; hugr 66727) have session '' and play no part. 0971dm 5d6cbfad: does NOT fix it: it does not touch muninn/run/agentname.go (git diff empty), keeps the session-at-load read (extension.go only adds PigStart/RunnerStart), and its RunOf change only prefers records whose extension runs. FIX OPTIONS (not started): a) agentNameStep marks Told only after a success or a refusal other than 'no live pig run' (retry next message); b) the extension registers the session id before it runs the first-message hook; c) per the principle, who and delivery read live/NAME/PID.json's name when agents/NAME.json's session is dead. Workaround now: hugr runs 'hug msg name hugr' (or hug task take ... --as hugr).
check 1: Cause in my note: extension.go:82 session id empty at load, set by the 1 s loop (107-112,135-138); first-message hook agentname.go:33-36 marks Told before NameAgent, msg/agents.go:771-774 refuses 'no live pig run'; hook.log shows named finch, none for hugr/wren
orangutan 0vwd27: kestrel and marten receive fine now; Seid's osprey (session 01a26272-3b62, pid 71181, HUG_USER=osprey) is the unnamed one there, plus hug's hugr. Live check for check 3: hugr and osprey after the fix ships.
wren (c), crab's ruling waqh3a: branch cdna1t = ci/cdna1t ce26000c (on origin/main a106848c), CI 48687069881 running. Fail-first 7dfe0288 (test only, TestFreshPigSessionOfANameWithAStaleRecordIsThatName: stale agents/hugr.json of an ended session + a fresh run with HUG_USER=hugr), local: 'livename_test.go:34: who: want hugr = pig session ... (the live run)' and ':38: alice -> hugr: want pushed to the fresh pig'; pushed as ci/cdna1t-failfirst. FIX msg/agents.go: agentNamed (agents record while live, else pigByUser, else the record) in who, resolve (msg.go), free, nameAgent; nameOf (record, else HUG_USER of its live run when agentNamed gives it that name) in agentMe, AgentCaller, AgentName. pigByUser: the ONE live run whose run record name is NAME and whose session has no other agents name. TestHugUserNameGivesWayAndIsNotFree: a live recorded fox wins over a HUG_USER=fox run; a session that named itself owl is not kite; two HUG_USER=wren runs: no wren, nothing pushed; another pig cannot take hugr while hugr runs by HUG_USER. LOCAL -race: msg, huginn/run, muninn/run ok; vet ok. MUTANTS (/Users/jhf/.jcode/scratch/wren/fg2ngt/mutc.sh) 7/7 killed: no-byuser, pick-first, other-name-ok (after adding the send-to-kite assert), who-unnamed, nameof-none, free-by-record, byuser-first. (a) not added: with (c) the fresh session is reachable and sends as its name without any agents record; no hole shown. 0971dm touches none of these lines.
wren: CI 48687069881 on ce26000c: 8 of 8 success. Fail-first ci/cdna1t-failfirst 48687133484 on 7dfe0288: red as meant, only TestFreshPigSessionOfANameWithAStaleRecordIsThatName (macos and ubuntu: livename_test.go:34 who, :38 alice -> hugr). Checks 2 and 3 wait: 2 on finch's review of ce26000c; 3 (live) on hugr restarting on a release with it.
## History
- 2026-12-11T01:54 todo -> doing/active (take)
- 2026-12-11T02:20 doing/active -> doing/waiting (wait)
