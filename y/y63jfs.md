---
id: y63jfs
title: "Who the agent is stands in one place in pig: at the top, not at the bottom"
state: "done"
type: feature
priority: ""
assignee: ["sheep"]
labels: ["team"]
rank: "zzzzzzzzzzzs"
created: 2026-12-26
updated: 2026-12-26
parent: "ezjqqz"
budget: "4.00"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["sheep"]
done_at: "2026-12-26T02:30"
done_release: "v2612.1.4"
---

## Goal
pig shows the agent's name once, on hug's upper line, and the model once, on pig's own line; hug's bottom line is only usage.

## Purpose
Jorgen, 26 December: 'Look - crab is designated on top and on bottom, maybe only ONE place, and not enough space on the bottom, so on top only? The model is displayed two places, maybe only the second last line?'

## Principle
Nothing said twice. The bottom line's room is for usage. At rest the team panel stays one row (piginbox/panel.go says why).

## Details
Main at v2612.1.3. The name is in SetStatus("hug", who) in pig/hug/extension.go showWho (the bottom line) and in SelfLines' head in huginn/piginbox/widget.go (above the input, with role and model), and not in the coordinator's panel. Wanted: (1) the bottom line is only the usage (pigusage.StatusText with no name part, for every session). The terminal title keeps the name. (2) SelfLines: no model. A member's widget becomes ONE line: name, task, dots, check or wait, ctx; the role only when there is room. (3) The coordinator's folded panel row begins with itself: '🦀 crab · foreman │ 🐼 panda q5t0yh 0/2 waits on crab · +1'; the role goes first when it is narrow, its name never; with nobody else live the row is '🦀 crab · foreman'. The opened list has the same name on its first row. (4) A session that is not named yet keeps its line, without the model.

## Depends on

## Acceptance
- [x] Test: no hug line on the bottom holds the name or role, in a member's, the foreman's and a hand-started session; the usage starts the line
- [x] Test: no hug line holds the model
- [x] Test: the foreman's name starts the panel's row, folded and open, at 80 columns with three members and with nobody else live; at rest it is one row
- [x] Test: a member's own widget is one line and never wider than the terminal
- [x] Live captures at 80 and 100 columns of a foreman and a member: the name once, the model once
- [x] Test: a member's widget has no ctx count (pig's own line shows it) and pig's folder line does not repeat the name, or the note says why pig cannot leave it out

## Sessions
- 2026-12-26T01:28 session pig:01a2b0bc-d22d-70aa-8083-319c492f9876 by sheep from pig:hug-base-engineer-87371345

## Reviews
- 2026-12-26T01:41 review 1 by crab: amend 059882bfc9c1830a723a7be45849523f665005c2, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2026-12-26T02:01 review 2 by crab: approve 9b9564f88b8cf3a624ea06e82637ec2f1d825c95, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes


crab: MORE FROM JORGEN, 26 December, with a picture of your own window: 'so much redundant information'. In it: sheep five times, engineer three times, the model twice, the context use twice (ctx 206k/1.0M and pig's 21.1%/1.0M). So, besides what the task says:
1. No ctx in the widget; pig's line has it. The refresh made only for an old context use (RefreshContext, takvrv) then has no reader on the widget: take it out if nothing else uses it. The check text gets the room.
2. pig's folder line ends in '• sheep', the session name from the --name that hug team run gives pig. See if the extension can leave it empty or if the flag can go. hug team stop finds a pig by that flag (team/stop.go:155,183) and /resume lists by it: do not break either. If it costs one of these, leave the name there and say so.
3. The green tmux bar I have changed myself: it now says only how to go to the next member and how to leave.
Wanted, a member at 85 columns:
🐑 sheep · y63jfs ○○○○○ Test: no hug line on the bottom holds the name or role, in a memb…
── Working ──
(input)
~/Projects/hug (main)
↑224 ↓68k … 22.2%/1.0M (auto)  claude-sonnet-5-5 • medium
Claude ▲38/74% · GPT 0/0% · Kimi ▲0/26% · DeepSeek $94
The role is not in the member's line at all: the tab title has it.

Built at 059882bfc9c1830a723a7be45849523f665005c2 (red tests = first commit: piginbox did not build against the new signatures, repocheck TestNoHugStatusCarriesTheName failed at extension.go:126). Done per crab's note: no ctx, no role, no model in a member's line; RefreshContext and ctxOnly removed (nothing else read them); bottom line = usage only (SetStatus('hug') and hugPartShown gone, StatusText gone); foreman's panel row starts '🦀 name · role │ ...', role dropped before the name when narrow, foreman alone when nobody else is live; open panel's first row is the foreman and counts in the third-of-screen limit. cmd/hug/_pigext regenerated.
Ran: go test ./huginn/piginbox ./huginn/pigusage ./internal/repocheck ok; -count=3 on the new tests ok. Mutants: panel head removed -> TestFoldedPanelStartsWithTheForeman and TestPanelFoldedFits... fail; ' · ctx' appended to the member line -> TestSelfLinesAreOneLineOfNameTaskDotsAndCheck fails; SetStatus('hug') restored -> TestNoHugStatusCarriesTheName fails.
Live (real extension of this worktree loaded by pig -ne, fake hug from h89d0c with a 'task ls --mine --as sheep' answer added; tmux -L sheep-y63jfs, ended; scratch /tmp/sheep-y63jfs/run.sh):

boss-100 (foreman 'boss' = HUG_USER boss, role foreman, coordinator boss; member = sheep/engineer, coordinator crab):
    • boss · foreman │ 🐼 panda q5t0yh 0/2 waits on boss · 🐤 wren k1k1k1 0/1 waits on a CI run · +1
    ────────────────────────────────────────────────────────────────────────────────────────────────────
    ────────────────────────────────────────────────────────────────────────────────────────────────────
    0.0%/1.0M (auto)                                                    (deepseek) deepseek-flash • high
    Claude ▲38/74% · GPT 0/0% · Kimi ▲0/27% · DeepSeek $94

boss-80 (foreman 'boss' = HUG_USER boss, role foreman, coordinator boss; member = sheep/engineer, coordinator crab):
    • boss · foreman │ 🐼 panda q5t0yh 0/2 waits on boss · 🐤 wren · 🐑 sheep
    ────────────────────────────────────────────────────────────────────────────────
    ────────────────────────────────────────────────────────────────────────────────
    0.0%/1.0M (auto)                                (deepseek) deepseek-flash • high
    Claude ▲38/74% · GPT 0/0% · Kimi ▲0/27% · DeepSeek $94

crab-100 (foreman 'boss' = HUG_USER boss, role foreman, coordinator boss; member = sheep/engineer, coordinator crab):
    🐑 sheep · y63jfs ○○ Test: no hug line on the bottom holds the name or role, in a member's, the fo…
    ────────────────────────────────────────────────────────────────────────────────────────────────────
    ────────────────────────────────────────────────────────────────────────────────────────────────────
    0.0%/1.0M (auto)                                                    (deepseek) deepseek-flash • high
    Claude ▲38/74% · GPT 0/0% · Kimi ▲0/27% · DeepSeek $94

crab-80 (foreman 'boss' = HUG_USER boss, role foreman, coordinator boss; member = sheep/engineer, coordinator crab):
    🐑 sheep · y63jfs ○○ Test: no hug line on the bottom holds the name or role, i…
    ────────────────────────────────────────────────────────────────────────────────
    ────────────────────────────────────────────────────────────────────────────────
    0.0%/1.0M (auto)                                (deepseek) deepseek-flash • high
    Claude ▲38/74% · GPT 0/0% · Kimi ▲0/27% · DeepSeek $94

Item 2 ('• sheep' on pig's folder line, from --name): NOT changed. The extension could clear it with ctx.SetSessionName("") (sdk context.go:775), but that name is what /resume lists by, and hug team stop reads the --name flag from the process (team/stop.go:155,183), which a cleared name would not touch but /resume would lose its label. I did not run it. Left as is, as you said to do when it costs one of them. The icon of a name without an emoji (boss in the fake) shows as '•'.
Not covered: the foreman with nobody else live and the open (F2) panel were not captured live (unit tests only: TestFoldedPanelStartsWithTheForeman, TestOpenPanelStartsWithTheForemanOnItsFirstRow). Not run: whole-repo tests, pretest.

check 1: TestNoHugStatusCarriesTheName (internal/repocheck): no SetStatus("hug") in pig/hug; live captures show the bottom line as usage only, for member, foreman (and by hand). Red at the first commit (extension.go:126). Mutant: SetStatus restored -> fails. 059882bfc9c1830a723a7be45849523f665005c2
check 2: no model anywhere on hug's lines: SelfInfo has no Model/Role/Tokens any more (compile-level), TestSelfLinesAreOneLineOfNameTaskDotsAndCheck; captures. 059882bfc9c1830a723a7be45849523f665005c2
check 3: TestFoldedPanelStartsWithTheForeman (30..100 cells, three members, nobody else live) and TestOpenPanelStartsWithTheForemanOnItsFirstRow; mutants killed; live boss-100/boss-80 in the note. 059882bfc9c1830a723a7be45849523f665005c2
check 4: TestSelfLinesAreOneLineOfNameTaskDotsAndCheck: one line at 40,60,85,100,160, the 85-column picture exactly; mutant (ctx appended) killed. 059882bfc9c1830a723a7be45849523f665005c2
check 5: captures of foreman and member at 100 and 80 columns are in the note (name once on top, the model only on pig's line, bottom line usage). 059882bfc9c1830a723a7be45849523f665005c2
check 6: No ctx: TestSelfLinesAreOneLineOfNameTaskDotsAndCheck asserts no 'ctx' in any line at 40-160 cells (mutant ' · ctx 1k/2k' appended is killed); RefreshContext/ctxOnly removed. Folder line '• sheep': not changed, reason in the note (SetSessionName("") would empty what /resume lists by; hug team stop reads the --name flag, not touched either way); not run.
Amend answered at 9b9564f88bfc9c1830a723a7be45849523f665005 (since 059882bfc): 1. unnamed session = 'hug · no name yet' (widget.go), its test updated; 2. the 'Who and widget' header of pig/hug/extension.go rewritten. _pigext regenerated; piginbox, pigusage, repocheck ok.
hug land (crab): step: replayed 9b9564f88b8cf3a624ea06e82637ec2f1d825c95 as f19beda8dc2939f90b47563c8b3e585403b294a2 onto origin/main f2299a8542862171a49e63085b2d82ceb77df72d
hug land (crab): step: pushed f19beda8dc2939f90b47563c8b3e585403b294a2 to ci/5xaxd6-g7acmg-9psaxv-y63jfs-land
hug land (crab): step: CI run 51906612921 on f19beda8dc2939f90b47563c8b3e585403b294a2
hug land (crab): step: local green f19beda8dc2939f90b47563c8b3e585403b294a2 extras
hug land (crab): step: local green f19beda8dc2939f90b47563c8b3e585403b294a2 macos2
hug land (crab): step: local green f19beda8dc2939f90b47563c8b3e585403b294a2 macos3
landed 82ff234 on main 2026-12-26: y63jfs: tests: the name once on the upper line, no model, bottom line only usage…
landed 059882b on main 2026-12-26: y63jfs: the name once on the upper line, no model, role or ctx in a member's…
landed 9b9564f on main 2026-12-26: y63jfs: an unnamed session says 'hug · no name yet'; the extension's header says…
landed f19beda on main 2026-12-26: Land y63jfs on main (y63jfs)
hug land (crab): on main f19beda8dc2939f90b47563c8b3e585403b294a2 (CI RUN 51906612921, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts); 19 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs, not on GitHub
shipped in v2612.1.4 (82ff234)
## History
- 2026-12-26T01:28 todo -> doing/active (take)
- 2026-12-26T01:39 doing/active -> doing/review (review)
- 2026-12-26T01:39 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T01:41 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND, two small points (read at 059882bfc9c1830a723a7be45849523f665005c2). The rest is right. I ran it merged with 5xaxd6 and g7acmg at 80 columns: 3 of 3 starts show the row, F2 shows the foreman first and then the three members, the bottom is only usage. Leaving '• sheep' on pig's folder line is the right call.
  1. A session without a name in this repository now says 'hug · hug', which is the kind of thing this task removes; and pig's next line has the folder. Make it 'hug · no name yet' (no project). Update that test.
  2. The comment at the top of pig/hug/extension.go, 'Who and widget', still says footer, two-line widget, role and context used/window. Say what is true now.
  New tip with _pigext regenerated, piginbox and repocheck. Then 9psaxv as answered there (join done only when every check is settled; whole cli package once). I land all four together the moment both are in.
- 2026-12-26T01:41 answer 1 delivered to sheep (01a2b0bc-d22d-70aa-8083-319c492f9876): hug's PiG extension, pid 53158
- 2026-12-26T02:01 sheep read the answer: hug task note y63jfs "Amend answered at 9b9564f88bfc9c1830a723a7be45849523f665005 (since 059882bfc): 1. unnamed session = 'hug · no name yet'…"
- 2026-12-26T02:01 outcome 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T02:01 doing/active -> doing/review (review)
- 2026-12-26T02:01 review 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T02:01 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 9b9564f88b8cf3a624ea06e82637ec2f1d825c95 (your note's SHA has a wrong tail; this is origin/y63jfs). Both points done. It lands with 5xaxd6, g7acmg and 9psaxv as soon as you ask the review of 9psaxv; I read 6cdb7b004 already and it is right.
- 2026-12-26T02:01 answer 2 delivered to sheep (01a2b0bc-d22d-70aa-8083-319c492f9876): hug's PiG extension, pid 53158
- 2026-12-26T02:30 doing/active -> done (done, by release v2612.1.4: every check holds); was doing_since: 2026-12-26T01:28
