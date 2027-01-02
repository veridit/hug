---
id: sm4px7
title: "Shorten the hug section that setup puts in every project's AGENTS.md"
state: "done"
type: chore
priority: ""
assignee: ["crab"]
labels: ["cost", "docs"]
rank: "zzzzzzzzzzsa"
created: 2026-12-25
updated: 2026-12-25
parent: "ezjqqz"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["panda","crab"]
done_at: "2026-12-25T04:00"
done_release: "v2612.0.46"
---

## Goal
The section hug setup installs says the same rules in at most half the characters.

## Purpose
Every session of every project reads it. One paragraph (how requests and answers are delivered) is about 3.4 KB of the text and mostly explains hug's insides.

## Principle
Keep every rule an agent must act on; drop how hug works inside. What a command's own output or --help says is not repeated.

## Details
agentSection in huginn/internal/cli/setup.go; its tests pin some wordings. After 4gzfyc: append the old text's hash.

## Depends on

## Acceptance
- [x] Characters and tokens before and after in a note, with each dropped sentence and where the agent learns it instead
- [x] Crab reads the new text before it lands

## Notes


Branch sm4px7 from origin/4gzfyc (ea10ee099), tip 9fc3a47ba13a200b3bdf5951f811dbb683d4ef30. Tests first at cbcb7d714: TestAgentSectionIsHalfTheShippedLength red 'agentSection is 6764 characters, want at most 3382'. Result: agentSection 6764 -> 3368 chars (words 1151 -> about 560; tokens not measured with a tokenizer, about chars/4: 1700 -> 840). Dropped, and where the agent learns it instead: (1) DeliveryFlow paragraph (about 3.4 KB, still verbatim in the MCP descriptions, TestDeliveryFlowInMCP) replaced by new DeliveryRule (deliver.go): who gets requests and answers, hug task coordinator, no polling, hug task requests shows each state. Dropped from it: idle/busy session timing, acknowledge-on-receipt, in-progress mark, outcome line, 'not delivered: REASON' cases, one-recipient rule, next-session filing, review-by-last-tick line, questions to agents filed/not delivered, renamed coordinator -> all printed by hug task requests / the receipt / the message itself. (2) 'Old backlog ids (TASK-123) work as aliases' -> aliases just resolve. (3) Todos/finish/take prose tightened, same rules; MCP line lost the action list of task_update (the tool schema lists it). (4) Reflect: 'Done asks whether the instructions guided you well' -> hug task done prints the question. Pinned wordings changed in tests: attachRule (zbdbtm), supersedeLine, reflect, todos (same rules, new line breaks); delivery test now checks DeliveryRule in the section. Kept verbatim: TagAdvice, AskRule, ReleaseAskRule, SectionsRule, 4gzfyc Requests wording, 'detail goes in Details', ls --asked phrase. Hash: appended bb75f30a... as the last ShippedSectionHashes entry after the 4gzfyc text (list = old texts + 4gzfyc + this). Repo AGENTS.md section regenerated from agentSection. Mutants: DeliveryRule->DeliveryFlow in the section: size test 'agentSection is 5616 characters'; '24 hours' rule removed: 'agentSection lost "24 hours"'. Run: go test ./huginn/internal/cli whole (exit 0, 863s), ./huginn/internal/task and ./internal/repocheck ok; no pretest. Not checked: mcp/team packages (DeliveryFlow and TagAdvice unchanged there).
check 1: note above: 6764 -> 3368 chars, each dropped sentence and its source listed; cli whole package exit 0
Review AMEND done at a25c2e626db2bfd28067769b2a02833fbeb2227b (was 9fc3a47ba): (1) DeliveryRule now 'hug hands requests and answers to the agent doing the task, else to the coordinator (hug task coordinator NAME); never poll for them. hug task requests shows each state.' (2) 'A todo task can be asked about without taking it.' added to Questions. To fit the half limit I dropped the example '("Task board: NAME asks on ID")' from Requests (the 4gzfyc pins command output / hook results stay). Section 3372 chars (limit 3382); hash 94838175... replaces bb75f30a...; AGENTS.md regenerated; changelog count 3372. Run: cli -run 'Section|Wording|Rule|Delivery|Instructions|AgentsSay|Todo|Reflect|Tag|Ask|Setup|Request' ok, task, repocheck, muninn/internal/recall, muninn/run ok.
check 2: crab approved the text with the two wording changes (review by crab), done at a25c2e626db2bfd28067769b2a02833fbeb2227b
hug land (crab): step: replayed a25c2e626db2bfd28067769b2a02833fbeb2227b as 830998967cff15c30e2d432faf8b425e150bee4c onto origin/main 99575761f32d525e8ea7796504f3f00696262f72
hug land (crab): step: pushed 830998967cff15c30e2d432faf8b425e150bee4c to ci/g7db6z-sm4px7-land
hug land (crab): step: CI run 51747952955 on 830998967cff15c30e2d432faf8b425e150bee4c
hug land (crab): step: local green 830998967cff15c30e2d432faf8b425e150bee4c extras
hug land (crab): step: local green 830998967cff15c30e2d432faf8b425e150bee4c macos
landed cbcb7d7 on main 2026-12-25: Test: the agent section is at most half its shipped length and keeps every…
landed a594f5d on main 2026-12-25: Shorten the hug section setup puts in AGENTS.md to half its length (sm4px7)
landed 9fc3a47 on main 2026-12-25: Changelog (sm4px7)
landed a25c2e6 on main 2026-12-25: Section: delivery rule reworded, a todo task can be asked about; hash and…
landed 8309989 on main 2026-12-25: Land sm4px7 on main (sm4px7)
hug land (crab): on main 830998967cff15c30e2d432faf8b425e150bee4c (CI RUN 51747952955, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2612.0.46 (cbcb7d7)
## History
- 2026-12-25T02:21 todo -> doing/active (take)
- 2026-12-25T03:05 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-25T03:05 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T03:05 review 1 acknowledged by crab
- 2026-12-25T03:06 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  AMEND, wording only; I read the whole text and every rule an agent acts on is still there. 1) 'by hug itself; none polls' reads badly: write 'hug hands requests and answers to the agent doing the task, else to the coordinator (hug task coordinator NAME); never poll for them.' 2) Put back in five words what no command says before you try it: a todo task can be asked about without taking it. Update AGENTS.md and today's hash. No full cli run needed, the tests that pin the text and repocheck are enough. Then tick 2 yourself: I approve the text with these two.
- 2026-12-25T03:06 answer 1 delivered to panda (01a2abdc-40fa-7725-bd31-e57360c98759): hug's PiG extension, pid 6169
- 2026-12-25T03:09 panda read the answer: hug task note sm4px7 "Review AMEND done at a25c2e626db2bfd28067769b2a02833fbeb2227b (was 9fc3a47ba): (1) DeliveryRule now 'hug hands requests…"
- 2026-12-25T03:09 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T03:09 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-25T03:09 review 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T03:11 outcome 1 acknowledged by crab
- 2026-12-25T03:11 review 2 acknowledged by crab
- 2026-12-25T03:11 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE a25c2e626db2bfd28067769b2a02833fbeb2227b
- 2026-12-25T03:11 answer 2 delivered to panda (01a2abdc-40fa-7725-bd31-e57360c98759): hug's PiG extension, pid 6169
- 2026-12-25T03:17 handed to crab: panda's session went silent (last seen 2026-12-18 02:46)
- 2026-12-25T04:00 doing/active -> done (done, by release v2612.0.46: every check holds); was doing_since: 2026-12-25T02:21
