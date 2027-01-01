---
id: 8ppt3y
title: "hug team ls and stop see only their own project's members"
state: "doing"
type: bug
priority: ""
assignee: ["sheep"]
labels: ["team"]
rank: "000000000001"
created: 2027-01-01
updated: 2027-01-01
budget: "3.00"
doing_since: "2027-01-01T22:13"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "1.50"
held_by: ["sheep"]
---

## Goal
In one project, hug team ls, hug team stop and pig's team lines never show or stop another project's agents.

## Purpose
crab, 1 January: in a new board in /tmp and in seid-lang, hug team ls says 'engineer 2 live: badger, sheep' (hug's members), and the foreman's team lines in pig show them as 'no task'. hug team stop NAME looks members up the same way: from Seid's folder it would end hug's sheep.

## Principle
A member belongs to the project it was started in. Outside every project nothing is stopped; ls may list all and says which project each is in.

## Details
huginn/internal/team/main.go: Config.Board is set (gitbranch.Locate(c.Cwd).Common) only in the run branch (about line 203). The stop and ls branches (about 108 and 129) build a Config without it, and here() (live.go) takes an empty Board as every board. Set it in one place for all, and do not let stop treat an empty Board as every one. help already promises 'ends that one member of this repository'.

## Depends on

## Acceptance
- [ ] Test through Main: two repositories, a live member in each: ls in one names only its own; red before the fix
- [ ] Test through Main: stop NAME for a member of the other repository refuses, says where it runs, and ends nothing
- [ ] Test: in a worktree of the repository ls and stop see its members
- [ ] Test: outside a repository stop refuses; ls lists all with their project

## Sessions
- 2027-01-01T22:14 session pig:01a2d2e7-34d1-70fc-a63d-ed85ed274964 by sheep from pig:hug-base-engineer-a12621de

## Notes


## History
- 2027-01-01T22:13 todo -> doing/active (take)
