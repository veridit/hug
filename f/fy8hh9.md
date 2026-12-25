---
id: fy8hh9
title: "Team role texts name Jørgen as every project's owner"
state: "done"
type: bug
priority: ""
assignee: ["sheep"]
labels: ["team"]
rank: "zzzzzzzzzzzp"
created: 2026-12-25
updated: 2026-12-25
parent: "ezjqqz"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["sheep"]
done_at: "2026-12-25T14:23"
done_release: "v2612.0.52"
---

## Goal
The texts hug gives team members name the owner of the board they work on, never a person built into hug.

## Purpose
Jørgen 2026-12-25 16:21Z on the poke text: 'Yes, except "Jørgen" can not be a hard coded general rule...' The role texts hug ships already do that: a member in any other project is told that Jørgen is its owner.

## Principle
The same way the coordinator's name works: a placeholder filled from the board. No name of a person, agent or project in a shipped text or prompt. Examples in help may name an invented person.

## Details
origin/main 50d316917: huginn/internal/team/texts/common.md lines 1 (twice, and 'never to him') and 6, engineer.md line 7, architect.md lines 2 and 9. The coordinator goes through strings.NewReplacer in team.go:177-179 with a fallback when none is set: add {owner} beside it, from hug.toml [people]; choose what happens with several people (all names) and with none ('the owner'). Help examples with his name: huginn/internal/cli/help.go lines 47, 48 and 70. Comments and tests may keep it: they quote what was said. A project's own role texts are not touched.

## Depends on

## Acceptance
- [x] Test: on a board with one other person, with two, and with none, no composed role text contains Jørgen or jhf, and each names the right owner
- [x] Test: a shipped role text or help text with a person's name from hug's own board fails

## Notes


check 1: TestBuiltInTextsNameTheBoardsOwner at 4a6083dedbad4c2400d7fb02efd0218ab4c0c577: one person (long, short name), two, none, no hug.toml: no Jørgen/jhf/placeholder, right owner phrase; red before (all cases failed), green after
check 2: TestShippedTextsNameNoPerson, TestHelpNamesNoRealPerson at 4a6083dedbad4c2400d7fb02efd0218ab4c0c577; mutant: Jørgen put back in architect.md failed the owner test (shipped-text test itself not run as a mutant)
At 4a6083dedbad4c2400d7fb02efd0218ab4c0c577: {owner}/{owns} in team.go builtIn from hug.toml [people] (long name, else short; 'A, B and C'; none: 'the owner'); texts: common.md 1,6, engineer.md 7, architect 2,9; help.go lines 47,48,70 now Mia/mia. Ran team (ok), repocheck, cli -run Help|Setup|Wait|Ask|Deduce|Review ok. Engineer text size guard (1875) forced '({co}, owner)'. Not run: whole cli package.
Review answered at 23e305f352503961ae25aa65f8cc6ddc964d6d51: help test loops over Commands; no-people text is 'talks to the owner of the board.' (placeholder {owner} now carries the 'who owns the board' tail, {owns} gone). Ran team (whole), cli -run NamesNoRealPerson.
hug land (crab): step: replayed 23e305f352503961ae25aa65f8cc6ddc964d6d51 as a1965fa1b907b2d3a9a56fbcd952690504aaab06 onto origin/main 2629a2c96921a323d9762cfa2edab6073ef1efba
hug land (crab): step: pushed 967ba5656e376647e4791ffac651f180acd9c532 to ci/hptg9a-en01tv-fy8hh9-9j9gsk-8vw5fy-land
hug land (crab): step: CI run 51822720896 on 967ba5656e376647e4791ffac651f180acd9c532
hug land (crab): step: local green 967ba5656e376647e4791ffac651f180acd9c532 extras
hug land (crab): not landed: batch hptg9a, en01tv, fy8hh9, 9j9gsk, 8vw5fy: CI run 51822720896 is red: test (windows 3/8)=failure; main unchanged
fix: fix the defect on the branch of hptg9a en01tv fy8hh9 9j9gsk 8vw5fy, push it, then hug land hptg9a en01tv fy8hh9 9j9gsk 8vw5fy   (a red job is never rerun)
hug land (crab): step: replayed 23e305f352503961ae25aa65f8cc6ddc964d6d51 as 57c29c8125deaff95d0bbfbc88111614c222d041 onto origin/main b48dd88393b5cefb1a916eac21b23d80de7058c9
hug land (crab): step: pushed 07918caa5e6c42270b34033e977ef3e2b8f40d0b to ci/hptg9a-en01tv-fy8hh9-9j9gsk-8vw5fy-3cxk52-land
hug land (crab): step: CI run 51825092739 on 07918caa5e6c42270b34033e977ef3e2b8f40d0b
hug land (crab): step: local green 07918caa5e6c42270b34033e977ef3e2b8f40d0b extras
hug land (crab): step: local green 07918caa5e6c42270b34033e977ef3e2b8f40d0b macos
landed 4a6083d on main 2026-12-25: role texts name the board's owner from [people], never a built-in person…
landed 23e305f on main 2026-12-25: owner phrase: 'the owner of the board' when nobody is listed; help guard loops…
landed 57c29c8 on main 2026-12-25: Land fy8hh9 on main (fy8hh9)
hug land (crab): on main 57c29c8125deaff95d0bbfbc88111614c222d041 (CI RUN 51825092739, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts); 21 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs, not on GitHub
shipped in v2612.0.52 (4a6083d)
## History
- 2026-12-25T12:24 todo -> doing/active (take)
- 2026-12-25T12:32 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-25T12:32 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T12:32 review 1 acknowledged by crab
- 2026-12-25T12:32 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND at 4a6083ded, two small things, the rest is right (people come in file order, so the composed text is stable; both folders of hug.toml are read). 1. TestHelpNamesNoRealPerson looks at 8 commands; check 2 says any help text. Loop over Commands, so a new command is covered by itself. 2. With nobody in [people] a member reads 'talks to the owner, who owns the board'. Make it 'talks to the owner of the board' for that case, and change the two table rows that expect the old words. Focused tests only, no whole run.
- 2026-12-25T12:32 answer 1 delivered to sheep (01a2ac97-9090-748d-b491-e858d8878db4): hug's PiG extension, pid 86842
- 2026-12-25T12:34 sheep read the answer: hug task note fy8hh9 "Review answered at 23e305f352503961ae25aa65f8cc6ddc964d6d51: help test loops over Commands; no-people text is 'talks to…"
- 2026-12-25T12:34 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T12:34 outcome 1 acknowledged by crab
- 2026-12-25T12:35 doing/active -> doing/review (review)
- 2026-12-25T12:35 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 23e305f352503961ae25aa65f8cc6ddc964d6d51. Branch fy8hh9. Both changes are right. I land it with en01tv, 9j9gsk and hptg9a.
- 2026-12-25T12:35 answer 2 delivered to sheep (01a2ac97-9090-748d-b491-e858d8878db4): hug's PiG extension, pid 86842
- 2026-12-25T14:23 doing/active -> done (done, by release v2612.0.52: every check holds); was doing_since: 2026-12-25T12:24
