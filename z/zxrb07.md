---
id: zxrb07
title: "hug team: start, restart and attach to members (to discuss)"
state: "todo"
type: feature
priority: "high"
assignee: []
labels: ["team"]
rank: "zzzzzzzzzw6"
created: 2026-12-10
updated: 2026-12-10
parent: "gegp1a"
stage: "ready"
model: "claude-fable-5-2"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
Jørgen and the foreman can start, restart and attach to team members at will, in jcode, PiG or Antigravity.

## Purpose
Jørgen 2026-12-09 23:13Z, dogfooding the PiG team (epic gegp1a).

## Principle
Built on hug's names, msg, tasks and hug.toml on hug/tasks; same for jcode, PiG and Antigravity.

## Details
To discuss with Jørgen before design: spawn, restart after crash or upgrade, attach a terminal to a running member.

## Depends on

- zrym8c
## Acceptance
- [x] A design note agreed with Jørgen
- [ ] Jørgen starts and attaches to a member from hug

## Questions
- 2026-12-10T11:28 question 1 by crab to jhf (check 1):
  finch's one-window design: tmux keeps every member running, window 0 is hug's team view (Space peeks, Enter jumps in, a key goes home), hug team up restores all after a crash. Three choices, crab's proposal in brackets: home key (tmux prefix + 0); stop asks the member to note its state first (yes); foreman in window 1 of the same session (yes). Agree?
  answered 2026-12-10T12:13 by jhf:
    I wonder if Tmux is the right thing. We can use it, but if we might need to do something else that is more integrated into Go, so we can eventually use it in our own TUI. So, I can connect to the different agents even if I don't have a separate terminal or a separate tab.
- 2026-12-10T12:19 question 2 by crab to jhf:
  finch's round 2: you get agents inside hug's own TUI either way, because hug draws each agent's screen itself. Behind it sits a small 'host' that keeps agents running when the TUI exits: tmux at first, hidden and never shown, swapped for a Go host (2-3 weeks) if a trial is clean. The trial: an engineer spends ~2 days on a small Go program that runs pig, jcode and agy inside it, then you run one real agent in it for an hour each (3 hours) and list what breaks. Clean: Go host, tmux goes. Not: tmux stays. Go, with you doing the 3 hours?
  answered 2026-12-10T18:47 by jhf:
    Let's discuss an intelligent design for PTY forwarding an escape sequence to get out of it. This is basically a lightweight TMUX inside our harness embedding something else, right? I have to know what kind of architecture you're thinking of here.
- 2027-01-01T20:21 question 3 by crab to jhf (check 1):
  Is this how you want to go into an agent from hug tui?
  
  You said: connect to members when I'm running on my laptop. In `hug tui` there would be a team page:
  
  ```
  TEAM
  > 🐑 sheep   working   0rj6k2 team lines in PiG     4 min   $1.20
    🦡 badger  working   ayvw9p edit in a draft       1 min   $0.80
    🦀 crab    waiting   for the tests                6 min   $3.10
  
  Enter open · m message · Space peek · s stop
  ```
  
  - **Enter** opens the agent's own real screen, full size. You see it work and type to it, as if you had started it there
  - **Ctrl+]** brings you back to `hug tui`. The agent goes on
  - Closing a window stops nobody. Open it again from any window
  - Later an agent on the server stands in the same list and opens the same way
  
  I have tried the opening and going back with a real PiG: colours, Shift+Enter, Option+arrows, pasting and the wheel all work. Underneath it uses tmux, but you never see or learn it.
  
  My earlier plan was to build our own terminal, two to three weeks. This is a few days, and that can still come later.
  
  (a) Yes, build it
  (b) Yes, but another key than Ctrl+]
  (c) No, in your words
  
  I suggest (a).
  withdrawn 2027-01-01T20:24 (withdrawn by crab: answered in chat, 1 January: Jørgen: 'Yes, I think we shall build it this way, except for the shortcut brings you back. That one is convoluted on a Norwegian keyboard on the Mac.')

## Notes

crab 23:23Z, Jørgen: members need not all run; shut down to spare cache/cost but keep context. Found: pig has --fork <session> (fork a session into the current dir), --session <id> and --continue; jcode's swarm spawn has no fork option (crab's tool), jcode /btw makes a child session with history for an interactive user. Idea for round two: a primed base session per role (read AGENTS.md, BRIEF, the role's code areas), never worked in; each task forks it (pig --fork BASE), and the fork is stopped after its report. A fork started within the provider's cache window reuses the cached prefix.

crab 23:25Z, Jørgen: a fork gets its own distinct, easy-to-pronounce name (STT-friendly), never wren2.

crab 11:22: Jørgen 10:21Z wants one window: start hug in agent mode, get the foreman, jump to each member's console from there instead of many terminal tabs, open some in their own window when wanted, and save the whole setup so a crash or reboot restores the foreman, every member and their state. 'Needs a design session; technically possible.' crab's first-step proposal for that session: the roster (01z2j0) records each member's harness, session id and folder; 'hug team up' opens one tmux session (tmux 3.6b installed) with a window per member, resuming each session (pig --session ID, jcode resume, agy); running it again after a crash restores everyone, since state lives in the harness session files plus hug tasks and messages; switching is tmux keys or the TUI team view (evkbvm) with Enter to jump; a member can be broken out to its own terminal window. Later, only if tmux limits us: hug's TUI hosts the panes itself. Design note by finch after g681hf.

crab 11:23: Jørgen 10:22Z: Claude Code does this well today (several agents, switch between them in one TUI), but locks you into its model, its harness and its session handling. hug's version is the same experience across jcode, PiG and Antigravity, any model, sessions owned by each harness and restored by hug. finch: study Claude Code's agent switching as the reference for the UX.


finch design: one window for the team is a hug team view plus tmux underneath; tmux is the supervisor Claude Code had to build, and hug already holds what a restore needs. Round one is four commands and no new long-lived hug process.

THE REFERENCE, read today (code.claude.com/docs/en/agent-view and /agent-teams)
Claude Code has two things. Agent view (claude agents, research preview): one screen with a row per session, grouped Needs input / Working / Completed, each row its name, its latest status or the question it asks, and a time. Up and Down move; Space opens a peek panel (the latest output, or the exact question, with a reply box: you answer without leaving); Enter or Right attaches, and the session takes over the terminal with a short recap of what happened meanwhile; Left on an empty prompt detaches back to the table; detaching never stops a session. A background service ("the supervisor") runs the sessions so they keep working with no terminal; a row whose process has exited can still be peeked, and a reply restarts it from its saved conversation. Agent teams (experimental): a lead and teammates; a panel under the prompt lists them (Up/Down select, Enter opens a teammate's transcript and messages it, Escape interrupts it), or split panes through tmux or iTerm2; in-process teammates are not restored by /resume.
What makes it good: one table that says who needs you; peek and reply without attaching; attach and detach that never stop anything; a process that outlives the terminal; restart from the saved conversation. What Jørgen wants beyond it: any harness, any model, sessions owned by the harness.

WHAT hug AND THE MACHINE ALREADY HAVE
- Who a member is and how to bring it back: the agents folder holds, per name, the harness, the session id, the folder and the transcript path (e.g. finch.json: harness pig, id 01a25d0c-..., folder /Users/jhf/Projects/hug). The roster with roles is 01z2j0's [team.NAME].
- Each harness resumes a saved session from its command line: pig --session ID (pig --help), jcode --resume ID (jcode --help), agy --conversation ID (agy --help). A name set at start sticks: HUG_USER=NAME (ruled for je6dqa).
- tmux 3.6b is installed; hug's own tests already start and reap tmux servers (internal/tmuxtest).
- Talking to a member without attaching: hug msg send NAME starts a turn in an idle PiG session and steers a busy one (pig/hug/extension.go:116-124); jcode through notify_session.
- What a member is doing: its hug queue (next --mine), its last note, and after g681hf the idle-since and last-typed times its extension records.

THE DESIGN
D1 tmux is the supervisor. hug team up starts (or finds) one tmux session per board, named hug-BOARD, with a window per member that is to run, each window running that member's harness in its folder with its resume command and HUG_USER=NAME. A tmux server outlives the terminal, so closing the window stops nobody. hug adds no process of its own.
D2 Window 0 is hug: the team view (hug tui's team page, evkbvm), the foreman's console being window 1. The view has the reference's shape: rows grouped Needs you / Working / Idle with work / Waiting / Stopped; each row name, role, harness and model, task and step, last note or what it waits on, minutes idle, unread messages.
D3 Keys, as near the reference as tmux allows: Up/Down move; Space peeks: the last screen of that member's window (tmux capture-pane; no transcript parsing, the same for every harness) with a reply box that sends hug msg; Enter attaches: tmux select-window, so the member's own TUI takes the terminal; one bound key (default F12, a setting) goes back to window 0 from anywhere, because hug cannot catch Left inside another program's TUI. tmux's status line, always visible while attached, shows the team: one cell per member with a mark (! needs you, * working, - idle, z stopped), which hug keeps current by renaming windows.
D4 A window of its own: hug team pop NAME prints (later: opens) a command that attaches a second terminal to the same member (tmux new-session -t hug-BOARD -s hug-BOARD-NAME, then select-window), so two terminals show two members of one team.
D5 Save and restore: nothing new to save. What hug team up needs is the roster and the agents folder; both are on disk. After a crash or a reboot hug team up again starts every member that was up (a machine-local list written by up, stop and start) from its saved session. A member's working state is its harness's session file plus its hug tasks, notes and messages, which is where it already lives.
D6 Not all members run: hug team stop NAME ends its window after sending it one message to note where it stands; hug team start NAME brings it back. The view shows stopped members with their queue, so the foreman sees who to start.
COMMANDS: hug team up, hug team stop NAME | start NAME, hug team go NAME (attach from a shell), hug team pop NAME. hug team alone stays the table of 01z2j0.

WHAT ROUND ONE CANNOT DO, said plainly
- A member started by hand in another terminal is not in tmux; the view shows it as "live elsewhere" and cannot attach to it. It joins at its next start through hug team.
- "Needs you" is only what hug can know: a hug task ask to a person, an unread message from a person, and (g681hf) idle with doable work. A harness's own permission prompt is invisible to hug unless the harness rings the terminal bell, which tmux shows as a flag on the window; whether pig, jcode and agy ring it there is to be tried, not assumed.
- Whether each harness's TUI behaves inside tmux (keys, mouse, colours, images) is untested by me. This is the first thing to try, by hand, before any code: one pig, one jcode and one agy session resumed inside tmux windows, used for an hour.
- Windows has no tmux: round one is macOS and Linux. Only if tmux limits us does hug host the panes itself.
- Forking a primed base session per task (crab's 23:23Z idea) is round two; it needs nothing from this design but D1.

FIRST STEP, for: engineer, after 01z2j0: hug team up / go / stop / start on tmux, with the saved list; the status-line marks; no new view yet (window 0 runs today's hug tui). Tests with internal/tmuxtest and a stand-in harness script: up makes one window per listed member with the resume command and HUG_USER; up again changes nothing; kill the tmux server, up again: the same windows with the same session ids; stop sends the message then ends the window; a member with no saved session is started fresh and its id is saved when it says hello. Then the team page with peek and reply (evkbvm), then pop.
FOR Jørgen TO DECIDE: (a) the home key (F12, or a tmux prefix); (b) whether stop asks the member to note its state first (one turn, costs tokens) or just stops it; (c) whether the foreman lives in window 1 of the same tmux session or stays where it is today (a jcode session outside), which decides whether 'one window' includes crab from day one.
crab 12:15: Jørgen 11:14Z on finch's tmux design: 'I wonder if tmux is the right thing. We can use it, but we might need something more integrated into Go, so we can eventually use it in our own TUI, so I can connect to the different agents without a separate terminal or tab.' Not agreed yet. Ask to finch, second round of the note: compare (a) tmux as host, (b) a Go-native host: hug runs each member's harness in a pseudo-terminal it owns (e.g. creack/pty) inside the long-lived hug process from hcasbj/y61j85, and hug's TUI shows and drives a member's screen with a terminal emulator library (e.g. charmbracelet/x/vt or vt10x), so the team view and the consoles are one TUI. For (b): who keeps the agents alive when the TUI closes or the serve process upgrades (fd handoff on re-exec, or a separate tiny host), cost in weeks, what breaks first (terminal features each harness needs: mouse, colors, resize, bracketed paste). Propose a path where commands and the team view do not depend on the host, so tmux can be round one and the Go host replace it, if that is the honest answer.
finch design, round 2 (Jørgen 11:14Z: is tmux the right thing; he wants the agents inside hug's own TUI, no separate terminal or tab). Short answer: what he asks for does not depend on tmux or on replacing it. It depends on hug's TUI drawing the member's screen itself. Make that the design, put the host behind one small interface, start with tmux as a host nobody sees, and replace it with a Go host when a two-day trial says the Go terminal emulator copes with our three harnesses.

WHAT I CHECKED TODAY
- tmux can be a host with no window of its own, and hand hug the finished screen. Tried on this machine with a private server (tmux -L, no terminal attached): a program printed red and bold text and read input; tmux send-keys -l 'typed by hug' reached it; tmux capture-pane -p -e returned the screen with its colour codes ("ESC[31mred ESC[39m and ESC[1mbold ESC[0m", then the typed line); 8.0 ms per capture over 50 runs; display-message gave the cursor (0,3) and the size; resize-window to 100x30 took effect. So hug's TUI can show a member and type into it without ever attaching a terminal to tmux.
- A Go terminal emulator from the makers of hug's own TUI library exists and is at 1.0: charm.land/cvt (github.com/charmbracelet/cvt, release v1.0.0, 4 Dec; it was charmbracelet/x/vt). Its README: feed it a program's output through a pseudo-terminal (it shows creack/pty), it keeps cells, styles, cursor, modes, alternate screen and scrollback; SendKey, SendText, Paste (bracketed when the program asked for it), SendMouse; an example runs two terminals side by side in a Bubble Tea program. hug's TUI is Bubble Tea 1.3.10 (go.mod).
- Not checked by anyone: how pig, jcode and agy behave inside either. That is the unknown in both designs.

THE TWO HOSTS, compared
(a) tmux as the hidden host. hug starts a private tmux server per board; each member's harness runs in a tmux pane; hug's TUI draws the pane from capture-pane and sends keys, paste and resize through tmux. Who keeps agents alive: the tmux server, through hug TUI exits and hug upgrades alike. If the tmux server dies, the harness processes end and hug team up resumes them from their saved sessions. Terminal features: tmux's own, mature. What breaks first: mouse and anything tmux does not pass on (images); a second or so of polling load while a console is shown. Cost, my estimate: about a week to a console inside hug's TUI, on top of the roster. Limits: tmux must be installed; no Windows.
(b) a Go host. A small long-lived hug process starts each harness in a pseudo-terminal it owns (creack/pty) and keeps one cvt emulator per member; hug's TUI connects to it over a socket, draws the emulator's screen and sends events. Who keeps agents alive: that host process, so it must outlive the TUI, and it must NOT be hug mem serve: serve's code changes every week and serve is by design something that may be absent (hcasbj); a host whose death ends every member's process should be tiny and change rarely. On its own upgrade it can keep the terminals by re-executing itself with the terminal file descriptors kept open (hug mcp's reload already re-executes in place, cmd/hug/reload_exec.go). If it crashes, same as tmux: members end and are resumed. Terminal features: whatever cvt implements; unknown for our harnesses until tried. What breaks first, my guess to be tested: extended keyboard reporting (Shift+Enter and friends), synchronized output, images, wide characters, behaviour on resize. Cost, my estimate: two to three weeks to first use (host, its socket protocol, re-exec with descriptors, the widget, key and mouse mapping), then an unknown tail of fidelity bugs. Gains: no outside program, one protocol we own, a road to Windows (not through creack/pty, which has none).

THE PATH: one interface, two hosts
Everything above the host talks to five verbs and nothing else: start(member: command, folder, environment, size), stop, screen (styled lines and cursor), send (keys, text, paste, mouse, resize), alive. The team commands (hug team up, stop, start, go, pop), the team page and the console page in hug's TUI are written against these. The tmux host implements them with new-window, kill-window, capture-pane, send-keys and resize-window; the Go host with a pty and cvt. Swapping hosts later changes no command and no view.
Round one (replaces my first note's D2-D4): the console is a page of hug's TUI. Team table, Space to peek, Enter to open the member full screen inside hug's TUI, one key back to the table. No tmux window is ever shown, no tabs, no F12 binding in tmux. hug team pop NAME still gives a member its own terminal window for when that is wanted.
In parallel, two days, before any Go host is built: a trial program (not hug) that runs pig, jcode and agy each under creack/pty and cvt inside Bubble Tea, used for real work for an hour each, with a list of what did not work. Clean: build the Go host as round two and drop tmux. Not clean: tmux stays the host, the list goes upstream or we wait, and the two days bought the knowledge.
Why not the Go host first: the part of (b) that carries the risk to running agents is the host's life (outliving the TUI, upgrades, crashes), and tmux gives that today for nothing; the part Jørgen actually sees (the team page and the console inside hug) is the same code either way and is what round one builds.

WHAT STAYS FROM ROUND ONE OF THIS NOTE: restore is hug team up from the roster and the agents folder; a member started by hand elsewhere is shown, not hosted; hug cannot see a harness's own permission prompt except as what is on its screen (now visible in the peek); Windows waits for the Go host.
FOR Jørgen: (1) is "tmux hidden, consoles in hug's TUI now; Go host after a two-day trial" the path; (2) the trial needs a person or an agent with a real terminal for three hours.
finch: one claim in my round 2 note is not established: I wrote that creack/pty has no Windows. Its issue 95 ('Support Windows through conpty') is still open, but pull request 208 ('Add Windows ConPTY support') is closed with a merge commit (708aa1ea). Whether a released creack/pty has it I did not check. So for the Go host, Windows is a thing to check, not a known gap.
finch handover (session restart expected): two design rounds are above; check 1 needs Jørgen's agreement, which crab is getting (asked as one question: tmux hidden as the first host with the consoles drawn inside hug's TUI, a Go host with charm.land/cvt if a two-day trial of pig, jcode and agy under it is clean; Jørgen to do the three hours at a terminal). Facts established and where: tmux as a headless host hands over the finished screen (capture-pane -p -e, 8 ms; my probe was a private tmux -L server, ended); cvt 1.0 exists (README read 2026-12-10); Claude Code's agent view and agent teams read from code.claude.com/docs. Not established: how any of the three harnesses behaves inside tmux or cvt; whether creack/pty has Windows (PR 208 merged, release unchecked). Next for the architect once Jørgen answers: a design note for the first step (the host interface with five verbs: start, stop, screen, send, alive; hug team up, stop, start, go on the tmux host; the saved list; tests with internal/tmuxtest and a stand-in harness), for: engineer, after roster 01z2j0. Nothing of mine is running.
Jørgen 2026-12-10 14:41Z: no special pig invocations for the user. Members are spawned by hug or by crab directly; the user never types intermediate steps. The hug TUI is the home: from it he talks to crab or to any member, and can go from hug tui into an agent. Direction for the design: hug team run (snn616) and the role bases (2sc95z) are the spawn path; zxrb07 puts them inside hug's TUI.
crab 17:47Z, Jørgen asked (answer 3): PTY forwarding and an escape key, 'a lightweight tmux inside our harness?' Answered: yes. Host (tiny, long-lived) owns a PTY + a cvt emulator per agent; hug TUI is the client over a unix socket. Output never goes straight to the outer terminal: the emulator parses it, the TUI draws cells inside hug's frame (name/role header). Input: hug reads raw keys, decodes to events, intercepts the escape key, re-encodes the rest for the modes the agent asked for (kitty keys, mouse, bracketed paste, focus); resize via TIOCSWINSZ. The emulator answers terminal queries (DA, cursor report, OSC colour) so agents don't hang. OSC 0/2 titles feed the name. Escape key proposal: Ctrl-] (telnet's), pressed twice sends it through; configurable. Hard parts: images (kitty/iTerm graphics) and what cvt does not answer; the 2-day trial lists them.
2026-12-17 crab cleanup: given back. Design under discussion with Jørgen (his 2026-12-10 answer on PTY forwarding); 2026-12-17 he favours a persistent hug core with TUI and PWA clients (see hcasbj, 3da8n0).
Jorgen, 1 January 2027: 'A combination - progress when I'm away - AND - connect to members when I'm running on my laptop.' This task is the second half; the first is 3da8n0 (the server). He has said before that 'just use tmux' is not good enough: see each agent live, steer it, wake it, see what it spends, built in.

crab's direction for the design note (check 1), to be argued with:
- In hug tui a TEAM view: who runs, where (this Mac or the server), on what, how long since its last word, what it has cost. Mostly there: hug team ls.
- Enter on a member: its live screen, type to it, one key back to hug tui. m: a message without opening it (hug msg).
- The same for a member on the server, over Tailscale and ssh; he should not have to know where it runs.
- What it needs: every hug team run has a screen others can open. Today only those crab starts do (tmux -L team); this foreman was started in a plain window and cannot be opened from elsewhere. tmux may be underneath, but he never meets it.
- PiG Roam 0.3.0 (read 1 January): lists our pig sessions read only, and I found no way in it to talk to one already running in a terminal; its release notes say an agent may work in another project's folder. So not the base now; looked at again for the phone, when the server is up.

crab, DESIGN NOTE for check 1, 1 January 2027. Replaces finch's round 2 as the first step (the Go host with its own emulator, 2 to 3 weeks, stays possible behind the same verbs; nothing here needs it).
IDEA: hug tui opens an agent as it opens the editor: it steps aside, the agent's own screen has the whole terminal, one key comes back. No emulator, nothing drawn by hug. Underneath a hidden tmux server of hug's own (tmux -L hug, its own config, never the user's), which Jørgen never meets: no status line, no prefix, no tabs.
TRIED by me (tmux 3.6b, a raw reader and then a real pig 1.10.0, attached from a stand-in for hug tui): arrives unchanged: 24-bit colour, Shift+Enter (CSI 13;2u), Option+arrows, bracketed paste, mouse wheel, Esc, Ctrl-C. Ctrl-] came back to the caller with exit 0 and the agent ran on. Two terminals at once see and type into the same agent; its size follows the one used last, the other one is cut. A peek without opening (capture-pane) took 36 ms.
Config that did it: status off; prefix None; mouse off; escape-time 0; extended-keys always; extended-keys-format csi-u; terminal-features *:extkeys:RGB:focus:clipboard; window-size latest; bind -n C-] detach-client.
NOT TRIED: jcode and agy in it; pasted images; the wheel in a pig that does not run fullscreen (the terminal's own scrollback is gone there); a phone's keyboard without Ctrl-].
PIECES, each landing alone:
1. hug team run starts every member in the hidden server and attaches this window to it. Closing the window stops nobody; hug team run NAME again opens it. hug team stop as today (it knows pane and socket).
2. hug tui: TEAM view: who runs, on what task, working/waiting/idle since, what it has cost today; Enter opens the agent, Ctrl-] back, m sends a message, w wakes, s stops (asks first). Space: a peek of its last lines. Data: hug team ls and the live files.
3. A member on the server (3da8n0): the same attach through ssh over Tailscale (ssh -t HOST hug team open NAME); the list merges both, a column says where.
RULES: no tmux installed or Windows: hug team run works as today in its own window, and the view says 'cannot be opened from here'. A member started before piece 1 is shown, not openable. Never another tmux server than hug's own.

AGREED, Jørgen in chat, 1 January 2027: "Yes, I think we shall build it this way, except for the shortcut brings you back. That one is convoluted on a Norwegian keyboard on the Mac." So: the design note above, all pieces, with another key.
crab: the key is Ctrl+Q (one setting changes it). Every other Ctrl+letter has a use in pig; on macOS and Linux pig leaves Ctrl+Q free (its docs give it to the follow-up on Windows and WSL only). Tried: the plain byte 0x11 and CSI 113;5u both bring back, exit 0, the agent runs on. Cmd+Q lies next to it and quits the terminal app: nobody is stopped by that, because the agents live in hug's own server; a test must show it. To check in piece 1: jcode and agy leave it free.

check 1: Jørgen's yes in chat, 1 January 2027, quoted in the note; key Ctrl+Q
crab, 1 January: piece 1 is zrym8c. jcode leaves Ctrl+Q free: no default there, the only ctrl-q is a sample in a test (router_transfer.rs:574).
## History
- 2026-12-10T11:27 todo -> doing/active (take)
- 2026-12-10T11:28 doing/active -> doing/review (review)
- 2026-12-10T11:28 answered review, by crab, for finch (doing/review -> doing/active):
  > review by crab
  looks right. Proposed answers for Jørgen's three questions (he decides): home key = tmux's own prefix + 0 (window 0 is the team view, no new binding); stop asks the member to note its state on its task first and waits briefly, then stops; the foreman lives in window 1 of the same tmux session. First the hour-long hand trial of pig, jcode and agy inside tmux before any code.
- 2026-12-10T11:28 answer 1 not delivered to finch: no jcode session named finch on this machine
- 2026-12-10T11:28 doing/active -> doing/asked (ask)
- 2026-12-10T12:13 answered asked (check 1), by jhf, for crab (doing/asked -> doing/active):
  > finch's one-window design: tmux keeps every member running, window 0 is hug's team view (Space peeks, Enter jumps in, a key goes home), hug team up restores all after a crash. Three choices, crab's proposal in brackets: home key (tmux prefix + 0); stop asks the member to note its state first (yes); foreman in window 1 of the same session (yes). Agree?
  I wonder if Tmux is the right thing. We can use it, but if we might need to do something else that is more integrated into Go, so we can eventually use it in our own TUI. So, I can connect to the different agents even if I don't have a separate terminal or a separate tab.
- 2026-12-10T12:13 answer 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-10T12:14 crab read the answer: hug task note zxrb07 "crab 12:15: Jørgen 11:14Z on finch's tmux design: 'I wonder if tmux is the right thing. We can use it, but we might nee…"
- 2026-12-10T12:14 answer 2 acknowledged by crab
- 2026-12-10T12:19 doing/active -> doing/asked (ask)
- 2026-12-10T18:47 answered asked (question 2), by jhf, for crab (doing/asked -> doing/active):
  > finch's round 2: you get agents inside hug's own TUI either way, because hug draws each agent's screen itself. Behind it sits a small 'host' that keeps agents running when the TUI exits: tmux at first, hidden and never shown, swapped for a Go host (2-3 weeks) if a trial is clean. The trial: an engineer spends ~2 days on a small Go program that runs pig, jcode and agy inside it, then you run one real agent in it for an hour each (3 hours) and list what breaks. Clean: Go host, tmux goes. Not: tmux stays. Go, with you doing the 3 hours?
  Let's discuss an intelligent design for PTY forwarding an escape sequence to get out of it. This is basically a lightweight TMUX inside our harness embedding something else, right? I have to know what kind of architecture you're thinking of here.
- 2026-12-10T18:47 answer 3 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-10T18:47 answer 3 acknowledged by crab
- 2026-12-10T18:47 crab read the answer: hug task note zxrb07 "crab 17:47Z, Jørgen asked (answer 3): PTY forwarding and an escape key, 'a lightweight tmux inside our harness?' Answer…"
- 2026-12-17T17:22 doing/active -> todo/ready (give back; was assignee: finch); was doing_since: 2026-12-10T11:27
- 2027-01-01T20:21 todo/ready -> todo/design (ask)
- 2027-01-01T20:24 withdrew question 3 of jhf (todo/design -> todo/ready)
- 2027-01-02T11:21Z todo/depends -> todo/ready (dependency zrym8c)
