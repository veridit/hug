---
id: yc7kgz
title: "hug's pig extension shows usage against time passed"
state: todo
type: feature
priority: ""
assignee: ["panda"]
labels: ["team"]
rank: "zzzzzzzzzzzx"
created: 2026-12-25
updated: 2026-12-25
budget: "6.00"
---

## Goal
The usage-pace extension Jørgen had made ships in hug: /usage and one footer line, for every account pig is signed in to.

## Purpose
Jørgen 2026-12-25 23:08Z: 'talk to the other agent and move the code into hug'. It is r7pveh check 2: usage read against how much of the window has passed, so he sees if he can keep driving at this speed.

## Principle
Move the code as it is (944 lines with tests), change only what the move needs: hug's SDK import path, package names, the cache in hug's own cache folder. The look stays as Jørgen has it. Credentials: tokens only from pig (GetModelAuth), sent only to that provider's host, no redirects, never written, logged or put in an error; auth.json is read for provider names only. Many pig sessions share one read per five minutes, also when they start together. An unknown answer shows nothing or the last numbers with their age, never a wrong number and never an error in the session. A setting turns it off, and then nothing is asked over the network.

## Details
Source: ~/.pig/agent/extensions/usage-pace (accounts.go, extension.go, render_test.go, pace/). Written by kite, who is asked for a handover (message k3fvam); its answer goes in a note here. Only read that folder: Crab removes it when hug's version is installed. pig/hug/extension.go is also changed by 0stvf7 (Sheep): keep the usage code in its own files, one call in extension.go.

## Depends on

## Acceptance
- [ ] Test with a fake server per provider: right rows from recorded answers without personal data, and a 401, 403, 429, broken JSON and no network each give the row the old code gives
- [ ] Test: no token in the cache file, an error or a rendered line, and a redirect to another host gets no token
- [ ] Test: ten sessions starting together make one read per account
- [ ] Test: turned off in hug's settings, there is no request, no footer part and no /usage
- [ ] Live: a pig with only hug's extension shows the same rows as kite's (both captures in a note, e-mail addresses removed)
- [ ] Crab: the old folder is out of the way after the release, and one usage line is shown, not two

## Notes
