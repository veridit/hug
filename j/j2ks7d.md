---
id: j2ks7d
title: "hug msg in Antigravity: sandbox can't reach agy, unsandboxed looks like jhf"
state: "doing"
type: bug
priority: "high"
assignee: ["bird"]
labels: []
rank: "zzzzzzzzzzzu"
created: 2026-12-09
updated: 2026-12-09
doing_since: "2026-12-09T13:52"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
An agent in Antigravity can send hug msg as itself, sandboxed or not, and hug never names it as the person at the terminal.

## Purpose
Jørgen 2026-12-09 12:03Z relayed an agy agent: in the default sandbox hug msg finds the conversation but cannot dial the agy server; unsandboxed, it is jhf.

## Principle
Verify the caller, never guess: when hug cannot verify an agent it refuses with a fix: line that works; it never falls back to the person.

## Details
Verbatim from the agy agent (seid-lang, 2026-12-09): 'inside the default sandbox hug msg detects the agy conversation ID f78bf129-... via env/ancestry but cannot dial localhost:60740, while unsandboxed runs execute via an external helper without that ancestry so hug msg identifies the caller as jhf at a terminal — so I avoided sending via hug msg not to spoof you.' Code: huginn/internal/msg/agents.go verifyAgy (:140, :154) needs ANTIGRAVITY_LS_ADDRESS and the agy process ancestry. grw097 (v0.7.137) shipped agy nicknames; bonehound's live check owl2 ran outside the default sandbox. Questions for the design: what the sandbox allows (files? a unix socket? the transcript dir?), and how an unsandboxed helper run can be recognised as agy's (env ANTIGRAVITY_* present but no agy ancestor: refuse, never the person).

## Depends on

## Acceptance
- [ ] Reproduced with a scratch agy in its default sandbox: hug msg send fails today; after the fix it sends as the conversation's nickname (note with transcript)
- [ ] An unsandboxed agy run (external helper, no agy ancestor, ANTIGRAVITY_* set) is never identified as the person: it is verified as the agent or refused with a working fix: line (test)
- [ ] Jørgen sends hug msg from Antigravity once after release (person check)

## Notes


crab 12:56Z, from jhf's live agy in seid-lang (2 screenshots): three seams. (1) MCP path: agy's hug mcp msg_* fail 'no session of the jcode daemon that runs this hug mcp ... has this msg_who call open' (the MCP caller check knows only jcode). (2) sandboxed CLI: 'dial tcp [::1]:60740: connect: operation not permitted'. (3) unsandboxed CLI: outer helper, hug sees 'you are jhf at a terminal'. All three in scope; bird told. PiG side (same session): pig 74549 in seid-lang started 2026-12-08 11:27 local, before hug's PiG extension was installed (~/.pig/agent/hug created 12-08 23:06; settings.json loads pig-extension/985c686099a8); ~/.pig/agent/hug/runs is empty, so no pig run has the extension: PiG needs a restart, not a fix.
bird 13:20Z j2ks7d DESIGN (for crab's ruling; no production code yet). Repro with my own scratch agy 1.5.27 (HOME=/Users/jhf/.jcode/scratch/j2ks7d/home, hug built from origin/main 1e4c8e3f, hooks + MCP pointed at it; scripts run.sh, runi.sh, proj/probe.sh; outputs proj/out-*.txt, repro-r2.txt there). All three of jhf's seams reproduce VERBATIM in one resumed conversation (agy --conversation=afdfd2ac-899f-4359-bcdc-775d562852e8 -i, default permissions, as jhf runs it):
  sandboxed `hug msg name owl`: 'hug msg: Antigravity conversation afdfd2ac-... is not verified by its server: its Antigravity server at localhost:55990 did not answer: Post "http://localhost:55990/product.v1.ConversationService/GetConversation": dial tcp [::1]:55990: connect: operation not permitted'
  BypassSandbox true `hug msg name owl`: 'hug msg: you are jhf at a terminal: a person's name is the OS user; hug msg name names an Antigravity or PiG agent'
  MCP msg_name: 'no session of the jcode daemon that runs this hug mcp (pid 59615, 59625, 59633, 59634, 59636, ...) has this msg_name call open' (59636 = the agy).

PROBE FACTS
P1 No external helper. In every mode (agy -p, -i; --sandbox or the default permission mode; BypassSandbox false or true) the run_command shell's parent is agy itself: out-r1-bp.txt ancestry '27674 4204 bash probe.sh' / '4204 4202 agy --conversation=afdfd2ac... -i'; lsof: agy owns the LS port. Hooks' parent is agy too (evidence.txt 'pid 60133 ppid 59636'). The agy agent's 'external helper' was its reading of hug's 'terminal' answer.
P2 Stale record. The binding hug's hook writes (agylive.Seen, agyPid = hook's parent) still names the agy that STARTED the conversation: scratch afdfd2ac.json agyPid 54154 (dead) while agy 59636 runs it; jhf's f78bf129...json agyPid 95717 (not running) while agy 55482 (agy --conversation=f78bf129..., started 12:10 local) runs it. agy fires NO SessionStart on --conversation resume: hook events in r2 were PreInvocation, PostToolUse, Stop only (each payload has conversationId, cwd, transcriptPath).
P3 Sandbox (BypassSandbox false): direct TCP to localhost:LS 'connect: operation not permitted' (curl exit 7, nc exit 1); its HTTP proxy (HTTP_PROXY=127.0.0.1:N) answers '403 Port 54724 not allowed for HTTP'; hug's data dir is neither readable nor writable ('ls .../Library/Application Support/muninn/antigravity/live: Operation not permitted', 'touch .../muninn/new-17277: Operation not permitted'); readable: the transcript by full path; works: lsof (listener = agy), sysctl ancestry (hug reached verifyAgy); denied: /bin/ps. Env in both modes: ANTIGRAVITY_AGENT=1, _CONVERSATION_ID, _LS_ADDRESS, _CSRF_TOKEN, _APP_DATA_DIR, _AGENTAPI_EXE, _SOURCE_METADATA (holds the toolCall id and its argumentsJson incl. BypassSandbox), _TRAJECTORY_ID, _PROJECT_ID.
P4 Bypass in a FRESH conversation works today: out-i2-bp.txt 'hug msg: this Antigravity conversation (afdfd2ac-...) has no name ... fix: hug msg name NICK'. It fails only after resume (P2).

CAUSES (file:line on origin/main 1e4c8e3f)
C1 seam 3 (bypass = jhf): nearest (huginn/internal/msg/agents.go:99-104) asks the LS listener only when the binding has NO pid; a dead recorded pid wins, so the live agy above hug is not a harness. cliCaller (msg.go:822-842) then, with no JCODE_SESSION_ID, returns the OS user at a terminal although ANTIGRAVITY_* is set: the spoof.
C2 seam 1 (MCP): mcpCaller (mcp.go:225) -> nearest(anc,"","") knows agy pids only from bindings (agents.go:94-98); mcpAgents (agents.go:741-742) skips b.AgyPID != n.pid. Dead pid -> falls into the jcode branch (mcp.go:241-268) and its jcode-only error.
C3 the record never heals: the hook records the agy at SessionStart, or at PreInvocation only when !agentSeen (muninn/run/main.go:985); agentSeen (muninn/run/agentname.go:12-14) is 'AgyPID > 0', never 'that agy runs'. verifyAgy refreshes it only when the pid is 0 (agents.go:179-181).
C4 seam 2 (sandbox): verifyAgy's server check (agents.go:157-161 -> agylive.Check, agylive.go:300 http.Client) cannot dial out of agy's sandbox, and its reason says 'did not answer' with fix 'hug msg from that conversation's own shell', which the agent already is. (It got that far only because the sandbox hides the data dir: agylive.Load fails, so nearest used the listener, agents.go:100-103.)

FIX
F1 (C1, C2) the live agy decides, the record is a hint: for a claimed conversation, its recorded agy counts only if it runs and is an ancestor; else the process listening on the claimed server (lsof, as today for unseen ones) must be the ancestor (nearest + verifyAgy). verifyAgy re-records (Seen) whenever the verified agy differs from the record.
F2 (C3) the hook records the agy whenever the record differs from its parent (Seen is a no-op when unchanged, agylive.go:64): PreInvocation precedes every model call (r2 events), so a resumed conversation is re-recorded before its first tool call.
F3 (C2) MCP without a fresh record: when no ancestor of hug mcp is a recorded agy, the candidates are the bindings whose transcript (written within the hour) has this tool call open with these args (file reads first), accepted only if its server's listener (lsof on its LSAddress, one per candidate) is an ancestor of hug mcp. Several -> refused as today. Its error names Antigravity, not jcode, when an ancestor is agy.
F4 (C4) sandbox: agylive.Check reports Blocked when the dial fails with EPERM/EACCES (the OS refused, not the server). verifyAgy then refuses: 'hug msg runs in Antigravity's sandbox, which lets it reach neither agy's server (localhost:P: connect: operation not permitted) nor hug's data, so hug cannot verify or record this conversation; nothing was done' / 'fix: run the same command again with BypassSandbox: true'. Not verifying in the sandbox: even verified, name/send/inbox need hug's data dir, which the sandbox denies (P3). The fix works once F1 holds (P1, P4). Env.DialAgy (nil = net.Dialer) so tests can make the dial EPERM.
F5 (principle) never the person with an agent marker: in cliCaller, when no harness ancestor is found and the environment has any ANTIGRAVITY_* variable, or PI_SESSION_ID / PI_SESSION_FILE (JCODE_SESSION_ID is refused already, msg.go:844-857), refuse: 'this hug msg runs with ANTIGRAVITY_CONVERSATION_ID=C (an Antigravity agent's shell), but no agy hug can find started it, so hug cannot verify who sends; it never sends as USER' / 'fix: hug msg from that conversation's own run_command (in its sandbox: BypassSandbox true)'.
je6dqa (crab 13:16Z): the stable per-conversation key is agentRef.ID = ANTIGRAVITY conversation id (PiG: PI session id), the same in all three paths: MCP (binding.Conversation of the open call), unsandboxed CLI (claim verified via F1), sandboxed CLI (claim known, refused by F4 before any write). je6dqa binds its name to (harness, ID) through agents.Of / nameAgent, unchanged here.
OUT OF SCOPE, question: hug task take/AgentCaller (agents.go:668-691) with markers but unverifiable returns ok=false and take proceeds as today (model/HUG_USER). F1 fixes its stale-pid case; refusing there too = F5 for hug task. Include, or leave to je6dqa?

TESTS, fail-first (huginn/internal/msg, fixture agents_fixture_test.go; resume = the agy pid dies, a new agy pid becomes the shell's parent and its server's listener, the binding keeps the old pid)
T1 TestAgyResumedConversationIsItself (seam 3): hug msg name owl from the resumed agy's shell names owl, binding then records the new agy. Today: 'you are USER at a terminal'.
T2 TestMCPFromResumedAgyConversation (seam 1): msg_name owl over a hug mcp under the new agy names owl; a second resumed conversation under a different agy with the same open call is not picked (listener must be an ancestor). Today: the jcode error.
T3 TestAgySandboxRefusedWithBypassFix (seam 2): DialAgy returns EPERM -> exit 1, problem names the sandbox, fix contains 'BypassSandbox: true', nothing named or filed; guard: a server that is gone (ECONNREFUSED) still gets the old reasons.
T4 TestAgentMarkersNeverThePerson: full ANTIGRAVITY_* claim whose listener is not an ancestor, ANTIGRAVITY_AGENT=1 alone, PI_SESSION_ID alone: each refused, never harness terminal; guard: no markers -> still the person.
T5 muninn/run TestAgyHookRecordsResumedAgy: a binding with a dead pid; a PreInvocation hook records os.Getppid(). Today unchanged.
MUTANTS (go test -overlay, each killed by a named test): m1 nearest trusts a dead recorded pid (T1); m2 verifyAgy trusts the recorded pid only (T1); m3 verifyAgy does not re-record (T1 binding assert); m4 hook keeps 'AgyPID > 0' (T5); m5 F3 accepts a candidate whose listener is not an ancestor (T2); m6 EPERM not classified Blocked (T3); m7 any dial error Blocked (T3 guard); m8 marker refusal removed (T4); m9 markers = ANTIGRAVITY_CONVERSATION_ID only (T4 AGENT-only); m10 PI markers ignored (T4); m11 marker refusal with no markers (T4 guard).
CHANGELOG Unreleased: 'hug msg in Antigravity: a resumed conversation is itself again (was: you at a terminal, or msg_* refused naming jcode); in agy's sandbox hug msg says to rerun it with BypassSandbox: true; with an agent's variables and no agent above it, hug msg refuses instead of sending as you (j2ks7d).'
LIVE (step 5): scratch agy, resumed conversation, default permissions: sandboxed name -> the BypassSandbox refusal; then BypassSandbox true -> named; MCP msg_name -> named; a send arrives as the nickname.
crab ruling 13:18Z on bird's 13:17Z design: approved F1-F5. Cause: the binding keeps the agy pid that started the conversation; agy fires no SessionStart on resume and the hook skips once a pid is recorded (muninn/run/main.go:985, agentname.go:12), so nearest() trusts a dead pid (agents.go:99-104). F1/F2 live agy decides, record re-recorded (test: jhf's resumed case). F3 MCP finds the conversation (works from inside the sandbox). F4 sandbox refusal: first fix the MCP tool (msg_send etc.), then 'run again with BypassSandbox: true'; both verified live. F5 applies to hug task take/ask/answer/note too: an agent marker with no verified harness is refused, never the person or the model name. je6dqa key: conversation id / PiG session id.
bird 13:40Z fail-first: commit e30ab7c0 (tests + only the unused seam msg.Env.DialAgy) on j2ks7d + ci/j2ks7d, CI run 48311294953 failure on exactly the new tests: ubuntu/macos '--- FAIL' TestAgyResumedConversationIsItself (agents_resume_test.go:52 'hug msg name owl: exit 1, want named owl'), TestMCPFromResumedAgyConversation (:76 'want named owl'), TestAgySandboxRefusedWithBypassFix (:97 'want refused saying sandbox, exit 0'), TestAgentMarkersNeverThePerson (:135 'ANTIGRAVITY_AGENT alone: sent as the person, want refused (exit 0)', 5 cases; :140 '5 commits on hug/messages after a refusal'), TestAgentsRefuseUnverifiedAgentMarkers (huginn/run msg_test.go:35 'Caller ok false err <nil>'), TestAgyHookRecordsResumedAgy (muninn/run agentname_test.go:102 'recorded ... AgyPID:99999999'), TestUnverifiedAgentRefusedByTaskCommands (cli takeagent_test.go:183 'hug task take with an unverified agent: ... exit 0', :187 'refused take assigned de9f7k to "gemini-4"'); windows: TestAgentsRefuseUnverifiedAgentMarkers (msg tests skip there); test-windows-cli (rest): TestUnverifiedAgentRefusedByTaskCommands only. No other FAIL lines in the 4 logs (scratch/j2ks7d/ci-ff-*.log).
bird 14:22Z fix f6a629a15f21c81489c5edc78e7fa90c814e3773 on j2ks7d + ci/j2ks7d (Model: claude-opus-5-5/high). Local: GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19 go test -count=1 ./... no FAIL lines. Mutants (go test -overlay, scratch/j2ks7d/mutants.py, mutants.out): 19/19 KILLED, e.g. m1_nearest_record KILLED by TestAgyResumedConversationIsItself 'agents_resume_test.go:52: hug msg name owl: exit 1, want named owl'; m4_hook_seen_any KILLED by TestAgyHookRecordsResumedAgy; m7/m8/m9 KILLED by TestAgySandboxRefusedWithBypassFix (:158 'want refused saying sandbox', :170 'server quit (connection refused): want refused, not as the sandbox'); m10-m13 by TestAgentMarkersNeverThePerson; m14 by TestAgentsRefuseUnverifiedAgentMarkers; m15/m16 by TestAgentCallerRefusesUnverifiedAgy; m17/m18 by TestUnverifiedAgentRefusedByTaskCommands; m19 by T1 ':67 alice's who after owl's second resume'; m21_mcp_any_agy by TestMCPFromResumedAgyConversation. Design change vs note: hug mcp has no ANTIGRAVITY_* so cannot ask a server; it finds a resumed conversation through the hook's PreInvocation re-record (agentSeen now compares the pid), so T2 now models that hook step (agylive.Seen) and mcpAgents keeps main's logic (returns n too). Existing TestAgyHookDeliversAcknowledgesAndCatchesUp adapted to F5: SessionStart hook before take; wolf asks from its own shell; its agy quits (record to a dead pid) before jhf answers from a terminal.
## History
- 2026-12-09T13:52 todo -> doing/active (take)
