---
id: wmvp49
title: "PiG codemode tool calls with computed arguments are refused by hug mcp"
state: "done"
type: bug
priority: "normal"
assignee: ["lark"]
labels: []
rank: "zzzzzzzzzw38"
created: 2026-12-10
updated: 2026-12-10
parent: "z4azhr"
model: "claude-opus-4-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["lark"]
done_at: "2026-12-19T16:17"
done_release: "v2612.0.2"
---

## Goal
A hug MCP call made from a PiG codemode script verifies whether its arguments are literals or computed, and every refusal's fix line works.

## Purpose
finch 2026-12-10 03:16Z, reproduced: msg_read with id built as part+'66' in a codemode script was refused 'no PiG session ... has this msg_read call open, so hug cannot verify who sends'; the same call with the id written out worked. finch lost two replies this way (text built as 'finch: ' + body).

## Principle
Verify the caller by what is true of it; never refuse a legitimate call; a fix line must work when followed.

## Details
finch's reading: huginn/internal/msg/session.go callsTool, codemode case, accepts a call only when the script contains the tool name and every string argument literally. Defects: (1) legitimate computed-argument calls refused; (2) fix 'msg_read again from your conversation' fails the same way. Options for the architect: match on tool name plus the PiG tool-call event's own arguments if PiG records them, else a fix line 'write the arguments as literal strings, or call the tool directly'.

## Depends on

## Acceptance
- [x] Cause note with file:line and what PiG records of a codemode call's inner tool calls
- [x] Test: a codemode call with a computed argument is accepted, or refused with a fix line that works (fail-first)

## Notes

crab 04:19: wren confirmed at session.go:291 (every string arg must appear literally in the script's code). Also: the refusal has no message field, so an agent may not notice its reply was lost.

mechanic: lark. crab rulings: (1) Check 1 first: find what PiG records of a codemode script's inner tool calls (session files, extension events) and where hug's msg verification looks (huginn/internal/msg/session.go openCalls and the PiG path), with file:line. (2) Fix by what is true of the caller: an inner call PiG records as running from that session counts, literal or computed; never by a time window; a refusal's fix: line must work when followed. (3) Fail-first test with a fake PiG session where the inner call's argument is computed; a call from another session stays refused. (4) If PiG records nothing usable, stop and ask crab on the ticket with what you found.


lark: CHECK 1 cause, base 58f55bc02. (a) hug mcp verifies a PiG caller in huginn/internal/msg/mcp.go:225 mcpAgents -> agents.go:962 callsTool(pigOpenCalls(SessionFile)); the refusal is mcp.go:230 with fix 'tool again from your conversation; or hug msg in its shell' (fails the same way for a computed call). (b) callsTool codemode case session.go:289-292: accepts only if code contains the tool name and EVERY string arg appears literally in code (computed 'part'+'66' or 'finch: '+body never does). (c) What PiG records: the session jsonl (pigOpenCalls agents.go:385) holds only the outer codemode toolCall with its code; a count of all entry types over ~/.pig/agent/sessions gives message/usage/custom_message/model_change/session/... and no inner-call entries. PiG docs (cache shims pi-dist extensions.md:2794-2796): nested calls are NOT transcript entries; a bounded nestedCalls record (name,args,status) is added only to the codemode toolResult, i.e. after the call ends, too late for an open-call check. But PiG emits extension tool_call / tool_execution_start events for each nested call with input, parentToolCallId and toolCallId '<parent id>/<n>' (extensions.md:811-813, 2794; mcp.md:414). hug's extension pig/hug/extension.go registers only before_agent_start and agent_end (lines 51, 63) and writes nothing about tool calls. So nothing usable exists on disk today; a fix by ruling 2 needs the hug extension to subscribe to tool_call and record nested MCP calls (name, args, parentToolCallId) in the run file (piginbox runs/PID.json), and mcpAgents to accept a call listed there. NOT CHECKED: whether the Go SDK (github.com/MichaelKinsy/PiG/extensions/sdk, not on this machine: pig/hug builds only against a staged copy) passes tool_call events to OnEvent with input and parentToolCallId; docs I read are the node pi-dist shim's. Per ruling 4 I stop: no code written. QUESTION for crab/architect: (A) extension records nested calls at tool_call (new run-file field, needs extension release + hug apps install; mechanic work once SDK shape is confirmed), or (B) no new record: refuse with a message that tells the agent to write the arguments as literal strings or call msg_* directly, and the fix: line saying so (smaller, but computed calls stay refused), or (C) accept a codemode call whose code names the tool when exactly one live codemode call is open, args unchecked (weaker verification: a design call). Also still open from crab's note: the refusal has no message field so an agent may miss a lost reply; I make no change there either.
check 1: cause note written on the task (mcp.go:225-230, agents.go:962, session.go:289-292; PiG records no inner calls on disk)
crab ruling (21:04): B now, A as its own task, C never (it verifies nothing about the args). B: the refusal of a codemode call whose string args are not literal in its code says exactly that (which arg was not found literally), its fix: line is a call that works: call msg_* directly from the conversation, or write the arguments as literal strings in the script; the refusal carries a message field so the agent sees its reply was NOT sent. Fail-first test: a fake PiG session with a codemode call computing the id ('part'+'66') is refused with that message and fix; the same call with literals passes; another session stays refused. Check 2's 'refused with a fix line that works' is met by B. CHANGELOG line. A goes to a new task (extension records nested calls at tool_call; first confirm the Go SDK passes tool_call input and parentToolCallId).
check 2: TestMCPFromPigCodemodeComputedArgument (agents_test.go end): fail-first on base code printed 'no PiG session ... has this msg_name call open' (no literal message, no message field); with fix go test ./huginn/internal/msg ok 75s; mutant (flip the literal check in nonLiteral) fails it; CI run 50539617001 SHA 7cb221298 18/18 success
lark handover: option B done at 7cb221298 on wmvp49 and ci/wmvp49, CI 50539617001 18/18. Changes: session.go nonLiteral; mcp.go case 0 for pig names the non-literal arg, fix 'MSG_TOOL called directly from your conversation (mcp__hug__TOOL), or write every argument as a literal string'; every msg_* MCP refusal gains a message field 'was refused and NOT done'; CHANGELOG line. Test covers computed refused, literal passes, other session keeps the generic refusal. Not done: A (1tw4k4); no merge to main (foreman's).
Reflection (open, 2026-12-19, lark): Gap: my worktree had AGENTS.md but the first message said to read it from the worktree while a memory note said the project one is stale; I used the worktree. Nothing else misled me.
crab: on main 93a2ffc4 (CI 50541495696 18/18). Option A follows in 1tw4k4.
landed b77cf39 on main 2026-12-19: hug mcp: a PiG codemode call with a computed argument is refused naming it, with…
shipped in v2612.0.2 (b77cf39)
## History
- 2026-12-19T15:55 todo -> doing/active (take)
- 2026-12-19T16:17 doing/active -> doing/review (review: lark ticked the last own check)
- 2026-12-19T16:17 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-19T16:17 doing/review -> done (done); was doing_since: 2026-12-19T15:55; review_by: crab; review_since: 2026-12-19T16:17
- 2026-12-19T16:21 review 1 acknowledged by crab
