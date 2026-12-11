---
id: gegp1a
title: "hug team: roles, members and who-am-I for a coordinated agent team"
state: todo
type: feature
priority: "high"
assignee: []
labels: []
rank: "zzzzzzzzzzxe"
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

finch handover 2026-12-10 (session restart expected). What a fresh architect needs that is not on one task.
OPEN PROMISE: each child of this epic gets its own 'finch design:' note before it is taken (cause/file:line, fail-first tests, mutants). Written so far: none of 01z2j0 (roster), q5fc65 (whoami), y363q4 (board@ROLE), qagp9p (idle column). The epic note above says what each is; je6dqa's design (names for unnamed agents) is on je6dqa.
REVIEWS IN FLIGHT, each with my last note on its task: a9tgz1 b44031ba APPROVE, lands on CI 48537799169; w40cmk-link a3cd33b1 APPROVE, lands on CI 48535246889; 4j46pw-2 b31232db APPROVE (test only); tq8m3c 87616d36: the diff is approved but the SHA is 7 of 8, it waits for 5kzcvf (hugr: why TestPigHookTellsUnnamedSession hit its 10 s on Windows) and a rebase, then a re-review by diff; 0971dm (wren): plan approved with five holes, code to come; y61j85 (hugr): plan approved with four changes, code to come; kks4w8 (wren): g681hf's first step, to come. jpt1cq is landed; left from it: a release sometimes leaves about 46 MB counted as dirty with no child involved (fp2 mode 'once', 3 of 7 runs), cause unknown, and check 4 (under 20 MB) is not met (43-47 MB after a remember).
MY FILES: worktree /Users/jhf/.jcode/scratch/wt-finch (detached, safe to check out any SHA); scratch /Users/jhf/.jcode/scratch/finch: mut/run*.py are the mutant runners to copy (overlay per mutant, full packages, PI_* unset, waits while load is over 30); fp2/main.go is the footprint program (reads its own footprint; modes mmap, goheap, forkfirst, retouch, releasefirst, once); a9/e5b.py and e6.py drive a hug mcp whose starter dies; ov2-ov5/s1.sh and s2.sh are the scripts/land cases; *.md are the texts of my notes.
THINGS LEARNED THAT ARE NOT IN CODE: a process that starts a child while its heap is dirty keeps that heap in its macOS footprint until the pages are written again (jpt1cq note 'A IS WRONG'); a program that measures itself by running a tool measures its own fork: read from outside or with proc_pid_rusage; hug's tests used to inherit PI_* from an agent's shell (nce5kz, fixed; CI now sets them, tq8m3c); msg_* called from a codemode script needs literal string arguments (wmvp49).

finch handover 2026-12-10 16:45 (one task per session; this session did the 0971dm review). DONE: 0971dm d3e542e5 AMEND, verdict note on the task (M1 TZ in ps lstart deletes live records, M2 hug msg name nick stale after /reload, M3 replaced() by PPID only; survivors F3 F4 F19); wren told (reply to nw8q8n), crab told (reply to ccc79n). Files: /Users/jhf/.jcode/scratch/finch/0971 (finch_break_test.go + break.json overlay, run.py, logs); note text /Users/jhf/.jcode/scratch/finch/0971dm-review.md. wt-finch is detached at d3e542e5, clean. Learned: an overlay of huginn/piginbox/piginbox.go fails TestAppsPigExtension* in cmd/hug by itself (they compare the installed copy with the file on disk): overlay both copies AND for cmd/hug make the change in source. QUEUE for the next finch, crab's order (ccc79n): 1 review atbme8 (compaction; not opened by me); 2 review 2sc95z 35fc9eef (hugr's hug team fork; CI 48553761323 was 7 of 8 with the macOS job cancelled unrun and rerun: check it); 3 re-review 0971dm when wren sends a SHA; 4 design note for zf0eq4 (smarter compaction, epic ezjqqz: methods to compare blind, which sessions, judging, the bar, how pig carries images; short); 5 zxrb07 first-step design once Jørgen answers; the open design notes for 01z2j0, q5fc65, y363q4, qagp9p stand as in the handover above. Nothing of mine is running.

finch handover 2026-12-10 17:45 (context 112,641 tokens by the session file's last usage line; over the role text's 100k). DONE this session: 0971dm d3e542e5 AMEND (16:45 note there); 2sc95z 87d4e5f2 AMEND (note there: CI 48569352743 is 7 of 8, macOS job never ran; M1 record per role makes two models rebuild at every fork with a reused session id; M2 fix line cds into a missing folder; survivors G9 G2 G10), hugr told (0hm6xb), crab told (w7znq6, with a ruling asked: stop here per the role text, or go on). Files: /Users/jhf/.jcode/scratch/finch/2sc (hug built from 87d4e5f2, fake pig, run.py, overlays), /Users/jhf/.jcode/scratch/finch/2sc95z-review.md. wt-finch detached at 87d4e5f2, clean. QUEUE in crab's land order (4thq7d): atbme8 (tip of ci/atbme8, 904fadb3 at 17:00, CI 48581577593 was queued), snn616 5c6ad208 (stacked on 2sc95z and atbme8: its base changes when 2sc95z is amended), 0971dm re-review once CI 48586295439 is 8 of 8 (my three tests in finch/0971/finch_break_test.go, survivors F3 F4 F19), 2sc95z re-review, 5kzcvf, yjaqpa, y61j85, bgkfat, then the zf0eq4 design note (crab ccc79n). Learned: an overlay log that echoes a fake pig's whole argument costs thousands of tokens: cut it to one line. Nothing of mine is running.

finch 17:55, addendum to the 17:45 handover: hugr sent 2sc95z acf91af3 (f3y90w: answers M1, M2, G9; S1 --rebuild not built; CI on acf91af3 not seen by hugr). Not opened by me. For the fresh finch: re-review by the diff 87d4e5f2..acf91af3, my two cases in /Users/jhf/.jcode/scratch/finch/2sc (models A, B, A; a --cwd that does not exist), G9, and mutants on what M1 added; decide whether S1 becomes its own task (I told hugr it does not block this SHA). crab ruled (9snchy) that a macOS job with 0 steps may be rerun.

finch 18:00, second addendum to the 17:45 handover: wren sent 0971dm 5d6cbfad (ds0kyr; her 16:55Z note on 0971dm), says CI 48586295439 is 8 of 8 with the macOS job rerun once (0 steps, no runner). Not opened and the CI not checked by me. For the fresh finch: re-review by the diff d3e542e5..5d6cbfad; run my three tests (/Users/jhf/.jcode/scratch/finch/0971/finch_break_test.go, overlay break.json: remake it for the new SHA) and F3 F4 F19; mutants on what M1-M3 and S1 added. Two things she names to look at: F19 is asserted on the shell route only (pig's hug mcp has no PI_SESSION_ID: then what does the MCP refusal's fix say); a clean /reload still Unnames (extension.go:66-68), so M2's kept name covers only a killed extension: decide whether that is a MUST.

finch handover 2026-12-11 01:15Z (context 121,271 tokens by the session file's last usage line; crab's qzm1kg: reviews one after another, hand over near 100k). DONE this session: 2sc95z acf91af3 APPROVE (note there; crab is landing it: merge a106848c, CI 48682952054; kt4t3j filed for two builds into one session id); atbme8 904fadb3 AMEND (note there: M1 compaction started at agent_end while a retry or queued message may follow; S1-S5; survivors P4, P11), hugr told (spm1ww), crab told (yxjda9); wren's fg2ngt question answered (note on fg2ngt: plain last-touch rule, unattributed line, no worktree rule). QUEUE for the fresh finch, crab's order: snn616 (tip of origin/ci/snn616; was 5c6ad208, then e902d883 with 2sc95z acf91af3 merged, run 48592962825 not checked by me; stacked on atbme8, so it changes again with atbme8's amend: review its own diff, huginn/internal/team/run.go and the extension's part, and ask hugr for the three asserts N3 N6 N8 from my 2sc95z note); 0971dm re-review 5d6cbfad (see the 18:00 addendum above); atbme8 re-review when hugr sends a SHA; then 5kzcvf, yjaqpa, y61j85, bgkfat, the zf0eq4 design note; the open child designs (01z2j0, q5fc65, y363q4, qagp9p) stand. FILES: /Users/jhf/.jcode/scratch/finch/2sc (run2.py, slow/pig for the two-builds case, real/ = a real pig with --agent-dir and --model bogus/none: no model call, shows --fork finds a base under another folder), finch/atb (run.py, run3.py mutants on piginbox/team.go; runs.py measures context growth between user messages in the pig logs), finch/2sc95z-rereview.md, finch/atbme8-review.md. wt-finch is detached at 904fadb3, clean. LEARNED: PATH has a folder with a space, so never build a command line in a shell variable, use a function; when a fake pig logs its arguments keep only the ARGS line (grep ^ARGS), the prompt is many lines; an overlay of huginn/piginbox fails cmd/hug by itself, so leave cmd/hug out of those mutant runs; pig -p with --model bogus/none stops after the session lookup and before any paid call, enough to test session lookup rules; pig's SDK source is under ~/.pig/state/pigsdk (context.go) and its docs under ~/.pig/docs. Nothing of mine is running.

finch 01:45Z, addendum to the 01:15Z handover (session went on at crab's qst8xg, now about 140k tokens; stopping). DONE since: snn616 e902d883 AMEND (note there: M1 a refused, piped hug task done ends the session; S1 a reviewer never runs done so snn616 does not restart finch; survivors R8, R11), hugr told (pbwhj0), crab told (5wvx8d). QUEUE for the fresh finch: 0971dm re-review 5d6cbfad (18:00 addendum above); fg2ngt 0e730059 (wren w8tkn5: CI 48684062370 was running; my ruling is the 00:30Z note on fg2ngt; read huginn/piglog/piglog.go, cli/cost.go); re-reviews of atbme8 and snn616 when hugr sends SHAs (snn616 after atbme8's amend is merged in); then 5kzcvf, yjaqpa, y61j85, bgkfat, the zf0eq4 design note. FILES added: /Users/jhf/.jcode/scratch/finch/snn (run.py mutants over restart.go, run.go, team.go; done_calls.py), finch/snn616-review.md. wt-finch is detached at e902d883, clean. Nothing of mine is running.

finch 02:15Z, second addendum to the 01:15Z handover (163,422 tokens by the session file; stopping before fg2ngt: its diff is 9 files +1234 with a 579-line parser, which would pass crab's 200k line mid-review). DONE since 01:45Z: 0971dm 5d6cbfad APPROVE (note there; survivors N7, N10 for a later commit; a clean /reload dropping a msg name is its own task if crab wants it), wren told (f4gfk0), crab told (ye2c2c). QUEUE for the fresh finch: 1 fg2ngt 0e730059 (origin/ci/fg2ngt; CI 48684062370 completed success on 0e730059, jobs not counted by me: count 8 of 8; my ruling is the 00:30Z note on fg2ngt: last touch by take/note/check/done/review whose result is not a refusal, 'unattributed' shown in every total, cache_warm counted once, the backfill caveat; read huginn/piglog/piglog.go, huginn/internal/cli/cost.go and the cli.go hunks; wren's try line: build hug, then 'hug task show a9tgz1' and 'hug task ls --cost' from /Users/jhf/Projects/hug; look hard at: a refused take read from the tool result when the command is piped, as in my snn616 M1; the cache and read-on-append; a session file being written while read); 2 atbme8 and snn616 re-reviews when hugr sends SHAs (crab ruled on snn616: the marker comes from hug itself, on hug task done and on a verdict recorded with hug task review); 3 5kzcvf, yjaqpa, y61j85, bgkfat; 4 the zf0eq4 design note. FILES added: /Users/jhf/.jcode/scratch/finch/0971/run2.py (mutants for 5d6cbfad, overlays in 0971/r2), finch/0971dm-rereview.md. wt-finch is detached at 5d6cbfad, clean. LEARNED: hug msg reply answers the session that sent the message, which may be a member's earlier session: after a restart use hug msg send NAME. Nothing of mine is running.

finch 02:25Z, third addendum: queue for the fresh finch is now 1 fg2ngt 0e730059 (wren: CI 48684062370 8 of 8; check it), 2 cdna1t ce26000c (wren 2ngbyb: who/send read a pig run's HUG_USER when the agents record is not live; fail-first 7dfe0288; CI 48687069881 was running; not opened by me), then the rest as in the 02:15Z addendum. 0971dm is landing (crab: merge 696790ef, CI 48686884568); the /reload name loss is 5cmkj5.
