---
id: 0stvf7
title: "A pig started by hand shows hug's widget too"
state: "done"
type: bug
priority: ""
assignee: ["sheep"]
labels: ["team"]
rank: "zzzzzzzzzzzd"
created: 2026-12-25
updated: 2026-12-25
budget: "5.00"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["sheep"]
done_at: "2026-12-25T21:04"
done_release: "v2612.1.1"
---

## Goal
Every pig session in a hug project shows its name, task and context at the bottom, also one started with plain pig.

## Purpose
Jørgen 2026-12-25 23:06Z, with a picture of his own pig in this project: 'I don't see any hug information i.e. header/footer? Didn't you write that?' The extension is loaded, and hug calls the session kite, but pig/hug/extension.go draws only when HUG_USER is set (piginbox.TeamMember), which hug team run does and plain pig does not. r7pveh's goal says each PiG session.

## Principle
Drawing only: the name hug already gave the session is used for the title, status line and widget. The rules for team members (compaction at 256k, pokes, handover) stay with HUG_USER. With no task: one line, name and project. Nothing outside a folder with a hug board. His usage-pace extension draws its own status line and /usage: do not draw usage, and do not touch its line.

## Depends on

## Acceptance
- [x] Test: a session without HUG_USER, named by hug, gets title, status and widget; one without a name or a board gets none
- [x] Test: that session is not compacted, poked or restarted as a team member
- [x] Live: plain pig in this project with usage-pace loaded shows both lines (capture in a note)

## Sessions
- 2026-12-25T19:11 session pig:01a2af71-74b9-7765-b592-19a7652d3592 by sheep from pig:hug-base-engineer-975b6a9b

## Reviews
- 2026-12-25T19:22 review 1 by crab: comment none, findings unknown, model unknown, session jcode:session_crab_1793783281662_44ffaee927a8a9d5, context separate
- 2026-12-25T19:24 review 2 by crab: approve 39da51b9e4d62877c6e888f847735a68a961e69a, findings unknown, model unknown, session jcode:session_crab_1793783281662_44ffaee927a8a9d5, context separate

## Notes


check 1: 1029bd2d3: TestShownNameOfAPlainSession, TestBoardRootIsFoundFromAFolderBelow, TestPlainSessionWidgetIsOneLineWithoutATask (huginn/piginbox/shown_test.go), red first at 8670ee683 (undefined Shown/BoardRoot/Project). Mutants killed: no board guard -> 'named, but no board: Shown = kite'; plain treated as member -> 'Shown = kite, true; want false'; no one-line gate -> 'got [kite, no task taken]'.
check 2: Gates untouched: compaction, restart, idle, poke (agent_end after showWho, turn_start) still follow piginbox.TeamMember/HUG_USER; a session shown by hand only reaches redraw() at agent_end then returns. TestShownNameOfAPlainSession asserts TeamMember is false for it and Shown's member=false. Not an extension-level test: pig/hug has no test harness (sdk not available here).
1029bd2d3 + changelog fragment, branch 0stvf7 pushed (from origin/main 3517f2fa8). Design per crab a8yyxt: shown name = HUG_USER else run name from agentDir/hug/runs/PID.json (one file read, no process, no timer) only inside BoardRoot (.hug/tasks, found once per session); looked at load, run start (after the recall hook that names the session), agent_end, tool_result; stops once found. Team lines/coordinator ask only for members. Ran: go test ./huginn/piginbox ./internal/repocheck ok; _pigext copy regenerated. Type-checked extension.go against a stub sdk in ~/.jcode/scratch/sheep-0stvf7 (real sdk not on this machine): only my stub's OnSessionShutdown signature complained. OPEN: check 3 (live, plain pig + usage-pace) NOT done: needs a pig loading this extension; cannot build it here.
check 3: Live at 2829e1939 (tmux -L sheep-0stvf7, pig -ne -e worktree/pig/hug -e usage-pace, HUG_HOME scratch, PI_/HUG_/JCODE_ env unset, no HUG_USER). 1) at load, new session: no hug line (the session has no name yet). 2) after one message: widget line '🐤 wren · deepseek-flash · hug · ctx 4k/1.0M' above the editor and status '🐤 wren Claude 7d ▲ 35%/70%t · GPT 7d ...' (usage-pace's text kept after ours). The name shows only after the first message: hug's hook names the session at the first prompt. 3) folder without a board, after a message: no widget, no hug status (agents record badger/droid exists, still nothing shown). 4) resumed (--session ID): widget and status at load, no message sent. First run (before the PI_SESSION_ID fix in my test env) failed with 'PI_SESSION_ID names X but the pig run is Y' from my own shell's env, not a code fault.
2829e1939 after crab n86q8p: red tests 'a hand-started pig's name is the agents record of its session' (shown_test.go + huginn/agents/piginbox_shape_test.go: DataDir equals datadir.Dir on 3 env branches; record shape written by agents.Save found by piginbox.AgentName) committed red first. Fix: piginbox.Shown(getenv, agentDir, dataDir, pid, sid, board) reads runs/PID name else the newest pig record of the session in DATA/agents; DataDir repeats datadir.Dir. Extension reads again at load, before_agent_start (also after the recall hook), agent_end, and when the session id first becomes known in the existing 1 s watch (no new timer), not at tool_result. Mutants: any harness, other id -> killed; oldest wins survived the first test, so TestAgentNameTakesTheNewestRecord was added and kills it. go test ./huginn/piginbox ./huginn/agents ./internal/repocheck ok. Debug logging used in the live run was removed (git status clean). Side effect to know: the live sessions wrote 4 pig session files (wren, kite, owl, badger...) into ~/.pig/agent/sessions/--Users-jhf-Projects-hug-- ; hug records went to my scratch HUG_HOME. I once started pig -c by mistake (it resumed the newest session of that folder, sent nothing, killed at once).
Review CHANGES answered at 39da51b9e4d62877c6e888f847735a68a961e69a: red test TestUnnamedSessionInABoardDrawsTheLineWithoutAName at ce3d3e976 (got [] want 'hug · deepseek-flash · hug · ctx 4k/1.0M'); fix: SelfLines with no name and a project draws that line; extension draws it when the session has a board but no name (nothing asked of hug, no title, no status, nothing registered). piginbox, agents, repocheck ok; _pigext regenerated; stub-sdk vet clean. Live at load (new session, board): 'hug · deepseek-flash · hug · ctx 0/1.0M' above the editor, usage-pace line untouched. At load without a board: nothing. After the first message: '🦁 lion · deepseek-flash · hug · ctx 4k/1.0M' replaces it, status '🦁 lion ...' set. Only these changes since 2829e1939.
hug land (crab): step: replayed 39da51b9e4d62877c6e888f847735a68a961e69a as 9a7e3360a752782fc5b268f17aafdcc4a13a586f onto origin/main 5d59b93bc7a3ff572401fad3961e2ddf5da51290
hug land (crab): step: pushed af91f1e2cb4796b23ce0539dae44691f85a18b20 to ci/rz6qtc-0stvf7-d4tcja-ygjs8g-land
hug land (crab): step: CI run 51866126232 on af91f1e2cb4796b23ce0539dae44691f85a18b20
hug land (crab): step: local green af91f1e2cb4796b23ce0539dae44691f85a18b20 extras
hug land (crab): not landed: batch rz6qtc, 0stvf7, d4tcja, ygjs8g: CI run 51866126232 is red: test (macos 3/3)=failure (it ran on GitHub); main unchanged
fix: fix the defect on the branch of rz6qtc 0stvf7 d4tcja ygjs8g, push it, then hug land rz6qtc 0stvf7 d4tcja ygjs8g   (a red job is never rerun)
hug land (crab): step: replayed 39da51b9e4d62877c6e888f847735a68a961e69a as 7fbe7dee91fc761b1c25575d0410630142aa7b4b onto origin/main 2af47039b8bcd395e97dbf467cc29994ed4ee976
hug land (crab): step: pushed fc2574fd3033d3cb7937e9139833e0682ef14791 to ci/rz6qtc-0stvf7-d4tcja-ygjs8g-land
hug land (crab): step: CI run 51867928189 on fc2574fd3033d3cb7937e9139833e0682ef14791
hug land (crab): step: local green fc2574fd3033d3cb7937e9139833e0682ef14791 extras
hug land (crab): not landed: batch rz6qtc, 0stvf7, d4tcja, ygjs8g: CI run 51867928189 is red: test (ubuntu 1/4)=failure; main unchanged; [land] regenerate was tried once and changed nothing
fix: fix the defect on the branch of rz6qtc 0stvf7 d4tcja ygjs8g, push it, then hug land rz6qtc 0stvf7 d4tcja ygjs8g   (a red job is never rerun)
hug land (crab): step: replayed 39da51b9e4d62877c6e888f847735a68a961e69a as 82b57bed352aa09630d3423d4930dcdc4235159b onto origin/main f2bd04451c5ab86c5f78cf8609b92406db9b0fa1
hug land (crab): step: pushed 4078ce6ba51c08f1a6edebf6f9f25c8de36b081b to ci/as44eb-rz6qtc-0stvf7-d4tcja-ygjs8g-land
hug land (crab): step: CI run 51872126598 on 4078ce6ba51c08f1a6edebf6f9f25c8de36b081b
hug land (crab): step: local green 4078ce6ba51c08f1a6edebf6f9f25c8de36b081b extras
hug land (crab): step: local green 4078ce6ba51c08f1a6edebf6f9f25c8de36b081b macos
landed 1029bd2 on main 2026-12-25: A plain pig shows hug's widget under the name hug gave it (0stvf7)
landed 07ba4ad on main 2026-12-25: Changelog fragment (0stvf7)
landed f8730af on main 2026-12-25: A hand-started pig's name is the agents record of its session, read again at…
landed 2829e19 on main 2026-12-25: Test: the newest record of a session names it (0stvf7)
landed 39da51b on main 2026-12-25: An unnamed session in a board draws the line without a name (0stvf7)
landed 82b57be on main 2026-12-25: Land 0stvf7 on main (0stvf7)
hug land (crab): on main 82b57bed352aa09630d3423d4930dcdc4235159b (CI RUN 51872126598, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
Reflection (unanswered, 2026-12-25, crab)
shipped in v2612.1.1 (1029bd2)
## History
- 2026-12-25T19:11 todo -> doing/active (take)
- 2026-12-25T19:22 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-25T19:22 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T19:22 review 1 acknowledged by crab
- 2026-12-25T19:22 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  CHANGES at 2829e1939, one small thing. The name lookup, the gates and the four live runs are right, and Jorgen's resumed session is covered.
  Missing: a new, empty session shows nothing until the first message, and the empty session is what he looks at when he asks "is hug on?". The goal says every pig session. So in a folder with a board and no name yet, draw the one line without a name: "hug · MODEL · PROJECT · ctx ...", no title, no status. It is replaced by the named line at the first message. No name is made up, and nothing is registered earlier than today.
  One red test in piginbox for that line, one live capture at load of a new session. No other change. Then review again; I approve on that diff.
- 2026-12-25T19:22 answer 1 delivered to sheep (01a2af71-74b9-7765-b592-19a7652d3592): hug's PiG extension, pid 4270
- 2026-12-25T19:24 sheep read the answer: hug task note 0stvf7 "Review CHANGES answered at 39da51b9e4d62877c6e888f847735a68a961e69a: red test TestUnnamedSessionInABoardDrawsTheLineWit…"
- 2026-12-25T19:24 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T19:24 outcome 1 acknowledged by crab
- 2026-12-25T19:24 doing/active -> doing/review (review)
- 2026-12-25T19:24 review 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T19:24 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 39da51b9e4d62877c6e888f847735a68a961e69a. Branch 0stvf7. Only the unnamed line since 2829e1939; an unnamed session never takes the context-only path, since it has no rows. Goes in the next land, after v2612.0.56.
- 2026-12-25T19:24 answer 2 delivered to sheep (01a2af71-74b9-7765-b592-19a7652d3592): hug's PiG extension, pid 4270
- 2026-12-25T19:24 review 2 acknowledged by crab
- 2026-12-25T21:04 doing/active -> done (done); was doing_since: 2026-12-25T19:11
