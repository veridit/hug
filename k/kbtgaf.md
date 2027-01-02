---
id: kbtgaf
title: "hug team run with its output thrown away starts an agent nobody sees"
state: todo
type: bug
priority: ""
assignee: ["badger"]
labels: ["team"]
rank: "zzzzzzzzzzzw"
created: 2027-01-02
updated: 2027-01-02
parent: "gegp1a"
budget: "3.00"
---

## Goal
hug team run asks for a real terminal: with input or output on /dev/null it runs in place, as without a terminal.

## Purpose
crab, 2 January 2027, v2701.1.1: 'hug team run engineer --name maple </dev/null >/dev/null' exits 1 and leaves the member in hug's hidden tmux server; the same with output to a file runs in place and exits 0.

## Principle
One way to ask 'is this a terminal', for all of hug.

## Details
huginn/internal/team/picker.go:41 isTerminal asks for os.ModeCharDevice, which /dev/null has too. cli/draft.go:74, tui/start.go:155 and tui/termanswer.go:107 use term.IsTerminal. Also: the two sessions of my try stayed in tmux -L hug as dead panes, nobody attached: a hosted run that ends with nobody attached leaves its session behind for good. See what removes them (hug team run NAME showing the last screen once is good; forever is not).

## Depends on

## Acceptance
- [ ] Test: with /dev/null as input and output nothing is hosted, and the exit code is the run's own
- [ ] Guard: no ModeCharDevice as a question for a terminal in the tree
- [ ] Test: a dead session in hug's server that nobody is attached to is removed by the next hug team run, after its last screen could be read for a day

## Notes
