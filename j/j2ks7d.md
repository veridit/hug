---
id: j2ks7d
title: "hug msg in Antigravity: sandbox can't reach agy, unsandboxed looks like jhf"
state: "doing"
type: bug
priority: "high"
assignee: ["bird"]
labels: []
rank: "zzzzzzzzzzzy"
created: 2026-12-09
updated: 2026-12-09
doing_since: "2026-12-09T13:52"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
An agent in Antigravity can send hug msg as itself, sandboxed or not, and hug never names it as the person at the terminal.

## Purpose
Jørgen 2026-12-09 12:03Z relayed an agy agent: in the default sandbox hug msg finds the conversation but cannot dial the agy server; unsandboxed, it is jhf.

## Principle
Verify the caller, never guess: when hug cannot verify an agent it refuses with a fix: line that works; it never falls back to the person.

## Details
Verbatim from the agy agent (seid-lang, 2026-12-09): 'inside the default sandbox hug msg detects the agy conversation ID f78bf129-... via env/ancestry but cannot dial localhost:60740, while unsandboxed runs execute via an external helper without that ancestry so hug msg identifies the caller as jhf at a terminal — so I avoided sending via hug msg not to spoof you.' Code: huginn/internal/msg/agents.go verifyAgy (:140, :154) needs ANTIGRAVITY_LS_ADDRESS and the agy process ancestry. grw097 (v0.7.137) shipped agy nicknames; bonehound's live check owl2 ran outside the default sandbox. Questions for the design: what the sandbox allows (files? a unix socket? the transcript dir?), and how an unsandboxed helper run can be recognised as agy's (env ANTIGRAVITY_* present but no agy ancestor: refuse, never the person).

## Depends on

## Acceptance
- [ ] Reproduced with a scratch agy in its default sandbox: hug msg send fails today; after the fix it sends as the conversation's nickname (note with transcript)
- [ ] An unsandboxed agy run (external helper, no agy ancestor, ANTIGRAVITY_* set) is never identified as the person: it is verified as the agent or refused with a working fix: line (test)
- [ ] Jørgen sends hug msg from Antigravity once after release (person check)

## Notes


crab 12:56Z, from jhf's live agy in seid-lang (2 screenshots): three seams. (1) MCP path: agy's hug mcp msg_* fail 'no session of the jcode daemon that runs this hug mcp ... has this msg_who call open' (the MCP caller check knows only jcode). (2) sandboxed CLI: 'dial tcp [::1]:60740: connect: operation not permitted'. (3) unsandboxed CLI: outer helper, hug sees 'you are jhf at a terminal'. All three in scope; bird told. PiG side (same session): pig 74549 in seid-lang started 2026-12-08 11:27 local, before hug's PiG extension was installed (~/.pig/agent/hug created 12-08 23:06; settings.json loads pig-extension/985c686099a8); ~/.pig/agent/hug/runs is empty, so no pig run has the extension: PiG needs a restart, not a fix.
## History
- 2026-12-09T13:52 todo -> doing/active (take)
