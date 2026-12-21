---
id: 0swxv5
title: "hug instances on several machines talk to each other securely"
state: todo
type: spike
priority: "normal"
assignee: []
labels: ["team"]
rank: "zzzzzzzzzztc"
created: 2026-12-17
updated: 2026-12-17
parent: "hcasbj"
---

## Goal
One hug core per machine finds and talks to the others (members, presence, messages, team runs), using a proven secure library.

## Purpose
Jørgen 2026-12-17 21:26Z: set up the cloud server by hand first (3da8n0), then a general hug that talks to other hug instances, directly if a library exists that is secure enough.

## Principle
Reuse, do not build crypto. First candidate: Tailscale's Go library tsnet, which embeds a tailnet node in hug, so peers are authenticated by the tailnet and nothing is public. Git stays the sync for boards and files; this channel is only for live things (presence, delivery, starting a member on machine X).

## Details
Compare tsnet with plain ssh between machines and with libp2p on: identity and auth, what an outsider can reach, binary size, Windows, offline behaviour. Waits on the core (hcasbj, y61j85) and on two real machines (3da8n0).

## Depends on

- 3da8n0
## Acceptance
- [ ] A note compares the options on identity, attack surface, size and Windows, with a recommendation Jørgen approves
- [ ] Prototype: hug msg send from the laptop reaches a member on the server through the chosen channel, noted

## Notes
