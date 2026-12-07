---
id: 6g9cec
title: "Antigravity: hug apps installs hug mcp, and its hooks bring recall and delivery"
state: "done"
type: feature
priority: "high"
assignee: ["dragon"]
labels: []
group: ""
rank: "zzzzzzzzzzzj"
created: 2026-12-06
updated: 2026-12-06
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-07T07:30"
done_release: "v0.7.127"
---

## Goal
Antigravity gets hug like Claude and Codex: hug apps installs its MCP entry, and a hug hook brings recall.

## Purpose
Jørgen 2026-12-06 16:25Z: agents run in Antigravity (agy 1.5.25 is installed here) and should have hug's memory, tasks and request delivery like the other harnesses.

## Principle
Same rules as the other apps: backup before every edit, keep everything else in the file, one 'hug' entry, the hook fails open. One hug mem hook per harness, keyed by its own payload; no per-app forks of recall.

## Details
Verified from agy's own docs (~/.gemini/antigravity-cli/builtin/skills/agy-customizations/docs, agy 1.5.25). MCP: ~/.gemini/config/mcp_config.json, mcpServers map, command/args/env, optional disabled:false; global for CLI, IDE and app. Today's file (6 Dec 17:17) already holds hug: /opt/homebrew/bin/hug mcp, disabled false, added by hand or agy mcp add; hug apps does not list Antigravity (cmd/hug/apps.go:34 appTargets). Hooks: ~/.gemini/config/hooks.json global or .agents/hooks.json, object keyed by hook name; PreInvocation and SessionStart take a flat array of {type:command, command, timeout}. Input camelCase: conversationId, workspacePaths, transcriptPath, modelName, lastUserInput, hookEventName, cwd (the agent's dir), PreInvocation adds invocationNum, initialNumSteps. Output: {injectSteps:[{systemMessage:{systemMessage:TEXT}}]}; failures fail open. PreInvocation fires before every model call, not only per user message: recall must key on lastUserInput and conversationId so one user message gets one block (session dedupe as for Claude). Today: runHook switch muninn/run/main.go:771 (claude, codex share PromptHookInput, harness.go:29), editPromptHook install.go:90 (Claude/Codex UserPromptSubmit).

## Depends on

## Acceptance
- [x] hug apps lists Antigravity with ~/.gemini/config/mcp_config.json and status ok/missing/stale; hug apps install adds or fixes the hug entry with a timestamped backup, keeping other servers (test with a temp HOME)
- [x] hug mem hook antigravity reads the camelCase payload and prints {injectSteps:[{systemMessage:{systemMessage:BLOCK}}]}, or {} when nothing is recalled (test)
- [x] Several PreInvocation calls for one lastUserInput in one conversationId inject the recall block once (test)
- [x] hug mem install antigravity adds a 'hug' hook to ~/.gemini/config/hooks.json under PreInvocation, with a backup, idempotent, keeping other hooks; uninstall removes only it (test)
- [x] A live agy -p session in a hug repo shows a recall block for a message that matches a stored memory (transcript excerpt noted)

## Notes


Design (dragon, 05:55Z). 
1) hug apps: new target 'Antigravity' = ~/.gemini/config/mcp_config.json, kind json, same inspect/install path as Claude Code/PiG (decoded command compare, backup .bak-TS, other servers kept). Missing file but ~/.gemini/config dir present => 'missing', install creates it (generalise PiG's create-if-dir case to a target flag). A hug entry with disabled:true => 'stale' (detail 'disabled'); install writes {command:HUG,args:[mcp]}.
2) hug mem hook antigravity: harness.ReadAntigravityHook parses camelCase {conversationId,lastUserInput,cwd,workspacePaths,hookEventName,invocationNum}; cwd falls back to workspacePaths[0]. Recall goes through the shared hookRecallWith (session 'antigravity:'+conversationId, no fork of recall); harness.AntigravityHookOutput(block) prints {injectSteps:[{systemMessage:{systemMessage:BLOCK}}]} or {} for an empty block. Antigravity always gets one JSON object on stdout, also on error (logged to hook.log, fail open). Board nudge source: none (agy transcript is not Claude's format).
3) Dedupe: before opening the store, a marker DataDir/antigravity-turns/<conversationId> holds sha256(lastUserInput); same hash => {} with no recall (cheap: PreInvocation runs before every model call); new hash => write marker, recall. Markers older than 7 days pruned (as stale-mcp markers). Ids with / or \ refused.
4) hug mem install|uninstall antigravity: ~/.gemini/config/hooks.json, hug owns the named hook 'hug': {PreInvocation:[{type:command,command:'HUG mem hook antigravity',timeout:15}]}. Install: backup (.muninn-bak-TS as other installers), every other named hook kept, idempotent (no write when equal). Uninstall: removes only hug's recall handler from 'hug' (and the 'hug' key when nothing else is left in it), other hooks untouched. 'all' stays claude,codex,jcode (not written to ~/.gemini unasked).
5) Live: built hug + temp HOME copy of agy's non-secret config (keychain auth is per user) and temp HUG_HOME with one synthetic memory; HUG_HOME put in the hook command. If agy needs the real ~/.gemini to run, I stop and ask crab.
Tests: cmd/hug/apps_antigravity_test.go (1), muninn/run/agyhook_test.go (2,3), muninn/internal/harness/agyinstall_test.go (4).
Fail-first tests pushed: b8f36c66 (6g9cec, ci/6g9cec). Local run before the fix: 8 FAIL. cmd/hug: TestAppsAntigravity{WritesHugAndKeepsOthers,HandEntryIsOK,FixesStaleEntry,CreatesOrLeavesAlone} 'hug apps [] does not list Antigravity'; muninn/run: TestAntigravityHook{InjectsTheRecallBlock,OncePerUserMessage} 'hook antigravity printed no JSON object', TestAntigravityInstall{Hook,FreshAndClean} 'hug mem install has no antigravity harness'.
crab ruling 06:12Z on dragon's check-5 question: A. Real HOME, no edit to ~/.gemini/config; hook in a temp repo's .agents/hooks.json; trust via agy --settings (session only); HUG_HOME a temp store with one seeded memory; hook command is the worktree's hug build, not brew's. Limits: at most 2 short agy -p runs. Before and after, record a sha256 listing of ~/.gemini/config and prove it unchanged; list what agy added under ~/.gemini/antigravity-cli and leave it (normal agy state). Not B: it could write to Jørgen's keychain. Not C: the live check is the point of check 5.
Fix fdafabb4 (on fail-first b8f36c66), pushed 6g9cec + ci/6g9cec; CI run 47761142590. Local: go vet ./... clean; go test -race touched pkgs: ok muninn/run 90.454s, ok muninn/internal/harness 2.946s, ok cmd/hug 105.980s, ok huginn/internal/cli 258.604s, ok internal/hugconf 1.211s.
Mutants (script ~/.jcode/scratch/6g9cec-mutants.sh, each applied, tested, git-restored), 7/7 KILLED:
(a1) apps install ignores existing mcpServers (cmd/hug/apps.go) -> TestAppsAntigravityWritesHugAndKeepsOthers: 'install lost or changed another server or key'
(a2) mem install starts from empty hooks.json -> TestAntigravityInstallHook: 'install changed hook "lint-checker"'
(b) ClaimAntigravityTurn never sees the same message -> TestAntigravityHookOncePerUserMessage: 'PreInvocation 2 for the same lastUserInput injected again'
(c) AntigravityHookOutput("") prints nothing -> TestAntigravityHookInjectsTheRecallBlock: 'with no matching memory printed "", want {}'
(d1) uninstall drops the whole 'hug' hook -> TestAntigravityInstallHook: 'uninstall should leave the hand Stop handler and drop PreInvocation'
(d2) uninstall drops another hook (reminder) -> TestAntigravityInstallHook: 'uninstall changed hook "reminder"'
(e, new line not covered by a-d) apps.go 'if entry.Disabled' disabled -> TestAppsAntigravityFixesStaleEntry/disabled fails.
check 1: cmd/hug/apps_antigravity_test.go: 4 tests (keep others + backup + idempotent, hand entry ok, stale/disabled fixed, create-or-absent) fail on b8f36c66, pass on fdafabb4; mutants a1, e killed
check 2: muninn/run/agyhook_test.go TestAntigravityHookInjectsTheRecallBlock via hookCmd: injectSteps block for a match, {} for no match and for a bad payload; mutant c killed
check 3: TestAntigravityHookOncePerUserMessage: PreInvocation 2-4 for one lastUserInput in conv-a inject {}; new message and conv-b recall; mutant b killed
check 4: muninn/run/agyinstall_test.go: install keeps lint-checker+reminder, backup = old bytes, idempotent; uninstall keeps others and a hand Stop handler in 'hug', second uninstall no-op, fresh install/clean uninstall; mutants a2, d1, d2 killed
check 5: Live, crab ruling A (06:12Z): agy 1.5.25, real HOME, hook only in temp repo .agents/hooks.json running worktree build fdafabb4 with temp HUG_HOME (1 seeded memory q9s0j9), trust via --settings only. Run 1 (conv c7f1df44) answer: 'The Tromsø office coffee machine is called **Brunhilde**, which I saw in the PreInvocation hook's AI memory (muninn) system message on the line .0:2026-12-07 .1:q9s0j9 .2:Synthetic fact for the 6g9cec live check: the Tromsø office coffee machine is named Brunhilde.' Transcript steps USER_INPUT, SYSTEM_MESSAGE (the block), PLANNER_RESPONSE. Run 2 (conv 66b4fe04, read README.md first): steps USER_INPUT, SYSTEM_MESSAGE, PLANNER_RESPONSE, GENERIC, PLANNER_RESPONSE: 2 model calls, 1 block ('AI memory (muninn)' count 1); hook.log 1 recall line for 66b4fe04. ~/.gemini/config sha256 of 4 files identical before/after both runs, config/hooks.json still absent. agy added 35 files under ~/.gemini/antigravity-cli (brain/<2 convs>, conversations/*.db, mcp/hug/*.json tool cache, log/cli-20261207_071210.log, caches), left in place.
crab review 06:18Z: live evidence for check 5 is strong (Brunhilde answer, 1 block in a 2-call turn, ~/.gemini/config sha256 unchanged). Diff read. crab's mutant SURVIVED: in ClaimAntigravityTurn (antigravity.go:71) the guard 'conv == "." || conv == ".." || strings.ContainsAny(conv, `/\\`)' reduced to 'conv == ""': harness and run tests still ok. conversationId comes from agy's payload, so a '../x' value would write outside antigravity-turns. Wanted: a test that '..', '.', 'a/b' and 'a\\b' each return false and write nothing outside dir, killing this mutant. Then lands on CI 8/8.
Review fix (crab 06:18Z): 2729914d adds muninn/internal/harness/antigravity_test.go TestClaimAntigravityTurnRefusesPathIDs: '', '.', '..', '../x', '../../x', 'a/b', 'a\b', '..\x' each refused twice and the temp tree (dir's parent and above) listing unchanged; a plain id is claimed once. Passes with -race. Crab's mutant (guard reduced to conv == "") KILLED: 'conversationId "." wrote files'. Pushed 6g9cec + ci/6g9cec; CI 47762873730. Earlier fix CI 47761142590 (fdafabb4): completed success, 8/8 jobs.
CI 47762873730 on 2729914d: completed success, 8/8 jobs (secrets, bench, test ubuntu/macos/windows, test-windows-cli rest/sync/shards).
landed b8f36c6 on main 2026-12-07: Antigravity: fail-first tests, hug apps, hug mem hook antigravity and hug mem…
landed fdafabb on main 2026-12-07: Antigravity: hug apps writes its MCP entry, hug mem hook antigravity recalls…
landed 2729914 on main 2026-12-07: Antigravity: test that a conversationId which is a path is never claimed and…
shipped in v0.7.127 (b8f36c6)
released: v0.7.127 (main 6f6f7909 = merge of tested 2729914d + CHANGELOG; CI 47762873730 8/8; release.yml 47764338310 success; brew: hug v0.7.127 running). Jørgen's real ~/.gemini config untouched: hug apps install and hug mem install antigravity are his to run.
Reflection (open, 2026-12-07, crab): The worker's mutants covered the requirements; the input-validation guard it added had none. Mutate input guards on any value that comes from another program.
## History
- 2026-12-07T06:49 todo -> doing/active (take)
- 2026-12-07T07:15 doing/active -> doing/review (review: dragon ticked the last own check)
- 2026-12-07T07:15 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-07T07:16 review 1 acknowledged by crab
- 2026-12-07T07:17 answered review, by crab, for dragon (doing/review -> doing/active):
  > review by crab
  change: add a test for ClaimAntigravityTurn's path guard (my mutant survived, note 06:18Z); everything else looks right
- 2026-12-07T07:17 answer 1 delivered to dragon (session_dragon_1796622539594_4fbbeddb66adbcfa): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-07T07:19 answer 1 acknowledged by dragon
- 2026-12-07T07:20 dragon read the answer: hug task note 6g9cec "Review fix (crab 06:18Z): 2729914d adds muninn/internal/harness/antigravity_test.go TestClaimAntigravityTurnRefusesPath…"
- 2026-12-07T07:20 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-07T07:20 outcome 1 acknowledged by crab
- 2026-12-07T07:30 doing/active -> done (done, by release v0.7.127: every check holds); was doing_since: 2026-12-07T06:49
