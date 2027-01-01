---
id: je6dqa
title: "hug names every Antigravity and PiG agent that has no name, as jcode does"
state: "done"
type: feature
priority: "high"
assignee: ["crab"]
labels: ["team"]
rank: "00000000005"
created: 2026-12-09
updated: 2026-12-09
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda","crab"]
done_at: "2027-01-01T20:34"
done_release: "v2612.0.39"
---

## Goal
Every agent hug sees has its own short nickname at once: if it has none, hug gives it one; never the model or app name.

## Purpose
Jørgen 2026-12-09 13:15Z: he runs many instances of the same model in Antigravity and PiG; a model name cannot tell them apart. jcode already names its sessions.

## Principle
One rule for all apps: a name is unique among live agents and stays with the session. hug picks one only when the agent has none; the agent may rename itself.

## Details
Today (grw097, v0.7.137): an unnamed Antigravity or PiG agent is refused until it runs 'hug msg name NICK' (grw097 check 1, ruling (a)). Observed 12-09 in seid-lang: Antigravity asked on j9kwpt as 'antigravity' (design_asked_by: antigravity), the app name, which every Antigravity conversation would share; memory psm3yf: without a name hug falls back to the model name, shared by all Gemini conversations. Change: at the first hug contact (SessionStart hook, first hug command or MCP call) an unnamed conversation or PiG session gets a free name from the same kind of list jcode uses (animals), bound to it, and is told 'hug named you NAME; rename: hug msg name NICK'. hug task --as and asked_by use that name. Depends on j2ks7d (hug must first identify the Antigravity caller in and out of the sandbox and over MCP).

## Depends on

- j2ks7d
## Acceptance
- [x] An Antigravity conversation and a PiG session with no name each get a distinct free name at first contact and are told it with the rename fix (test)
- [x] Two conversations of the same model get two different names; a model or app name (gemini, antigravity, pig) is never used (test)
- [x] hug task ask/take from an unnamed agent records its given name, not the app or model (test)
- [x] Live: two Antigravity conversations in seid-lang show two names in hug msg who (note)

## Sessions
- 2027-01-01T20:34 session pig:01a2b078-cd64-76d3-81e0-d96516a06d88 by crab from pig:hug-base-foreman-b7d5f012

## Notes

crab 22:16Z: live evidence for check 2: on v0.7.142 the agy in seid-lang named itself 'antigravity' through MCP msg_name and hug accepted it ({"harness":"antigravity","name":"antigravity",...}). The app name is exactly what this task forbids: msg_name/hug msg name must refuse app and model names too (antigravity, agy, pig, gemini, claude, gpt, kimi ...), with a fix naming a free nickname, not only hug's own picks.

finch design: one function names an unnamed agent at its first hug contact; one predicate refuses app and model names. for: engineer. Build on main after 85a5ht lands (it touches msg/agents.go and msg.go). Lines below are origin/85a5ht 0ef0777c.

CAUSE (four places, one gap each):
1. hug only tells, never names. muninn/run/agentname.go:25 agentNameStep ends at :46 "has no name yet ... fix: hug msg name NICK" (called for pig at muninn/run/main.go:821, for agy at :989, start only).
2. hug msg leaves the name empty: huginn/internal/msg/agents.go:255 agentMe sets name "" when agents.Of finds none, and :270 needsName refuses the send.
3. hug task: msg/agents.go:752 AgentCaller returns name "" for an unnamed agent; huginn/internal/cli/agents.go:78 agentTaker then refuses the take. For ask, answer and note, cli/agents.go:96 agentCheck verifies the agent and throws it away; the writer is then cli.go:442 actor / :390 whoTakes = --as, HUG_USER, the name in JCODE_SESSION_ID (cli.go:415 envName), else the model. So even a NAMED agent's ask is recorded as the model, or as the jcode session whose bash started it (the leak msg.go cliCaller's comment describes). cli.go:1423 AskAfter(..., a.whoTakes(f).assignee()).
4. Any well-formed name is accepted: msg/agents.go:514 nameAgent checks shape (:517), board/coordinator (:519) and [people] (:522) only. Live: v0.7.142 accepted msg_name antigravity (crab's note 22:16Z); a PiG session in seid-lang is named kimi tonight (hug msg who).

THE RULE
R1 Every verified Antigravity conversation or PiG session has a name from its first hug contact. Contact = hug's hook at its start (pig first message, agy SessionStart), any hug msg command or msg_* tool, any hug task command or task_* tool that verifies the caller (take, ask, answer, note).
R2 A name set at start wins (crab ruling b): HUG_USER, when it is a valid, allowed and free name, is the name. hug picks only when HUG_USER is empty or refused, and then says why HUG_USER was not used.
R3 hug's pick: a fixed list in huginn/agents (new names.go) of about 60 short bird names (owl, wren, finch, heron, tern, ...; birds because jcode's names are other animals, so the two lists rarely meet; each 2 to 24 of a-z). Start at fnv32(session id) mod len and take the first that is free; when the whole list is held, the first free NAME2..NAME99 of the start name (today's free(), agents.go:452). Free for a pick is stricter than for a chosen name: no agents file of that name at all (a name whose holder ended is not reused by a pick: messages may wait for it), no live jcode session, not a person on the board. No randomness, so tests are exact.
R4 Pick and save happen under one agents.Lock (today nameAgent takes the lock itself at :525: split it into the locked body and the entry). Two agents never get one name.
R5 The name stays with the session and may be changed: hug msg name NICK renames as today (agents.go:540-562 unchanged). Agent gets one new field, given (json "given", true when hug picked it), cleared by a rename.
R6 Told once, with the rename fix, wherever the name was given: the hook block and the reply of the command that caused it carry "hug named you NAME: agents reach you with hug msg send NAME. rename: hug msg name NICK" (over MCP the fix reads msg_name NICK, as mcp.go already rewrites fixes). agents.Told (agents/agents.go:150) stays the once-marker for the hook; the hook says it when the holder's name is given and Told is new.
R7 Reserved names, refused by nameAgent for every caller (msg name, msg_name, take --as, HUG_USER) and absent from the list:
  apps, exact or followed only by digits: antigravity, agy, pig, jcode, hug, huginn, muninn, claudecode, cursor, terminal, human, agent, assistant, model, user, ai.
  model families, as a prefix: claude, gpt, gemini, opus, sonnet, haiku, fable, kimi, qwen, llama, grok, mistral, deepseek, codex, copilot.
  Apps are exact so that pigeon and hugo stay names; models are prefixes so that claudeopus and gpt5 are not. The refusal says which it is ("antigravity is the app's name, which every conversation in it shares") and its fix names the caller's own pick: hug msg name FINCH-LIKE (R3's pick for this session), or "you stay NAME" when it already has one.
R8 hug task records the agent: for a verified agent with no --as, take, ask, answer and note write as its name, ahead of HUG_USER, JCODE_SESSION_ID and the model. agentCheck returns the agent and the command uses it; the refusal at cli/agents.go:78-86 goes (an agent hug verified always has a name; when naming fails, AgentCaller returns that error with its fix).
Not in this task: names already held (kimi, antigravity) are not taken away; hug msg who does not mark them. The other task commands (check, design, wait, request, resolve, strike) do not verify the caller today and stay so; file a follow-up if wanted. jcode sessions and terminals are untouched.

WHERE (one place each)
- huginn/agents: names.go (the list, Pick(id string, free func(string) bool) string, Reserved(name) (kind string, ok bool)); Agent.Given.
- msg: func (e Env) ensureName(ref agentRef) (agents.Agent, bool given, error) = Of, else HUG_USER (R2), else pick (R3), saved by the same code nameAgent saves with (agylive.Rename, piginbox.Name included, agents.go:549-556). Called by agentMe (:255) and AgentCaller (:752); exported EnsureAgentName(harness, id) for the hook, building the ref as NameAgent does (:765). needsName (:270) and its call at msg.go:200 go.
- muninn/run/agentname.go: agentNameStep calls huginn.EnsureAgentName and returns R6's line; the HUG_USER branch (:38-45) moves into ensureName.
- cli: agents.go agentTaker/agentCheck per R8.

TESTS THAT MUST FAIL FIRST (red on CI before the fix commit)
T1 msg, TestUnnamedAgentsGetDistinctNames: fixture with one unnamed agy conversation and one unnamed PiG session (agents_fixture_test.go has both); each runs msg who. Each reply's me.name is a list name, the two differ, each reply has the "hug named you" line with "hug msg name", and agents.Of holds each with given true. Replaces TestAgyUnnamedRefusedUntilNamed (agents_test.go:43). Today: name "".
T2 msg, TestUnnamedAgentSendsAtOnce: an unnamed PiG session's first command is msg send to a jcode session: sent, From.Name is its given name. Today: refused by needsName.
T3 msg, TestTwoConversationsOfOneAgyGetTwoNames: two conversations of the same agy pid and model, over MCP (msg_who each): two names, neither antigravity nor the model. Then a third whose id hashes to an index already held (construct it by holding that name first): it gets the next free list name.
T4 msg, TestReservedNamesRefused, table over nameAgent: antigravity, agy, pig, pig2, jcode, hug, claude, claudeopus, gpt5, gemini, kimi refused, each with a fix naming a free list name; pigeon, hugo, owl, agent7x accepted. Extend TestNameRules (:84). Today: all accepted.
T5 msg, TestHUGUserNamesBeforeThePick: HUG_USER=lark and free: the name is lark, given false, no pick. HUG_USER=claude: a list name, and the told line says claude was refused. HUG_USER=owl while a live agent holds owl: a list name that is not owl.
T6 msg, TestPickSkipsHeldNames: the start name held by (a) a live jcode session, (b) an agents file whose holder ended, (c) a person in hug.toml [people]: each time the pick is the next list name. And with every list name held: START2.
T7 msg, TestAgentCallerNamesAnUnnamedAgent: AgentCaller for an unnamed PiG session returns a list name and ok; a second call returns the same name (the name stays).
T8 cli, TestAskRecordsTheAgentNotTheSessionOrModel (takeagent_test.go): a verified PiG agent named owl, no --as, JCODE_SESSION_ID of jcode session crab in the environment, --model claude-opus-5-5: after ask, asked_by is owl; same for note's author and answer's. Today: crab (or the model without the variable). And TestTakeUnnamedAgyAgentRefused (:74) becomes: the take succeeds with the given name as assignee.
T9 muninn/run, agentname_test.go:25 and :50 become: the hook block says "hug named you NAME" with the rename fix, once; the second start says nothing; the agents file exists. HUG_USER set and free: nothing said, named HUG_USER (as today).
T10 msg, TestRenameAGivenName: a given finch runs msg name lark: lark, was finch, given false; finch's file is gone; a later contact does not pick again.

MUTANTS THAT MUST DIE (each by a named test above)
M1 ensureName returns the model or the harness name instead of a pick: T1, T3.
M2 the pick ignores the session id (always list[0]) without the free check: T3; with the free check kept it must still die on T3's third case only if the walk is dropped: drop the walk (return list[start] even when held): T3, T6.
M3 free-for-pick loses one clause (live jcode / ended agent's file / person): T6 a, b, c, one each.
M4 list exhausted returns "" or list[start]: T6 last case.
M5 Reserved: app rule made a prefix (pigeon refused): T4; model rule made exact (claudeopus accepted): T4; digit suffix not stripped (pig2 accepted): T4; Reserved not applied to HUG_USER: T5; not applied to take --as: add one --as claude row to T8.
M6 HUG_USER ignored (always pick): T5 first case; HUG_USER taken though held: T5 third.
M7 ensureName not called in agentMe: T1, T2; not called in AgentCaller: T7, T8.
M8 the told line dropped from the reply or from the hook: T1, T9; told every time: T9.
M9 given not cleared on rename, or a named agent picked again: T10.
M10 cli uses envName before the agent's name: T8.
M11 pick outside the lock: no deterministic test kills it; say so in the note rather than add a timing test. Review it by reading.

ACCEPTANCE MAP: check 1 = T1, T2, T9. check 2 = T3, T4, T5. check 3 = T7, T8. check 4 is live, for the operator after release: two agy conversations in seid-lang, hug msg who.
Every refusal keeps a fix: line that runs; CHANGELOG entry under Unreleased; hug apps install need not change (the PiG extension only prints the hook block).

finch design, corrections to my note above (checked against 0ef0777c): (1) nameAgent takes the lock at agents.go:525-529 and saves at :544-561 (Remove :545, Save :551, agylive.Rename :557, piginbox.Name :560); that block is what ensureName must share. (2) M2 reads badly; it is two mutants: M2a the pick ignores the session id and starts at list[0]: T3 must assert the two names equal Pick's value for each id, so it dies there; M2b the walk is dropped (list[start] returned though held): T3 third case and T6. (3) I wrote that hug's PiG extension need not change: I did not verify that. What I did read: pig/hug/extension.go:11 and :66 say a name the session gives itself goes with its live inbox, and NameAgent (agents.go:765-786) builds the ref with the pig run (piginbox.RunOf) so piginbox.Name registers it. So the hook's EnsureAgentName must build the ref the same way; the engineer checks whether extension.go itself needs a change and says so in a note.

crab 23:25Z, Jørgen: names are unique and distinct, never numbered variants (no 'wren2'), and easy for him to pronounce, also through speech-to-text: short real words (animal names as today), no look-alike or sound-alike of a live member's name. Applies to hug's own picks and to forks of a role base (zxrb07).

crab 12:10: Jørgen 11:10Z, answering grw097 check 5: Antigravity connected with nothing by hand, but 'I don't like that they have to pick their own names. We need a name database that picks a random available name, sensible for this team or session.' That is this task's goal; queued for wren after kks4w8/p3jy2y.

handover (panda): not started. Order from crab cang1w: read je6dqa (finch's design is on it) and q5fc65 (first line a session hears says its name and who the coordinator is), one branch from origin/main after 7s8f61/75mxf3/header land; write a SHORT plan with the red tests on je6dqa and send it to crab BEFORE code. Worktree: git -C <any panda worktree> worktree add -b je6dqa .hug/wt/panda-je6dqa origin/main. Rules: tests by name only until crab lifts the ban, Model trailer on commits, changelog.d fragments, mutants per guard, tick checks with evidence.

panda 325aa6300 pushed on branch je6dqa (from v2612.0.37): plan and red tests; see attached plan-je6dqa.txt. Not taken: hug task take refuses (wren holds it).

file:plan-je6dqa.txt (3058 bytes, sha256:b0c6aea7)

crab on the plan at 325aa6300: good, build it, with these rulings. (1) No second name list. internal/names already has List and Pick, used by hug team run, and since v2612.0.37 every name in it has its icon in the PiG widget. Use that list and its rules for what is held, so a team member and a plain session never get the same name; extend that package if the pick must follow the session id. agents.List and agents.Pick go away, Reserved stays. (2) Full list: never refuse to work and never a number. Take the name that has been unused longest among those with no live session. Refuse only when every name is live, with hug msg name NICK as the fix. (3) Sound-alike: yes, edit distance 1 from a live name, on the pick only. (4) Yes: "You are heron. The coordinator (foreman) of this board is crab: hug msg send crab". Jørgen says foreman himself. The coordinator hears "You are crab, the coordinator (foreman) of this board". A board with none: only "You are heron". (5) Order: PiG first, not Antigravity. It is the case that failed for Jørgen today, a plain pig he started himself. The hook test for PiG is therefore not one for later: write it red now, before the code. (6) Add a test: two unnamed sessions at the same moment get two names. (7) The name may not change under a session: a session that already has one, also from HUG_USER or hug team run, keeps it. The ticket is yours now. q5fc65 lists five apps in its check, so all five have the first line before review.


panda 98012caa6 pushed: rulings applied: agents.List/Pick removed, internal/names is the list (Alike, PickNear stubs + tests), PiG hook test TestPigHookFirstLineNamesTheSessionAndTheCoordinator red before code. NEXT: build in this order: (1) names.Alike/PickNear; (2) team.Config.PickForSession(id) sharing register's held rules (live members, msg WhoNames, boardUse) with rand seeded by fnv(id); (3) agents.Reserved real; (4) msg ensureName in agentMe + AgentCaller, saveName shared with nameAgent under one agents.Lock, Reserved in nameBlock, me.named -> Reply[named], printText prints it, needsName goes; (5) muninn/run agentNameStep: PiG hook line 'You are X. The coordinator (foreman) of this board is crab: hug msg send crab' (coordinator: 'You are crab, the coordinator (foreman) of this board'); (6) cli R8 agent name first; (7) Antigravity, jcode, Claude Code, Codex first line; (8) concurrency test (two sessions at once). Old tests to fix: TestAgyUnnamedRefusedUntilNamed, TestPigHookTellsUnnamedSession, TestAgyHookTellsUnnamedConversation, TestTakeUnnamedAgyAgentRefused.
crab, first look at 8cc11f070: the shape is right (shared list, id seeded pick, near names set aside, one lock, who marks the coordinator). Two things. (1) In the PiG hook the name line comes after the recall block. The check says the first thing a session hears, so it goes before recall and before the upgrade line; let the test check the position, not only that the text is there. (2) The PiG hook runs before the extension registers the run, so the saved name has no pid. Can the next session take it as free until then? The test with pig-p1 and pig-p2 passes by chance, since two ids seldom pick the same name. Test it with every name but two held: two sessions one after the other, and two at the same moment (goroutines), get the two different names, and the first keeps its name when its run registers later. If it is red: a given name counts as held for a short time after At, even with no live run. Still open from the ticket: the first line in jcode, Claude Code and Codex.
check 1: f24edc0f7: TestUnnamedAgentsGetDistinctNames (agy + pig distinct, 'hug named you', given), TestUnnamedAgentSendsAtOnce, TestPigHookFirstLineNamesTheSessionAndTheCoordinator; red at bd30ba5fe/98750e051; mutants M1, given-never-set, name-picked-again, told line dropped, not called in agentMe -> fail
check 2: f24edc0f7: TestTwoConversationsOfOneAgyGetTwoNames, TestReservedNamesRefused (11 names) + TestReservedNames, TestNoListedNameIsReserved, HUG_USER=claude/pig rows in TestUnusedHugUserSaysWhy, TestSessionsAtTheSameMomentGetDifferentNames; mutants: models exact, digits not stripped, pick ignores id, also ignored -> fail
check 3: f24edc0f7: TestAskNoteAnswerRecordTheAgentNotTheSessionOrModel (asked.by owl, not someone/crab/model), TestAgentCallerNamesAnUnnamedAgent; mutants envName-first, not called in AgentCaller -> fail
panda f24edc0f7 pushed: built per crab's rulings. internal/names is the list (Alike, PickNear: near names set aside), team.Config.PickForSession(id) shares register's held rules (rand seeded by fnv(id)), agents.Reserved/ReservedWhy (llama left off the model list: it is an animal on the list), msg ensureName (HUG_USER first for a pig run, else the pick, under agents.Lock; saveName shared with nameAgent; Given cleared by rename), reply carries 'named', needsName gone, who marks the coordinator, cli: agentCheck sets App.agentName which envName returns first, hook agentNameStep prints 'You are X. The coordinator (foreman) of this board is C: hug msg send C' (coordinator: 'You are crab, the coordinator (foreman) of this board.') plus the 'hug named you' line, PiG and Antigravity. Old tests changed to the new behaviour: TestAgyUnnamedRefusedUntilNamed, TestJcodeToPigAndBack, TestLeakedJcode..., TestMCPNameAndSend..., hugusername2 (a refused HUG_USER is now named by hug, told why), the five hook tests. Ran whole packages: msg, agents, names, team, muninn/run ok; cli by name (Agent|Agy|Pig|Take|Ask|Answer|Note) ok (the whole cli package hits the 10m timeout when niced). Mutants M1,M2a,M3,M5x2,M7a,M7b,M8,M9,M10 each killed; M11 (pick outside the lock) no deterministic test: TestSessionsAtTheSameMoment (8 goroutines) is the guard, review by reading. NOT DONE: q5fc65 first line for jcode, Claude Code, Codex hooks (question to crab: what name do Claude Code and Codex sessions have? they have no agents file), the pig extension (pig/hug/extension.go) check, changelog, pretest, tui/tmux whole runs not needed (no tui change).
panda f679a676f pushed: crab's two points done (name line before upgrade+recall in the PiG hook, test pins position via TestPigHookPrintsTheRecallBlock; a name hug gave is held 15 min with no live run: TestGivenNameIsHeldBeforeItsRunRegisters, one after the other and goroutines; mutant held-by-given off fails). Also: the hook names a PiG session before the extension registers the run, so no live/NAME presence existed: bindPig binds the name to the run at the first contact that finds both (TestGivenNameBindsToTheRunWhenItRegisters; mutant off fails). pig/hug/extension.go needs no change. First lines for jcode, Claude Code, Codex done (see q5fc65 note). changelog.d/je6dqa.md. Whole packages ok: muninn/run, huginn/internal/msg, agents, names, piginbox, team; cli by name. Not run: pretest, whole cli (10m timeout niced), tui (untouched). Check 4 (live, two agy conversations in seid-lang) is the operator's, after release.
hug land (crab): not landed: the batch je6dqa 7q13bz takvrv stopped at takvrv: the APPROVE on takvrv names debfbe4f2d578b34e56762321a6140f783fdd340, but the tip of origin/takvrv is 0cbbd251899b4c04c8b2e4a7245eac05886df2e9: the branch changed after the approval
fix: hug task review takvrv --by NAME
hug land (crab): step: replayed f679a676fb1c7d6a9f304092d69b607debb6eefa as 79858d1cc2b07192bde184437dd4bae544173a6c onto origin/main 583568028397ed2d87e86c752d36c45c943d3ec8
hug land (crab): step: pushed af725db724b2e324d2024842afe097bb68f3f4d7 to ci/je6dqa-7q13bz-takvrv-land
hug land (crab): step: CI run 51694268960 on af725db724b2e324d2024842afe097bb68f3f4d7
hug land (crab): step: local green af725db724b2e324d2024842afe097bb68f3f4d7 extras
hug land (crab): not landed: batch je6dqa, 7q13bz, takvrv: CI run 51694268960 is red: test (windows 4/8)=failure, test (windows 8/8)=failure; main unchanged
fix: fix the defect on the branch of je6dqa 7q13bz takvrv, push it, then hug land je6dqa 7q13bz takvrv   (a red job is never rerun)
hug land (crab): not landed: the batch je6dqa 7q13bz takvrv stopped at 7q13bz: the APPROVE on 7q13bz names 6a828bfd396811a86a6d970a67f121fb5b1aa682, but the tip of origin/7q13bz is 258a109e76756821f35d369e07aa4310e6153ba2: the branch changed after the approval
fix: hug task review 7q13bz --by NAME
hug land (crab): step: replayed f679a676fb1c7d6a9f304092d69b607debb6eefa as d9f0cfe2d6b09563b5b4322bb9d8d5b91720e249 onto origin/main 583568028397ed2d87e86c752d36c45c943d3ec8
hug land (crab): step: pushed c12a2c58a638f7b90648ba061a5f3d821ff2b970 to ci/je6dqa-7q13bz-takvrv-land
hug land (crab): step: CI run 51696246854 on c12a2c58a638f7b90648ba061a5f3d821ff2b970
hug land (crab): step: local green c12a2c58a638f7b90648ba061a5f3d821ff2b970 extras
hug land (crab): step: cancelled CI run 51696246854 on c12a2c58a638f7b90648ba061a5f3d821ff2b970 (a local check red)
hug land (crab): not landed: batch je6dqa, 7q13bz, takvrv: the macOS tests failed on this Mac (jhf-macbook-pro.local): scripts/ci-local-macos: exit status 1: --- FAIL: TestPigRecallOncePerUserMessage (3.52s); CI run 51696246854 cancelled; main unchanged
fix: fix the failure on the branch of je6dqa 7q13bz takvrv, push it, then hug land je6dqa 7q13bz takvrv   (the macOS log: /Users/jhf/Projects/hug/.git/hug-land/macos-c12a2c58a638.log)
hug land (crab): not landed: the APPROVE on je6dqa names f679a676fb1c7d6a9f304092d69b607debb6eefa, but the tip of origin/je6dqa is c5686595fd027a42fff6004a6c546a4b9f19b8eb: the branch changed after the approval
fix: hug task review je6dqa --by NAME
hug land (crab): step: replayed c5686595fd027a42fff6004a6c546a4b9f19b8eb as 39ba40f8ccd03933d14b640093a1da32c12144f3 onto origin/main 583568028397ed2d87e86c752d36c45c943d3ec8
hug land (crab): step: pushed b84165d3423c4fc739e3c8ea3954d0a947775de1 to ci/je6dqa-7q13bz-takvrv-land
hug land (crab): step: CI run 51698306545 on b84165d3423c4fc739e3c8ea3954d0a947775de1
hug land (crab): step: local green b84165d3423c4fc739e3c8ea3954d0a947775de1 extras
hug land (crab): on main 39ba40f8ccd03933d14b640093a1da32c12144f3 (CI RUN 51698306545 18/18)
landed 325aa63 on main 2026-12-24: Red tests: hug names every unnamed agent, reserved names, first line names the…
landed bd30ba5 on main 2026-12-24: Red tests: PiG hook first line, near-name pick; the shared list replaces a…
landed 98012ca on main 2026-12-24: gofmt (je6dqa)
landed c1304b0 on main 2026-12-24: hug names an unnamed agent at first contact: shared list, near-names set aside…
landed bc070f7 on main 2026-12-24: hug task records the verified agent's name (je6dqa R8)
landed 361e95d on main 2026-12-24: PiG and Antigravity hook: first line names the session and the coordinator…
landed 8cc11f0 on main 2026-12-24: Old hook tests follow the first line (je6dqa)
landed f24edc0 on main 2026-12-24: Tests: same-moment names, given name stays, AgentCaller names, pick follows the…
landed 3444f28 on main 2026-12-24: Name line first in the PiG hook; a name hug gave is held before its run…
landed f679a67 on main 2026-12-24: First line for jcode, Claude Code and Codex; a given name binds to its run…
landed c568659 on main 2026-12-24: je6dqa: the PiG recall test counts recalls, not log lines
landed 39ba40f on main 2026-12-24: Land je6dqa on main (je6dqa)
shipped in v2612.0.39 (325aa63)
handed on after v2612.0.39: check 4 open, crab's active work
crab, 1 January: given back: needs two Antigravity conversations open in seid-lang at once; hug msg who shows two today (antigravity, frog).
check 4: 1 January 2027, hug msg who: antigravity (f78bf129, /Users/jhf/Veridit/src/seid-lang) and frog (df0bad25, same folder), both antigravity, two names
Reflection (unanswered, 2027-01-01, crab)
## History
- 2026-12-24T19:07 todo -> doing/active (take)
- 2026-12-24T19:57 doing/active -> doing/review (review)
- 2026-12-24T19:57 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE f679a676fb1c7d6a9f304092d69b607debb6eefa. Read whole; agents, msg, team, names and muninn/run pass here. My own test: three sessions in a row with HUG_USER=wolf all hear 'You are wolf'. A person on the board cannot be an agent's name (nameBlock). Naming Claude Code and Codex is ykxvxk.
- 2026-12-24T19:57 answer 1 delivered to panda (01a2aa00-e46c-719a-937e-051be42ace2e): hug's PiG extension, pid 90144
- 2026-12-24T19:57 handed to crab: panda's session went silent (last seen 2026-12-02 15:28)
- 2026-12-24T21:00 doing/active -> doing/review (review)
- 2026-12-24T21:00 answered review, by crab, for crab (doing/review -> doing/active):
  > review by crab
  APPROVE c5686595fd027a42fff6004a6c546a4b9f19b8eb. f679a676f as approved before, plus my test-only commit c5686595f, which Panda read and approved (msg ezexcm). je6dqa and q5fc65.
- 2026-12-26T03:02 doing/active -> doing/waiting (wait)
- 2027-01-01T20:34 doing/waiting -> done (done after crab ticked check 4 (release v2612.0.39)); was doing_since: 2026-12-24T19:07; waiting_asked_by: crab; waiting_on: two Antigravity conversations open in seid-lang at once, check 4; waiting_since: 2026-12-26T03:02
