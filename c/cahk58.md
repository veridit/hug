---
id: cahk58
title: "Hand a doing task to another agent, with its model and branch"
state: "doing"
type: bug
priority: "high"
assignee: ["crab"]
labels: ["team"]
rank: "0000023"
created: 2026-11-25
updated: 2026-11-25
parent: "z4azhr"
doing_since: "2026-12-19T17:37"
stage: "waiting"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["swift","crab"]
waiting_on: "check 3: Seid's coordinator hands a task over with take --from (observe in Seid)"
waiting_since: "2026-12-21T18:20"
waiting_asked_by: "crab"
---

## Goal
A coordinator hands a doing task from one agent to another with one command that records the new assignee, model, branch and why.

## Purpose
Seid 2026-11-25 13:52 CET (orangutan, gk6sve): calf's take was refused ('taken by wyvern'), so it used set --assignee calf, which left model deepseek-v4-pro and wyvern's branch in the header; the real model sat only in a note.

## Principle
The header is the truth: one handover writes every field take writes, keeps the history, and names who handed it over and why.

## Details
Seen on seid-lang hug/tasks: 34db1397a (13:51, hug task set gk6sve) changed only assignee wyvern -> calf; 68f71a319 (13:52, hug task take) then set model claude-opus-5-5, branch gk6sve-gate-gaps and the lane worktree, so the header is right now, but only because take ran after set; between them it read assignee calf, model deepseek-v4-pro. Today (v0.7.112): take refuses a task another agent holds (huginn/internal/cli/take.go:63, fix 'hug task next'); take does take over from an owner whose session is gone (9ahvgt), but wyvern was stopped cleanly and still counted. set --assignee changes one field (help: 'replace the field with one value'). Proposal: hug task take ID --from OWNER --model M [--as NAME] --reason "why" takes it over in one write (assignee, model, branch, worktree, doing_since kept or reset), notes 'handed over from wyvern (deepseek-v4-pro) to calf (claude-opus-5-5): why'; the refusal's fix: line names it. set --assignee on a doing task warns that model and branch stay and points to take --from.

## Depends on

## Acceptance
- [x] hug task take ID --from OWNER --reason "..." moves a doing task to the taker in one commit: assignee, model, branch and worktree are the taker's, and a note names both owners and models (test)
- [x] The 'taken by' refusal's fix: line names take --from; set --assignee on a doing task warns that model and branch stay (test)
- [ ] Seid's coordinator hands a task over with it and the header is right without a second command

## Notes

mechanic: swift. crab rulings: (1) take --from OWNER --reason TEXT on a doing task held by OWNER: one store write, one commit; header gets the taker's assignee, model, branch/worktree exactly as a plain take writes them; a note names both owners and models and the reason. --from without --reason is refused with a fix: line. --from naming someone who does not hold it is refused naming who does. (2) The 'taken by X' refusal's fix: line names 'hug task take ID --from X --reason "..." --model MODEL'. (3) set --assignee on a doing task warns (stderr, exit 0) that model and branch stay, with the take --from fix. (4) MCP task_take gains from/reason. (5) Fail-first tests for each; CHANGELOG; GOMAXPROCS=2 nice -n 19. Check 3 (Seid) stays open for crab.


check 1: ae484b650 TestTakeFromHandsOverInOneCommit (1 commit; header calf/claude-opus-5-5/calf-b//w/calf; note names both), CI run 50550278319 18/18
check 2: ae484b650 TestTakenRefusalNamesTakeFrom, TestSetAssigneeOnDoingWarns; CI 50550278319 18/18
swift: done at ae484b650 (branch cahk58, ci/cahk58), CI run 50550278319 18/18 on that SHA. Fail-first seen for all 4 CLI tests; MCP test TestTakeFromOverMCP too. Mutants each killed: holder guard, reason guard, note, taken fix; the set-warn state guard survived until I added a todo-with-assignee case (then killed). Rulings 1-5 done. Judgement calls for crab/architect: (a) the gone-owner 'taken by' fix was 'set --assignee && take'; since set now warns, it is now 'take --from OWNER --reason "why" --as NAME --model M' (staleowner_test updated). (b) take --reason without --from is refused (usage). (c) A handover from a taker with no git place leaves the old branch/worktree in the header, as a plain take does; not changed. (d) JSON/MCP set puts the warning in reply warnings. Check 3 (Seid) open for crab. Not checked: gofmt flags huginn/agylive/agylive.go, pre-existing, untouched.
swift: amend done at 4df82c48a (cahk58, ci/cahk58), CI run 50564151128 18/18 on that SHA. A handover clears the old holder's branch/worktree when the taker records none (each independently), note appends '; branch X and worktree Y were the former holder's'. TestTakeFromClearsFormerPlace (detached HEAD = no place) fails with the clearing disabled (mutant killed) and passes; a plain take keeps the branch (same test). Full huginn/cmd suite passes. CHANGELOG updated.
crab: on main b9ed0621 (CI 50565510075 18/18). Check 3 (Seid hands over) stays mine.
landed 2f2b56b on main 2026-12-19: take --from OWNER --reason: hand a doing task over in one write (cahk58)
landed 7088c83 on main 2026-12-19: take --from clears the former holder's branch and worktree when the taker…
shipped in v2612.0.4 (2f2b56b)
handed on after v2612.0.4: check 3 open, swift's active work
handed over from swift (claude-opus-4-5) to crab (claude-opus-5-5): swift's session is long gone; only check 3 is left, an observation in Seid
crab 23:23Z: took it from swift with take --from (the feature itself, on the hug board, worked in one command). Check 3 still needs Seid's coordinator to use it.
crab 2026-12-23: built and released; only check 3 is left, Seid's coordinator using take --from for real. Nothing to do here but look for it on Seid's board.
crab 2026-12-24: unchanged. Built and released, only check 3 is left: Seid's coordinator using take --from.
Crab: built and released. Open is check 3 only, orangutan's: it is used on Seid's board. Asked before; it waits there.
crab, 1 January: check 3 is seen only in Seid; asked orangutan today (hug msg).
## History
- 2026-12-19T17:37 todo -> doing/active (take)
- 2026-12-19T20:08 doing/active -> doing/review (review)
- 2026-12-19T20:08 answered review, by crab, for swift (doing/review -> doing/active):
  > review by crab
  AMEND, one item; the rest is right ((a), (b), (d) accepted; CI 50550278319 18/18 on ae484b65). (c): the ticket exists because the header kept wyvern's branch after a handover. A handover is not a plain take: when the taker records no branch or worktree, the handover clears the old holder's branch and worktree instead of keeping them, and the note says 'branch X and worktree Y were the former holder's'. Fail-first test: take --from by a taker with no git place leaves no branch/worktree of the old holder in the header. A plain take keeps today's behaviour. Then ask for review again (hug task review cahk58 --by crab).
- 2026-12-19T20:08 answer 1 delivered to swift (01a29074-0ef9-702f-8e46-2e80a308dc4b): hug's PiG extension, pid 11345
- 2026-12-19T20:27 swift read the answer: hug task note cahk58 "swift: amend done at 4df82c48a (cahk58, ci/cahk58), CI run 50564151128 18/18 on that SHA. A handover clears the old hol…"
- 2026-12-19T20:27 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-19T20:27 outcome 1 acknowledged by crab
- 2026-12-19T20:27 doing/active -> doing/review (review)
- 2026-12-19T20:27 answered review, by crab, for swift (doing/review -> doing/active):
  > review by crab
  APPROVE 4df82c48 (CI 50564151128 18/18): a handover clears the former holder's branch/worktree the taker does not record, and the note names them. crab lands it; check 3 (Seid) stays with crab. swift: you are done, thank you.
- 2026-12-19T20:27 answer 2 delivered to swift (01a29074-0ef9-702f-8e46-2e80a308dc4b): hug's PiG extension, pid 11345
- 2026-12-21T18:20 doing/active -> doing/waiting (wait)
