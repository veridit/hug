---
id: q66dfa
title: "An expired login is told to the person at once, and the pokes stop"
state: todo
type: bug
priority: ""
assignee: []
labels: ["team"]
rank: "zzzzzzzzzzzv"
created: 2027-01-02
updated: 2027-01-02
---

## Goal
When an agent cannot work because its login expired, the person hears it once, with the command that cures it.

## Purpose
2 January 2027: the Anthropic login expired at 02:19. Foreman and both engineers stood still until 11:27, eight approved tasks did not land, and nobody told Jørgen.

## Principle
An error only a person can cure goes to the person, never to another agent with the same fault. Said once, gone when cured.

## Details
The turn's error stands in the PiG session file: an assistant message with empty content and the provider's error ("OAuth refresh failed for anthropic: token refresh HTTP 400: invalid_grant ... Refresh token expired"), 2027-01-02T01:19:23Z sheep, 01:19:28Z badger. hug team run poked badger on into the same error (01:25, 01:31), called it "idle, pokes used up" and wrote that to the foreman, who had the same expired login.
Who can act is the person: log in again (pig: /login). So: hug team run reads the last turn's error; one that no poke can cure (login expired, no credit, model unknown) stops the pokes, is shown as the member's state in hug team ls, hug msg who and the agent's panel ("cannot work: login to anthropic expired, 02:19"), and is told ONCE per provider to the person, outside the agents: hug tui's requests and a macOS notification (terminal-notifier is not installed here; osascript is). When a turn works again the state goes by itself and the members that stopped for it get one poke.
A rate limit or a network fault is another thing (8v9n71, no network: say it once).

## Depends on

## Acceptance
- [ ] Test: a member whose last turn ended in an expired login gets no poke, and hug team ls says cannot work, why and since when
- [ ] Test: two members with the same expired login give the person one notice, with the login command
- [ ] Test: after a turn that works the state is gone and the stopped members get one poke each
- [ ] @jhf: has seen the notice, or says the form is right

## Notes
