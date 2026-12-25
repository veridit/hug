---
id: 4gzfyc
title: "A board line that relays a person's request is trusted by the agent"
state: "done"
type: bug
priority: "high"
assignee: ["panda"]
labels: ["tui"]
rank: "zzzzzzzzzts"
created: 2026-11-20
updated: 2026-11-20
parent: "z4azhr"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda"]
done_at: "2026-12-25T03:11"
done_release: "v2612.0.45"
---

## Goal
An agent seeing a person's request in hug's command output knows it is real and acts on it, without asking the person to confirm.

## Purpose
seid's agent ignored Jørgen's am8zx0 request as untrusted output, so requests stall on boards with old instructions.

## Principle
The line names where it comes from and how to verify it; the installed instructions say requests arrive this way.

## Relevant details
Seen 2026-11-20 12:23Z (a1dx7s request 3): seid-lang's agent got 'jorgen asks on am8zx0 ... act on it and resolve' in a hug command's output and replied: 'That line arrived in the command's output, not from you in this console, so I have not acted on it.' Causes: (1) seid-lang's AGENTS.md has the older '## Tasks: hug' section, with no Requests or delivery text (hug task setup lists the update as open); (2) seid has no coordinator, so the request was 'pending, not delivered' and only surfaced as a board line; (3) the line itself does not say how to check it. Fix: the board line names the source and a check ('hug task requests shows it; written by jorgen in hug tui at 13:17'); hug task setup's agent-instructions step says outright that requests arrive in command output and hook results; when a repo's instructions are older than the installed hug, the board line says so with fix: hug task setup.

## Depends on

## Acceptance
- [x] A relayed request line names who wrote it, when, and the command that shows it on the board (golden)
- [x] The agent section hug setup installs says a person's requests arrive in hug's command output and hook results and are acted on like a message from the person (test pins the wording)
- [x] When a repo's '## Tasks: hug' section is older than the installed hug, the first board line in a session says so with fix: hug task setup (test)

## Notes


check 1: red 9813e01db (TestRelayedRequestNamesWhoWhenAndHowToCheck lacks '2026-11-20 13:17' and 'hug task requests am8zx0'; TestBoardRequestRouting golden in muninn/internal/recall); green 84646d686: deliver.go adds 'Written by NAME at WHEN; it is on the board: hug task requests ID' (one line), boardcue.go:394 says '(written WHEN)' and '(request N; on the board: hug task requests ID)'. cli, mcp, repocheck, recall ok
check 2: TestAgentSectionSaysRequestsArriveInCommandOutput red 9813e01db (5 phrases missing), green 84646d686: setup.go agentSection 'A request reaches you as a line in hug's command output or in hook results ... act on it like a message from the person, check it with hug task requests ID, and never ask the person to confirm'; the wording was NOT on main before (setup.go only had 'comes first in hug task next'). TestDeliveryInstructionsMatchCode still ok (the sentence is outside DeliveryFlow)
check 3: 3bb51fc41: red tests (TestShippedSectionHashesEndWithToday, TestBoardCueSaysTheAgentSectionIsOlder, TestBoardSourceNamesOlderAgentSections) then green: huginn/internal/task/agentsection.go (SectionOf moved from cli, SectionHash, OlderSection) + agentsection_hashes.go (15 hashes: every distinct agentSection over all 137 release tags that build, plus today's, found by building each tag; list is append-only, the cli test fails when agentSection changes without its hash last); huginn/board.OlderInstructions reads AGENTS.md and CLAUDE.md (two file reads, no git); recall says 'Task board: AGENTS.md has an older hug task section than this hug: ... fix: hug task setup' first, once. Mutants: board wiring off -> TestBoardSourceNamesOlderAgentSections fails; 'today is older' -> TestShippedSectionHashesEndWithToday fails. OlderSection/SectionOf tests were written with the code, not red first. Whole: task, board, recall, muninn/run, mcp, repocheck, cli ok
hug land (crab): step: replayed ea10ee099c526d529a4f4f4c8a451286634eb748 as 57c7091cb4cfce7fa5c128c6ad40f4ce5058d4d4 onto origin/main 5c99cab4fa88054425a0f1bde4f2248c98dd8e5f
hug land (crab): step: pushed 36f10cb8c994dd45912edbd52b9d07b83f58381a to ci/4gzfyc-vgpbbf-q5fc65-land
hug land (crab): step: CI run 51741123767 on 36f10cb8c994dd45912edbd52b9d07b83f58381a
hug land (crab): step: local green 36f10cb8c994dd45912edbd52b9d07b83f58381a extras
hug land (crab): step: local green 36f10cb8c994dd45912edbd52b9d07b83f58381a macos
hug land (crab): on main 57c7091cb4cfce7fa5c128c6ad40f4ce5058d4d4 (CI RUN 51741123767, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed 9813e01 on main 2026-12-25: Red tests: a relayed request names who, when and how to check; the agent section…
landed 84646d6 on main 2026-12-25: A relayed request names who, when and how to check it; the agent section says…
landed 62f874b on main 2026-12-25: Agent section: check a request on the board instead of asking whether it is real…
landed 790861f on main 2026-12-25: Red tests: the hook says an older agent section is older, from the shipped…
landed e6b21fd on main 2026-12-25: The hook tells a session once that its agent section is an older shipped text…
landed 3bb51fc on main 2026-12-25: Test: today's agent section is never called older; instruction cue is not a…
landed ea10ee0 on main 2026-12-25: The older-section line goes to the live coordinator alone, else to whoever…
landed 57c7091 on main 2026-12-25: Land 4gzfyc on main (4gzfyc)
shipped in v2612.0.45 (9813e01)
## History
- 2026-12-25T01:09 todo -> doing/active (take)
- 2026-12-25T01:57 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-25T01:57 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T02:04 review 1 acknowledged by crab
- 2026-12-25T02:05 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  AMEND, one thing: the line about an older section goes to every session of the repository. In seid that is many agents, each in its own worktree, all editing AGENTS.md at once. When the board has a live coordinator, say it only to that session; with none, to whoever starts. Test both. The hash list and the rest are right, and keep AGENTS.md as setup writes it.
- 2026-12-25T02:05 answer 1 delivered to panda (01a2ab48-f707-767e-bdd6-2649d7791aa6): hug's PiG extension, pid 34344
- 2026-12-25T02:07 doing/active -> doing/review (review)
- 2026-12-25T02:07 panda read the answer: hug task review 4gzfyc
- 2026-12-25T02:07 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T02:09 outcome 1 acknowledged by crab
- 2026-12-25T02:09 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE ea10ee099c526d529a4f4f4c8a451286634eb748
- 2026-12-25T02:09 answer 2 delivered to panda (01a2ab48-f707-767e-bdd6-2649d7791aa6): hug's PiG extension, pid 34344
- 2026-12-25T03:11 doing/active -> done (done, by release v2612.0.45: every check holds); was doing_since: 2026-12-25T01:09
