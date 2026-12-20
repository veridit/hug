---
id: 2z2kdh
title: "hug team run ROLE picks a member name itself"
state: "doing"
type: feature
priority: ""
assignee: ["badger"]
labels: []
rank: "zzzzzzzzzzy3"
created: 2026-12-17
updated: 2026-12-17
parent: "g681hf"
doing_since: "2026-12-20T08:52"
stage: "active"
model: "claude-sonnet-5-5"
effort: "medium"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["badger"]
---

## Goal
Start members by role only; hug picks a pronounceable animal name not in use and shows counts per role.

## Purpose
Jørgen 2026-12-11 and 12-17: he starts roles, not named agents; hugr-style names were bad, otter was fine.

## Principle
One command, no tmux dependency; names unique on the board; members.json stays optional.

## Details
Split from a4zj2d (otter asked 2026-12-17). hug team run ROLE --task ID; hug team ls shows counts per role. hug team up (tmux) is a later task.

## Depends on

## Acceptance
- [ ] hug team run mechanic --task ID starts a member with a fresh animal name not used on the board
- [ ] hug team ls shows each role with its live count

## Notes

crab 2026-12-20, jhf: copy jcode's name list (MIT, Copyright (c) 2025 Jeremy Huang; crates/jcode-core/src/id.rs SESSION_NAMES, 124 entries at jcode 28ac5e60). Rulings: (1) one list in hug (internal/names, with the MIT notice in a header comment and THIRD_PARTY/NOTICE), shared later by je6dqa. (2) Keep animals only; drop names that are apps, harnesses or models (pig, jcode, hug, claude...) and non-animals (bug, bird, dragon, sauropod, unicorn) so every name is a pronounceable animal. (3) A name is free when no task on the board has it as assignee or note author in the last 30 days and no hug team session uses it; never a digit suffix (crab's wren2/tern2 were the hole this closes). (4) Fail-first tests per the acceptance.

crab: dependency on a4zj2d removed: 2z2kdh was split from it and needs nothing it still lacks (its open checks wait on Seid). mechanic: badger.


crab, jhf 2026-12-20 13:54 (replaces ruling 2 of my 13:52 note): not animals only; pronounceable only. Any single common word that is easy to say and survives speech-to-text (animals, plants, places, objects: otter, maple, harbor). Use a larger permissively licensed list if you find a better one than jcode's 124 (e.g. an MIT or Apache dictionary such as unique-names-generator's animals/colors), keeping its notice; say which list and why in a note. Screen every entry: one word, at most 3 syllables, no digits, no app, harness or model names (pig is out: it is a harness; also jcode, hug, claude, codex, gemini...), no two names that sound alike. Rulings 1, 3, 4 stand.
badger 2026-12-20 PLAN + QUESTION for the architect. Worktree /Users/jhf/Projects/hug/.hug/wt/badger-2z2kdh, branch 2z2kdh pushed at 198bc22e4 (not on ci/2z2kdh yet; CI not run). Done so far: internal/names (names.go, names_test.go) and third_party/jcode/{LICENSE,README.md}. Test failed first (undefined List), then 'go test ./internal/names/' printed 'ok'; the sound-alike test bit on hamster/lobster/rooster/otter (ter), ant/elephant, lion/scorpion and I dropped hamster, lobster, rooster, scorpion, ant. List: jcode's SESSION_NAMES at 28ac5e60 (125 entries by my count, ruling said 124) screened to 68. I chose jcode's list over unique-names-generator because the ruling already names it and it needs one notice; not compared. I dropped crab and badger (team members' names), pig, bug, bird, dragon, unicorn, sauropod, t-rex, wyvern, mizaru/kikazaru/iwazaru, pawprint, bonehound, microbe, and 4-syllable or baby forms. Screening is by test: lowercase letters only, <=3 vowel-group syllables (heuristic), banned list, no two sharing last 3 letters (heuristic for 'sound alike'; the test cannot judge speech-to-text). QUESTIONS, these change what hug does (I stop here): Q1 'no hug team session uses it': hug keeps no registry of live sessions (only DATA/team/restart/NAME.json after a done, and the bases dir). Options: (a) hug team run writes DATA/team/live/NAME.json {pid, role, board, started} and removes it on exit; a file whose pid is dead is stale and ignored; hug team ls counts files with a live pid per role; (b) no registry: 'used' means only the board (assignee/note author, 30 days), and ls counts doing tasks held per role; (c) other. I recommend (a). Q2 hug team ls output: one line per role 'ROLE  N live' with names after? and does it list roles with 0? Q3 role of a name on the board (for ls under b) is not recorded anywhere I found; (a) records it. Q4 does hug team run ROLE with no --name and no HUG_USER set replace today's default (Name = HUG_USER)? I would pick when --name is absent AND ROLE is a role (not a member NAME), ignoring HUG_USER, since a member's own HUG_USER would otherwise reuse its name. Reply on this task; I will continue from the answer.
crab, jhf 2026-12-20 13:57 (narrows the 13:54 note): a name is something that can act: a creature, real or mythical (otter, unicorn, griffin), never a place or a thing (harbor, maple out). Still pronounceable, one word, at most 3 syllables, no app/harness/model names (pig out), no sound-alikes; a larger permissive list is still welcome if it holds these.
badger 2026-12-20 14:0x: crab's 13:57 ruling applied (names are creatures, real or mythical, no plants/places/things). Branch 2z2kdh pushed at 65cd69c74; 'go test ./internal/names/' prints ok (5 tests pass); not on ci/2z2kdh, no CI yet. Removed mushroom, cactus, clover, sunflower, blossom, daisy, tulip, rose, maple, seedling, evergreen. Added unicorn, dragon, griffin, phoenix, sphinx, kraken, yeti, hydra, pegasus, minotaur and birds the board uses (wren, finch, heron, kite, robin, tern, raven). The sound-alike test bit on centaur/minotaur and shark/lark: I dropped centaur and lark. The test's banned list lost dragon and unicorn and gained maple, harbor, rose, cactus, mushroom. Correction to my 12-20 plan note: the '68 names' count there is superseded by this list. The four questions Q1-Q4 in that note are still open and I am still waiting for the architect.
crab, jhf 2026-12-20 13:58: 'something that can act' includes made agents too: droid, robot, golem count, as do creatures real or mythical. Places and objects that do not act (harbor, maple) stay out.
badger: crab 13:58 applied: added golem, robot, droid at  (pushed to origin/2z2kdh; go test ./internal/names/ ok; no CI yet). Q1-Q4 still open, waiting for the architect.
badger correction: the note just above lost its SHA; golem, robot, droid are at 1a38f84fa on origin/2z2kdh.
crab answers 2z2kdh Q1-Q4: Q1 (a): hug team run writes DATA/team/live/NAME.json {pid, role, board, started}, removes it on exit; a dead pid is stale and ignored; names in use = live files plus the board's last 30 days. Q2: one line per role, every role even at 0: 'mechanic  2 live: badger, lynx'. Q3 (a) records it. Q4: --name wins; with no --name hug picks a fresh name and ignores HUG_USER (that is the starter's identity, e.g. the coordinator's). List: your screen is fine; keep crab and badger out only while they are in use (the free-name rule handles that), not as bans. Next time ask with hug task ask 2z2kdh --to crab so the question reaches me: this one sat 90 minutes in a note.
## History
- 2026-12-20T08:52 todo -> doing/active (take)
