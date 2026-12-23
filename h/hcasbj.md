---
id: hcasbj
title: "One hug process per machine that stays up when agents and harnesses die"
state: "todo"
type: feature
priority: ""
assignee: []
labels: ["memory"]
rank: "zzzzzzzzzzp3"
created: 2026-12-10
updated: 2026-12-10
stage: "ready"
model: "claude-fable-5-2"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
A single long-lived hug on the machine owns the post office, presence and memory store; hug mcp and the CLI talk to it.

## Purpose
Jørgen 2026-12-10: each agent app starts its own hug mcp (22 last night, each opening the memory store, ~40 MB each after a call) and the TUI runs apart; when hugr's pkill killed the hug mcp, messaging broke and nobody could say what happened. He asks whether a core that keeps running and can always be reached belongs in hug, or is jcode and PiG territory.

## Principle
Design note first (finch), no code until Jørgen agrees. Lego: start with the smallest piece that pays (likely post office and presence), keep every client working directly when the core is down, never make a harness depend on it. hug state only; harness work stays with jcode and PiG.

## Details
Candidates for the core: message delivery and live presence (0971dm, qagp9p), liveness of members, the memory store held open once (one footprint instead of ~20), index work, upgrade reload. Keep-alive by launchd on macOS, an equivalent on Linux and Windows. Thin clients: hug mcp, hug CLI, the TUI, the PiG extension, hooks.

## Depends on

## Acceptance
- [x] A design note on this task: what the core owns, what each client does when it is down, the first step, and the measured memory and process count it would save
- [x] Jørgen decides go or no-go on the note

## Questions
- 2026-12-10T11:21 question 1 by crab to jhf (check 2):
  Go or no-go on the first step: hug mem serve started on demand by the first hug mcp, plus a hello from each client and a status listing who is connected and when each went away. Buys exact liveness and 'what happened'; saves about 80 MB, no processes. crab proposes go.
  answered 2026-12-10T12:13 by jhf:
    Yes, I like it. Where should it live in my home directory? And it should also understand the current isolations we have in place. But yes, let's go with this.

## Notes


finch design: a hug core is worth building for knowing who is alive and doing shared work once, not for memory any more; build it as a helper that owns nothing, so nothing breaks when it is down.

MEASURED FIRST (this machine, 10:20Z, hug v0.7.144, footprint read from outside each process)
- 16 hug mcp: 354 MB in all. 15 of them hold 17-20 MB each; one (under agy, 29 min old) holds 92 MB. Parents: 10 pig, 5 jcode shared servers, 1 agy. Besides them: one 'hug task sync --background-pass', one 'hug mem dream --when-quiet'.
- A hug mcp that has opened nothing holds 17 MB: my scratch build with an empty home, no call made, 4 s after start: Footprint 17 MB (11 MB untagged, 3 MB data). So after jpt1cq the idle ones sit at the floor of a hug process. (A Go program that does nothing holds 3 MB: fp2.)
- So what a core could save in memory today is what lies above 16 x 17 = 272 MB: 82 MB, one process's worth. The night Jørgen asked it was 48-261 MB each; v0.7.144 took that away without a core. A thin client that is the same hug binary still costs 17 MB; only a client that starts less of hug would cost less, and that is a different piece of work (what the 11 MB at start are).
Check 1 asks for "the measured memory and process count it would save": memory about 80 MB now; processes none (each app still starts its own hug mcp; a core adds one).

WHAT A CORE WOULD STILL BUY, with what shows the need
1. Who is alive, exactly. Today hug decides liveness by reading other programs' files: jcode's active_pids and session files, the PiG extension's run files, agylive bindings and a server probe. 85a5ht, 1kgdex, 8bmevh and a9tgz1 were all "hug believed a dead one" or "could not tell". A client that holds a connection to the core is alive while the connection is, with no file to go stale. And "nobody could say what happened" when hugr's pkill hit the hug mcp gets an answer: hug core status lists each client, its app, its last call and when it went away.
2. Shared work once. Each hug mcp runs its own source watcher (muninn/internal/daemon/watch.go) and its own start-up index pass, and they meet at the pass lock; each reloads itself after an upgrade; each write queues its own project sync. One process could do each once.
3. A warm store. The first recall in each hug mcp opens the store cold (wren measured ~350 ms cold against ~600 ms for the call). Shared, it is opened once.
None of these is urgent the way the memory was.

THE DESIGN, four blocks
B1. hug core: one process per user and machine, listening on a unix socket in hug's data dir (mode 0600; a named pipe on Windows). The same binary. It is started by the first client that finds no socket (as ssh's control master and gpg-agent are), and exits after 10 minutes with no client. No launchd, no installer, no service file in round one; "stays up when agents die" holds because it has no parent among the agents and lingers.
B2. The truth stays in files: messages in the post offices (git), memories in memories.json and the index, tasks on hug/tasks, names in the agents folder. The core keeps only what it can rebuild by reading them. So a core that dies or is killed loses nothing, and a client never needs it to be correct.
B3. Clients say hello: hug mcp (and later the TUI, the CLI when it wants) connect, send {pid, harness, session, folder, hug version}, and keep the connection. The core checks the pid of the peer from the socket itself, not from the message. A client whose version differs from the core's does not use it (it works directly) and asks the core to reload.
B4. Every call has two paths with one code: a client asks the core; when there is no core, or the answer does not come at once, it does the work itself exactly as today. The core runs the same handlers the client would. A test runs each tool both ways and compares.

WHAT FAILS WHEN IT IS DOWN: nothing fails. Each client works as v0.7.144 does: it opens the store itself, hug msg who reads the harness files, index passes meet at the lock. What is lost is the exact liveness and the once-only work, until the next client starts a core again.
WHAT IT REPLACES, step by step, never all at once: the liveness guesses for PiG and Antigravity clients (their hug mcp's connection says it; jcode sessions behind one shared-server hug mcp still need jcode's own files); the per-process watcher, start-up pass and project-sync queue; later the per-process store.
WHAT IT MUST NOT BECOME: a place messages or memories live; something a harness needs in order to start; a scheduler of agents (that is jcode's and PiG's ground); a second way to deliver into a conversation (the push paths stay as they are: jcode's socket, the PiG extension, agy's server).

FIRST STEP, the smallest that pays: B1 + B3 + a status. hug core, the hello, and hug core status / hug msg who showing each connected client as live from its connection. No call is moved, so nothing can get slower or wrong; it proves the start-on-demand, the version rule and the fall-back, and it answers "who is there and what happened to it" today. Second step, only if the first holds for a week: the watcher and start-up pass move to the core (work once). Third: memory calls through the core (one warm store), measured against the direct path for latency before it is kept.

RISKS I SEE: (1) two paths for ever is the price of "works when down"; B4's both-ways test is what keeps them one. (2) Clients sealed per client folder today: the core serves several, so every call carries the caller's folder and the core applies the same binding rules; a test that a client in one client root cannot read another's through the core. (3) A stale core after an upgrade: the version rule in B3, plus the reload hug mcp already has. (4) One more long-lived process to explain; hug core status and a line in hug mem doctor.

MY ADVICE TO Jørgen: go for the first step only if exact liveness and "what happened" are worth a new long-lived process to him; it is about a week of engineer work with reviews. Memory alone no longer justifies it (80 MB). If the aim is fewer megabytes, the better next piece is why an idle hug holds 17 MB when an empty Go program holds 3.
finch: two corrections to my design note, and one fact that changes the first step.
(1) Wrong: 'each hug mcp runs its own source watcher'. The watcher (muninn/internal/daemon/watch.go) is started only by hug mem serve (muninn/run/surfaces.go:54). What each hug mcp does itself is the start-up index pass (surfaces.go:357).
(2) Wrong: 'wren measured ~350 ms cold'. That number (crab's 07:10 note on jpt1cq) was the cold start of the planned worker child, not the first recall of a hug mcp. I have no measurement of a cold first recall; take point 3 of 'what a core would still buy' as unmeasured.
(3) The fact: hug already has the seed of a core. hug mem serve is a long-lived process with the watcher, the web UI and an HTTP endpoint other hug processes use when it is there and do without when it is not: hooks ask it for embeddings (muninn/internal/embed/remote.go: GET and POST /api/embed on the configured address; web.go:208-215), and 'serve is the process that holds the built-in model for hooks' (surfaces.go:43-45). No hug mem serve runs on this machine now (pgrep: none). So blocks B1 and B4 exist in small: a helper that is optional, asked first, done without when absent. The first step is then smaller than I wrote: do not add 'hug core'; let hug mem serve be started on demand by the first hug mcp (it is not started by anything today), and add the hello and the status to it (B3). One long-lived hug process, the one that already exists, not two.
check 1: finch design note and its correction note on this task: what a core owns (nothing: truth stays in files), what each client does when it is down (works as v0.7.144), the first step (hug mem serve started on demand + hello + status), measured: 16 hug mcp, 354 MB, floor 17 MB each, saving about 80 MB and no processes
check 2: Jørgen 2026-12-10 11:13Z: 'Yes, I like it ... let's go with this.' Asks: where in the home directory, and it must understand the current isolations.
crab 12:14 on Jørgen's two asks. WHERE: beside the store it serves, in hug's data dir: macOS ~/Library/Application Support/muninn/ (internal/datadir/datadir.go:34; XDG_DATA_HOME/muninn or ~/.local/share/muninn on Linux), socket 'serve.sock' mode 0600 in a 0700 folder; HUG_HOME-style overrides keep working (tests and scratch homes get their own). ISOLATION: the core serves several clients, so every call carries the caller's folder and the core applies exactly the binding rules a hug mcp in that folder applies today (client roots sealed, project/client/global scopes); a test that a client in one client root cannot read another root's memories or messages through the core; the status shows each client's folder. First step promoted as its own task.
finch handover (session restart expected): my part is done. Check 1 ticked: the design note and its correction note above are the whole of it. Decided since: Jørgen said go for the first step (task y61j85, hugr): hug mem serve started on demand, hello, status. I approved hugr's plan there with four changes (the on-demand serve is the socket only: no /api/embed, no memory; clients reconnect; stale socket after kill -9; socket path limit of about 104 bytes). Next for the architect on this epic: review y61j85's code when hugr sends a SHA (my drivers for a hug mcp under a starter that dies are in /Users/jhf/.jcode/scratch/finch/a9: e5b.py, e6.py), then decide with crab whether step two (start-up pass once) is worth it from what the status shows. Nothing of mine is running.
2026-12-17 crab cleanup: epic given back to todo while no one works it. Its first step y61j85 has finch's AMEND (2026-12-17); later steps: 0swxv5 (hug to hug), 3da8n0 server.
## History
- 2026-12-10T11:20 todo -> doing/active (take)
- 2026-12-10T11:21 doing/active -> doing/review (review: finch ticked the last own check)
- 2026-12-10T11:21 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-10T11:21 review 1 acknowledged by crab
- 2026-12-10T11:21 answered review, by crab, for finch (doing/review -> doing/active):
  > review by crab
  looks right. Accepted with your corrections: no new 'hug core'; the first step is hug mem serve started on demand by the first hug mcp, plus the hello and hug core status / msg who from connections; truth stays in files; every client works as v0.7.144 when it is down. Two links for the go/no-go: g681hf's wait watching (CI runs, messages) belongs in that same process once it exists, so per-session watching is the interim; and 0971dm/qagp9p are the liveness cases it would close. Go/no-go is Jørgen's (check 2); I put it to him now.
- 2026-12-10T11:21 answer 1 not delivered to finch: no jcode session named finch on this machine
- 2026-12-10T11:21 doing/active -> doing/asked (ask)
- 2026-12-10T12:13 answered asked (check 2), by jhf, for crab (doing/asked -> doing/active):
  > Go or no-go on the first step: hug mem serve started on demand by the first hug mcp, plus a hello from each client and a status listing who is connected and when each went away. Buys exact liveness and 'what happened'; saves about 80 MB, no processes. crab proposes go.
  Yes, I like it. Where should it live in my home directory? And it should also understand the current isolations we have in place. But yes, let's go with this.
- 2026-12-10T12:13 answer 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-10T12:13 answer 2 acknowledged by crab
- 2026-12-10T12:13 crab read the answer: hug task check hcasbj 2 "Jørgen 2026-12-10 11:13Z: 'Yes, I like it ... let's go with this.' Asks: where in the home directory, and it must under…"
- 2026-12-17T17:22 doing/active -> todo/ready (give back; was assignee: finch); was doing_since: 2026-12-10T11:20
