---
id: sqmry3
title: "hug team run picks a name already live; hug msg cannot reach it"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzw"
created: 2026-12-20
updated: 2026-12-20
parent: "z4azhr"
---

## Goal
A member name picked by hug team run is unique among live sessions, and hug msg can still reach a session when two share a name.

## Purpose
21:22 a pig member lion (repo, hug) and a jcode lion (global, iTerm2 review) were both live; hug msg send lion went to neither and refused, and there is no address by session id. crab had to type into the tmux pane.

## Principle
Pick against every live name in hug msg who, global and repo. Never guess between two sessions: refuse and name both with an address that works.

## Details
hug msg who shows both lion rows; send by id says not an address.

## Depends on

- 1qy8cq
## Acceptance
- [ ] Test: hug team run never picks a name in hug msg who
- [ ] Test: with two live sessions named X, hug msg send X refuses and its fix line gives an address (X@repo or the id) that delivers

## Notes

crab 21:23: exact refusal, sent from /Users/jhf/Projects/hug: 'hug msg: lion names two live sessions: jcode session ... (in /Users/jhf/Projects/iTerm2-review-895c) and PiG session ... (in /Users/jhf/Projects/hug); nothing was sent'. hug msg help says a NAME resolves to 'its live session in your repository, else the one live NAME in your client', so the repo session should have won: the code contradicts the help.

crab 00:42: this also broke hug team run's CI wake for lion (1qy8cq): 'could not wake lion after CI run 50657927320: lion names two live sessions'. hug team run knows its member's session id and should deliver by it.
