---
id: jnkjgt
title: "Dream runs with pig too, and the team's messages don't count as the person awake"
state: todo
type: bug
priority: "high"
assignee: []
labels: ["memory", "team"]
rank: "zzzzzzzzzzzr"
created: 2027-01-02
updated: 2027-01-02
---

## Goal
Memories are tidied about once a day on any machine with hug, whichever tool is used.

## Purpose
Jørgen asked on 2 January 2027; the last pass was 26 December though one a day is meant.

## Principle
Never while he works; but it does run.

## Details
Jørgen in chat, 2 January 2027: "I'm also wondering if our dream mode works in PIG or just in jcode?"
ANSWER FOUND: only jcode starts it. nudgeDream() is called in one place, muninn/run/capture.go:194, the capture hook, which only jcode runs (hug mem capture --help: 'jcode detached turn_end/session_end observer'). pig runs 'hug mem hook pig' and never starts a pass. On a Mac with pig alone dream never runs (read in the code, not tried).
SECOND FAULT, seen in his data: the quiet hours are learned from 'when you type', but the counted turns include the team's: hug messages and pokes arrive in pig as prompts. hug mem dream --week shows 143 turns on Thursday 00-01, 77 and 100 on Wednesday 22-24, no hour of the week empty. So quiet is nearly never: last pass 26 December 05:04, next stretch Sunday 11:00; a waiter has stood since 1 January 02:14; on 19 December one gave up after 52 hours.
WANTED: a pass is started from any harness that has hug's hook (pig first); only the person's own words count as his turns (n0dc63 gives hug's messages their own type; until then their first line tells); if no quiet stretch has come for some days, a pass runs anyway at the calmest hour. It took 11 to 38 seconds so far.
Dream's questions to agents (memory_dream): 60 items wait. Check that a pig session is told of them and can answer them; not checked by crab.

## Depends on

## Acceptance
- [ ] Red test: with only pig's hook a due pass is started
- [ ] Test: hug messages and pokes are not the person's turns in the quiet hours; his own are
- [ ] Test: no quiet stretch for 3 days: a pass runs at the calmest hour
- [ ] Note: a pig session told of waiting items answers one, live
- [ ] On this Mac: a pass on at least 5 of 7 days, from hug mem dream --status and hook.log

## Notes

crab, analysed 2 January from session files, read only, at Jørgen's wish ('see what experiences we can draw'). Dream has two halves. HALF 1, the nightly pass that finds things: started by jcode only (this task). HALF 2, an agent settles what waits (memory_dream): works in pig ALREADY: 13 cues found in pig sessions, and lynx in pig settled many on 25 December. So check 4 here is shown by history; strike or tick it with that. IsPerson (muninn/internal/activity/activity.go:66) leaves out only jcode's 'DM from ' and 'Cross-swarm DM': hug's 'hug msg from ...' and 'hug: ...' count as the person, as the details say.
