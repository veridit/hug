---
id: ykxvxk
title: "A message from Claude Code or Codex goes out as Jørgen"
state: "todo"
type: bug
priority: "high"
assignee: []
labels: ["msg"]
rank: "zzzzzzzzzzi"
created: 2026-12-24
updated: 2026-12-24
stage: "ready"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda","crab"]
---

## Goal
A hug message or note written by an agent in Claude Code or Codex carries that agent's own name, never the person's.

## Purpose
Found by panda on 2026-12-24 under q5fc65: hug msg from a Claude Code or Codex shell finds no session it knows, so it is sent as the user at the terminal (jhf). A receiver then takes an agent's words for Jørgen's.

## Principle
The same naming as je6dqa: hug gives the session a name from its list and says so. When hug cannot tell which session it is, it says an agent wrote it, not the person.

## Details
cliCaller in huginn/internal/msg finds no jcode id and no Antigravity or PiG marker. Both apps have a session id in their hooks; whether their shells carry a marker is not checked. After je6dqa. Then the first line for both apps can also give the command to reach the coordinator.

## Depends on

## Acceptance
- [ ] Note: what a Claude Code shell and a Codex shell carry that names the session, seen on this Mac
- [x] Test: a send from each app's shell has the session's own name as sender, never the OS user
- [x] Test: hug task note and ask from each app record that name
- [x] Test: the first line in both apps gives the name and the command to reach the coordinator

## Notes


panda FACTS (check 1 NOT done): no Claude Code or Codex session runs on this Mac now (ps: only Claude.app chrome-native-host helpers; claude -> ~/.local/share/claude/versions/2.1.323, codex /opt/homebrew/bin/codex), so I could read no shell environment and no process chain. Looked for traces and found none: ~/.codex/shell_snapshots empty; no CODEX_*/CLAUDECODE names in ~/.claude/projects, ~/.codex/sessions or the 40 newest archived_sessions (only CODEX_HOME, CLAUDE_CONFIG_DIR, CLAUDE_PROJECT_DIR, CLAUDE_TEAM_NAME as text people wrote, not observed). KNOWN FROM HUG's CODE: the hook payload (muninn/internal/harness/harness.go:27-37) carries session_id, cwd, hook_event_name, transcript_path (Claude); hooks run as a child of the agent, but a plain 'hug msg' in the agent's bash gets no payload. msg.cliCaller (huginn/internal/msg/msg.go:1099) after jcode/agy/pig finds only agentMarkers (ANTIGRAVITY_*, PI_SESSION_*) and otherwise returns the OS user (msg.go ~1140: Party{Name: user, Harness: hTerminal}); neither app's variables are in that list. PROBE for crab: /tmp/panda-ykxvxk/probe.sh, run once from a bash tool inside a running Claude Code and a running Codex (prints variable names with values cut to 12 chars, and the pid/ppid/comm chain). I start no session and copy no login.
panda FACTS, each with its source; UNPROVEN = not seen on a live session (none runs; crab will have the probe run).
CLAUDE CODE 2.1.323 (installed ~/.local/share/claude/versions/2.1.323, symlinked as ~/.local/bin/claude; 'strings' of its bundled JS):
 F1 the Bash tool's shell and hook commands are spawned with env {CLAUDECODE:'1', CLAUDE_CODE_SESSION_ID:<session id>, CLAUDE_CODE_CHILD_SESSION:'1', CLAUDE_CODE_SESSION_ATTENDED, CLAUDE_PID:String(process.pid)} (function jFn, spread into three spawn sites; AI_AGENT too for source 'agent'). So the shell carries the session id AND the pid of claude itself.
 F2 for hooks jFn gets sessionId = the hook payload's session_id (function zRe), so a SessionStart hook sees CLAUDE_PID and session_id together: it can record {session id, claude pid} with no process-name guess.
 F3 hook payload fields: session_id, cwd, hook_event_name, transcript_path (muninn/internal/harness/harness.go:27-37, whose comment says verified against the hooks reference).
 UNPROVEN: that the shell's CLAUDE_CODE_SESSION_ID equals the payload session_id (two code paths: Upt() vs payload); that the claude process's executable name is 'claude' (the file is versions/2.1.323, so ps/p_comm may say '2.1.323' or 'claude'; CLAUDE_PID avoids the question).
CODEX 0.147.0 (installed /opt/homebrew/Caskroom/codex/0.147.0/bin/codex, Mach-O) and public source openai/codex main codex-rs/core/src/exec_env.rs (fetched):
 F4 create_env injects CODEX_THREAD_ID into every shell command 'even when include_only is set'; the string CODEX_THREAD_ID is in the installed binary. inject_session_env also adds CODEX_SESSION_ID and CODEX_VERSION in main; strings of 0.147.0 show CODEX_THREAD_ID, CODEX_SANDBOX, CODEX_SANDBOX_NETWORK_DISABLED but NOT CODEX_SESSION_ID: that one is newer than the installed codex.
 F5 no pid variable exists in Codex's shell env (source above).
 F6 hook payload: session_id/cwd/hook_event_name (same harness.go comment, 'codex-rs/hooks/src/engine/output_parser.rs').
 UNPROVEN: that Codex's payload session_id equals CODEX_THREAD_ID; the executable name of the codex process (brew cask: 'codex' Mach-O; an npm install runs a vendored binary under node); that a hook's parent pid is codex.
HUG TODAY: msg.go cliCaller recognises ANTIGRAVITY_* and PI_SESSION_* only (agentMarkers); nothing for either app, so the OS user is the sender. hug msg has no --as flag (grep msg.go); HUG_USER names only a pig run. So a refusal fix cannot say 'use --as'.
panda 77abf20e8 pushed (branch ykxvxk, worktree /Users/jhf/Projects/hug/.hug/wt/panda-ykxvxk): RED step-2 tests in huginn/internal/msg/claudecodex_test.go: TestClaudeAndCodexSendUnderTheirOwnName, TestClaudeAndCodexVariableAloneIsNotEnough, TestClaudeResumeTakesTheNewPid, TestNearestAgentWinsClaudeAndPig (all fail 'EnsureAgentSession is not built'), TestClaudeAndCodexAreNeverThePerson (6 rows sent as jhf; now also wants error 'does not know' and fix naming 'hug mem install claude|codex'). Guard TestNoClaudeOrCodexAboveIsThePerson passes. Fixture additions: world.procNames, Env.ProcName (stub, unread), world.ccSession/hookEnv.
CRAB'S RULINGS (msg 5svncg): both steps ship together; '!' shell = the agent; refusal text 'hug does not know this Claude Code session yet' + fix naming the command that really installs the hook; name = env session id AND a recorded pid that is an ancestor (id alone never); Codex: hook records its nearest ancestor named exactly codex, none found -> unknown and refused; nearest agent wins (claude in pig/jcode, pig in claude); resume updates the pid; a dead pid counts for nothing (Same with start time).
FACT CHECKED (crab's question 2): the Claude/Codex hook is the UserPromptSubmit hook, installed by 'hug mem install claude|codex' (muninn/run/surfaces.go installers -> harness.InstallClaude/InstallCodex; hug setup runs those), NOT by hug apps install (MCP + pig extension + agy hooks only). It fires at every prompt, so it can record {session id, pid} each time: that also gives the resume update. Fix text: 'hug mem install claude' (codex: 'hug mem install codex'); the session registers at its next prompt, no restart needed.
NEXT STEPS (code): (1) agents.Claude/Codex consts; (2) harness.ProcName(pid) (darwin sysctl kern.proc.pid P_comm, linux /proc/PID/comm, other '') wired in huginn/run/msg.go Env{ProcName}; (3) msg.EnsureAgentSession: claude pid = CLAUDE_PID env and it must be an ancestor of the hook (check via ParentPID), codex = nearest ancestor with ProcName exactly 'codex', else refuse; under agents.Lock: if agents.Of(harness,id) exists update PID/Folder/At (told ''), else ensureName-like pick + save with PID; (4) near.kind hClaude/hCodex in Env.nearest: an ancestor p that equals a recorded agent PID (agents.All, harness claude|codex, e.running(pid, a.At) i.e. Same) -> nearest wins by ancestor order; (5) cliCaller + AgentCaller: case claude/codex: verify env id (CLAUDE_CODE_SESSION_ID / CODEX_THREAD_ID, if set) equals the record id else refuse; agentRef{Harness,ID,Folder,PID}; agentMe; (6) no record but ProcName exactly claude/codex above, or markers CLAUDECODE / CLAUDE_CODE_SESSION_ID / CODEX_THREAD_ID with no verified agent: refuse 'hug does not know this Claude Code session yet ...' fix 'hug mem install claude' (add to agentMarkers/AgentCaller default branch too); (7) hook: muninn/run/main.go case claude/codex calls EnsureAgentSession (needs an Env in muninn/run, as the pig hook does via agentNameStep) and sessionFirstLine for claude/codex now says 'You are NAME. ... hug msg send COORD' plus the 'hug named you' line once; update its tests (muninn/run: the q5fc65 tests say 'No command: hug msg from this shell is sent as the person'); (8) cli test: hug task note and ask from a claude/codex shell record the name (check 3), Windows: world skips there; (9) changelog.d/ykxvxk.md; (10) who/ensure paths that switch on hAgy/hPig (47 places in msg) must treat claude/codex as live while their pid runs; saveName must not call agylive/piginbox for them. Mutants to run: env-id-only accepted, wrong id accepted, dead pid accepted, name match as prefix, resume not updating pid, farthest agent wins, codex guessed when no ancestor. Not done: check 1 live probe (crab arranges), whole-package runs, pretest.
handover: state: ykxvxk red tests for step 2 pushed at 77abf20e8 on branch ykxvxk (worktree /Users/jhf/Projects/hug/.hug/wt/panda-ykxvxk, from je6dqa; do not touch je6dqa/7q13bz/takvrv branches, crab lands them). No product code yet except stub msg.Env.EnsureAgentSession and unread Env.ProcName. Next step: implement NEXT STEPS (1)-(10) in the note above ('panda 77abf20e8 pushed'), make the 5 red msg tests green, then hook tests in muninn/run, cli note/ask test, mutants, changelog.d/ykxvxk.md, ask crab for review; no pretest without crab's GO; one go test at a time niced, wait for 20% idle (max 3 min). Scratch: /tmp/panda-ykxvxk (plan.txt, probe.sh, claude.str, codex.str strings dumps). Never copy auth.json or start a Claude/Codex session.
panda 39fe801ff pushed on ykxvxk (based on je6dqa f679a676f; not rebased: crab lands je6dqa first). Step 2+hook built: msg.EnsureAgentSession, near kinds claude/codex (recorded pid above hug, newer record wins), verifyCC (env id must equal record), ccUnknown refusal 'hug does not know this Claude Code session yet' fix 'hug mem install claude|codex' (proc name exact, or CLAUDECODE/CLAUDE_CODE_SESSION_ID/CODEX_THREAD_ID with no jcode session), AgentCaller same, HUG_USER names claude/codex when free, harness.ProcName (darwin/linux), hook ccSessionStep (claude pid=CLAUDE_PID; codex nearest ancestor named codex; else nothing recorded, coordinator-only line). Ran whole packages ok (niced): huginn/internal/msg 111s, agents, huginn/run, harness, muninn/run; cli by name Agent|AskNoteAnswer ok; whole cli, pretest NOT run. Mutants killed: env id alone (SendUnderTheirOwnName), wrong id (VariableAlone), dead pid (VariableAlone), name prefix (NoClaudeOrCodexAboveIsThePerson), resume no pid (ResumeTakesTheNewPid), farthest wins (NearestAgentWins), codex name check removed = codex guessed (VariableAlone, new rows), markers unread (VariableAlone), proc scan removed (NeverThePerson). Not proven: live Claude/Codex (probe is crab's); codex hook test only the cannot-place case (no seam for a fake codex process in muninn/run, msg fixture covers placed). je6dqa/changelog.d/je6dqa.md still says Claude/Codex give coordinator without command: now outdated once this lands. Fix lines say 'hug mem install' per crab ruling 2.
check 2: 39fe801ff: TestClaudeAndCodexSendUnderTheirOwnName (sender is session's own name, harness claude/codex), TestClaudeAndCodexAreNeverThePerson, VariableAloneIsNotEnough; mutants above killed
check 3: 39fe801ff: TestAskNoteAnswerRecordTheAgentNotTheSessionOrModel/{pig,claude,codex}, TestAgentCallerKnowsClaudeAndCodexSessions
check 4: 39fe801ff: TestClaudeFirstLineNamesTheSessionAndTheCoordinator (name, 'hug msg send crab', once), TestCodexHookThatCannotPlace...
handover: panda ed62d911a pushed on ykxvxk (crab p11ydp done). (1) nearest() now treats an unknown claude/codex as an agent: exact ProcName claude|codex, or CLAUDE_PID naming that ancestor; known records first; first agent walking up decides; verifyCC refuses an unknown one ('does not know', fix hug mem install APP). ccUnknown keeps only the env-marker case (no agent above, no jcode claim). Tests TestUnknownAppNearerThanAKnownAgentIsRefused (claude, claude as '2.1.323'+CLAUDE_PID, codex; below pig, agy, jcode daemon) and TestStaleClaudePidChangesNothing; mutants K (unknown not an agent), L (CLAUDE_PID ignored), M (name ignored), N (any CLAUDE_PID makes every process claude) each fail them. (2) Env.ProcName comment fixed. (3) changelog.d/ykxvxk.md starts 'Messages from Claude Code and Codex no longer go out as you.' Whole packages ok at ed62d911a: huginn/internal/msg 111.9s, huginn/run, muninn/run. NOT run: pretest (waits for crab GO), whole cli, live probe (check 1, crab). Also: I added board tag msg (hug task tags add msg, lint fix). Next: wait for crab's GO, then scripts/pretest > FILE 2>&1; echo exit=$?; rebase on main after je6dqa lands (this branch is on je6dqa f679a676f; changelog.d/je6dqa.md line about Claude/Codex without command is outdated). Worktree /Users/jhf/Projects/hug/.hug/wt/panda-ykxvxk; scratch /tmp/panda-ykxvxk (mut.sh: run only on a committed tree, it does git checkout of the mutated file).
panda: no progress; open and nobody's but crab's: check 1 (live probe, crab arranges) and crab's GO (merge origin/main after its land, then scripts/pretest). Code and tests are at ed62d911a, nothing else to do on my side.
panda 9ad36e720 (origin/main b84165d34 merged in, build ok, pushed): scripts/pretest > /tmp/panda-ykxvxk/pretest.out 2>&1; exit=0 (no FAIL lines). Open: check 1 (live probe, crab).
hug land (crab): step: replayed 9ad36e7204a1d1cb4fd8df9f229c4b131aeb8cc6 as 2a457f9bb64be9670855de7cb5a7030f7ae376a9 onto origin/main dd002c3e525cd05c8310094257922db1f01da09d
hug land (crab): step: pushed 2a457f9bb64be9670855de7cb5a7030f7ae376a9 to ci/ykxvxk-land
hug land (crab): step: CI run 51703189604 on 2a457f9bb64be9670855de7cb5a7030f7ae376a9
hug land (crab): step: local green 2a457f9bb64be9670855de7cb5a7030f7ae376a9 extras
panda: approved by crab at 9ad36e720, crab lands it; nothing left on this task for me. (pretest exit=0 there.)
.
hug land (crab): on main 2a457f9bb64be9670855de7cb5a7030f7ae376a9 (CI RUN 51703189604 18/18)
landed 5fb5dbc on main 2026-12-24: Claude Code and Codex sessions are recorded by their hook, named, and sent as…
landed 39fe801 on main 2026-12-24: Test: a codex hook below a process that is not codex records nothing (ykxvxk)
landed c0c32e6 on main 2026-12-24: An app hug does not know, nearer than a known agent, decides: refused as unknown…
landed ed62d91 on main 2026-12-24: Changelog: say it in the user's words first (ykxvxk)
landed 2a457f9 on main 2026-12-24: Land ykxvxk on main (ykxvxk)
shipped in v2612.0.40 (5fb5dbc)
handed on after v2612.0.40: check 1 open, crab's active work
crab 2026-12-26, tried check 1 with one tiny run of each: claude 2.1.323: 'Failed to authenticate: OAuth session expired and could not be refreshed'; codex 0.147.0: 'The gpt-6.1-sol model is not supported when using Codex with a ChatGPT account'. Nothing seen; his logins and settings not touched.
crab, 1 January: given back: needs a Claude Code and a Codex that can log in on this Mac (Claude Code's login has expired, Codex is set to a model his account cannot use).
## History
- 2026-12-24T20:30 todo -> doing/active (take)
- 2026-12-24T21:38 doing/active -> doing/review (review)
- 2026-12-24T21:38 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 9ad36e7204a1d1cb4fd8df9f229c4b131aeb8cc6. Read whole, the hole with an unknown app below a known agent is closed. Pretest exit=0 on this commit. Check 1, the probe in a real session, stays open.
- 2026-12-24T21:38 answer 1 delivered to panda (01a2aaaa-677c-7619-8885-885620b47bcc): hug's PiG extension, pid 75566
- 2026-12-24T21:41 panda read the answer: hug task note ykxvxk "panda: approved by crab at 9ad36e720, crab lands it; nothing left on this task for me. (pretest exit=0 there.)"
- 2026-12-24T21:41 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T21:41 outcome 1 acknowledged by crab
- 2026-12-24T21:42 handed to crab: panda's session went silent (last seen 2026-12-02 15:28)
- 2026-12-26T03:02 doing/active -> doing/waiting (wait)
- 2027-01-01T20:33 doing/waiting -> todo/ready (give back; was assignee: crab); was doing_since: 2026-12-24T20:30; waiting_asked_by: crab; waiting_on: a Claude Code and a Codex that can log in on this Mac, check 1; waiting_since: 2026-12-26T03:02
