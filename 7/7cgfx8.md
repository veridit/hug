---
id: 7cgfx8
title: "pig is the home of a hug team; Claude Code, Codex and Antigravity are guests"
state: todo
type: feature
priority: "medium"
assignee: []
labels: ["team"]
rank: "zzzzzzzzzzzl"
created: 2027-01-02
updated: 2027-01-02
parent: "gegp1a"
---

## Goal
One written strategy: full team control in pig, tasks, memory and messages everywhere, other agents driven as members.

## Purpose
Jørgen, 2 January 2027: 'I just want you to understand and that we agree on this major kind of vision for a strategy a bit more like t3 code.'

## Principle
Team features are built for pig first; tasks, memory and messages stay whole in every tool; what a guest lacks is said.

## Details
Jørgen in chat, 2 January 2027: "I think we're going to aim for perfect PIG integration or a tool like PIG and then sub-par support for other tools such as Claude Code, Codex and anti-gravity but for those will work perfectly for using hug messages. Tasks and so on but the full control. I think we're going to reserve only for pig as the other ones don't support all the things it would like to do. So it would be a warning that it's a sub-par experience to drive the team but it can be integrated into the team meaning we could drive instances of the other clients. ... a bit more like t3 code."

crab's reading, three levels (he has not confirmed it yet, check 1):
1. HOME, pig (or a tool as open as pig): everything. Panel, colours, compaction, restart, waking, cost, limits, team page. New team features are built for pig first and need not wait for the others.
2. EVERYWHERE, no second class: tasks, memory, messages and the agent's own name in Claude Code, Codex and Antigravity. A fault there is a fault.
3. GUESTS: hug may start and drive a Claude Code, Codex or Antigravity as a team MEMBER: give it a task, send it a message, see whether it works, stop it, resume it. What a guest lacks is shown, not hidden. A person who runs the FOREMAN from one of them gets one plain warning of what is missing there; it is not refused.

T3 Code for comparison (docs/user/faq.md v0.1.13; server/src/provider/builtInDrivers.ts): a frame that drives other agents, one driver per agent, each with its list of what it can do, and ACP for the rest. All agents are equal there; with us pig is home and hug holds the team, board and memory.

TODAY: hug team run refuses a member whose harness is not pig (hug team help). Doors seen in the installed tools' --help: claude --input-format stream-json, --resume, --fork-session; codex app-server (marked experimental), exec, resume, fork. Antigravity's not checked today. 5dxzxe has crab's earlier trial of pig --mode rpc and his target of 6 December.
NOT TRIED: a live guest. Claude Code's login has expired here and Codex is set to a model his account can't use (ykxvxk waits for the same).
ORDER: after compaction, restart and the team page; first one guest end to end (one small driver), then the next. No frame for drivers before the second guest needs it.

## Depends on

## Acceptance
- [x] @jhf: this is the strategy he means
- [ ] README.md and AGENTS.md say it in a few plain lines, with a table of what works where, each cell tried
- [ ] A foreman run from another tool than pig is told once what it lacks; not refused
- [ ] One guest (Claude Code or Codex) takes a real task as a member: started, messaged, stopped and resumed by hug, seen on the team page; cost noted

## Notes

crab: Jørgen CONFIRMS the strategy, 2 January 2027: "Yes, that's exactly what I meant, because we're doing many special things more than T3 code does, and we're doing that to improve the team. But we might not be able to do all of our tricks in other harnesses. ... But we can do them in PIG. That is why it's our preferred work." And for people "who are not married to Pig yet or to Pi": use hug by MCP, perhaps ACP.

ACP AND MCP, read today. MCP: an agent calls tools (hug mcp is that, over stdio only). ACP, Agent Client Protocol: a client (editor, hug) drives an agent: starts a session, sends prompts, gets messages, tool calls and permission requests back (agentclientprotocol.com/get-started/related-protocols). Not IBM's Agent Communication Protocol, which went into A2A in 2025. So for hug:
 a. hug as ACP CLIENT: the door to guests. One driver instead of one per tool: agy acp (seen in agy 1.6.2 --help on this Mac), codex-acp and claude-agent-acp (adapters, listed on agentclientprotocol.com/get-started/agents), pi-acp. Try this before own drivers for stream-json and app-server.
 b. hug as ACP AGENT: an editor such as Zed talks to hug's foreman or to a member as if it were one agent. Possible, later, only if somebody wants it.
 c. ACP over the network: the proposal is 'Active', not finished (rfds/streamable-http-websocket-transport, revision of 2026-10-30).

GOOGLE. The models of his subscription may NOT be moved into pig. Antigravity's terms, section 6 (antigravity.google/terms, read today): forbidden "using entitlements or credentials (such as OAuth tokens) ... outside the official Antigravity runtime" and "repurposing the Antigravity harness to act as a raw model proxy for an external agent loop"; may cost the access. Permitted: "wrapping it with a third-party user interface (e.g., via agent client protocol), calling it as a tool or subagent from another harness, using the Antigravity CLI in headless mode". So Gemini in pig needs an API key (paid per use), and Gemini on the subscription joins as a guest through agy acp. He tried Antigravity from outside before and it did not work with the subscription; agy acp is not tried yet.

check 1: Jørgen in chat, 2 January 2027: 'Yes, that's exactly what I meant'

crab: A2A beside ACP, asked by Jørgen 2 January ('does hug acp make sense, or hug using acp?'). agentclientprotocol.com/get-started/related-protocols: 'Use ACP when a program drives an Agent and stays involved during each turn. Use A2A when an agent hands a task to another agent, often one run by a different party, and that agent handles it on its own.' For hug: (1) hug USING ACP as the client, to run guests: yes, first. (2) 'hug acp', hug as the agent an editor talks to (Zed): a small thing later, in front of the foreman. (3) A2A: a door between teams of different owners: the sharing link (zj3xse) may be an A2A agent card with a task list behind it, as its tasks look like ours; weigh it there. Inside one team hug's own board and messages do this already.
