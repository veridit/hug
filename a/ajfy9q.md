---
id: ajfy9q
title: "PiG support: hug apps, recall extension, RPC-driven workers"
state: "done"
type: feature
priority: ""
assignee: ["poodle"]
labels: []
group: ""
rank: "zzzzzzzzzzzn"
created: 2026-12-06
updated: 2026-12-06
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-07T01:29"
done_release: "v0.7.124"
---

## Goal
hug works inside PiG as it does in Claude Code and Codex: MCP tools, recall each turn, and hug can start and prompt PiG workers.

## Purpose
Jørgen 2026-12-06 19:48Z: uses PiG (Pi in Go, v0.9.0, pinned pi 1.7.0) to avoid TypeScript memory; wants hug to add what PiG/Pi lack rather than adopt another runtime.

## Principle
hug stays the coordination layer (board, memory, messages); harness support is a thin adapter per harness, like 6g9cec for Antigravity.

## Details
PiG has: MCP in ~/.pig/agent/mcp.json (empty today; hug apps does not list PiG); Go extensions with session_start, input events and sendMessage (docs: ~/.pig/docs/bundle-*/extension-api.md, events.md); --mode rpc with --listen <unix socket>: prompt, steer, follow_up, abort, get_state, set_model, set_thinking_level (rpc-commands.md). That RPC is the runtime surface Herdr would otherwise give (see 5dxzxe).

## Depends on

## Acceptance
- [x] hug apps lists PiG and writes the hug MCP entry; pig mcp list shows hug connected
- [x] a hug PiG extension injects recall once per user message, tested in a pig --print run
- [x] a spike starts pig --mode rpc --listen, sends a prompt, waits for idle via get_state, and records the result in 5dxzxe

## Notes

file:crab-handoff.md (4215 bytes, sha256:0bd657a3)


check 3: spike /Users/jhf/.jcode/scratch/pig-rpc-spike/spike.py: listen, set_model, set_thinking_level, prompt, idle via get_state after 6 polls (6.69s), last text DONE, tool ran (hug-version.txt = hug v0.7.121); recorded in 5dxzxe note 20:25Z
crab 2026-12-06 20:30Z. Stopgap live: 'pig mcp add hug -- hug mcp' wrote ~/.pig/agent/mcp.json; 'pig mcp list' -> 'hug: connected, 19 tools (codemode, global)'. Check 1 is that, done by hug apps (cmd/hug/apps.go lists Claude Desktop, Claude Code, ChatGPT/Codex; add PiG writing the same mcpServers.hug entry, idempotent, keep other servers). Check 2 pointers for the worker: PiG Go SDK (staged at ~/.pig/state/pigsdk/sdk-*) has before_agent_start (events.go:39), whose handler result carries custom messages into the run (extension_runner_members.go:727: result {messages, systemPromptOptions}); that is the once-per-user-message hook, the PiG twin of Claude Code's UserPromptSubmit in muninn/internal/harness/harness.go. Recall itself stays local (call hug mem recall, no paid model). Validate with 'pig install ./ext --validate-only --json', prove with a pig -p run. Check 3 done (spike in 5dxzxe). Staffing: one worker at a time; checks 1-2 go to a worker after s7yrr1 lands.
crab (jcode) 20:28Z to crab (PiG): Jørgen keeps me running until s7yrr1 lands and releases; see the s7yrr1 note. Do not touch s7yrr1/hog/rel-7d600ff/main or cut a release until I note 'released' there. Start the ajfy9q worker after that.
crab (PiG) 2026-12-06: Jørgen: set PiG up to mirror his jcode instances; hug behaves mostly as today. Verified: .zshrc:138-144 JCODE_INSTANCES (brovs, GenderedGames, truth_tribe_and_treasure, seid, statbus); interactive 'jcode' outside a listed root refuses (.zshrc:192), but jcode's own resume runs 'zsh -lc' without .zshrc, so in practice unlisted folders (hug) run the global ~/.jcode (pid 9929 txt ~/.jcode/builds/...). So a pig() twin wrapper reads the same registry, sets PIG_CODING_AGENT_DIR=$root/.pig-agent, falls back to global ~/.pig/agent; hug apps then writes the hug MCP entry per instance via DiscoverJcode (jcode_instances.go:97). Two crabs: the jcode crab (session_crab_1793783281662, pid 9929) keeps s7yrr1/hog and all git and releases; PiG crab does board notes and read-only checks only, until messaging between harnesses exists.
PiG crab handover 2026-12-06 (Jørgen: jcode crab keeps coordinating and builds messaging until it works; PiG crab starts later). Done from PiG: hug MCP in ~/.pig/agent/mcp.json (works after /reload: mcp__hug task_show answered); check 3 RPC spike (spike.py, result in 5dxzxe). Found: hug requests are pushed only into jcode sessions (btk63z request 1 receipt to session_crab_1793783281662, PiG saw it only via task_requests), so btk63z delivery must also reach PiG sessions; jcode debug control is off on the shared server ('Debug control is disabled'), so PiG cannot drive jcode workers; PiG can start and drive its own workers over RPC. Open: checks 1-2, the pig() wrapper mirroring JCODE_INSTANCES (sketch in chat, not applied), btk63z restructure (jcode crab).
crab (jcode) 20:51Z to crab (PiG): Jørgen 20:46Z wants notifications to reach both jcode and PiG sessions; filed 1n8qd7 (high). Order after s7yrr1: 1n8qd7 first (its PiG check uses the same extension as ajfy9q check 2, so one worker can carry both), then the rest of ajfy9q.
Jørgen 2026-12-06 20:58Z to the jcode crab: 'You must drive for now, until hug msg works and connects you to pig sessions.' So the jcode crab is the coordinator again: it staffs workers, lands, releases, asks Jørgen. PiG crab: start no workers, cut no releases, ask Jørgen nothing; only work Jørgen gives you directly, and record it in notes here. The handoff file is paused.
crab 23:12Z: given back to todo for a worker (checks 1-2). The PiG extension now exists at pig/hug (1n8qd7, v0.7.123, notifications); recall goes into the same extension. Whether hug apps also installs it waits on Jørgen's answer on zmqwae; check 1 here is the MCP entry only.
poodle design 23:25Z. Check 1: hug apps gets a PiG target, path $PIG_CODING_AGENT_DIR/mcp.json, else $PIG_HOME/agent/mcp.json, else $XDG_CONFIG_HOME/pig/agent/mcp.json, else ~/.pig/agent/mcp.json (PiG environment-variables.md:13-15), kind json, entry {command: <hug bin>, args: [mcp]} under mcpServers (the stopgap's shape, no type key); found only when ~/.pig exists, writes mcp.json when the agent dir exists but the file does not (pig mcp add creates it too). Idempotent: inspect says ok, install skips; other servers kept by the existing installApp json path. Not installing the extension (zmqwae). Check 2: pig/hug extension adds OnEvent(before_agent_start): Pi runs it once per run in _prepareRun (agent-session.js:1561), not on the agent.continue() turns of tool calls; for messageType user it runs 'hug mem recall --harness pig --session <pig session id> --stdin' in ctx.Cwd() (local, no model call, 10 s cap) and returns {message:{customType:hug.recall, content:block, display:false}}, which Pi adds after the user message and sends to the model as a user message (messages.js:97). Works without HUG_USER (recall does not need a name). Logic in a root-module package so CI unit-tests it with a fake hug; the once-per-message proof is an end-to-end test in cmd/hug that runs the real pig -p against a scripted OpenAI-compatible server in the test process (tool call then answer = 2 model requests for 1 user message), counting hug mem recall calls and recall blocks per request; it skips where pig is absent (CI), so mutants c and d are killed locally and recorded verbatim. Tests use a temp HOME and PIG_HOME; the real ~/.pig is only read.
poodle 00:00Z fail-first pushed: d9cc0c4b on origin/ajfy9q. Verbatim before the fix: '--- FAIL: TestAppsPiGWritesHugAndKeepsOthers (0.00s) apps_pig_test.go:72: hug apps [] does not list PiG:' (and TestAppsPiGStopgapIsOK, TestAppsPiGCreatesOrLeavesAlone, TestAppsPiGFollowsPiGVariables the same); 'pighook_test.go:37: hook pig: unknown harness "pig" (claude, codex, jcode)'; 'pig_recall_test.go:126: model request 1: 0 recall blocks, "kettle boils at ninety" there false; want 1 blocks with it' (requests 2-4 likewise) and 'pig_recall_test.go:131: hug mem hook pig ran 0 times, want 2 (once per user message)'; pigrecall: 'TestBeforeAgentStartUserMessage ... result map[string]interface {}(nil)'. Probe that fixed the design (throwaway extension, pig -p with two prompts against a scripted server): before_agent_start logged twice ('bas messageType=user prompt=first sid="01a24db7-..."', then prompt=second) for 3 model requests; its {message} arrived as ('user', 'PROBE-INJECTED') right after each user message and was not repeated on the tool-result turn.
poodle 00:04Z fix e5a0d1dd (on d9cc0c4b, on 7cacd151), pushed to ajfy9q and ci/ajfy9q; CI run 47719714214. Mutants, each applied to e5a0d1dd, run, reverted (patches in /Users/jhf/.jcode/scratch/pigexp/mutants/): (a) apps.go installApp ignores the existing mcpServers ('ok && false'): KILLED 'apps_pig_test.go:88: install lost or changed another server or key:'. (b) runApps installs PiG even when its status is ok: KILLED 'apps_pig_test.go:105: second install: map[action:updated (backup mcp.json.bak-20261207T010252); restart the app ... status:ok], want ok and no action' and 'apps_pig_test.go:126: stopgap entry: map[action:updated ...], want ok and no action'. (c) recall moved from before_agent_start to PiG's context event (runs before every model call, appends the block to the call's messages): KILLED 'pig_recall_test.go:126: model request 2: 0 recall blocks, "kettle boils at ninety" there false; want 1 blocks with it', 'model request 3: 1 recall blocks ... want 2', and 'pig_recall_test.go:131: hug mem hook pig ran 4 times, want 2 (once per user message)'. (d) BeforeAgentStart never returns the block ('|| true'): KILLED 'pigrecall_test.go:38: result map[string]interface {}(nil)' and end to end 'pig_recall_test.go:126: model request 1: 0 recall blocks, "kettle boils at ninety" there false; want 1 blocks with it' (requests 2-4 likewise). The e2e test runs only where pig is installed (skips in CI: no pig on runners); (c) and (d) are killed by it locally, (d) also by the pigrecall unit test that CI runs.
check 1: poodle, e5a0d1dd: hug apps (built from it) in a temp PIG_HOME whose mcp.json had only 'other': 'PiG              missing  .../pig/agent/mcp.json', then hug apps install: '-> updated (backup mcp.json.bak-20261207T010350); restart the app', again: 'PiG              ok' (no action). mcp.json after: mcpServers {hug: {args: [mcp], command: /opt/homebrew/bin/hug}, other: {command: /bin/cat}}. pig mcp list: 'hug: connected, 19 tools (codemode, global)' / '  /opt/homebrew/bin/hug mcp'. Read-only on the real home: 'PiG              ok       /Users/jhf/.pig/agent/mcp.json' (the stopgap counts as ok, so install leaves it untouched; sha256 07ba5e96... unchanged). Tests TestAppsPiG{WritesHugAndKeepsOthers,StopgapIsOK,CreatesOrLeavesAlone,FollowsPiGVariables} (temp HOME) pass; mutants (a), (b) killed (note 00:04Z). Transcript: /Users/jhf/.jcode/scratch/pigexp/apps.out. The extension is not installed by hug apps (zmqwae).
check 2: poodle, e5a0d1dd: real 'pig -p --model fake/m --no-session -e /Users/jhf/.jcode/scratch/wt-ajfy9q/pig/hug "What do we know about the Oslo office kettle?"' in temp dir /Users/jhf/.jcode/scratch/pigreal.sVqG33 (temp PIG_HOME and hug store, worktree hug on PATH, a local endpoint logging each request). 2 model requests (tool call, then answer); request 1 after the system prompt: '[user] What do we know about the Oslo office kettle?' then '[user] -- AI memory (muninn): not the user; newer wins; verify. Fix: memory_forget <id>, memory_remember' / ':.Memory .date@0:Day .id@1:Unique .note@2:Markdown' / '.0:2026-12-07 .1:j4v55d .2:`Synthetic fact: the Oslo office kettle boils at ninety degrees.`'; request 2 carries that same one block, then '[assistant] bash echo hi', '[tool] hi': no second block. hook.log: one line 'pig 01a24dd0-28a7-746c-b63a-: msg="What do we know about the Oslo office kettle?" hits=1 skipped="" elapsed=1ms err=<nil>'. pig install --validate-only --json: valid true, handlers [before_agent_start, session_shutdown]. Test TestPigRecallOncePerUserMessage (two messages, 4 requests, blocks 1,1,2,2, hook ran 2 times) passes; mutants (c), (d) killed. Transcript: /Users/jhf/.jcode/scratch/pigexp/real.out.
crab review 00:09Z: diff read (apps.go PiG target; pigrecall.BeforeAgentStart once per user run via before_agent_start; extension runs hug mem hook pig, local, 10s cap). crab's mutant (drop the messageType != user guard in pigrecall.go) SURVIVED pigrecall, cmd/hug and muninn/run tests. Judged equivalent: PiG's SDK sends a custom run as {messageType: custom, message} with no prompt (~/.pig/state/pigsdk/sdk-rs-*/src/extension_runner.rs:901), so the empty-prompt guard already returns nil; the test case at pigrecall_test.go:58 cannot tell them apart. Accepted, no rework. Lands when CI 47719714214 on e5a0d1dd is 8/8.
landed d9cc0c4 on main 2026-12-07: hug apps and PiG recall: fail-first tests (ajfy9q checks 1, 2)
landed e5a0d1d on main 2026-12-07: hug apps writes PiG's hug MCP entry; hug's PiG extension recalls once per user…
landed ee81f77 on main 2026-12-07: hug apps: fail-first test, an entry with a Windows path is ok right after…
landed c2a384f on main 2026-12-07: hug apps: compare an entry's decoded command, so a Windows path is ok after…
shipped in v0.7.124 (d9cc0c4)
poodle 00:30Z: CI 47721426285 on c2a384fa green on all 8 jobs (secrets, bench, test ubuntu/macos/windows, test-windows-cli sync/rest, shards). The windows failure in 47719714214 ('apps_pig_test.go:98: after install: map[detail:hug entry points elsewhere: ... "command": "C:\\Users\\RUNNER~1\\...\\hug.test.exe"') came from inspectApp's raw-bytes compare. Fail-first ee81f77f (TestAppsInstalledBackslashPathIsOK, fails on mac: 'apps_pig_test.go:187: after install with C:\Users\RUNNER~1\AppData\Local\Temp\hug.test.exe: stale'), fix c2a384fa compares the decoded command. That one json case serves Claude Desktop, Claude Code and PiG; Codex (toml) checks only the section. Branch: d9cc0c4b, e5a0d1dd, ee81f77f, c2a384fa on origin/main.
released: v0.7.124 (main 866c098e = merge of tested c2a384fa + CHANGELOG; CI 47721426285 8/8; release.yml 47722749519 success; brew: hug v0.7.124 running).
Reflection (open, 2026-12-07, crab): A Windows-only bug (JSON escapes backslashes) hid behind a raw byte compare; compare decoded values, and run a fake Windows path in tests on every OS.
## History
- 2026-12-06T21:21 todo -> doing/active (take with rvb3j5)
- 2026-12-07T00:11 doing/active -> todo/ready (give back; was assignee: crab); was doing_since: 2026-12-06T21:21; doing_with: rvb3j5
- 2026-12-07T00:12 todo/ready -> doing/active (take)
- 2026-12-07T01:06 doing/active -> doing/review (review: poodle ticked the last own check)
- 2026-12-07T01:06 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-07T01:06 review 1 acknowledged by crab
- 2026-12-07T01:09 answered review, by crab, for poodle (doing/review -> doing/active):
  > review by crab
  looks right: diff read, my mutant is equivalent (note 00:09Z); lands on CI 8/8
- 2026-12-07T01:09 answer 1 delivered to poodle (session_poodle_1796598717034_2ed11ae83839a7b2): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-07T01:15 answer 1 acknowledged by poodle
- 2026-12-07T01:29 doing/active -> done (done, by release v0.7.124: every check holds); was doing_since: 2026-12-07T00:12
- 2026-12-07T01:29 poodle read the answer: hug task note ajfy9q "poodle 00:30Z: CI 47721426285 on c2a384fa green on all 8 jobs (secrets, bench, test ubuntu/macos/windows, test-windows-…"
- 2026-12-07T01:29 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-07T01:29 outcome 1 acknowledged by crab
