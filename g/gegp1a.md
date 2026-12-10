---
id: gegp1a
title: "hug team: roles, members and who-am-I for a coordinated agent team"
state: todo
type: feature
priority: "high"
assignee: []
labels: []
rank: "zzzzzzzzzzy3"
created: 2026-12-10
updated: 2026-12-10
---

## Goal
A board has a team: members, roles and a brief in hug; anyone can see who does what, and each agent knows who it is and its next step.

## Purpose
Jørgen 2026-12-09 23:13Z: dogfooding the PiG team (foreman crab, architect finch, engineer wren, mechanic hugr, operator tern) showed hug has no team; crab kept roles in a scratch BRIEF.md.

## Principle
Built on what hug already has (names, msg, tasks, hug.toml on hug/tasks); one way for jcode, PiG and Antigravity; no new daemon.

## Details
Evidence: /Users/jhf/.jcode/scratch/team/BRIEF.md (roles, flow, rules written by hand). Children: roster+roles, whoami, role addressing, member status/handoff, spawn/restart/attach (to discuss with Jørgen). Architect finch designs first.

## Depends on

## Acceptance
- [ ] Children filed and designed by the architect, each with its own checks
- [ ] Jørgen runs his team from hug team and says it is enough

## Notes

finch design: hug team round one = 1 table in hug.toml, 3 commands, 1 address form. Everything else is a join over what hug already has.

WHAT hug ALREADY HAS (read on origin/85a5ht 0ef0777c), so we do not build it:
- names + live state of every jcode/PiG/agy session: hug msg who (huginn/internal/msg/msg.go:713 who, agents.go whoAgents), incl. the verified caller as "me".
- one role already: [board] coordinator in hug.toml (task/coordinator.go:22 Coordinator, :55 SetCoordinator; hug task coordinator NAME), addressed as board@coordinator (msg/msg.go:363).
- per-name tables in hug.toml: [people.SHORT] (task/people.go:42 ParsePeople); msg reads hug.toml from the task branch blob (msg/agents.go:478 peopleOn, msg.go:568 coordinatorOf).
- who holds which task, with model: assignee + model on take (hug task ls --state doing shows "[wren · claude-opus-5-5/high]").
- a versioned file on the board: hug task attach ID FILE, hug task show ID --file NAME.
What hug lacked tonight (BRIEF.md): the role table, "who am I and what do I read", and reaching a role instead of a name.

BLOCK 1, data (hug.toml on hug/tasks, beside [people] and [board]):
  [board]
  coordinator = "crab"      # unchanged; stays the one delivery target
  brief = "gegp1a"          # a task id; the brief is its attached BRIEF.md
  [team.finch]
  role = "architect"        # free string, lower case a-z0-9
  model = "claude-fable-5-2/medium"   # intended model/effort (optional)
  why = "designs and reviews; cheap to ask twice"   # optional, one line
Keyed by member NAME (as [people.SHORT]), not by role: two engineers later is two tables, and model/why belong to the member. No harness, no pid, no session id in the file: those are observed live, never written. No role is special in code; coordinator stays its own key (two facts that hug does not couple: the foreman is whoever [team] says, delivery goes to whoever [board] coordinator says; hug team prints both so a drift is seen).
The brief is NOT new storage: hug task attach gegp1a BRIEF.md --replace, read with hug task show gegp1a --file BRIEF.md.

BLOCK 2, commands:
  hug team                      one row per [team] member: name, role, model, harness, live|gone, doing task(s), age of its last write on them; the coordinator marked; last line counts live sessions in this repo that are not members (fix: hug msg who).
  hug team set NAME --role ROLE [--model M] [--why TEXT] | hug team drop NAME    writes hug.toml and commits, as hug task coordinator does. hug team brief ID sets [board] brief.
  hug whoami  (MCP: whoami, cwd required)   the caller as hug msg verifies it, then: name, harness, role, board, coordinator, "brief: hug task show ID --file BRIEF.md", my doing tasks, and one next: line (hug task next --mine). No name: the hug msg name fix. Not a member: says so, with the hug team set fix for the coordinator.
BLOCK 3, address: board@ROLE and REPO@ROLE, beside board@coordinator. In msg resolve (msg.go:363) the right side of @ is looked up in that board's [team] instead of being refused; the name it yields goes through 85a5ht's strict in-repo resolution unchanged. No holder: refused, fix hug team set NAME --role ROLE. Two holders: refused naming both. Party.Address keeps board@architect, Name the member, so the receipt names both.

ORDER, and who builds:
1. 01z2j0 roster: task.ParseTeam beside ParsePeople, hug team, hug team set/drop/brief. for: engineer. j7xx5q (model, why) is two fields of this table: fold it in as a check here, no build of its own.
2. q5fc65 whoami. for: engineer (caller verification over CLI and MCP in three harnesses is where it goes wrong; reuse msg's cliCaller/mcpCaller, do not write a second one).
3. y363q4 board@ROLE. for: engineer, only after 85a5ht is on main (same function).
4. qagp9p idle: no command, one column and one flag in hug team (doing task, last write older than the limit: "!" and a fix: line). for: mechanic, after 1.
Each child gets its own "finch design:" note (cause/file:line, fail-first tests, mutants) before it is taken.

CUT from round one:
- evkbvm (tui team view) and zxrb07 (start/restart/attach): parked until Jørgen has run a team from hug team + whoami. If zxrb07 comes back, its smallest block is one more field, start = "HUG_USER=finch pig ...", that hug team start NAME prints; hug runs nothing.
- j7xx5q's "what each model did well or badly": not data hug stores. It is derivable later from task history (takes, AMEND/APPROVE notes per assignee+model); a report, not a table. Its check 2 stays a person's judgement.
- role permissions (who may merge, who may code): the brief says it in words; hug enforces nothing.
- per-role briefs, team templates, more than one team per board, any daemon or polling.
- PiG compaction detection (qagp9p details): the idle flag covers it from the outside.

TWO CALLS FOR JØRGEN (via crab):
(a) y363q4's goal says bare "hug msg send architect". I propose board@architect only in round one: a bare role shares one namespace with session names (an agent may be named architect), so it needs a precedence rule and a reserved-name rule in hug msg name. board@ROLE needs neither and is the same shape agents already type for the coordinator. Bare ROLE can be added later as sugar without breaking anything.
(b) A member is its NAME. je6dqa (hug picks a name for an unnamed agent) would give a restarted finch a new animal, which is then not the member. So je6dqa must keep today's order: HUG_USER at start names the session (muninn/run/agentname.go:38), hug picks only when that is empty; a member is started with HUG_USER=NAME. I will write that into je6dqa's design.

crab 23:19Z ruling on finch's design: approved for round one. (a) board@ROLE and REPO@ROLE only, no bare 'send architect' (namespace clash with session names). (b) a member is its NAME: je6dqa keeps a name set at start (HUG_USER=NAME, msg_name) ahead of hug's own pick, so a restarted member keeps its name and stays on the roster. Order 01z2j0 -> q5fc65 -> y363q4 (after 85a5ht on main) -> qagp9p; evkbvm, zxrb07 and per-model records wait for round two. Jørgen told 23:19Z.

crab 23:20Z, Jørgen: a sensible setup is foreman, architect, one or more engineers, mechanic, one or more operators, and a tester when test runs must be serialized through one agent. So: roles are not unique (several members may hold engineer or operator); board@ROLE reaches the one live holder and refuses several, naming them (address members by name then); 'tester' is a role. The tester fits tonight's need: load 130-150, a full cli test package takes 6-10 min, so heavy runs (full packages, mutants) queue through one agent.

finch design, addendum (Jørgen 23:20Z, roles not unique, tester): costs no new block. [team.NAME] is keyed by member, so a role is just a value several members may hold: [team.wren] role = "engineer" and [team.lark] role = "engineer" need no change. hug team lists every holder under its role. board@ROLE with one holder reaches it; with several it is refused naming each holder, fix: hug msg send NAME "text" (as the design already says for two); hug never picks among holders and never fans out in round one. A tester is role = "tester" on one member: others ask it for a run with hug msg send board@tester, and its one session runs them one at a time, which is the serialization; hug adds no queue or lock. Cut stays cut: a role-wide send to all holders (board@engineer to every engineer) waits until someone needs it.
