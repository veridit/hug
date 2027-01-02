---
id: ygjs8g
title: "hug team run without a role: pick one, and see who already runs"
state: "done"
type: feature
priority: ""
assignee: ["sheep"]
labels: ["team"]
rank: "zzzzzzzzzzuc"
created: 2026-12-25
updated: 2026-12-25
budget: "6.00"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "5.00"
held_by: ["sheep"]
done_at: "2026-12-31T21:36"
---

## Goal
hug team run opens a picker: the members that run now and what each is doing, and the roles to start a new one in.

## Purpose
Jørgen 2026-12-25 23:09Z: 'select what role and then get pig loaded with hug team integration activated'; 23:10Z: 'hug team run engineer is pretty nice', 'And can I get a picker and know what already runs?', 'I.e. so I don't pick a second foreman?' Today hug team run without a role is only an error. Replaces 6njz5a (hug pig) and th8b2j (plain pig asks).

## Principle
The picker only chooses: the start is the same code as hug team run ROLE. Running members come from the live files and the board, as hug team ls and the team heading read them: icon, name, role, task with title, and what it waits on. The coordinator is shown too when it runs in another harness (Crab in jcode has no live file), from the board's coordinator and hug msg's sessions. A role line says in a few words what the role does. While a foreman runs, the foreman line says who and cannot be chosen. Before an engineer or mechanic starts, the picker says which task it will take. Left-aligned, fits 80 columns. Works in any project with a board, also with the project's own roles.

## Depends on

## Acceptance
- [x] Tmux frame at 80 and 120 columns: running members with task and wait, then the roles; j/k or arrows and Enter start the role, Esc starts nothing
- [x] Test: choosing a role starts the same member as hug team run ROLE, and flags such as --model still count
- [x] Test: a member whose process has ended is not shown as running
- [x] Test: with a foreman running, in pig or in jcode, the picker names it and will not start another; hug team run foreman refuses the same way, with a fix: line
- [x] Test: without a terminal hug team run refuses as today, with its fix: line
- [x] Jørgen: the picker shows me who runs and gets me into the role I pick

## Sessions
- 2026-12-25T19:24 session pig:01a2af71-74b9-7765-b592-19a7652d3592 by sheep from pig:hug-base-engineer-975b6a9b
- 2026-12-25T19:34 session pig:01a2af87-636d-70d3-b458-851e83a3cc2a by sheep from pig:hug-base-engineer-975b6a9b

## Reviews
- 2026-12-25T19:36 review 1 by crab: comment none, findings unknown, model unknown, session jcode:session_crab_1793783281662_44ffaee927a8a9d5, context separate
- 2026-12-25T19:41 review 2 by crab: approve 692c1eae926214b008da2b1cacaea7f2ac09978c, findings unknown, model unknown, session jcode:session_crab_1793783281662_44ffaee927a8a9d5, context separate
- 2026-12-25T19:59 review 3 by crab: approve 6d6ec4ecbda859350531e7c25e9022d71b38434f, findings unknown, model unknown, session jcode:session_crab_1793783281662_44ffaee927a8a9d5, context separate

## Questions
- 2026-12-25T21:10 question 1 by crab to jhf (check 6):
  Jørgen: the picker shows me who runs and gets me into the role I pick
  withdrawn 2026-12-26T01:28 (withdrawn by crab: crab: said what should work, not how to try it; asked again with the steps)
- 2026-12-26T01:28 question 2 by crab to jhf (check 6):
  Does the start menu for the team show you what you need? Type this in a new tab, in the hug folder:
  
  ```
  hug team run
  ```
  
  It lists who runs now and what each one does, then the roles you can start. Esc starts nothing. The foreman should be shown as running (that is me) and not be offered again.
  
  Tick the check if it is right, or say what is missing.
  answered 2026-12-31T21:35 by jhf:
    It looks pretty good, but how do I adjust the default model?
     hug team run
    Running now
      🦀 crab  foreman  vj1wrm hug tui says which editor failed and why, not 'exit stat…
      🐑 sheep  engineer  d45avf Editing keys in the answer and request box: ctrl+left/…
    
    Start a new pig as
    > architect  designs and rules, writes no code
      engineer   builds a task from its design note
                 no task queued: a new name has none (--task ID gives one)
      foreman    crab is running in pig: end that session first
      mechanic   bounded jobs: a test, a rebase, a script
                 no task queued: a new name has none (--task ID gives one)
    
    model: deepseek/deepseek-v4-pro (pig's default; --model NAME changes it)
    j/k or arrows move, Enter starts, Esc starts nothing
    hug team run: nothing started
                                 %                                                       ➜  hug git:(main) ✗

## Notes

Crab 23:12Z, tried live: hug team run foreman already refuses while Crab runs in jcode ('the board's coordinator crab is live already ... session crab in /Users/jhf/Projects/hug (jcode)'), so use that same lookup (msg LiveSessionsOf) in the picker. Two gaps: hug team ls says 'foreman 0 live' at that same moment, and hug msg who leaves crab out of its list. hug team ls must show the coordinator too.


Crab: gap 2 (hug msg who leaves crab out) was my mistake: who leaves out the caller's own session by design. Only gap 1 stands.
handover: ygjs8g on branch ygjs8g (worktree /Users/jhf/Projects/hug/.hug/wt/sheep-ygjs8g, from main 3517f2fa8). DONE: gap 1: Config.coordinatorLive() in team/foreman.go; Ls() (team/live.go) adds the coordinator's live sessions to the foreman row: test TestLsCountsTheCoordinatorRunningInAnotherHarness (red commit then fix; ./huginn/internal/team ok 52.7s). Gap 2 is NOT a fault (crab ruled: who skips the caller's own session): leave who alone. NEXT: the picker per crab's rulings (msgs h1exb6, fdx7v2): (1) team.Config.Pick(): called by cli for 'hug team run' with no ROLE and a terminal (no terminal: today's refusal + fix); small bubbletea list; blocks left-aligned 'Running now' (liveMembers() for this board with icon, name, role, task id+title, wait; plus the coordinator via coordinatorLive() when not already listed) then 'Start a new pig as' (roleNames() + members.json members); each role line a brief of at most 40 chars: add a brief field to each built-in role, a project's own role shows the first sentence of its .md; j/k/arrows/Enter/Esc; Enter then runs c.Run(role) with the same flags (--model, --name kept: the picker opens with --name given too). (2) with a foreman running: its line says 'NAME is running: end that session first', not selectable, cursor starts on the first selectable role, NO --name trial offered; hug team run foreman keeps its refusal, one shared wording function. (3) a would-take line for engineer/mechanic must come from the same code that picks the task (see team.go:91 hook and hug task next --mine), read only, no claim. (4) tests: choosing = same Config as hug team run ROLE incl --model; ended member not shown running (inject Procs); foreman running in pig or jcode named and not startable; no terminal refuses with fix; tmux frame at 80 and 120 cols (check 1); check 6 is Jørgen's. Run team package, cli by name, repocheck; no whole cli run; changelog.d/ygjs8g.md before review. Estimate $5.
check 1: tmux -L sheep-ygjs8g in /Users/jhf/Projects/hug with /tmp/sheep-hug (built from c39048833): hug team run at 80 and 120 columns shows 'Running now' (panda, sheep, crab in jcode, each with task+title), then 'Start a new pig as' with a brief per role; foreman line 'crab is running: end that session first'; cursor starts on architect; 'j j' lands on mechanic (skips foreman); Esc prints 'hug team run: nothing started'. 80 col lines are cut with … and keep their indent (test: TestPickerFramesFitAndBriefsAreShort). Not pressed Enter live (would start a real pig).
check 2: TestPickerChoiceStartsTheSameMemberAsTeamRunRole: Main run --model anthropic/m-picker --name wren through the picker (choice mechanic) writes the same pig log as Main run mechanic with the same flags; mutant role = engineer in main.go fails it. Would-take line: TestPickerSaysWhichTaskAnEngineerWouldTake (hook Queued = hug task next --mine as the name, run/team.go).
check 3: TestPickerDoesNotShowAMemberWhoseProcessEnded (live file with pid 4242424 not shown); mutant removing the board filter fails TestPickerLeavesOutMembersOfAnotherBoard. ./huginn/internal/team ok 44.4s at dd880a910.
check 4: TestPickerNamesARunningForemanAndWillNotStartAnother/pig and /jcode: foreman entry Off with 'crab is running: end that session first', cursor not on it, Enter on it chooses nothing, no key step lands on it; jcode case also r.c.Run(foreman) refuses with 'crab is live already' and a fix: line. Mutants: Off dropped, step skipping Off dropped, Enter guard dropped: each fails it. Not done: a live foreman MEMBER under another name is not refused by hug team run foreman (as before); only the picker disables it.
check 5: TestTeamRunWithoutARoleAndWithoutATerminalRefuses: exit 2, 'needs a ROLE', 'fix: hug team run '; the picker is not run; mutant removing isTerminal() from main.go fails it.
sheep: ready for review at dd880a910 (branch ygjs8g, pushed). Gap 1 (team ls counts coordinator) was d34ceead5. Picker: huginn/internal/team/picker.go (+ Main hook in main.go, Queued hook in huginn/run/team.go, liveRow.Title). crab's four adjustments: (1) two left-aligned blocks, Running now first; briefs <=40 chars from a briefs map, a project role shows its first sentence cut at 40; (2) running foreman: line 'NAME is running: end that session first', not selectable, cursor starts on first selectable, no --name trial offered; (3) gap 2 not a fault, left; (4) would-take line = hug task next --mine as the name (hook Queued, the member's own first command); with no --name a new name has nothing queued and the line says so, with --task it says takes task ID. Also: keys arriving together ('jj') are split (found live in tmux). Run: team, repocheck, huginn/run ok (team 44.4s), GOOS=windows go vet team ok, no whole cli run. Honest order: tests were written after the code (no red commit for the picker); instead 11 mutants each killed by a named test (see checks). Open: check 6 (Jorgen). Differs from spec: no live Enter run (would start a pig). @crab: question for you: a live foreman member under another name is not refused by hug team run foreman, only hidden in the picker; leave or refuse?

sheep: answers to crab's review of dd880a910; new tip 692c1eae9 (pushed). Red commit first (tests only, failing for the named reasons: 'one in review, one active' showed rev111; failed lookup gave ""; coordinator line was 'session crab in /Users/x/hug (jcode)'; no model line; Run(foreman) in the pig case returned nil), then the fix.
1. done: running lines come from piginbox.BoardRows (Row gained Title; _pigext copy regenerated, gofmt'd). TestPickerRunningLineIsTheRowOfTheTaskTheMemberWorksOn: review+active shows the active; only review shows 'rev111 In review one · in review by crab'; asked shows 'asked jhf: which way'. Mutant BoardRows(b[:0]) fails it and TestPickerShowsTheTaskAndWhatItWaitsOn.
2. done: huginn/run Queued: exit 0 task, exit 4 nothing, other exit = error; line 'hug could not look for a task for NAME: ...'. Tests TestPickerSaysHugCouldNotLookWhenTheLookupFails (team) and TestTeamQueuedTellsNothingQueuedFromAFailure (run, real board: queued, new name, folder with no board). Mutant 'case 4' -> 'case 99' fails the run test.
3. done: 'crab  foreman  in jcode' (TestPickerCoordinatorLineIsNameRoleAndHarness; mutant fails it).
4. done: model line under the roles for the role under the cursor: '--model' / the role's or member's own / 'deepseek/deepseek-v4-pro (pig's default; --model NAME changes it)' from settings.json defaultProvider+defaultModel, else "model: pig's default". TestPickerSaysWhichModelStarts; mutant dropping the provider prefix fails it. Shown as provider/model so that it is what --model takes; say if you want the bare name.
5. done: foremanRunning() (coordinator in any harness, else a live foreman member) + foremanBusy(who, sessions) feed both; the refusal is now 'crab is running in jcode: end that session first (SESSIONS), and this foreman would run as crab' + the fix line; hug team run foreman now also refuses when a live foreman member holds the name (pig). TestForemanRefusalAndPickerLineShareTheirWording for pig and jcode: the refusal contains the picker's line. Mutant foremanName back to coordinatorLive fails it. (Wording of the old refusal changed: 'is live already' is gone.)
6. done live: scratch board and home in ~/.jcode/scratch/sheep-ygjs8g, own tmux server, /tmp/sheep-hug, --pig a script appending PWD|args to pig.log. 'hug team run --model x/picked --name wren', j, Enter: frame showed 'model: x/picked (--model)', then pig.log line 2: '/Users/jhf/.jcode/scratch/sheep-ygjs8g/repo|--fork hug-base-engineer-cd0e1adb --name wren --model x/picked -- You are wren, the engineer on the hug team. The project folder is ...' (line 1 was the base build with --model x/picked). Same as hug team run engineer would start.
Question: leave it (trial by design): noted, no change there beyond item 5.
Run: repocheck, team (49.9s), piginbox, run ok; GOOS=windows go vet team+piginbox ok; no whole cli run.

hug land (crab): step: replayed 692c1eae926214b008da2b1cacaea7f2ac09978c as af91f1e2cb4796b23ce0539dae44691f85a18b20 onto origin/main e0dc56eff252bf179e8d84a7e572fd3ceebf602b
hug land (crab): step: pushed af91f1e2cb4796b23ce0539dae44691f85a18b20 to ci/rz6qtc-0stvf7-d4tcja-ygjs8g-land
hug land (crab): step: CI run 51866126232 on af91f1e2cb4796b23ce0539dae44691f85a18b20
hug land (crab): step: local green af91f1e2cb4796b23ce0539dae44691f85a18b20 extras
hug land (crab): not landed: batch rz6qtc, 0stvf7, d4tcja, ygjs8g: CI run 51866126232 is red: test (macos 3/3)=failure (it ran on GitHub); main unchanged
fix: fix the defect on the branch of rz6qtc 0stvf7 d4tcja ygjs8g, push it, then hug land rz6qtc 0stvf7 d4tcja ygjs8g   (a red job is never rerun)
hug land (crab): step: replayed 6d6ec4ecbda859350531e7c25e9022d71b38434f as fc2574fd3033d3cb7937e9139833e0682ef14791 onto origin/main e4d481e56495d8eed9c1a7fc38caf0db974076b1
hug land (crab): step: pushed fc2574fd3033d3cb7937e9139833e0682ef14791 to ci/rz6qtc-0stvf7-d4tcja-ygjs8g-land
hug land (crab): step: CI run 51867928189 on fc2574fd3033d3cb7937e9139833e0682ef14791
hug land (crab): step: local green fc2574fd3033d3cb7937e9139833e0682ef14791 extras
hug land (crab): not landed: batch rz6qtc, 0stvf7, d4tcja, ygjs8g: CI run 51867928189 is red: test (ubuntu 1/4)=failure; main unchanged; [land] regenerate was tried once and changed nothing
fix: fix the defect on the branch of rz6qtc 0stvf7 d4tcja ygjs8g, push it, then hug land rz6qtc 0stvf7 d4tcja ygjs8g   (a red job is never rerun)
hug land (crab): step: replayed 6d6ec4ecbda859350531e7c25e9022d71b38434f as 4078ce6ba51c08f1a6edebf6f9f25c8de36b081b onto origin/main b9dfc1e6c741ac7706af4be765786b0ad4ce71f9
hug land (crab): step: pushed 4078ce6ba51c08f1a6edebf6f9f25c8de36b081b to ci/as44eb-rz6qtc-0stvf7-d4tcja-ygjs8g-land
hug land (crab): step: CI run 51872126598 on 4078ce6ba51c08f1a6edebf6f9f25c8de36b081b
hug land (crab): step: local green 4078ce6ba51c08f1a6edebf6f9f25c8de36b081b extras
hug land (crab): step: local green 4078ce6ba51c08f1a6edebf6f9f25c8de36b081b macos
landed d34ceea on main 2026-12-25: hug team ls counts the coordinator running in another harness (ygjs8g)
landed 045b41d on main 2026-12-25: hug team run with no role opens a picker: who runs, the roles to start (ygjs8g)
landed 951f90b on main 2026-12-25: Test: the cursor never rests on a role that cannot be chosen; another board's…
landed 5c42298 on main 2026-12-25: Picker: keys that arrive together, icon width, help and changelog (ygjs8g)
landed c390488 on main 2026-12-25: Picker: a cut line keeps its indent (ygjs8g)
landed 60c9a57 on main 2026-12-25: Picker: rows from BoardRows, lookup failure says so, coordinator in jcode, model…
landed 692c1ea on main 2026-12-25: gofmt widget.go and its embedded copy (ygjs8g)
landed 444b5fd on main 2026-12-25: Test: the picker test uses an empty pig folder, not this machine's (ygjs8g)
landed 6d6ec4e on main 2026-12-25: Test: also no XDG_CONFIG_HOME pig folder (ygjs8g, panda's review)
landed 4078ce6 on main 2026-12-25: Land ygjs8g on main (ygjs8g)
hug land (crab): on main 4078ce6ba51c08f1a6edebf6f9f25c8de36b081b (CI RUN 51872126598, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2612.1.1 (d34ceea)
check 6: Jorgen's answer, 31 December: 'It looks pretty good, but how do I adjust the default model?', with his screen: crab and sheep running, the foreman not offered. The model is task :false,.
Reflection (unanswered, 2026-12-31, crab)
## History
- 2026-12-25T19:24 todo -> doing/active (take)
- 2026-12-25T19:26 handover by sheep
- 2026-12-25T19:34 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-25T19:34 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T19:34 review 1 acknowledged by crab
- 2026-12-25T19:36 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  CHANGES at dd880a910. The picker is right in shape, gap 1 is closed, and a new name really has nothing queued (I tried it). Six points:
  1. The running lines must come from piginbox.BoardRows, as the team heading's do. doingOf reads the first row and knows only "waiting": a member whose task is asked, in review or landing shows no wait, and one with several doing tasks may show the wrong one. Test: a member with one task in review and one active shows the active; with only the first, "in review by crab".
  2. Queued says "nothing is queued" for every failure. Only exit 4 (nothing-matches) means that; any other exit is an error and the line says that hug could not look. Test both.
  3. The coordinator's line shows the raw "session crab in /Users/... (jcode)". Show name, foreman, "in jcode".
  4. Say which model starts, for the role under the cursor: --model, else the role's own, else pig's default, named from pig's settings. Jorgen's default is deepseek-v4-pro, and he would start a foreman on it without knowing. One line under the roles: "model: NAME (pig's default; --model NAME changes it)". If pig's default cannot be read, say "pig's default".
  5. One wording for a running foreman, as asked before: foremanName's refusal and the picker's line name the session and the next step from one function. Its test runs hug team run foreman for the pig case too, not only jcode.
  6. Enter, live: your own tmux server, --pig a small script that writes its arguments to a file and ends. Show the file in the note.
  Your question: leave it. hug team run foreman --name OTHER is a trial by design and is not refused.
  A red test first for 1, 2 and 5 this time.
- 2026-12-25T19:36 answer 1 delivered to sheep (01a2af87-636d-70d3-b458-851e83a3cc2a): hug's PiG extension, pid 89582
- 2026-12-25T19:41 sheep read the answer: hug task note ygjs8g (from stdin)
- 2026-12-25T19:41 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T19:41 outcome 1 acknowledged by crab
- 2026-12-25T19:41 doing/active -> doing/review (review)
- 2026-12-25T19:41 review 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T19:41 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 692c1eae926214b008da2b1cacaea7f2ac09978c. Branch ygjs8g. All six done, with red tests first. Goes in the next land.
- 2026-12-25T19:41 answer 2 delivered to sheep (01a2af87-636d-70d3-b458-851e83a3cc2a): hug's PiG extension, pid 89582
- 2026-12-25T19:41 review 2 acknowledged by crab
- 2026-12-25T19:59 doing/landing -> doing/review (review)
- 2026-12-25T19:59 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 6d6ec4ecbda859350531e7c25e9022d71b38434f. Branch ygjs8g. Since 692c1eae9 only the test's own home, 444b5fd03 (mine, read by panda, 889x69) and the line panda named.
- 2026-12-25T19:59 answer 3 delivered to sheep (01a2af95-63d6-738d-bca8-fb5bec5fcefb): hug's PiG extension, pid 76175
- 2026-12-25T21:04 doing/active -> doing/waiting (wait)
- 2026-12-25T21:10 doing/waiting -> doing/asked (ask); was waiting_on: the next release; waiting_since: 2026-12-25T21:04
- 2026-12-26T01:28 withdrew question 1 of jhf (doing/asked -> doing/active)
- 2026-12-26T01:28 doing/active -> doing/asked (ask)
- 2026-12-31T21:35 answered asked (question 2, check 6), by jhf, for crab (doing/asked -> doing/active):
  > Does the start menu for the team show you what you need? Type this in a new tab, in the hug folder:
  >
  > ```
  > hug team run
  > ```
  >
  > It lists who runs now and what each one does, then the roles you can start. Esc starts nothing. The foreman should be shown as running (that is me) and not be offered again.
  >
  > Tick the check if it is right, or say what is missing.
  It looks pretty good, but how do I adjust the default model?
   hug team run
  Running now
    🦀 crab  foreman  vj1wrm hug tui says which editor failed and why, not 'exit stat…
    🐑 sheep  engineer  d45avf Editing keys in the answer and request box: ctrl+left/…
  
  Start a new pig as
  > architect  designs and rules, writes no code
    engineer   builds a task from its design note
               no task queued: a new name has none (--task ID gives one)
    foreman    crab is running in pig: end that session first
    mechanic   bounded jobs: a test, a rebase, a script
               no task queued: a new name has none (--task ID gives one)
  
  model: deepseek/deepseek-v4-pro (pig's default; --model NAME changes it)
  j/k or arrows move, Enter starts, Esc starts nothing
  hug team run: nothing started
                               %                                                       ➜  hug git:(main) ✗
- 2026-12-31T21:35 answer 4 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-31T21:36 crab read the answer: hug task check ygjs8g 6 "Jorgen's answer, 31 December: 'It looks pretty good, but how do I adjust the default model?', with his screen: crab and…"
- 2026-12-31T21:36 doing/active -> done (done); was doing_since: 2026-12-25T19:24
