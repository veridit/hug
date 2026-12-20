---
id: xkc80k
title: "A member's turn end is followed up from its hug task, as jcode pokes from todos"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzj"
created: 2026-12-20
updated: 2026-12-20
parent: "g681hf"
---

## Goal
When a member's turn ends, hug's PiG extension pokes it on from its task's open checks, as jcode's turn-end policy does with todos

## Purpose
jhf 2026-12-20: copy jcode's poke. jcode (crates/jcode-todo-policy/src/followup.rs, MIT) decides after every turn: open actionable work gets a poke (at most 3 per unchanged state), running waits suppress it, then gates (completion validation, confidence) and a final-response handoff. hug members instead stop with handover notes (plover2, lynx, badger on 2026-12-20, 1-4 h each)

## Principle
Port the policy, not the prose: the task's checks are the todos; a recorded wait (hug task wait) is the only way to stop without a poke; after the budget, tell the coordinator (h31csj)

## Details
At agent_end (pig/hug/extension.go): own open checks and no wait -> a poke naming them; a check ticked without evidence -> ask for it; all own checks ticked and not in review -> say how review starts; same state poked 3 times -> stop poking, h31csj's notice tells the coordinator. A question in a note is not a wait: hug task ask is.

## Depends on

## Acceptance
- [ ] Test (fail-first): a turn ends with check 2 open and no wait: the next turn is a hug poke naming check 2
- [ ] Test: a recorded wait (CI or person) suppresses the poke
- [ ] Test: the 4th unchanged turn end pokes no more and the coordinator is told once

## Notes

duck (vffcwm) 16:39: the 'at most 3 pokes per unchanged state' is not in jcode's followup.rs; jcode's 3 is overnight mode (commands_overnight.rs:11). Re-read the source before building; the cap stays a crab ruling, not a copy.
