---
id: zrym8c
title: "hug team run keeps its members when the window closes"
state: "doing"
type: feature
priority: ""
assignee: ["sheep"]
labels: ["team"]
rank: "000000000003"
created: 2027-01-01
updated: 2027-01-01
parent: "gegp1a"
budget: "15.00"
doing_since: "2027-01-02T00:25"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "8.00"
held_by: ["sheep"]
---

## Goal
Closing the window, or Cmd+Q, stops no agent; hug team run NAME opens it again and Ctrl+Q comes back.

## Purpose
Jørgen, 1 January: 'A combination - progress when I'm away - AND - connect to members when I'm running on my laptop.' On the design: 'Yes, I think we shall build it this way, except for the shortcut brings you back.'

## Principle
The agent's own screen has the whole terminal; hug draws nothing over it. tmux is underneath and he never meets it. What cannot run there runs as today.

## Details
Piece 1 of the design note on zxrb07 (read it, and "AGREED, Jørgen in chat" below it, first).

What changes: hug team run ROLE|NAME, in a terminal, starts the run inside hug's own hidden tmux server (tmux -L hug, hug's own config file, never the user's ~/.tmux.conf) and attaches this window to it. hug team run NAME of a member that runs there opens it. hug team stop NAME works as today (the live file records pane and socket).

Config tried by crab: status off; prefix None; mouse off; escape-time 0; extended-keys always; extended-keys-format csi-u; terminal-features *:extkeys:RGB:focus:clipboard; window-size latest; one bind -n C-q detach-client.

The key: Ctrl+Q, one setting changes it (hug settings, internal/env or the config the other keys use). jcode: no default on Ctrl+Q (its only "ctrl-q" is a sample in a test, router_transfer.rs:574). agy: still to look at; write what you find.

As today, in its own window: no tmux on PATH, Windows, no terminal, or already inside a tmux pane that is not hug's (crab starts members with tmux -L team). One plain line says why when a person could expect otherwise. Never another tmux server than hug's own, never kill-server on anyone's.

Environment: the run inside the server must carry the starter's HUG_*, PI_*, PATH and keys' variables as a direct start does; a tmux server keeps the environment of its first start, so pass them per session (new-session -e), and test it with a second member started from another environment.

Not in this piece: the TEAM page in hug tui, the server over ssh, a Go emulator.

## Depends on

- 8ppt3y
## Acceptance
- [ ] Test (internal/tmuxtest, a stand-in pig): hug team run starts the member in hug's own server and attaches; killing the attached client leaves the member running
- [ ] Test: hug team run NAME of a running member attaches to it and starts no second one
- [ ] Test: Ctrl+Q, as byte 0x11 and as CSI 113;5u, detaches with exit 0 and the member runs on; the setting moves it to another key
- [ ] Test: a second member started from another environment gets its own HUG_*, PI_* and PATH
- [ ] Test: no tmux, no terminal, Windows or inside another tmux: runs as today
- [ ] Test: hug team stop NAME ends that member and leaves the server's other members running
- [ ] Live: a real pig in it: Shift+Enter, Option+arrows, paste, wheel, colours, and the time from Ctrl+Q to the shell, noted; agy's use of Ctrl+Q noted
- [ ] @jhf: has closed the window on an agent, opened it again and come back with Ctrl+Q

## Sessions
- 2027-01-02T00:26 session pig:01a2d391-f96f-73bc-84df-60587f3360ad by sheep from pig:hug-base-engineer-a0e09786

## Notes


## History
- 2027-01-02T00:25 todo -> doing/active (take)
