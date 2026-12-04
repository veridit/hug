# hug messages: design (btk63z)

Status: proposal for Jørgen, 2026-12-03. Author: crab.

## The problem in one line

Agents in the same client but different code folders cannot reach each other:
Brovs/bapi and Brovs/BusinessWeb (both `client:brovs`), ssb/statbus and
ssb/sql_saga (both `client:ssb`), per `hug mem project` on 2026-12-03. hug and
seid-lang (no client) have the same gap. Today Jørgen copies text between
consoles.

## What already exists (reuse, do not rebuild)

| Piece | Where | What it gives us |
|---|---|---|
| Live delivery into a jcode session | `huginn/internal/harness/deliver.go` (notify_session on the daemon socket) | an idle session starts a turn at once, a busy one gets it at its next step |
| Finding sessions by name across homes | `harness.SessionsNamed`, `DiscoverJcode` (12 jcode homes on this machine) | who is out there, by name |
| Missed-delivery catch-up | `DeliverPending` at turn start (bbxdd7) | a message to an idle or closed session arrives at its next turn |
| Hook in Claude Code / Codex | `UserPromptSubmit` hook (`muninn/internal/harness/install.go:89`) | a line injected at the next user turn |
| Client boundary | `project.ClientRoot` (`muninn/internal/project/client.go:26`) | which folders belong to which client |
| Machine-wide store | `~/Library/Application Support/muninn/` | local, never pushed |
| Caller's folder over MCP | `internal/callerdir` (5kn3n7, v0.7.120) | the MCP caller says where it works |

So delivery, discovery and catch-up exist for task items. Messages generalise
them from "an item on a task" to "a message to someone".

## Proposal

### 1. Store: a post office at each level, kept in git, local only

Jørgen 2026-12-04 19:48Z: the post office sits at three levels, global,
client root and git repo, each a local-only git branch, so older messages can
be read locally. Both `hug msg` and `hug message` work.

| Level | Folder | Git | Holds |
|---|---|---|---|
| Repo | `<repo>/.hug/messages/` | branch `hug/messages` of that repo, never pushed (gitbranch `LocalOnly`) | messages between agents in this repo |
| Client | `<client root>/.hug/messages/` (beside `.muninn/client`) | its own git repo there, no remote (client roots are not repos: `~/Projects/Brovs` and `~/ssb` have none) | messages between repos of one client |
| Global | `~/.hug/messages/` | its own git repo, no remote | messages between clients, or folders outside any client |

A message is filed in the **narrowest post office that both sender and
receiver belong to**: bapi to BusinessWeb goes to Brovs' client post office;
two agents in seid-lang use seid-lang's branch; hug to seid-lang (no client)
uses the global one. A channel lives at the level it names (`#brovs` at the
Brovs root). Each send is one commit; `hug msg log` and `git log` show the
history; nothing is ever pushed, so a client's messages never leave the
machine.

Read and delivered marks are not edits to the message: each is its own small
file (`receipts/<msg-id>/<reader>`) committed at the same post office, so the
message stays never-edited and the history shows who read what, when.

#### Superseded first draft: one machine-wide mailbox, local only

`~/Library/Application Support/hug/messages/` (XDG equivalent on Linux), one
file per message, never edited after it is written (DESIGN.md:34's rule). A
small index for "what is unread for X" lives beside it (SQLite, like memory).

**Change from DESIGN.md:18**, which planned a `hug/messages` git branch: a
branch belongs to one repo, and the senders here are in different repos, so a
branch cannot be the shared mailbox. Messages are machine-local and never
pushed. A message about a task is linked to it by id; if one should stay
with the task, it is copied there as a note.

A message: id, time, from (name, model, folder, client), to, thread (optional:
reply-to id or a task id), text, attachments (paths copied in).

### 2. Addressing: names that already exist

| Address | Means | Example |
|---|---|---|
| `NAME` | an agent session by its name, newest live one first | `stallion` |
| `@coordinator` of a board | the board's `[board] coordinator` | `seid-lang@coordinator` |
| `#channel` | everyone who joined it | `#brovs` |
| `jhf` (a `[people]` name) | the person; shown in hug tui, never pushed into a console | `jhf` |

**Client rule** (Jørgen 2026-12-04 20:09Z: sealed by default, sometimes
it makes sense): inside a client, every agent can message every other agent
and `#<client>` exists by default (`#brovs`, `#ssb`). Folders outside any
client (hug, seid-lang) are one shared space with each other.

Crossing a client boundary is refused unless the sender gives a reason:

```
hug msg send ssb/statbus@coordinator "..." --cross-client "why it must cross"
```

Without the reason the reply is `NOT SENT: statbus is in client ssb, you are
in client brovs; clients are sealed. fix: --cross-client "why"` (the same
shape as memory's place_reason). With it, the message goes to the global post
office, is shown to the receiver with a banner `from another client (brovs):
REASON`, and appears in Jørgen's inbox too, so every crossing is visible to
him. A board can name clients it always accepts from (`[messages] accept =
["brovs"]` in hug.toml); then no reason is asked.

**Why not "if you can cd there you can message"**: an agent can cd anywhere,
and over MCP `cwd` is only what the caller says. So the sender's client is
taken from where its session really runs (jcode's session file records
`working_dir`; the Claude/Codex hook payload carries the session's cwd), not
from a `cwd` it passes. A sender hug cannot place is treated as outside every
client and needs the reason to reach one.

### 3. Delivery: push where we can, pull everywhere

1. **jcode**: notify_session, as task requests do today. Live: now. Not live:
   at the receiver's next turn (DeliverPending).
2. **Claude Code, Codex**: the existing UserPromptSubmit hook adds "1 new
   message from X: `hug msg read ID`" at the next turn.
3. **Any harness, any time**: `hug msg inbox` / MCP `msg_inbox`.

Delivery is recorded on the message (delivered / read), so the sender can see
it arrived, and nothing is delivered twice.

### 4. Commands and tools

CLI:

```
hug msg send TO "text" [--thread ID] [--task ID] [--attach FILE]
hug msg inbox [--all]          # unread for me; --all includes read
hug msg read ID                # marks read, shows the thread
hug msg reply ID "text"
hug msg who                    # live agents I can reach: name, folder, board, harness
hug msg join #channel / leave #channel
```

MCP: `msg_send`, `msg_inbox`, `msg_read`, `msg_reply`, `msg_who`; each takes
`cwd` (5kn3n7 rule) so the sender's folder and client are known.

hug tui: an Inbox view for the person, the same rows.

### 5. Identity and trust

The sender is whatever hug can verify about the caller, not what it claims:
the jcode session id from the environment (`JCODE_SESSION_ID`), the folder
(`cwd`), and the client from the folder. A message shows "from stallion
(jcode, hug, client: none)". A name that cannot be verified is shown as such.
This answers the seid agent's distrust of a hug board line (4gzfyc).

### 6. What it replaces

- The swarm DM between jcode sessions for cross-project work (swarm stays for
  a coordinator's own workers).
- Task Deliver kinds become messages with `--task ID`: one path, not two.
  (Phase 2, after messages work on their own.)
- dtrad8 (a task filed from another repo announces itself) becomes a message
  to the board's coordinator.

## Phases

1. Store + CLI + MCP + pull (`inbox`), within one client; `who` from jcode
   sessions. Acceptance: bapi's agent sends to BusinessWeb's agent and gets an
   answer, with Jørgen copying nothing.
2. Push: jcode notify, Claude/Codex hook line, catch-up at the next turn.
3. Channels and cross-client permission.
4. Task items (request, answer, review, new) carried as messages.

## Questions for Jørgen

1. ~~Name~~: both (Jørgen 2026-12-04).
2. ~~Across clients~~: sealed; crossing needs `--cross-client "reason"`, is
   shown to the receiver and to Jørgen (2026-12-04, proposal on his rule).
3. ~~jhf inbox~~: yes (Jørgen 2026-12-04 21:58Z), inside one hug tui with
   tasks and memory, switched from the palette: task 57wq3d.
