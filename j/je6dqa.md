---
id: je6dqa
title: "hug names every Antigravity and PiG agent that has no name, as jcode does"
state: todo
type: feature
priority: "high"
assignee: []
labels: []
rank: "zzzzzzzzzzze"
created: 2026-12-09
updated: 2026-12-09
---

## Goal
Every agent hug sees has its own short nickname at once: if it has none, hug gives it one; never the model or app name.

## Purpose
Jørgen 2026-12-09 13:15Z: he runs many instances of the same model in Antigravity and PiG; a model name cannot tell them apart. jcode already names its sessions.

## Principle
One rule for all apps: a name is unique among live agents and stays with the session. hug picks one only when the agent has none; the agent may rename itself.

## Details
Today (grw097, v0.7.137): an unnamed Antigravity or PiG agent is refused until it runs 'hug msg name NICK' (grw097 check 1, ruling (a)). Observed 12-09 in seid-lang: Antigravity asked on j9kwpt as 'antigravity' (design_asked_by: antigravity), the app name, which every Antigravity conversation would share; memory psm3yf: without a name hug falls back to the model name, shared by all Gemini conversations. Change: at the first hug contact (SessionStart hook, first hug command or MCP call) an unnamed conversation or PiG session gets a free name from the same kind of list jcode uses (animals), bound to it, and is told 'hug named you NAME; rename: hug msg name NICK'. hug task --as and asked_by use that name. Depends on j2ks7d (hug must first identify the Antigravity caller in and out of the sandbox and over MCP).

## Depends on

- j2ks7d
## Acceptance
- [ ] An Antigravity conversation and a PiG session with no name each get a distinct free name at first contact and are told it with the rename fix (test)
- [ ] Two conversations of the same model get two different names; a model or app name (gemini, antigravity, pig) is never used (test)
- [ ] hug task ask/take from an unnamed agent records its given name, not the app or model (test)
- [ ] Live: two Antigravity conversations in seid-lang show two names in hug msg who (note)

## Notes

crab 22:16Z: live evidence for check 2: on v0.7.142 the agy in seid-lang named itself 'antigravity' through MCP msg_name and hug accepted it ({"harness":"antigravity","name":"antigravity",...}). The app name is exactly what this task forbids: msg_name/hug msg name must refuse app and model names too (antigravity, agy, pig, gemini, claude, gpt, kimi ...), with a fix naming a free nickname, not only hug's own picks.
