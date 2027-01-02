# Changelog

Releases are tagged `vX.Y.Z` and ship one `hug` binary. Earlier part releases
are in [muninn/CHANGELOG.md](muninn/CHANGELOG.md) and the `muninn-v*` and
`huginn-v*` tags.

## v2701.1.2 - 2027-01-02

- In hug tui, the link step finds a task by words of its title as well as by its id (ids first, then the board's own search order), `/` there searches the tasks by the board's search, Esc goes back to the empty id place, and the no-choices line says when the id is a closed task or nothing matches.
- hug team run NAME, hug team run ROLE --name NAME and hug team fork ROLE --name NAME for a member that already runs in another tmux or a plain window no longer start a second run under the name: hug says where it runs and that nothing was started, and ends with a fix: line that opens or writes to the member and never ends it.

## v2701.1.1 - 2027-01-02

- hug team ls and hug team stop see only the members of the repository they are run in (also from a worktree of it); before, ls counted every project's members and stop NAME could end another project's. Outside every repository stop refuses and ls lists all members with their project.
- Times on the board are written in UTC with a Z (2027-01-01T19:34Z) and shown in the zone the machine has now, also by a program that ran on through a trip; an older hug reads such times as unknown (no stale or wait ages, a handover line is not found).
- The terminal page, the link, unlink and dep menus, the new-task prompts and `hug task show` use one pair of words for a link between two tasks: needs and needed by (before: waits for, dependency, dependent, depends on). The new-task prompt names no id and a small line under it says which epic the task goes in and what Tab takes away. `link` takes `needs` and `needed-by`; `dependency` and `dependent` typed as before still work, and files and JSON do not change. The stage `depends` reads `needs` where a person reads it (the page, the list, groups, the board, help, `hug task states`, `hug task board`); `--json`, files and lint codes keep `depends`; `needs` and `depends` typed as a filter do the same. The page has two headings, NEEDS and NEEDED BY, each row title, state, id.
- A refused `hug task take` names everything that stands in the way at once: every stale task and every task in hand, one row and one command each (a stale task in hand is told to `hug task wait`, not to note, which freed nothing), and ends with a `fix:` line.
- `hug task wait` on a task with a question open is refused, naming the question and who it is for, instead of withdrawing the question unseen; only `hug task ask ID --withdraw N` withdraws it.
- `hug task resume`, `hug task set --state todo` and `hug task drop` say each open question they withdraw unanswered ("question 1 to jhf is withdrawn, unanswered"), in text, `--json` (withdrawn) and MCP; `hug task wait` also refuses over a question in the old asked_* form.
- A team member's PiG session keeps the name hug team run gave it when it runs `hug task take --as NAME` (only `hug msg name` renames it), and a message to a member whose live session runs under another name tells its sender at once, with the command that reaches it.
- `hug task ask` takes a question laid out in numbered steps when its first line already asks it: a question mark in a step, a quote or code no longer makes it "2 questions in one ask"; two real questions in running text are still refused.
- After a release the person is asked a check with the question written for it, not its raw words; a check with none goes to the coordinator to write. Write it with `hug task ask ID --to NAME --check N --after-release "steps"` (also the MCP `after_release`): it moves no stage, and a second one replaces the first. Nothing is asked until the installed hug has the released version, but only for hug's own releases: another project's tags are asked at once. A check marked @NAME for an agent stays that agent's and is never asked.
- hug team run, in a terminal with tmux installed, keeps its member running when the window closes: the member runs in hug's own hidden tmux server and the window is attached to it; hug team run NAME opens it again and Ctrl+Q (HUG_TEAM_DETACH_KEY) leaves it running. Without tmux, a terminal or on Windows, and inside a tmux pane, it runs in its own window as before.

## v2701.1.0 - 2027-01-01

- Breaking: `hug task edit ID` edits a draft of the task's text (`.hug/drafts/NAME/ID.md`: title, Goal, Purpose, Principle, Details, open checks), not the task file; at a terminal it opens the editor and saves on close, elsewhere it returns the draft's path and `--save` merges it into the board, so a note, tick or answer written meanwhile is never wiped; `--discard` drops it, `--open` opens the editor. Whole-file editing (front matter, ticks, notes) is gone: use `hug task set`, `check`, `note`. `e` in `hug tui` opens the draft.
- hug team run no longer reads the whole board every 30 s while nothing changes: its passes take one cheap look at the board's files and read tasks only after a write (CI ends, due wakes and messages come as fast as before; a due review reminder may wait up to 10 minutes longer). `HUG_TEAM_PROFILE=FILE` writes a CPU profile of a team run.

## v2701.0.2 - 2027-01-01

- A landed task that waits on "the next release" is no longer called forgotten: hug team run neither pokes its member nor tells the foreman while the release has not come.
- An editor left open (`hug task edit`, `e` in `hug tui`) no longer wipes what others wrote to the task meanwhile: on close the file as it was opened, the committed file and the editor's are merged by section (a note, a tick and an answer stay beside your edited Goal); if both changed the same lines the committed text stays, your edit is saved as `edit-kept-*.md` in the task's folder and the reply names both with a fix; a refused edit puts back the task as committed now. Limit: an editor that saves midway and stays open still makes its own earlier save look like another writer's change, and a note written before that save can be lost; editing in a draft (ayvw9p) is the answer.
- A wait (`when branch X merged`, a tag, a release) is now checked against the repository of the board it was read from, not the last one the process opened, so one hug mcp serving several repositories no longer answers a wait from another repository's branches.
- The team panel in pig shows one row per member with the task's slug and tags, and a rule under it, instead of one line for all (the coordinator's). F2 folds the rows to one line and opens them again; /team-panel shows the long list. A member's own line and the list show the slug and tags too. A landing task ranks last in a member's row.
- `hug tui`: Esc from a file shown with Space, or from a dependency opened with Enter, comes back inside the list: j and k step through the rows again instead of scrolling the page.

## v2701.0.1 - 2027-01-01

- F1 in the answer and request box lists the editing keys: alt-left/right (a word), ctrl-a/ctrl-e, ctrl-w, alt-backspace, alt-d, ctrl-u, ctrl-k (they all worked; none was named).
- hug task take: a take refused by a condition names `hug task dep ID --remove 'when ...'` as its fix only for a lone CI run (hug cannot read it here); every other condition, a date, a load or a branch, known or not, keeps `hug task show`; hug team run now also ends the CI wait of a task given back to todo while it waited (the condition goes, the task stays todo).
- hug tui: a failed editor is named with its own last line and what became of the file, instead of 'exit status 1' (EDITOR='subl --wait' and Sublime unreachable: 'subl --wait failed: Timeout waiting for detached instance to start:' and 'fix: task file unchanged; EDITOR=vi hug tui'); the editor keeps the real terminal (its stderr is a pty copied to the terminal), for tasks, marked tasks, files and the box (Ctrl-X). hug task edit says the same with a fix: line. A file the editor wrote before it failed is kept and committed.
- hug task set, note, check, ask, answer, strike, dep and move now answer with what they changed (the field or item and its new value), what hug has to tell and the next step, not the whole task; with --json and over MCP the reply's `task` is a short form (id, slug, title, state, stage, tags, assignee, budget, progress) without notes, details, checks or history; `hug task show ID` has all of it.
- In hug tui's palette, Enter on a link, unlink, goto, dep, parent or epic line that ends in a part of an id now runs the row the list marks (the confirm line names the whole id), not the letters typed; with no matching row it says "no open task matches …" and asks nothing.
- A member that waits on a CI run and has taken another task meanwhile is now told when the run ends (task, run, result, and "finish or park ID, then hug task resume ID2"); the foreman no longer gets the "could not wake" message for it.

## v2701.0.0 - 2027-01-01

- Fix lines that join commands now work in Windows PowerShell 5.1, which has no `&&`: each next command waits in an `if ($?)`, so a failed first command still stops the second (POSIX shells and Git Bash see the same lines as before).
- Fix: `hug task lint` no longer reports an attached file as missing when its name holds spaces, and renaming a file, the waiting-row mark and the question picture follow such a name (read from the attach note's "(N bytes, sha256:" or from the files the task holds).

## v2612.1.7 - 2026-12-26

- hug tui draws a request, its account, and a question and its answer in the Questions record as formatted Markdown (bold, code, lists, code blocks), as the Goal is; the stored text is as typed.
- hug tui: Shift-Enter starts a new line in the answer and request boxes where the terminal reports it (iTerm2, kitty, WezTerm; not inside tmux or on Windows, Alt-Enter works everywhere; hug asks for kitty keyboard flag 1 only while a box is open and gives it back on close, editor, quit and crash), and Ctrl-X takes the text so far into your editor and brings it back into the box, unsent.
- hug tui: r always shows its box: REQUESTS opens while the request box is open (it was folded away at 80x24 and 80x30 on a task with a long record) and folds again when the box closes.
- hug tui: on a big board the next key is drawn in about 0.3 s after an answer, a tick or a request (was 0.6 s): the task's file is saved and shown at once, its git commit follows in the background (a failed one is shown with the task's id and a fix line, and the next hug write commits the file), and only the written task's attachments are read again
- hug task: a task over its limit stops new work on itself only while it is worked on; an approved task in landing no longer stops its holder's other tasks, and note, check, strike, review, done and answer on other tasks are never refused for money. A session's cost for a task ends at done, give back and approval (the calls after are the session's own until its next take), and the projection leaves out checks for a person (@name).
- hug task answer: the reviewer who approved a task now in landing takes the approval back with `hug task answer ID "AMEND ..."` in one command; anyone else is told `hug task review ID --by NAME`. hug land re-reads each approval before it pushes to main and stops, pushing nothing, when it was taken back while CI ran.

## v2612.1.6 - 2026-12-26

- hug tui: the screen no longer waits for the message to the agent after you answer, tick or request on a big board: the message goes out and its receipt is written in the background, and shows on the task when it is done; hug task answer and the other commands that deliver also ask git once per session folder, not for a folder that is gone

## v2612.1.5 - 2026-12-26

- hug tui no longer freezes for seconds after a write on a board with a long history: the file ages are read after the write, off the screen's thread, and only from the commits since the last read
- A team member's PiG session now compacts by clearing old tool output first, with no model call: older tool results become stubs with their entry id, all user and assistant text stays whole, and pig's own summary runs only when that would leave more than 75k tokens or on any failure (reason in compactions.jsonl; off with team.compact.clear = false in config.json). After every compaction the member gets one message with its task, unticked checks, newest notes and next command from the board (the foreman: plan, requests, inbox, wakes).
- hug mem store --check and --adopt compare the memory files with the backup of the move itself (the one memories/.migrated names, else the backup written last), no longer with whichever backup sorts last by name (hug upgrade's memories.json.bak-upgrade-... sorted after the move's and gave thousands of false differences); the fix line no longer advises putting back older files.

## v2612.1.4 - 2026-12-26

- Fixed: hug tui no longer shares the runes of a key with bubbletea's own slice, a data race under -race when two TUI programs run in one process (tests on Linux).
- hug team run no longer reports a member as hung while its tool call waits in a timed sleep of 15 minutes or more that is not over; the silence counts again from the sleep's end (not on Windows, which has no process view: there a sleep is judged by the log as before)
- A finished task still in todo (every check ticked) can be taken and closed while you hold a doing task untouched for 24 hours; new work is still refused, and the reply to a tick on a todo task now says the tick is written
- A PiG session's name now stands once on hug's upper line (a member's own line, the foreman's panel row) and no longer on the bottom line, which holds only the usage; a member's line drops the model, the role and the context use that pig's own lines show

## v2612.1.3 - 2026-12-26

- On a Mac, hug land runs only the macOS shards GitHub has not started a step on (one at a time, asked again before each) and takes the others' results from GitHub's artifacts; a land where GitHub gives every macOS job a machine runs nothing here.
- hug's pig extension shows usage against time passed: `/usage` and one footer part for every account pig is signed in to, such as `Claude ▲38/73% · GPT 0/0% · Kimi ▲0/26% · DeepSeek $94` (used/time passed; a window is named only when it is not the longest one), with one read per five minutes shared by all sessions. `"pig": {"usage": false}` in hug's config.json turns it off.
- In pig, the coordinator's team panel is one row at the top of the screen (the members other than the coordinator, those waiting first, `+N` for what does not fit) instead of two widgets above the input box; F2 or `/team-panel` opens the list (one row per member, a waiting member shows its wait), and sending a message folds it again.

## v2612.1.2 - 2026-12-26

- Fixed: building the concept index twice from the same memories gave different concept communities and sometimes different search results; the Louvain pass now visits concepts in ascending id, and jcode memory files are indexed in path order.
- Fix lines that quote a value, hug task and hug mem commands included, now use single quotes in every shell, so a dollar name or a backtick in the text reaches the command as written; on Windows they used double quotes, which Git Bash and PowerShell expand. A quote inside the text is written for the shell in use (Git Bash if MSYSTEM or a POSIX SHELL is set, else PowerShell). Limits: cmd.exe reads no single quotes and is not served (hug prints the PowerShell line there); Git Bash turns an argument that starts with / into a Windows path when it starts a Windows program, whatever the quoting; Windows PowerShell 5.1 drops a double quote inside a program's argument whatever the quoting; PowerShell 7 and Git Bash keep it.

## v2612.1.1 - 2026-12-26

- A pig started by hand in a hug project now shows hug's title, status line and widget under the name hug gave it (one line, name and project, when it has no task).
- A bug's review asks once for its siblings: hug task review ID --by NAME --siblings WORD searches the branch for the word and tells the reviewer which hits the branch did not change; --siblings none --why TEXT says there are none.
- `hug team run` with no role, in a terminal, opens a picker: who runs on this board (name, role, task, what it waits on; the coordinator too when it runs in jcode), and the roles to start in. A running foreman cannot be chosen twice; `hug team ls` now counts the coordinator running in another harness.

## v2612.1.0 - 2026-12-25

- `hug land` no longer stops with an empty `not landed: git commit ... :` on a loaded machine when git had succeeded and something still held its output open; a git that fails without a word is reported with its exit status or signal.
- Breaking: `hug msg send NAME` no longer files a message for an ended session of NAME in another repository. A NAME that holds a todo or doing task on this board and has no session here gets the message on this board, handed over at the first turn of its session here (jcode, Antigravity, Claude Code, Codex or PiG), and the receipt names a live NAME elsewhere that did not get it; any other NAME whose only session ended elsewhere is refused, and the fix is the whole command that sends it to that session by its id.
- A budget stop refuses new work (take, next, edit) and never the record of work done: check, strike, note, review and done pass; a projection needs two ticked checks; the stop's fix line names the `hug task set ID --budget` amount that lifts it.
- Internal: the command maps (allowed flags, bool flags, usage, msg flags) hold one entry per line, so branches that change different commands no longer conflict.
- On a task page the header's asked: line shows a question without backticks or stars, a question's pieces are one blank line apart, and Sessions and Reviews stand folded with their count (Enter opens them, like History).

## v2612.0.55 - 2026-12-25

- hug task note ID --handover also writes the History line "handover by NAME"; hug team run foreman names the task with the coordinator's newest handover that no foreman has been shown (it writes "handover read by NAME" when pig starts; hug task note ID --read-handover writes it by hand), and the refusal while the coordinator is live names the session's harness instead of an empty ().
- `hug task ask` and `hug task design` to a person refuse a dense question (a line over 400 characters outside a code block, or options (a) (b) inside a sentence) and print the layout and `hug task ask ID --to NAME - <<'Q'` as the last line; usage and help show the heredoc form first; `hug tui` draws a question as Markdown and the header shows its first line only.

## v2612.0.54 - 2026-12-25

- hug task show prints a task's tags (`tags: a, b`) and ls prints them after the title (`#a #b`), open or done; `--tag` filters in ls, search, next and board as `--label` always did, and in the MCP list, search and next tools.
- hug task answer on a review now records the review (reviewer, verdict, commit, model, session, and whether it was made in a context apart from the work) under `## Reviews`, and a holder's session is recorded under `## Sessions`; a parked (waiting) task can be reviewed without resuming it.
- hug task ls and the task page say "not reviewed" for a finished task no review in a separate context counted (done is not refused); hug team run's poke asks a member whose checks are all ticked for a review of its last commit, or says a commit came after the last review, up to 3 pokes; hug task ls --jsonl rows carry review_cover and review_tip for it.

## v2612.0.53 - 2026-12-25

- hug task note ID - and hug task wait ID - read the text from stdin instead of saving a dash; hug msg send and reply read the body from stdin ("-") or --file PATH, byte for byte, so a shell never runs backticks or $( ) in it.
- hug task refuses a bare - as the text of a command that does not read stdin (drop, strike, review, design, done, set, new, ...), with a fix line, saving nothing.
- Release archives depend only on the files in them (fixed times, owners, order, one gzip level; cmd/mkarchive writes them), and a release on the releasing Mac places its own build in brew's cache when its sha256 equals the formula's, so brew does not download it; otherwise it says so and downloads as before.
- A release no longer runs brew update (its 17 MB index): it pulls the veridit/tap folder and runs brew upgrade with HOMEBREW_NO_AUTO_UPDATE=1; the fix lines say the same.
- `hug team` reads the board's own hug.toml (`.hug/tasks/hug.toml`), not one in the project's root: `hug team run foreman` takes the coordinator's name, and the role texts name the coordinator and the owner, in every project. Before, only the tests had a file in the root, so a real foreman got a random name (49ckmt).
- A list of known defects in a folder with a long name (`compiler/test/known-red/*.tsv`) is found: `hug task defects`, `next` and `done` read it. Before, git left every such file out and hug said that nothing was listed. When no pattern matches a file, that is all it says (6v5d64).

## v2612.0.52 - 2026-12-25

- The cli tests run in parallel where nothing process-wide is touched (206 more tests), a test keeps it so, and a copied board with tasks replaces repeated hug commands in the cost tests: 816 s to 583-701 s wall and 838 to 707-760 CPU s on this Mac (two runs, the load differed) (test code only).
- hug task sync asks git once for the tip of origin's main line, not twice: one git process fewer per pass.
- The role texts hug gives team members name the owner of the board from hug.toml [people] (the owner when there is none), not a person built into hug; help examples name an invented person.
- (test only) The tmux J-scroll tests wait for the page to scroll and the frame to settle, not for any change of the screen.
- With `[defects]` in hug.toml: `hug task next` offers the task of a listed known defect after the plan and before the rest; `hug task plan` prints the listed defects that are not in it; `hug task done` on an epic is refused while a row belongs to it or one of its tasks, with the rows and `hug task defects` as the fix. No `[defects]`: no git call. With it: one rev-parse and one `ls-files` over tracked lists, no history (8vw5fy, points 3 and 4).
- `hug task defects [--check]`: reads the project's lists of known defects (hug.toml `[defects] lists = ["path/**/*known-red*.tsv"]`; a row is a line naming its task id or alias) and prints, per task, its rows, state, assignee and days idle (the last commit naming it on any branch, or a row leaving a list; a note does not count). A missing, dropped, done or unassigned task is unowned, with a fix line; `--check` exits 1 on one. Read only: nothing is poked (8vw5fy, first step).
- `hug team run foreman` starts a pig as the board's foreman (3cxk52), under the coordinator's name: it is the whole command. Its text is hug's own foreman text alone (no `common.md`), then the project's `.hug/team/foreman.md` after it; no task; `hug task done` restarts nothing; it is poked only after 10 minutes of silence while a review, question or request to it waits (once per state, naming the oldest and the command). It is refused only when a live session in this repository has the coordinator's name; `--name OTHER` is a trial: it starts, and `hug task coordinator OTHER` moves the role. `scripts/release` run detached (`RELEASE_LOG=LOG nohup scripts/release > LOG 2>&1 &`) messages `HUG_USER` at its end, on success and on every failure, with the last line and the log path; a message that cannot be sent is said in the log (`could not message NAME`).

## v2612.0.51 - 2026-12-25

- Acceptance checks can be moved: on the task page, m grabs the check marked >, j/k move it, Enter saves once and Esc puts it back; hug task set ID --move-check N --to M --expect TEXT does the same for agents, and hug task check now says the text of the check it ticked.
- A member can schedule its own wake-up: `hug msg send NAME --at "2026-12-26 09:00" "why"` (also `+5m`, `+2h`, RFC 3339; `msg_send` takes `at`). The wake is filed in the repository's own post office, stays out of the inbox and the unread count until due, and is fired once, by the machine that set it, with how late it was if the Mac slept or nobody looked. `hug msg wakes [--all] [--cancel ID]` lists and cancels (MCP `msg_wakes`). Fired by `hug mcp` (a 30 s timer, for any repository on the machine), by `hug team run`, and by any `hug msg` or `hug task` call. A running `hug mcp` of an older hug has no timer until its app restarts; an older hug shows a wake in the inbox early but never pushes it.

## v2612.0.50 - 2026-12-25

- hug land no longer refuses a branch for editing CHANGELOG.md when it only merged a landed branch or a release: it looks at the commits the branch has and main has not.
- The prompt hook is about 80 ms faster on a store of 30,000 memories: the semantic search reads its sketches without a lookup per memory, the prompt's embedding is asked of Ollama (or hug mem serve) while the index pass runs, and the project sync check runs beside the store's open instead of before it.
- A task whose approved commit reached main on another task's branch leaves landing by itself: hug land and the deduce pass note it as landed.
- The prompt hook is about 40 ms faster: it checks that Ollama is running with its own version call instead of asking it to list every model.

## v2612.0.49 - 2026-12-25

- hug starts fewer git processes: the prompt hook 6 to 4, `hug task check` 17 to 14 on a board with approved tasks (what git says about origin/main is asked once for one look over the tasks, never kept longer), `hug task take` 9 to 7 in a scratch repository.
- The cli tests copy a template repository, board and land fixture instead of building each one with git init, commits and pushes: 8,044 fewer git processes in a run (63,103 to 55,059) and 816 s to 742 s wall and 838 to 758 CPU s on this Mac (test code only).
- The first prompt hook after `hug mem store --migrate` no longer re-reads every memory file, and on a store with one file per memory each hook skips statting all files and listing all sources (about 150 ms less on 30,000 memories).

## v2612.0.48 - 2026-12-25

- hug team: two projects can run a member of the same name at once (live files, restart and idle markers are keyed by the repository); hug team stop ends this repository's member and names the other project when only that one runs it; hug team ls lists the project's members and which run here; hug's own role texts and first message name the board's coordinator instead of crab, and promise no message when there is none.
- hug task ls --cost also says what each member cost over every call in the project's PiG sessions (calls, tokens, dollars; --json: members).
- hug mem: a jcode session that ended before anything was saved is a skipped capture ("no saved session"), not a failure; any other capture failure before extraction says what failed and ends in a fix: line instead of "details withheld".

## v2612.0.47 - 2026-12-25

- The `:` palette says what `›` does ("› has more choices: Enter shows them"), `?` opens help while it picks from choices (F1 still works; in a row that takes text, `?` is typed), any part of a task id finds the task in goto, link, unlink and dep with prefix matches first, and a focused dependency, parent, dependent or file has its own unlink, detach or rename offered first.
- A running `hug team run` now moves to the newly installed hug between two sessions (same name, role, model and arguments; never in the middle of a turn); if the installed hug is missing, broken or cannot be started it says so once and the member stays on the old one. On Windows it says to restart the run.
- A tmux screen test that the CPU load guard skipped is now named at the end of its run; scripts/pretest exits 2 for it as for any busy CPU (HUG_TMUX_STRICT=1 does the same by hand), and the land says in its result line how many screen tests the macOS shards skipped.
- A task that is approved and waits for its land is no longer offered "hug task done": its owner is sent to other work and the coordinator is told to run `hug land ID`.
- A task in review is no longer offered "hug task done" to a session that is both its owner and its reviewer, once hug has handed the review over.

## v2612.0.46 - 2026-12-25

- hug records each successful `hug task` command that changed a task as a touch (time, member, PiG session id and file, task, command) in one file per month under hug's data folder (one append, no lock, 13 months kept); `hug task ls --cost` reads a PiG session that has touches from them, not from command text. Older sessions read as before.
- The hug section that hug setup puts in AGENTS.md is half as long (3372 characters instead of 6764): it keeps every command and rule and drops how hug hands requests and answers over; run hug task setup to update a project.

## v2612.0.45 - 2026-12-25

- A person's request that hug relays into an agent's session now says who wrote it, when, and the command that shows it on the board (hug task requests ID), and the agent instructions hug setup installs say such lines are real requests, to act on like a message from the person.
- A session whose AGENTS.md or CLAUDE.md still holds an older hug task section (a text an earlier hug shipped) is told once, in its first board line, to run hug task setup.
- `scripts/land` and `scripts/release` fetch only main, the branch (or SHA) they use and the tags; `hug/tasks` is tried once and a failed fetch of it is a warning, so a push or lock on it no longer stops a land or a release ("cannot lock ref").
- hug whoami (and the msg_whoami MCP tool) tells an agent its verified name, harness, role, board, coordinator, its role's brief and its first steps, so a new team member starts from it alone.

## v2612.0.44 - 2026-12-25

- hug land names the branch that is missing and its task, lands tasks that share one branch together, and sends a refused batch one message instead of one per task.
- hug land makes its replay folder under your cache folder, one per repository, where a file sync of the repository cannot empty it; an old folder in .git/hug-land is removed by the next land.
- A task its reviewer approved and the coordinator has not landed is in the stage landing, not active: hug team run no longer pokes its engineer, hug task show and ls say landing, and its member is free to take the next task.
- A review verdict (`hug task answer` on a task in review) by a member under `hug team run` now ends that session and starts the next one, as `hug task done` does; before, a reviewer never restarted.
- `hug team run` starts a reviewer (the architect role) in a detached worktree at the task branch's pushed tip, so it no longer fails with "already used by worktree" when the engineer has the branch checked out.
- In the file viewer, r on a picture keeps the picture drawn above the request box, shrunk to the rows left (hidden when fewer than 5 remain), instead of hiding it.
- `hug msg send` reaches several at once: `hug msg send a,b,c "text"` or `hug msg send board@team "text"` (every live member of your board, a member that is just starting included; REPO@team for another repository's board). One message and one receipt line per recipient; a refusal for one is named with its fix and never stops the others (exit 1 when any was refused). The same over `msg_send`.
- `hug msg send architect "text"` (any role of your board) reaches the one live member running as that role; the receipt says "architect is finch". No live holder, or two (both named), is refused with a fix. Works in a list (`engineer,architect`) and over `msg_send`.
- The check that the PiG extension copy embedded in hug equals its source now runs in `./internal/repocheck`, which every review runs, so a changed `huginn/piginbox` file without its regenerated copy is caught before a land.

## v2612.0.43 - 2026-12-25

- The move to memory files (`hug mem store --migrate`) carries the neighbour lists of memories that did not change over from the old index instead of computing them again, which was most of its time on a large store.
- A memory file or notes file deleted from the index no longer leaves stale neighbour lists: the lists that named it are refilled in the same pass.

## v2612.0.42 - 2026-12-25

- `hug land` no longer loses a green land when the download of the shard artifacts times out: each retry starts with an empty folder, and the download has a limit of 5 minutes instead of 20 seconds.
- `hug team fork` builds the role base again by itself, and says so in one line, when its record matches but pig's session file for it is gone (deleted, or never kept); when hug cannot tell where pig keeps sessions it forks as before.
- Team members in the engineer and mechanic roles are told to take a task with `--estimate USD`, and to look at what done tasks cost (`hug task ls --state done --cost`) to guess it; the base session is rebuilt once, as its text changed.
- Striking a check out now withdraws the open question that asks about it, so the task is no longer shown as asked (other questions stay open; the history keeps the question and why it went).
- A team session that passes its compaction threshold is compacted once: a context size read from a call sent before the compaction ended no longer counts as the size after it, so there is no second compaction of a summary and no false "after" row.
- A name given with `hug msg name` survives a clean `/reload` of a PiG session.
- A team session is told in one line, with no model call, that its context was compacted and is small now, so it does not stop as full.
- A member started by hug team no longer inherits the starter's HUG_USER or HUG_TEAM_* variables: its environment holds its own name only.
- hug task take --from NAME --reason WHY now also takes over a todo task held by a member that has ended, so the fix line of a refused take works.

## v2612.0.41 - 2026-12-25

- Memories are stored one file per memory, in id subfolders (memories/ab/ID.md), instead of one memories.json: a write touches one small file, two memories never wait for each other, and nothing rewrites 30 MB for one remember. Nothing starts the move by itself: `hug mem store --migrate` copies, verifies, builds the index of the files and only then switches; memories.json is kept as a dated backup, `hug mem store --check` lists differences, `hug mem store --adopt` takes files that lost their marker, and `hug mem store --export-json` writes memories.json back for an older hug. An older hug still running after the switch is folded in (its writes and forgets reach the files).
- A message to a team member that `hug team run` has just started, or is between two sessions, now waits for that member (its first turn hands it over, once) instead of going to an older session of the same name in another folder.

## v2612.0.40 - 2026-12-25

- Messages from Claude Code and Codex no longer go out as you. A hug msg, hug task note or ask written by an agent there is sent and recorded under that session's own name, never the person's name at the terminal. The hook (`hug mem install claude` or `codex`, which `hug setup` runs) records the session and its process at each prompt and hug names it from its list; a session hug does not know yet, or an app that runs below or above another agent, is refused with that fix instead of being sent as you or as the other agent.

## v2612.0.39 - 2026-12-25

- hug names every Antigravity conversation and PiG session that has no name, at its first contact, from its list of names (a name never changes under a session; hug msg name renames it), refuses an app's or a model's name (antigravity, pig, claude, gpt5, kimi ...), and records the agent, not the model or the jcode session in its environment, on what it asks, notes and answers. The first thing a session hears now says who it is and who the board's coordinator (foreman) is: "You are heron. The coordinator (foreman) of this board is crab: hug msg send crab" (jcode, PiG, Antigravity; Claude Code and Codex name the coordinator without a command, and "You are NAME" only when HUG_USER is set), and hug msg who marks the coordinator, live or not.
- A task stays with a member who is working: a live PiG run that took its name after it started, and a hug team run with a live file in DATA/team/live, now count as live sessions, so an older gone session of the same name no longer gets its task handed to the coordinator or flagged stale-owner.
- hug never puts an older PiG extension over a newer one: hug apps install and hug team run leave an extension written by a newer hug (hug apps shows it as "newer", not open), and a running hug team run no longer replaces it at its next fresh session. "hug apps install --force" replaces it. The version of the hug that wrote an extension is in <hug data dir>/pig-extension/<folder>/.hug-version; an older hug's extension, or one with no such file, is still replaced.
- The PiG widget of a team member follows its task and context use inside a long turn: a finished hug task write redraws it at once, and an old context use (30 seconds) is redrawn without asking hug.

## v2612.0.38 - 2026-12-25

- The task page header starts at the left edge: ids have no leading space, focus is a ▸ after the id, and an answer shows there only when it is for you (History keeps every answer).
- The task page shows the board's status line under the title (asked, waiting, in review, depends), with since at the right; it replaces the line above the title.
- On a task page, + adds an acceptance check from anywhere (a line, Enter), and ": set accept TEXT" adds it at once; the ACCEPTANCE heading says so.
- On a task page, - removes the file marked in FILES after a yes, and typing delete, remove or rm in the palette finds detach; the FILES heading says so.
- A release is one more tag: the tickets it shipped sit under a heading with its tag and count, in RECENTLY CLOSED and in ASKED, as tickets sharing a tag do (a release with one ticket makes no heading). `hug task ls --release TAG` lists a release's tickets (an open shipped ticket too) and `hug task ls --releases` lists the releases with tickets and open questions. The release is derived, never written to a task, and the tag editor does not offer it; a question counts under a ticket's newest release only. Owner-confirm questions stay on the shipped ticket; an ask on a "Release vX" ticket that names another ticket is refused with the ask for that ticket.
- Release scripts: a check of a command's output no longer fails, or passes, at random on a busy Mac.

## v2612.0.37 - 2026-12-24

- hug's PiG extension shows, for a team member, a widget with its icon, name, role, model, task, check dots, first open check (or wait and how long) and context used/window, and the coordinator also sees a team heading with one row per live member; the member's name and role are in the footer and the tab title. Every member name has its own Unicode icon.

## v2612.0.36 - 2026-12-23

- hug starts faster: the task package no longer compiles its 64 regular expressions before main (1.1 MB and about 1 ms less at the start of every command, hooks included).

## v2612.0.35 - 2026-12-23

- An approved task that no land note names yet says landing in the stage cell of IN PROGRESS and in hug task plan, on its member's row, instead of looking like active work.
- Test repositories no longer fail their cleanup with "unlinkat .../.git: directory not empty": every test package that runs git turns off git's detached auto maintenance (internal/gitquiet, hnax43).

## v2612.0.34 - 2026-12-23

- A task page's title block reads like the board: the epic row, then `ID └ title`, ids in one column, the tags as #tag on the created line, and the breadcrumb without the task id. On a task page the corner counts this task's open questions for you (`Q · 2 questions for you`), and Q goes to the first, then the next, wrapping; the amber `?` marks each. The overview keeps `? N for you`.
- `hug land` and `hug task done` remove a task's `ci/ID-failfirst` (and a local one, and a batch `ci/*-land` holding the id) only when every commit on it has a byte-identical change (paths, modes, blob ids) on main, and keep it otherwise, naming the commit; a merge main may lack, an empty commit, a failed comparison or a failed worktree listing keeps it too, and the fix: lines only inspect. `hug task done` also removes the `ci/ID-land` an earlier land left (5mvq44).
- A message to an Antigravity conversation hug cannot push to (agy was restarted, and only its shells know its new server) is handed over at the conversation's next turn by hug's hook, once; the sender's receipt says "filed for its next turn" with why and a `fix:` line. The hook's bind hint is said once per agy run (not once for ever) and its fix line names `BypassSandbox: true`, which agy's sandbox needs for hug to write its data (8bmevh).

## v2612.0.33 - 2026-12-23

- The TUI no longer types the terminal's answer to its colour question into a request line, and no hug command but the TUI asks the terminal anything: `hug version` no longer waits five seconds on a terminal that does not answer.
- In the `hug tui` command palette, Up moves back after Down instead of recalling the last command. Up first still opens command history (nhf7jj).

## v2612.0.32 - 2026-12-23

- Fixed: tests no longer go red around midnight UTC: the fix-trail tests take their own clock (hug mem forget, remember and rescope stamp the trail from it).
- Refuses broad kill commands from agents: in a PiG session (hug's extension, at `tool_call`) and in Claude Code and Codex (a `PreToolUse` hook that `hug mem install` adds, `hug mem hook claude-guard` / `codex-guard`), a bash command with `pkill`, `killall`, `kill -1`, `kill 0`, `fuser -k`, or a kill whose pids come from `pgrep`, `ps`, `lsof` or `pidof` (also after `&&`, `;`, `|`, and inside `sh -c`) is refused before it runs, with a `fix:` line that shows how to keep a run's pid and stop that pid with its children; `kill` by a literal pid or `$!` runs as before. No model call, no prompt (y70rra).
- `hug msg sent [--unread]` shows a sender which of its messages were read, delivered or are still unread, oldest unread first; a message to a member whose name went to a new one says "nobody will read it" with a `fix:` line that sends the text to the task's holder (or the coordinator), and a send that is only filed ends with `next: hug msg sent` (zksqhy).
- The TUI writes a tag `#tag` everywhere (rows, headings, board cards, search results), and a tag heading names every tag all its rows share (`#paper-cut #plan  [3]`), so those rows no longer repeat them; a tag only some rows have stays on those rows (vszsg6).

## v2612.0.31 - 2026-12-23

- An approved member goes straight on: while the coordinator lands its approved work, that task is no longer its active one, so `hug task take` and `hug task next --mine` go on to the next task at once; an AMEND or a red land brings it back, and with two in hand the older is named first (njk9m4).
- Every git hug starts is the real git on a Mac, not Apple's `/usr/bin/git` stub (half the time per call), and one command asks git once for the top folder, the common dir and `core.sshCommand`.
- A memory lookup that fails for another reason than not found or hidden now says so (store busy, unreadable, ambiguous among the memories you can see) with a fix line, and a short id shared with a memory you cannot see resolves to the one you can; hidden still reads as "no visible memory".
- A land whose local check ends red only because generated files (the TUI screens) are stale runs `[land] regenerate` once in the replay, commits the listed files it changed, and goes one more round, so nobody rebases for a golden.
- A land no longer breaks other test runs on the same Mac: its script test put a fake git in the folder they take theirs from.

## v2612.0.30 - 2026-12-23

- `scripts/pretest` and `scripts/ci-local-macos` run git through the real git on a Mac instead of Apple's `/usr/bin/git` stub, half the time per call; `engineer.md` tells a member to run only the tests it touches by hand.
- hug team run: a member whose name hug picked starts with an empty inbox; messages sent to the name's earlier holder stay unread and are not shown to it (a name given with --name, a handover and a restarted coordinator take over as before).
- A release skips its Test step when the tagged commit is a commit CI already passed, or differs from one only in CHANGELOG.md and changelog.d/ (scripts/ci-tested.sh says yes or text); any other word or an error runs the tests as before (j64zmq).

## v2612.0.29 - 2026-12-23

- Approved members are told who lands: the delivered APPROVE, `hug task done` and the next: line say the coordinator lands it and send the member to `hug task next`, instead of offering done or `hug land` (p6t4r8).
- hug task next lifts the task that has waited longest (created, given back or reopened), once it has waited 7 days, when none of the last 4 tasks taken had; it says "lifted: waited N days; ...", NEXT UP shows it first, and hug.toml [next] aging_days, aging_every (0 turns it off) and aging_skip (default ["later"]) tune it.
- hug team run always gives a new member a name: when every name was used in the last 30 days it takes the one unused longest; a live member's name, one that holds an unfinished task and the coordinator's are never given, and only when all names are held does it refuse.

## v2612.0.28 - 2026-12-23

- hug land compares its own replay folder with the land commit when a local macOS or pretest step fails; a folder that lost tracked files (or is gone) is rebuilt at the same commit and that step runs once more, naming the files, instead of telling the worker to fix the branch; a second time it stops with fix: hug land IDS again.
- hug task ask refuses a second open question on a check another question still asks, naming it with the withdraw as the fix, and hug task ask ID --withdraw K [--reason "why"] (MCP: ask with withdraw) lets the asker or the coordinator withdraw an open question: it stays in the record marked withdrawn, leaves the person's list and the task goes back to what it was.
- hug land writes a commit status (context hug/land) on the SHA it pushes to main, and main's CI run counts a SHA with it as already tested: a land whose macOS tests ran here no longer starts the 18 jobs again (ci.yml reads `statuses: read`).
- hug land on a Mac reads GitHub's run every round while the local macOS run works: a green run lands without waiting for the Mac, a red macOS job stops the land at once, and the Mac's run and its children are ended; the 'still queued after 10m' line shows again.
- Land: a replay that conflicts only in files hug.toml [land] generated lists runs [land] regenerate, commits the result as its own commit, and the land note names the regenerated files; any other conflict still stops (ta6sha)

## v2612.0.27 - 2026-12-23

- Team texts: a member asks for review on local evidence (the failing test's red line, then scripts/pretest with its exit code) and no longer pushes ci/ branches or waits for a CI run; hug land runs CI on the exact commit, and hug task wait ID --ci RUN is the way to wait for one.
- Agents are asked to tag tasks. On a board whose hug.toml lists tags, `hug task new` without a tag ends with `next: hug task set ID --tag NAME   (tags: ...)`, the most used tags on open tasks first, at most 8 and then `N more: hug task tags`; MCP `task_new` carries the same line. `hug task new --tag NAME` (repeatable, one word each; `task_new` takes `tag`) files the task tagged. `hug task lint` gives one advice line for the board, code `untagged`, when open tasks have no tag (`hug task lint --code untagged` has the count); never an error, and a board with no list is not judged. The AGENTS.md section `hug setup` writes and the team's common.md gain one two-sentence line: one area tag, plus a workflow tag (pr, half-done, owner-decision, next-release) when the board cannot say it otherwise.
- scripts/pretest stops at once, before any fetch or test, when a rebase, merge, cherry-pick or revert is unfinished or a file has conflicts, and prints the state, the files and one fix: line.
- CI on a release commit that differs from an already tested commit only in CHANGELOG.md and changelog.d/ runs the ubuntu jobs and no macOS or Windows job, so the next land gets the Macs (scripts/ci-tested.sh, scripts/ci-matrix.sh).
- scripts/release: when the Homebrew formula lags the tag, it says which version `hug version` printed and runs `brew update` and `brew upgrade` again, 6 tries 30 s apart (LAND_BREW_TRIES, LAND_BREW_SLEEP), before it fails with the same fix: line.

## v2612.0.26 - 2026-12-23

- scripts/release accepts a landed commit whose macOS tests ran on the land's Mac while GitHub's own macOS jobs still wait for a runner (the run then lists one job fewer, no test-shards), and names an absent job ("test-shards is missing") instead of "17 jobs, not 18"; hug land ends that run once main has moved.
- In a task's page, H and L jump to the previous and next heading (the heading comes to the top, and a folded section opens as you land on it; the next jump away folds it again); a section now folds by its size, not its name: any section taller than the page area starts folded, with its heading and count, the one holding the opening focus stays open, and Details no longer folds at 6 lines. j, k, J, K and the wheel never open or fold; in a list H and L still mark a column.
- `hug task note ID --handover "state, next step, where your files are"` (MCP: task_update action note with handover: true) writes the note as "handover: ..." and, for a member under `hug team run` on its own doing task in stage active, ends that session and starts a fresh one on the same task by itself, with a start message that says it continues after a handover and that the worktree and branch already exist; on a task in review, asked or waiting the note is kept and the session stays (one line says why). A plain note that says "handover" gets one line that names the flag. After two handover restarts in a row with no new ticked check and no new commit on the task's branch, the run stops and tells the coordinator once, with a `fix:` line that starts it again.
- The land holds the Mac awake with caffeinate -i -s -w PID, so a land started on mains power no longer sleeps under it in a dark wake; scripts/release holds itself the same way; on battery a closed Mac still sleeps.
- An answer its asker acknowledged (the receipt line "answer N acknowledged by NAME") is no longer announced again, and a done or dropped task announces no answer; the board's coordinator hears what an asker did with an answer once, not again every day; an item a session acknowledged without a delivery line is not said to that session again.

## v2612.0.25 - 2026-12-23

- hug land and hug task done remove a finished task's worktree (.hug/wt/), its local branch and its branches on origin (ID, ci/ID, ci/ID-failfirst, the land's ci/...-land) once its work is on main; a dirty or unpushed worktree, a branch with a newer tip and a worktree a process works in are kept and named with a fix: line; hug task drop lists what exists and the command that removes it.
- `hug team run` no longer tells the coordinator "it may be hung" about a member whose tool call is working: it reads the CPU time of the processes under the member's pig once a minute (the processes that started with the tool call, children it has waited for included) and counts a tool call as silent only for the awake time (a Mac that slept adds one look, not the sleep) in which they used no more than 1% CPU and the session log did not grow; the notice now says what it idles in ("idle for 15m in: sleep 40 (under: bash -c ...)"). Where the processes cannot be read (Windows) the rule is as before: 15 minutes since the log last grew.
- hug land on a Mac pushes ci/ID-land first and runs its local checks beside GitHub's run: the macOS run covers every package, so scripts/pretest runs only its new `--extras` part (the script tests) instead of the Go packages a second time; a red local check cancels the CI run and names its step and log; what was green on a commit is recorded by SHA and a resumed land reruns only the rest.
- In a task's page, j/k and the mouse wheel scroll one line, through Questions and Acceptance too; l, h, Tab or Enter enter a list of checks, dependencies, links or files and only then do j/k step through it (scrolling the item off screen leaves it); every item that can take focus carries a dim · in the gutter, the focused one the > cursor.
- The macOS tests a land runs on this Mac use the system's temp folder, as GitHub's Macs do, not the one the caller's shell has: a test that depends on the /var symlink no longer passes here and fails there.

## v2612.0.24 - 2026-12-23

- `scripts/release` and `scripts/land --promote` accept a commit whose macOS jobs got no runner on GitHub when `hug land` recorded them passing on this Mac on that same commit; the run is judged as `hug land` judges it, and the output says "macOS passed on HOST", never "18/18".
- In hug tui, ': tag+ NAME' and ': tag- NAME' add or remove a tag on the marked tasks, else on the focused row or the open task, in one board commit; the message says what changed ('#ui on 3 tasks', '#ui already on 1 of 3') and a name hug.toml tags does not list gets the unlisted-tag advice. Tab offers the board's tags the tasks lack, or for tag- the tags they have; ': tag NAME' still filters. hug task set ID ID... --tag NAME is the same many-task form on the command line: all the tasks or none.
- A reused pid no longer makes a dead member or session count as live: `hug team ls`, the name `hug team run` picks, `hug team stop`, `hug msg` delivery, `hug msg name` and `hug task take --as` count a process as a member's or a jcode session's only when it is still that process (a hug team run for a member; for a session, a process that started no later than the record naming its pid was written). `hug team ls` removes the live file of a run that is gone, and `hug team run` and `hug msg name` now agree on which jcode session names are in use.

## v2612.0.23 - 2026-12-22

- A landed task leaves IN PROGRESS: after `hug land`, a task whose only open checks are a person's waits on the next release (the release then asks the person; a repo with no release tag asks at once), one with its own check open stays active and the land reply names the check; and `hug task done` (CLI and MCP) refuses while the task's approved SHA is not on origin/main, with `fix: hug land ID` (z31v58).
- The key bar shows at most four common keys for where you are, then ': cmd' and '? help', always last and never cut; the keys it no longer names (h/l, H/L, o, u, J/K, N, f, r, find, raw source, zoom and the rest) are rows of the ':' palette showing their key, and '?' lists every key.

## v2612.0.22 - 2026-12-22

- Team members start their tests when 20% of the CPU is idle and wait at most 3 minutes; they no longer sleep until the load average falls, which on macOS stays high on an idle machine (91v8xg).
- Overview: the line under a focused waiting row hangs from the row's own tree mark, in the title column, and the epic and #tag lines run through it unbroken (n6etkg).
- Tests: the real-terminal test of `hug mem tui` waits for idle CPU for at most 3 minutes and then runs; it waited on the load average with no end (r141ny).
- hug task ask order --to NAME ID#N ID#N ... sets the order a person's open questions are shown in (hug tui, hug task ls --asked, MCP task_update order), and hug task ask --top places a new one first; the time asked, the text and the number stay, nothing is re-asked.
- `hug land ID ID ...` lands the tasks together: one land commit each, one pretest, one CI run, one push to main; a conflict or a red test names the task and lands nothing. On a Mac it runs the macOS shards' tests itself (and test-shards' checks over every OS's artifacts) instead of waiting for GitHub's macOS runners, and the land note says where they ran.

## v2612.0.21 - 2026-12-22

- The TUI no longer picks the overview section again when the first board lands under an open task page: after N before the board arrived, the new task's crumb read `overview › IN PROGRESS › ID · now NEXT UP` instead of its own section (m1e2sp).
- `hug team run` and `hug team fork` install the PiG extension of this hug before pig starts when the installed one is stale (an older hug's), saying `hug team: installed the PiG extension of vX`, so a member starts on the extension of the hug brew just installed; `scripts/release` runs `hug apps install` after brew and fails while `hug upgrade` still reports the extension stale.
- `hug land` names `--model` in its usage and help, and its fix line suggests your own model (`HUG_MODEL`), not a fixed one; its CI wait says the run and each status change once, plus `still STATUS after Nm` every ten minutes, instead of a line per poll; and its message to the caller comes from `hug land`, so it arrives while the caller's session is running another tool call (1tym83).
- `hug team run` restarts a member whose model stream died: a turn with no new log entry (usage cache_warm lines do not count) and no tool call open for 15 minutes is stopped and started again on its own session log, at most 2 times per task per hour, and the coordinator is told each time; it no longer reports a member blind in the pig's first 2 minutes.
- CI: a push to a ci/ branch cancels that branch's older run (main, tags and pull requests never cancel), `hug task land` cancels the task's queued or in-progress ci/ID runs once ci/ID-land is pushed, and reruns the failed jobs up to 3 times when GitHub gave a job no runner ('not acquired by Runner'), then stops with a fix: line naming GitHub capacity (10485m).
- The task page shows a check's question once when its text repeats the check's own, with the asker line under it.
- The overview's section headings begin with ═══ (bright on the focused section, dim on the others), so the eye lands on them; the heading text stays where it was.
- The overview draws the epic line above every ├/└ group in a section, the first group and a scrolled one too, so no tree mark hangs from nothing.
- Each file in a task's FILES list shows its age after its size (`3 min`, `2 h`, `5 d`), read from when hug/tasks first added it, not from mtime; the file's view (Space) adds `added DATE · AGE`, and `changed DATE` when it was replaced later. A file can be renamed with `m` on its row or in its view, `rename` in the `:` palette, or `hug task file rename ID OLD NEW`: every `file:OLD`, plain-name link and `task:ID/OLD` in the board's notes, requests and answers follows the new name, and after `V` (paste) the new file's row has focus, so renaming it is one key away (65kjn8).
- hug tui: a row's file count is its own dim column right of the progress, before the type (`◕3/4 ⎘1`), no longer a prefix of the title, so titles start in one column; the progress reads tight (`◑2/4`, `●5`, `○3`: no space inside a cell); the files column is as wide as the widest count and is the first to drop on a narrow screen, before the title is cut
- Overview: a dropped task's row shows its drop reason, dimmed, after the title ("Title · dropped: reason"); the reason is cut before the title (z93kec).
- hug tui: in the overview, a focused section with no row under the cursor (an empty one) shows the blinking > as its heading's first cell, '>══ LINT', so focus is always visible.
- `hug team stop NAME` ends exactly one member: the `hug team run` whose pid `DATA/team/live/NAME.json` holds (checked to be that member's run with its pig `--name NAME`), its pig and its tmux pane, never the tmux server or another pane; it prints `ended NAME (pid N, session S)`. `hug team run` now records its tmux pane and socket in the live file.
- A struck check counts nowhere: a task with four checks, one struck, two ticked reads ◑ 2/3 on its row, in `hug task ls`, `hug task show` and MCP (new `progress` field), and the task page's ACCEPTANCE heading carries the same cell (`ACCEPTANCE ◑ 2/3`), its FILES heading `FILES ⎘2`.
- The N prompt on a task in an epic reads "new task ID waits for, in the same epic (EPIC short title…):" instead of a bare epic id, and the overview's "new task in epic" prompt shows the epic's title too; the title is cut to leave room to type.
- An empty tag on a task is dropped by `hug task set ID --tag =` (lint now names that line instead of `tags add` with no name), and `--label`, `new --label`, `--tag` and `tags add` refuse an empty or blank name (h7c6jz).
- A task in review by NAME now shows in `hug task requests` (and the `task_requests` MCP tool) as "ID review for NAME, since T, waiting 3h 5m" with the `hug task answer` that closes it, oldest first among the requests; a review unanswered for 2 hours is sent again to its reviewer by the watcher of the member holding the task (`hug team run`; the reviewer needs none), every 2 hours, 3 times at most, the count kept in the task's History as "review N reminder K of 3" (s6cvz0).
- `hug land` survives a sleep or a network drop: every git fetch, git push and gh call waits out a network error (connect, resolve, timeout, a ref lock held by another fetch) for up to 30 minutes with one `network error, retry N` line each, then stops with a fix: line, while auth errors and rejected pushes stop at once; it and `scripts/pretest` fetch only origin main (and the task branch) instead of every ref, and pretest says `git fetch failed`, not FAIL; each step is recorded as a note on the task, so a land run again with main unchanged re-reads the recorded CI run and pushes it when green instead of replaying; on macOS it holds `caffeinate -i -w PID` for its whole run (6rb08b).
- A task a person creates (hug task new as a name in hug.toml [people] or --model human, or N in hug tui) is delivered to the board coordinator like a request, shows in hug task requests and first in the coordinator's hug task next with its receipt (pending, delivered), and is acknowledged by the coordinator's first write to it; an agent's task sends nothing. hug task new now takes --as and --model.
- `scripts/pretest` and the tmux tests wait only when under 20% of the CPU is idle, read by one helper (`internal/cpuidle`), not on the macOS load average, which counts threads waiting on I/O; a busy machine still waits 3 minutes, then pretest exits 2 and the tmux tests skip; `HUG_CPU_IDLE=N` stands in for the reading (r1vgmr).

## v2612.0.20 - 2026-12-21

- `hug tui` overview: only the focused section sits between its titled rule and its end rule (↑/↓ on them when rows are hidden); the other sections show a plain dim title line with their count and no rules, so about five more task rows fit at 100x30; the focused section gets the freed rows first, RECENTLY CLOSED shrinks first. `sectionFrame` stays a build switch: `-X .../tui.sectionFrame=end` draws the old frame (hd74ct).

## v2612.0.19 - 2026-12-21

- A dependency that is landed on main (a `landed` or `shipped` note) and open only on a person's check (`@NAME:`) no longer blocks take, next or the depends stage; show and the TUI print it as `[doing, waits on NAME]`, an epic is unchanged. Cache schema 42 (p40av1).
- `hug team run ROLE --task ID` tells the member first "Your task is ID (title). Take it now: hug task take ID --model MODEL --as NAME" with the real model and name, and sets the member on the task so `hug task next --mine` lists it before it takes it.

## v2612.0.18 - 2026-12-21

- `hug land ID [ID...]` lands approved tasks on main, one after the other, in any repo: it refuses without an APPROVE on the branch tip, replays onto origin/main in its own worktree, runs the pretest, pushes `ci/ID-land`, waits for that exact SHA's CI run (never rerunning a red job), promotes it by fast-forward, and notes the outcome on the task and messages you (tcarja).

## v2612.0.17 - 2026-12-21

- `scripts/pretest [--allow-skip] [BASE]` runs, niced, the Go packages a diff touches, the packages that import them and the repo guards (`internal/repocheck`, `internal/env`) on the replayed merge onto `origin/main`; a `huginn/internal/tui` change adds the tmux package. Above a 5-minute load of 120 it waits up to 3 minutes, names each package it skipped and exits 2 (`--allow-skip` to go on) (gwzv4x).
- hug team run now classifies each doing task of its member once a minute: working (the pig session log grew in the last 5 minutes, or a tool call is open), live wait (a CI run gh says is not completed, a condition or date not yet reached, a question or review not yet answered) or stalled. A stalled member, such as one whose recorded CI wait ended without waking it, is poked from hug team run (two pokes per unchanged state), then the coordinator is told once; a tool call silent for 15 minutes is told to the coordinator once, naming the tool. The PiG extension no longer sends its own poke, and the idle notice for waiting tasks is gone.

## v2612.0.16 - 2026-12-21

- `hug tui`: an epic line over children whose epic is elsewhere sits in the columns (id in the id column, title in the title column) with the children's ├ └ marks under its title; `↳` is gone: the task page lists dependencies, children and links with ├ and └, and the footer no longer explains `↳` (2xz3cp).

## v2612.0.15 - 2026-12-21

- Two live sessions of one name no longer lock each other out of `hug msg`: `hug msg send NAME` goes to the one live NAME in your repository (a jcode or PiG session), whichever harness the other is; two in the same repository, or none there and two elsewhere, are refused with a fix line naming each by session id, and `hug msg send` now takes a session id (as `hug msg who` prints it) or NAME@REPO (REPO the repository folder's name). `hug team run` picks its member name against every live name `hug msg who` lists, in any repository or client (sqmry3).
- `hug task deduce` also reads a task id from the start of a commit subject (`ID: ...`, `ID, ID2: ...`; only known tasks), so landed and shipped notes reach tasks whose commits do not end in `(ID)`; `scripts/land` names the task in its merge subject, `Land BRANCH on main (ID)`.

## v2612.0.14 - 2026-12-21

- `hug task show`, MCP `task_show` and the TUI task page list the tasks waiting on a task (`dependent:` lines, `dependent_details`, `needed by` rows under DEPENDENCIES, each an id stop for h/l and Enter), so a dependency is visible from both ends; a task with neither says `no dependencies or dependents` (f8gk0k).
- Changelog entries are one file per task (1d313y): a branch adds `changelog.d/ID.md` (the bullet line, `- Breaking: ...` as before) and never edits CHANGELOG.md. `scripts/release` joins the `## Unreleased` lines (while main has them) and then every fragment, in the order each reached main, into the new `## vX - date` section and deletes the fragments in the release commit; a `Breaking:` fragment bumps MINOR as before. `scripts/land` refuses a branch whose diff touches CHANGELOG.md (`fix:` names changelog.d/ID.md), no longer resolves CHANGELOG conflicts, and a branch cut before a release (main with no `## Unreleased`) lands instead of exiting silently with the squash staged (f8gk0k).

## v2612.0.13 - 2026-12-21

- `hug tui`: the message line sits right on the key bar, and the input line takes a row only while a prompt, a confirm or a `fix:` uses it; otherwise the list has that row (vm3vm8, jhf). After a reload the version corner says so (`hug v… · reloaded (idle 1h)`), taking the room of the last hints as the newer-hug offer does; the message line no longer says `reloaded hug …`.
- `hug tui`: N on the page of a task inside an epic asks 'new task ID waits for (in epic EPIC): ', makes the task in that epic and adds it to the page's dependencies; Esc comes back to the page, which lists it. Two levels stay. Tab drops the link ('new task in epic EPIC: ') (w5bgjj).
- A CI wake resolves only the run it names (1qy8cq): a task with two `hug task wait ID --ci RUN` waits keeps its stage waiting when run 1 ends (the wake drops run 1's `when ci run 1 finished` line and says the task still waits on run 2) and is resumed when the last CI wait has ended; before, run 1's line stayed, the next poll woke it again, and run 2's wake failed on `doing/active -> doing/active` (lion idled 3 h 20 min). The wake no longer depends on the resume, goes to the member's own PiG session by id (found as the run's pig child) so a second live session of the name does not refuse it, and a wake that fails is told to the coordinator once, with the error and a fix: line.
- The tmux tests' load guard waits at most 3 minutes for a 5-minute load above 120, then skips with the load it saw, and later tests skip at once; before, it waited without bound and the suite died at go test's 10-minute timeout (9zmq16).
- A team member's turn end is followed up from its task (xkc80k), as jcode pokes from todos: when a turn ends that nothing follows and the member's doing task is active (a recorded wait, question or review is a blocker, never a poke) with an own check open, a check ticked without its `check N:` note, or every own check ticked and no review, the pig extension sends the member a poke as its next turn: it names what is open and asks it to classify its last turn as progress, a verified wait (a live handle) or no progress. Two pokes per unchanged state (`piginbox.PokeCap`); a new note, tick or commit resets that; after the cap the idle notice (h31csj) tells the coordinator once. `hug apps install` updates the extension.
- `hug tui`: a task page shows its epic on its own line right above the title (`epic ID  title`), as the crumbs read overview › epic › task, and the meta line no longer ends in `epic:ID` (y5hkqc). Tab reaches the epic last in the header, right before the title.

## v2612.0.12 - 2026-12-20

- `hug tui`: N from the overview or a list opens the new task's page, and Esc comes back to the rows with the cursor on the new task, not on the row N was pressed on (hahr3c). From a task page it is as before.
- hug tui says a newer hug once, in the bottom-right version corner; the top line that said the same is gone (cv7nwz).
- n and p are next and previous on every screen, the board's lists too; after y, P pastes above the selected row (p no longer pastes) (0515h3).
- The overview's last section is RECENTLY CLOSED · done or dropped (was RECENTLY DONE), so a dropped task no longer reads as done (yyf4kn).

## v2612.0.11 - 2026-12-20

- CI installs the Go toolchain named in go.mod (go1.26.11) directly, so no job downloads Go mid-run; a sum.golang.org timeout had failed a macOS shard (zttqf5).
- `hug team run` tells the coordinator when a member sits idle with its task active (h31csj): a member that ended a turn with a doing task in stage active (no wait, question or review) and was not woken for 5 minutes (`piginbox.IdleGrace`) is told once, naming the member and task with a fix: line, as `hug msg from NAME (team, FOLDER)`. plover2 stopped with CI running and its pig stayed alive, so the run-end message never fired and crab heard nothing for 4 hours. The pig extension leaves the marker (`HUG_TEAM_IDLE`) at the end of the turn and removes it when a turn starts; it is `hug apps install` that updates the extension.
- `hug task wait ID --ci RUN` wakes the member when the CI run has finished (h31csj): it parks the task (text `CI run RUN`, or your own) and writes the condition `when ci run RUN finished`. While the member's pig lives, `hug team run` asks `gh run view RUN` every 30 s (`team.CIPoll`); when the run has completed it ends the wait as `hug task resume` does and messages the member's session as `hug msg from ci (team, FOLDER)`: 'CI run RUN finished (completed: success on SHA); your wait on ID is over'. A run gh cannot read for 10 minutes (gh absent, offline, wrong id) is told to the coordinator once, with `fix: gh run view RUN`, so a wait that can never resolve is not a new silent stall. A read (`hug task show`) says the condition is checked by hug team run; `hug task lint` does not call it unknown. MCP `task_update` action `wait` takes `ci` (the run id) too.
- scripts/release judges release.yml by the run's conclusion: a gh run watch that drops mid-run is watched again, not reported as a failure (50zfjv).

## v2612.0.10 - 2026-12-20

- `hug team run ROLE` picks the member's name itself (2z2kdh): with no `--name` it takes a name from hug's list of creatures (real, mythical or made: otter, griffin, golem; `internal/names`, adapted from jcode's session names, MIT, notice in `third_party/jcode`) that no task on the board has as assignee or note author in the last 30 days and no running `hug team run` holds, never a digit suffix; when all are in use it refuses with a `fix:` line. The starter's `HUG_USER` (the coordinator's, say) is no longer the member's name; `--name` still wins. A run leaves `DATA/team/live/NAME.json` (pid, role, board, start) while it works; a file with a dead pid is ignored. `hug team ls` prints every role with its live count and names (`mechanic  2 live: badger, lynx`).

## v2612.0.9 - 2026-12-20

- `hug task lint` no longer flags a long Goal (`goal-too-long`) on a task written before the Goal rule (8dmgp2): a task whose `updated:` (else `created:`) date is before 2026-11-19, or has none, is left alone. On the Seid board that was 1210 of 1217 findings. New and set still refuse a long Goal.
- `hug upgrade --apply` says who ran it and `hug task next` says it happened (8dmgp2): each upgrade commit reads `hug upgrade by NAME: ...` (NAME as take records it: --as, HUG_USER, the session, else the model, else `an unnamed session`), and `hug task next` shows the board's newest upgrade commit, with its id, for 24 hours (`board upgraded 3h ago: ... (commit abc1234)`), also when nothing is up next and in MCP `task_next` (field `upgraded`).

## v2612.0.8 - 2026-12-20

- A check can name who does it (0bye3z): opening with `@NAME: ` (`--accept '@crab: Go's race detector passes'`) marks it as NAME's. Review and the after-release ask read the mark before any prose rule: a check marked for another party is theirs (a member's last own tick sends review; after a release it is asked of NAME), one marked for the member keeps review from starting. `Seid hands over ...` and `Go's race detector passes` no longer depend on a guess when marked. Checks without a mark behave as before. `hug task help new` and the engineer role text name the mark.

## v2612.0.7 - 2026-12-20

- `hug team run` tells the coordinator as the member (9dks0z): wren2's 'session ended' message arrived as `hug msg from jhf (terminal)` because `hug msg send` takes a caller with no pig above it for the person at the terminal and ignores `HUG_USER`. The run now files the message in-process through the msg package, from the member's folder, with harness `team`: the line reads `hug msg from wren2 (team, FOLDER)`, and `hug msg reply` reaches the member's pig session of that name in that repository (filed; read it with `hug msg inbox`). `hug msg send` is unchanged: no flag and no variable sends as another name. `HUG_TEAM_NOTIFY` and the test-binary guard are gone with the subprocess.
- The `huginn/internal/cli` tests pass inside a `hug team run` session (3vdxk7): a member exports `HUG_TEAM_ROLE`, `HUG_MODEL` and `HUG_EFFORT`, and the real git and sh the commit-msg gate tests start inherited them (5 tests failed locally, none in CI). `TestMain` now clears the three; a guard test starts the test binary with them set and fails if the child still sees them. Test-only; no behaviour change.
- `hug setup` and `hug task people` no longer offer a bot or an AI model as a person for hug.toml [people] (dm9qqd): in lodgebook the people step asked to add `Claude <noreply@anthropic.com>` and could never be ticked. The skipped addresses are an explicit list (`noreply@anthropic.com`, `noreply@openai.com`, `noreply@github.com`) and any address ending `[bot]@users.noreply.github.com`; every other author is offered as before.

## v2612.0.6 - 2026-12-20

- `hug task done` by a task's assignee is refused while the task is in review by the board's coordinator (7f21nd): six members closed their tasks seconds after the review request, so the coordinator's answer found nothing to answer and an AMEND needed a manual reopen. The refusal says who closes it and ends `fix: hug task next`; the coordinator's own done (after APPROVE, or in review) and a person's done are unchanged, and an AMEND still returns the task to the same member in doing/active. The guard is in the store write, so `hug task set ID --state done`, MCP `task_done` and `task_update` set state done are refused the same way (the TUI's done is a person's and unguarded). The coordinator does not close a member's task: the APPROVE delivery to the member now ends `approved: run hug task done ID`, and the member's own done restarts its `hug team run` session.
- `hug team run`/`fork`: a member records the model it really runs on (33320s, robin on pzxk8s, heron on mmfw71). The member's environment now carries `HUG_MODEL` (the `--model` id without its provider, `anthropic/claude-sonnet-5-5` is `claude-sonnet-5-5`) and the new `HUG_EFFORT` (the `--thinking` level), replacing any the parent had. When `HUG_MODEL` is set and `--model` names another model, `hug task take` and every other command record `HUG_MODEL` (with `HUG_EFFORT`) and say so in one line on stderr naming both. The commit-msg gate refuses a `Model:` trailer, `human` included, whose model is not `HUG_MODEL`, with a fix: line naming the right trailer. Unset `HUG_MODEL` leaves everything as it was.

## v2612.0.5 - 2026-12-20

- `hug task resume ID` on a todo task that was asked without taking it (7n03x9) withdraws your open question and the stage goes back to ready; it no longer fails with `todo/design -> doing/active is not a move a command makes`. It never takes the task. A todo task with nothing to withdraw is still refused, now with `fix: hug task take ID --model MODEL` (it was `hug task show ID`). A doing task held with `--with` another already resumed without the one-ticket refusal (g4qy60).
- `hug team run` tells the board's coordinator (hug msg send board@coordinator, as the member) when a member's session ends without `hug task done`, naming the member and its task with a fix: line, so the coordinator needs no watcher of its own (g3j22b, jhf).
- `hug mcp` whose app ended before it looked at its parent now ends when its client does not answer (0zey06): a parent of pid 1 at start was read as started on purpose and never watched, so under load (a slow start) it lived on under launchd. A hug mcp whose parent is pid 1 now pings its client once, at the first 5 s tick; a client that answers (a container's pid-1 client) keeps it serving, one that does not ends it as at the end of input.

## v2612.0.4 - 2026-12-20

- A member that ticks its last own check now starts review even when a check is left that names another party (2k8hqd, crab on cahk58): the check "Seid's coordinator hands a task over ..." named nobody in hug.toml [people], so hug counted it as the member's own and the task stayed active, unseen, for 2.5 h. A check with no owner mark that opens on the coordinator ("crab reads ...") or on a plain name's possessive ("Seid's ...") is now another party's; code names ("TestRetry's output") stay own.
- `hug team run`/`fork`: two members started together no longer race on the base (1fgspk, crab): building or finding the base is under a lock (`team/bases.lock` in hug's data folder), so the second run waits and forks the base the first built, where it failed with `building the mechanic base failed ... EEXIST` and sat dead unnoticed. A `hug team run` that cannot start now also sends the error and its fix line to the board's coordinator (`hug msg send board@coordinator`), not only its own pane.
- `hug tui`: opening a prompt on a task's page (`N`, `:`, `/`) and closing it with Esc leaves the page where it was (pzxk8s, tern on d3br33: 39% before, 42% after). The prompt takes a row from the page and may scroll it to keep the focus in sight; closing it now scrolls back, unless the reader moved the page meanwhile or another task's page is open.
- `hug task take ID --from OWNER --reason "why" --model M` hands a doing task over in one write and one commit (cahk58, Seid's gk6sve): the assignee, model, branch and worktree become the taker's and a note says `handed over from wyvern (deepseek-v4-pro) to calf (claude-opus-5-5): why`. Without `--reason`, or naming someone who does not hold the task, it is refused with a fix: line. The `taken by X` refusal's fix: now names it (it was `hug task next`), also when X's session is gone (it was `set --assignee` then take). `hug task set ID --assignee NAME` on a doing task warns on stderr that the model and branch stay the old holder's, with the take --from fix. A handover clears the old holder's branch and worktree when the taker records none, and the note says so. MCP `task_take` takes `from` and `reason`.
- `hug tui`: `:` in a task answers `link` and `unlink` (e8x1vv, jhf on 6841af): `link` offers `parent` (as child of), `dependency` (as its dependency) and `dependent` (as depending on it), then the ids that fit (a parent must have no parent itself, and none is offered to a task with children); `unlink` lists the task's parent, dependencies and dependents. They run `set --parent` and `dep --add/--remove`, after the usual confirm line. No new keys; `?` in a task names `: link / unlink`.

## v2612.0.3 - 2026-12-19

- `hug tui`: `N` on a task's page makes the new task that task's child, and the prompt says so (`new child of ID: `); Tab in the prompt makes a plain new task instead, and Esc after creating comes back to the page `N` was pressed on (d3br33, jhf on 6841af). On a child's page it names the same epic (two levels). The task and its parent are one write and one commit.
- `hug tui` left open across a release (mmfw71, jhf): a newer installed hug shows as a reversed-colour corner and one line at the top, "hug vX is installed; R reloads", at every width; and a TUI with no key for an hour and nothing open (no prompt, palette, confirm, help or editor) reloads itself into it and says "reloaded hug vX (idle 1h)". Before, only the dim-blue corner showed and nobody pressed R: three TUIs ran a two-day-old hug. The board's task format is now in hug.toml (`format = N`, beside `layout`): a hug older than the board's format writes nothing to it, from the shell, MCP and the TUI, with `fix: brew upgrade veridit/tap/hug, then R in hug tui`; the first write by a newer hug raises it. A test fails when what task files may contain changes without a bump of `task.Format`.

## v2612.0.2 - 2026-12-19

- `hug mcp` msg_* from a PiG codemode script with a computed argument (wmvp49, finch): PiG records the script, not the calls it makes, so such a call cannot be verified. The refusal now names the argument that is not literal in the script, its fix: is a call that works (call the tool directly from the conversation, or write every argument as a literal string), and every msg_* refusal carries a `message` field saying it was NOT done. Recording nested calls so computed arguments pass is 1tw4k4.
- `hug task resume` works on a task taken with `--with` (g4qy60): it no longer counts the task it was taken with as other work, so a question asked on it can be withdrawn and `done` goes through. Before, done said `fix: hug task resume ID` and resume refused that fix.
- `hug msg` after a slow command in the same jcode bash call is no longer refused (2rmfsm): when jcode moves the call to the background (by itself after 3 s, or run in the background) its result names the task, whose status file is under jcode-bg-tasks in the temp folder (TMPDIR, the OS's, on macOS the user temp folder, /tmp); a call whose task still runs for that session counts as running hug msg, so chained sends and reads all go through. A finished task or another session's still refuses.
- `hug tui`: text on a task's page fills each line to the page width, no more one-word lines (zybbxp): the word wrap library counted no hyphen toward the line, so glamour wrapped the overlong line a second time and left its last word alone; a patched copy is in `third_party/reflow`. A Details that now fits in 6 lines opens at 100 columns.
- `hug tui`: in a task, after you scroll the focus off screen, `l` focuses the first thing in view and `h` the last, and `j`/`k` keep scrolling instead of jumping back to the old focus (zq6pwa, jhf on p87ngv). Before, h/l and j/k went back to where the focus was, out of view.

## v2612.0.1 - 2026-12-19

- `hug tui` takes the mouse wheel (6q4fbb, jhf): it moves and scrolls as ↑/↓ (a list's cursor, a page, a file) instead of scrolling the terminal's history and hug off the screen. Clicks do nothing yet. Select text with Option-drag (macOS) or Shift-drag, as `?` help now says.
- Tests: two flaky tests fixed by cause (1w1fd4). The hug mcp end-to-end tests read a reaped hug mcp as running (a kill(0) then ps race) and, under load, started hug mcp after their starter had ended; they now decide in one ps look and wait for hug mcp to watch its starter (HUG_MCP_TEST_READY). 24 stress runs pass. The product side of the second is 0zey06.
- `hug tui`: the overview and list footers name N new, and ? help lists N new task right after Enter, on its first screen at 80x24 (6841af, jhf): before, N was row 13 of EVERYWHERE, below the first screen. To make room the footers drop # id, which ? help still lists.
- The TUI's `e` (and the marked tasks' editor) runs what `hug task edit` runs after its editor closes (cqhn4m, finch's zknz8h round 3): the budget guard puts the file back and refuses an edit by a holder that changes id, model, estimate, budget, revised_budget or held_by, and the assignees of the task as it was and as it is are recorded in held_by, in the edit's own commit. Before, only `hug task edit` did, so the TUI was a way round both. One function (`afterEdit`) serves both.
- `hug tui`: Esc back from a task opened from a parent's Children, a dependency, a link or an id returns to the row it was opened from, scrolled as it was (vw1y3s, jhf): walking an epic's children is Enter, Esc, Tab, Enter. Before, the parent opened at its top each time. If that row is gone meanwhile, the parent opens as a fresh page.
- The board's plan (pyb4x1): the tag `plan` on open tasks, in rank order, is the foreman's ordered list. `hug task plan A B C` tags them, untags the rest and moves them to the top in that order; `--add ID [--after ID]` and `--drop ID` change one place; no ids prints it numbered. `hug task next` offers the first planned task that fits the asker (the same filters), then the rest by rank; `ls` shows the plan numbered on top (`"plan": N` in `--jsonl`), the TUI list view under a PLAN heading, MCP `task_update` has action `plan`. A task that closes loses the tag; an unknown or closed id is refused with the same command minus those ids. `plan` is a system tag (`task.IsSystemTag`): lint never calls it unlisted.
- CI queues per branch and skips a repeat (dn8m1e, jhf): a push waits for the run before it on the same branch and a newer push replaces the waiting one; a push to main whose commit already passed every job on its ci/X-land branch (every `scripts/land --promote`) runs only the secrets job instead of all 18 again (6 of the last 30 runs were such repeats). scripts/test-land.sh now runs in CI (test-shards job).

## v2612.0.0 - 2026-12-19

- Release numbers are now vYYMM.MINOR.PATCH, the year and month in place of the major number (1yx6qj, jhf): `scripts/release` computes the version from the newest tag, the date and `Breaking:` lines under `## Unreleased`, and refuses a given version that differs; `scripts/release --next` prints it. Before, every release bumped the patch by hand (156 releases on v0.7). `hug upgrade`, the TUI's newer-version corner and brew compare numerically, so v2612.0.0 sorts above v0.7.155.
- CI fetches Go modules with up to 3 tries before a test shard plans its work, so a Go proxy blip no longer fails a shard; go test itself is never retried (myjd5k).
- scripts/test-ci-shard.sh pins that only huginn/internal/cli leaves the package list, never a package below it (agwrct).
- A repository whose team runs only under pig reports a gone owner (ztqsn7): the owner check counts as known when a jcode session list or a pig run list was read, not only a jcode list, so `hug task next` and `hug task lint` name a doing task whose owner has no live session even where no jcode session ever ran.

## v0.7.155 - 2026-12-19

- A question for a person goes on a ticket (keqgsn): the AGENTS.md block `hug setup` writes and the `task_update` MCP description now say "A question for a person: hug task ask ID --to NAME", so an agent does not ask only in chat, where `hug tui` shows nothing to answer. Detecting a question asked only in chat is a later round.

## v0.7.154 - 2026-12-19

- A name that ever held a task is in its `held_by`, budgeted or not (zknz8h): `held_by` is written at every `hug task take` and wherever a doing task's assignee is set or leaves (`set --assignee`, a hand-over, the give-back, turning a task doing with an assignee, and `hug task edit`, which records the assignees of a doing task as it was and as it is), so a name that held a task without a budget, gave it back and met a budget set while it was todo can no longer raise that budget. A consequence: a past holder of a task that never had a budget may not set even its first budget (`hug task ask` is the way). `held_by` stays "who held it"; the budget and the estimate say whether a task is budgeted, so a task with `held_by` and no budget is never stopped. Boards already written are not backfilled: earlier unbudgeted takers are in History only.
- A review answer that starts with AMEND or BLOCK is no green light: while it is the latest, the task's `next:` line names the amend (`hug task review ID --by REVIEWER`, to ask again after the changes), never `hug task done`; `hug task done` refuses with that fix (exit 3, `review-amend`); the board cue and the stale step no longer say "every check holds, close it"; a later review answer or a new review request clears it, a give-back does not (8f9j4d). Task cache schema 41.

## v0.7.153 - 2026-12-19

- `hug team` role texts name no scratch folder or home path any more (a member took the foreman's release worktree as its own because common.md named it): the member's first message carries the project folder and the exact command for its own worktree at `REPO/.hug/wt/NAME-ID` (git-ignored), from the project folder or from a linked worktree's main checkout; it creates the task's branch from origin/main, or checks the branch out when it already exists locally or on origin (an amend round), never resetting it; a test refuses a built-in text that names `/.jcode/scratch/` or an absolute home path (bz2ae8).

## v0.7.152 - 2026-12-18

- In `hug tui`, `r` in a task's file view (text, Markdown or picture) opens the request box under the file, prefilled with `PATH: ` (the file's path in the task); Enter files a request whose text starts with it, Esc leaves the same file shown, and the box left at the bare path sends nothing. The bar and `?` name it (wm44xf).

## v0.7.151 - 2026-12-18

- Budget gate, finch's review follow-ups (vnn2f6): a bare `hug task people` is a read and works for a stopped name (`people add` is still refused); the ask fix never tells a stopped agent to ask itself; the team texts and `scripts/land` / `scripts/release` messages name ci.yml's job count (18) or none, pinned by `scripts/test-ci-shard.sh`. Correction to the z64afg entry: besides someone who never held the task, a person on the board who held it can also revise the limit.
- A live pig run counts for the owner check when either its session file's folder or its record's folder is this repository, and never when it has no folder (tm3f64); the guards of the owner list are pinned by tests (recall hook wiring, other jcode instances, run folders).

## v0.7.150 - 2026-12-18

- The coordinator's `hug task next --mine` counts a pig run started by `hug team run` as a live owner (03jf9f): the run's name (its HUG_USER) in this repository is a live session, as `hug msg who` already says; before, it reported "owner finch ... has had no live session" for a member who was running. A live run wins over an old or closed jcode session of the same name, and the recall hook's gone-owner line reads the same list (`harness.OwnerLiveness`).
- CI runs the suite in shards (7s66md): `scripts/ci-shard.sh` gives each runner some packages and some top-level `huginn/internal/cli` tests (ubuntu 4 shards with -race, macOS 3, Windows 8); `test-shards` proves on each OS that every unit ran in exactly one shard (`scripts/ci-shard-check.sh`, tested by `scripts/test-ci-shard.sh`). Windows jobs skip the setup-go cache (its restore cost more than a cold start). A green ci run now has 18 jobs; `scripts/lib-land.sh` expects 18, and the test pins it to ci.yml.

## v0.7.149 - 2026-12-18

- `hug task take ID --model MODEL --estimate 10 --budget 15` records a fixed estimate and a spending limit in USD (z64afg). `hug task show ID` compares PiG spending with progress on applicable checks. Above the budget or a projected 1.5 times the estimate (never below what is spent), whoever holds or held the task is told to stop and ask before continuing: it may still read, note or give back the stopped task, ask, wait and answer. Parking the stopped task (give back, ask, wait) frees that name's other tasks, never the stopped one, in any state: its checks, strikes, edits, a take again and done wait until someone else revises the budget. Only someone who never held the task can revise the limit, with `hug task set ID --budget 20` or `hug task edit` (the task records `held_by`); a session hug verifies as an agent is never a person and cannot take with `--model human`. This guards task commands for sessions hug verifies (PiG, Antigravity), not provider billing.

- Each task says what it cost (fg2ngt): `hug task show ID` prints the tokens, calls and money PiG logged for it, per member and model, and `hug task done ID` its total; `hug task ls --cost` adds a cost column, the listed tasks' total and the unattributed calls. The numbers are pig's own (`message.usage` and `cache_warm` entries in the session files of every checkout of the repository), never an estimate of hug's. A call counts for the task its session last touched with a `hug task` take, note, check, done or review (or the same `task_*` tool) whose answer was not a refusal; calls before the first touch or for tasks missing from the board are shown as unattributed. Forks inherit the task but do not charge for copied calls. A session that works on several tasks between touches gives its calls to the last one touched: on 2026-12-09 that disagreed with the folder worked in for 226 of wren's 757 calls ($22 of $87). Each session file is read on from where the last read stopped (`~/.pig/agent/hug/cost/sessions.json`). jcode and Antigravity are not counted yet.

- A PiG run whose `HUG_USER` is not used as its name (a live jcode session's name, an address word, a person on the board, a live session that holds it, two runs of it) is told why when it sends: `has no name (HUG_USER=NAME is not used as this session's name: ...)`. The two-runs refusal's fix line is now the one runnable command `hug msg who` (b0d3n7).
- Team compaction tells projects apart (a4zj2d piece 4): `hug team fork` sets `HUG_TEAM_PROJECT` (the folder that holds `.hug/team`; a linked worktree names its repository), `team.compact.members` accepts `PROJECT/NAME`, which wins over `NAME`, so `heron` in Seid and in hug do not collide, and every compactions.jsonl line carries `project`.
- `hug team fork|run` work in any project (a4zj2d, epic ezjqqz, pieces 1-3): a folder `.hug/team` in the repository (found walking up from `--cwd`, no further than the repository's root) holds `common.md`, `ROLE.md` (optional front matter `model:` and `thinking:`, stripped from the text the base gets) and `members.json` (`{NAME: {role, model, thinking, harness, note}}`); per file the repository's beats `DATA/team`, which beats hug's built-in text, and a role only the project has is valid. `hug team fork NAME` looks the member up (model and thinking: flag, then member, then the role's front matter, on base and fork alike); an unknown name is refused listing the roles and members; `fork` replaces an inherited `HUG_TEAM_PROJECT`; a member whose `harness` is not pig is refused with `fix: start it in its own harness`. With a project `common.md` the first message is `You are NAME, the ROLE. Do what common.md says under Start of every session, then continue.` and names no hug tasks. Tested on Seid's real files (`huginn/internal/team/testdata/seid`). A project's base is its own fingerprint, so bases stay separate.

## v0.7.148 - 2026-12-11

- `hug team run ROLE` keeps a team member working task after task in one terminal (snn616, epic ezjqqz): it forks the role's base as a child, and when `hug task done` has recorded the member's task as done, hug itself leaves a marker (finch's review: not the extension, and never from a bash exit status or a command line, so a refused done piped into `tail`, a done with a flag before the id, or one called from a codemode script is right too; a repeated done leaves none; under `hug team run` only: `HUG_TEAM_RESTART` names the marker file) and hug's PiG extension ends that pig after the run's last message; hug then forks a fresh session from the base, which takes the next queued task, or says nothing is queued and stops. A pig that ends without a finished task is you quitting: hug stops. pig lets an extension shut a session down but not switch it (`ctx.NewSession` is command-only), hence a supervisor.

## v0.7.147 - 2026-12-11

- A name a PiG run gets from HUG_USER passes the rules of `hug msg name` (cdna1t, finch M1/S1): not a live jcode session's name, not `board` or `coordinator`, not a person on the run's board; otherwise the run stays unnamed, as before (`nameBlock`, one function for both paths). Two live PiG runs of one HUG_USER, also in another client, are named in the refusal (`NAME is the HUG_USER of 2 live PiG runs: ...`) instead of `no session named NAME`.
- A pig session started with `HUG_USER=NAME` is NAME in `hug msg who`, gets what is sent to NAME and sends as NAME from its first turn (cdna1t), also when hug's naming at its first message lost the race with hug's PiG extension (which learns the session id only on its 1 s loop) and hug's record of NAME still names NAME's ended session. Before, such a session showed as `-` and messages to NAME were filed for the ended one. The name a running session's record gives it counts only while no live session hug's records name so runs, and only when it is the one run started as NAME: two such runs are refused as ever, never guessed. A name a run holds this way is not free for another agent to take.

## v0.7.146 - 2026-12-11

- `hug team fork ROLE` starts a team member as a pig session forked from its role's base session (2sc95z, epic ezjqqz: the team's running cost). ROLE is architect, engineer or mechanic; `--name` (default HUG_USER), `--task`, `--cwd` (the member's worktree), `--model`, `--thinking` and `--pig` shape the start. The base is one pig session per role, built once by `pig -p` from hug's built-in role texts (a file `team/common.md` or `team/ROLE.md` in hug's data folder overrides one) and carrying nothing of the day: the fork's first message tells the member to read AGENTS.md (pig reads the fork's own folder's, fresh), run `hug task next --mine` and `hug msg inbox`, and take its task. The base is rebuilt, under a new session id, when a role text, hug's version, `--model` or `--thinking` changes; a stale base is never forked. A failed build forks nothing and says how to run it by hand. The fork runs as HUG_USER=NAME and starts at the base's few thousand tokens of context, not a long session's hundreds of thousands.
- A PiG session keeps `hug msg` when hug's PiG extension stops while the session runs on (0971dm; PiG runs Go extensions in one process, which a `pkill` ended and PiG does not restart). Before, hug dropped the run's record, so the session's shell and its MCP tools were both refused, each naming the other as the fix. Now hug keeps the run while its pig runs, checking that the recorded pig and extension processes still have their recorded start times, so a later process that takes either pid does not count. The session is verified as before; a message to it is filed (`msg_inbox` lists it), not pushed, and the receipt says `/reload` in that pig (or `pig --session ID`) restores pushing. Its hug tool results and its `hug msg` output carry a note saying the same. A pig that moved to another session after its extension stopped is refused with that fix too. A PiG session hug cannot verify at all gets that fix from its shell and over MCP, never the other route. A `/reload` replaces the old extension's record and hands over what waited in its inbox and the name the session gave itself (`hug msg name`); a new pig that took a dead pig's pid gets neither. Start times read the same in any time zone (`ps` runs with `TZ=UTC`), so a hug run with another `TZ` takes no live run for dead.
- Team compaction waits for the end of the work (finch's review of atbme8): `agent_end` can be followed by a retry (`willRetry`) or a queued message (hug's inbox steers one into a busy session), so a compaction starts only when the event says no retry and `HasPendingMessages` is false; else the next run's end decides. The 'after' log line survives an end with unknown tokens, `hug task ls` runs only when a line is written, and the log's `task` names every doing task of the member (comma-separated), not the first row.
- hug's PiG extension compacts a team member's session when its context passes a threshold (atbme8, epic ezjqqz). At the end of each run, a PiG session with HUG_USER set (`piginbox.TeamMember`, the one place that says who a team member is) whose context is over its threshold is compacted by pig itself (`ctx.compact`), with instructions to keep the task ids and their notes' state, the branch, SHAs and CI run ids, failed commands and the next step; a toast says it started and a failure says why. The threshold is read at every run's end from hug's settings file (config.json, `team.compact`, in HUG_HOME/config or the user config folder's muninn folder), so a change applies at the next run with no restart: `default` (built in: 256000), `models` (`provider/model` or the bare id), `roles` (HUG_TEAM_ROLE, set by `hug team fork`) and `members` (HUG_USER); a member's number wins over its role's, that over its model's, that over the default; 0 means never; HUG_COMPACT_AT overrides all of them (for tests). Each compaction is logged, one JSON line per step (started with the tokens before, done or failed, and after with the tokens that were left), to `hug/compactions.jsonl` in the PiG agent folder: time, member, role, model, task (the member's doing task), session, threshold and which setting set it. Other pig sessions and pig's own compaction settings are not touched. Before, a long session re-read 600-980k tokens on every call (those calls were 78% of one member's cost); pig's project settings could not do this, since they apply only when the session's folder holds `.pig` (and only once trusted). pig keeps `compaction.keepRecentTokens` (default 20000) of the newest conversation: a context that is not much larger than that has nothing to compact and says so.

## v0.7.145 - 2026-12-10

- `scripts/land BRANCH` and `scripts/release vX.Y.Z` are the operator's procedure as two commands (4j46pw). `land` merges origin/BRANCH onto origin/main on a detached HEAD, resolves a CHANGELOG-only conflict by keeping both sides under one `## Unreleased`, refuses any other conflict and any conflict marker before it commits, pushes `ci/BRANCH-land` and prints the run id; `land --promote SHA` pushes main only when one ci run on that exact SHA has 8 of 8 jobs success and origin/main is its ancestor. `release` refuses a moved main, a ci that is not 8/8 on the SHA, a tag that exists or an empty Unreleased, then commits the version, merges, tags, pushes main and the tag together, watches release.yml, runs brew upgrade and needs `hug version` to print the version. Every refusal ends with a `fix:` line; neither reruns a job nor forces a push. `scripts/test-land.sh` tests both against a scratch remote with a fake gh.
- `hug mcp` ends when the app that started it is gone (a9tgz1), also when another process of that app still holds its input open, so no end of input comes: before, such a server lived on, unparented, until that process ended. It first pings its client: a client that answers within a minute keeps it. Otherwise it gives the calls in flight 5 s, closes as at the end of its input (queued project syncs start), and ends within 5 s more even if nobody reads its answers. A server started on purpose without a parent is not touched; a reload keeps watching the process that started it.

## v0.7.144 - 2026-12-10

- `hug mcp` holds far less memory after a call (jpt1cq). Measured as physical footprint (what the machine pays) on a copy of a 2.4 GB memory store, 60 s after the call: after one `memory_remember` 43-47 MB instead of 322 MB, after a `memory_recall` 36-41 MB instead of 48 MB; about 17 MB at start; recall as fast as before. Three causes fixed: a process hug started (git, to name the project) while the server's heap was large kept that heap in the footprint, so a remember or recall in an unchanged checkout no longer starts git, and the rest start at the call's start; an idle server gives freed memory back after 5 s, and a call that finds much memory still held gives it back first; and a remember reads the memories file once, not three times. A write to a shared project starts its background sync once the server has given its memory back (or when it ends), never dropped.
- The same rule for PiG and Antigravity (1kgdex): a board's item for a name reaches a pig run or an Antigravity conversation of that name only when it works in the board's repository (the folder hug's PiG extension or hug's hook recorded, or a worktree of it). Before, the newest pig run of the name and the three most recently seen conversations of the name on the machine were tried, wherever they worked. Two live in the repository are refused with both named, and a refusal of two live jcode sessions is no longer undone by a pig run or conversation of the same name. An Antigravity conversation takes a waiting item at its turn's start only for a board it works in.

## v0.7.143 - 2026-12-10

- A name reaches its live session in the board's repository (85a5ht). `hug msg send NAME` and `board@coordinator` read only the 20 newest sessions of a name, so a live session older than 20 others of its name was never found and the newest, on a daemon that had gone, got the message (filed, not pushed). `hug task` delivery took the most recently written session of the name on the machine, so a seid-lang answer for octopus reached Jørgen's lodgebook octopus. Now every session of the name counts and only one in the board's repository (its folder or a worktree of it) is chosen: one live there gets it, two live there are refused with both named, and with none live it waits for the name's next session there, which a same-named session in another repository never takes. `hug msg send NAME` stays cross-project: with no NAME in your repository, the one live NAME in your reach gets it and the reply names its repository; two are refused. `board@coordinator` keeps to the board's repository for a PiG or Antigravity coordinator too: one in another repository never gets it, and one there that is not live now has it filed for it.
- CI no longer fails at random on the TUI search-walk test (979dpp): it searched `zz`, and a task's random id holds `zz` about 5 times in 1024, which made that task a match. It searches a word no id can hold, and a test checks that.
- A stale task's step no longer asks for what is already done (edevmf, Jørgen: don't ask the same question in two tickets). A person's answer the holder wrote on after (a note, check or other hug write naming the task, in a later minute than the answer and than the take) is no longer "act on it": the step is the next one. The take itself still counts as only reading the answer. A child whose one open check is a person's (with two or more it is asked as before), when that person answered a question on a ticked check of its parent (`hug task ask PARENT --check N`) after the child was last worked, is not asked again: its step is `hug task check CHILD K "NAME on PARENT check N, DATE"`. Before, hya1st and 32ym01 asked jhf again what he had confirmed on their release ticket a2k4r5, and ta6fy6 said act on an answer crab had noted on.

## v0.7.142 - 2026-12-09

- A question to an agent reaches that agent, and its answer the agent who asked, though neither holds the task (zkkkmf, seid-lang j9kwpt). `hug task ask ID --to NAME` hands the question at once to NAME's live session (jcode or PiG; Antigravity through the same path) when NAME is not a person in hug.toml, never to the coordinator; with no live session it waits for NAME's next session. `hug task requests` lists it beside the requests with its receipt, and `hug task next` offers NAME its oldest open question right after its requests. The answer goes to the asker first, then as before. A question or answer that only a next session can take says `filed, not delivered: REASON; it reaches NAME's next session` (with `fix: hug task show ID`), never delivered, and every request, answer and ask now prints its receipt.

## v0.7.141 - 2026-12-09

- On Windows a hug command that reads a file while another hug command replaces it (setup's remembered checks, task files, memory's pointer files) now always gets one whole version, never "The system cannot find the file specified" (w3kxm2). Windows' replacing rename takes the old name away a moment before it puts the new file there, and an open in that moment found no file (CI 48367650580: 59999 of 67536 reads in TestCacheWriteRacesReads). Now opens and replaces in one folder take turns on a lock every hug process shares; each holds it only for the open or the rename, never for the read after it.
- `hug msg` in an Antigravity conversation resumed with `agy --conversation` is that conversation again (j2ks7d). hug's record still named the agy that started it, which had quit (agy fires no SessionStart on resume), so a `run_command` with `BypassSandbox: true` was "you at a terminal" and the MCP `msg_*` tools were refused as if from jcode. The agy that runs the conversation now decides (the process listening on its server, from the shell); hug's hook re-records it at the next turn (PreInvocation), so hug mcp, which has no `ANTIGRAVITY_*` to ask by, finds the conversation by its open call again.
- A resumed Antigravity conversation is live again as soon as hug's hook sees its new agy, before it runs any hug command (j2ks7d). hug kept the quit agy's server and port and asked that, so it called the conversation ended: `hug msg who` left it out, a send by name was filed as to a conversation whose server did not answer, and another agent could take its name with `hug msg name`. hug now forgets the old server when another agy runs the conversation; a send waits for the conversation's next turn, and its next hug command binds the new server.
- In agy's sandbox, which lets hug reach neither agy's server nor its own data, `hug msg` says so and gives the two ways that work: hug's MCP tool (`msg_send`, `msg_name`, ...), or the same command again with `BypassSandbox: true` (j2ks7d). It was "not verified by its server ... connect: operation not permitted".
- With an agent's variables (`ANTIGRAVITY_*`, `PI_SESSION_ID`, `PI_SESSION_FILE`) and no agy or pig that hug can verify above it, `hug msg` and `hug task take`, `ask`, `answer` and `note` (and their MCP tools) are refused with a fix naming hug's MCP tool first; they never act as the person at the terminal or as the model (j2ks7d).

## v0.7.140 - 2026-12-09

- `hug task take` refuses new work while you hold a doing task you have not touched for 24 hours (fxd9xd). It exits 3, says up front that hug moves none of them, and lists each stale task on its own line with one `fix:` line: `hug task done ID` when every check holds, `hug task note ID "what I did on NAME's answer"` when a person answered, `hug task ask ID --to NAME --check N "..."` when every open check is a `[people]` person's and nobody asked them, else `hug task note ID "where it stands"` (the line also says how to give it back: `hug task set ID --state todo`). `--with` is no way past it, and MCP `task_take` refuses the same way (`exit_code` 3, the tasks in `waiting`, the steps in `fixes`). Touched means your own note, check, ask, wait or other hug write naming the task, or a commit on main naming it; a person's answer and a rebalance that rewrote many task files do not count. A task with a question open to a person, in review, or waiting until a date still ahead is not stale; an epic is not while one of its children was touched in the last day. A person's own take (`--model human`) is never stale. Your next take after a release may be refused for tasks you left open: each line says what to run.
- When git cannot read the task branch's history, `hug task take` cannot tell which of your doing tasks are stale, so it takes the task and says so: one warning naming git's reason, and `fix: hug task ls --state doing --mine --as NAME` to see them (fxd9xd). Before, the check was skipped without a word.
- `hug task next --mine` (MCP `task_next` with `mine`) lists your stale tasks first, with the same steps, and its `next:` is the first one's fix. With none, it reads as before. The coordinator's `next --mine` also lists doing tasks whose owner has no live harness session, with `fix: hug task sync` when the sync hands them over.
- `hug task lint` checks only that task files are correct (format, links, ids, sections) (fxd9xd, Jørgen 2026-12-08). Six board-state codes left lint and its code list: `doing-idle`, `stale-owner`, `shipped-not-done`, `checks-all-hold`, `landed-unchecked` and `todo-has-commit`. What they asked is a step of the holder's next take now. A shipped task with only plain open checks gets no finding and no step; one whose open checks are a person's gets the ask step, also as its `next:` in `hug task show`. `hug task lint --code stale-owner` is refused as an unknown code. The task cache is rebuilt once (schema 37) so a cached finding of those codes is not served.
- The board hook no longer says those findings. The coordinator still hears of a finished task (every check holds) whose owner has no live session, now read from the task's step.
- A hug mcp started by Antigravity (agy) now reloads into the new hug after an upgrade, even when idle (6pfrj7). Before, it kept running the old hug, and after an upgrade each agy tool call waited 30 s and was then answered by the old hug. agy uses MCP 2026-07-28, which keeps a `subscriptions/listen` request open for the whole session, and hug counted that request as still running. Now hug passes the open listen on to the new hug on the same id, and agy gets `notifications/tools/list_changed` there so it reads the new hug's tools. jcode sessions reload as before.

## v0.7.139 - 2026-12-09

- hug no longer starts git's background maintenance while it replays a board in its private worktree (`hug upgrade --apply` catch-up, and a sync whose clone and remote diverged) (9w3vzy). Each replayed commit and the catch-up fetch used to leave `git maintenance run --auto` running after hug returned. It ran from the private worktree hug had just removed and could prune worktrees while hug was still adding or removing its own. Your repository's own maintenance runs as before on your next commit or fetch.
- v0.7.138 was tagged but not published: its release build stopped on this bug (a test saw a background git still writing after the catch-up ended).

## v0.7.138 - 2026-12-09

- The memory index moves out of muninn.db into its own file, `index-NNNNNN.db`, which `index.current` names (1qe1xk). The first open moves it with its vectors, so nothing is embedded again and search, related memories and tidy answer as before. `hug mem index --rebuild` builds a new index beside the live one while remember, forget and search go on, then swaps it in; a rebuild killed midway leaves the old index in use, and the next run deletes what it left. A hug from before this release refuses the moved store and says to restart or upgrade it, without writing anything.
- `hug upgrade --apply` renames an empty (never committed) `muninn-notes` memory checkout to `hug/memory`, as its preview says, instead of moving it to `.hug/memory/` and leaving it on `muninn-notes` (yffd5b). A `.hug/memory` an older hug left that way is shown by `hug upgrade` and the board's upgrade notice, and `--apply` renames it in place; the same holds for an empty `huginn` tasks checkout. Where the rename would put the empty checkout on memories that have commits (a `hug/memory` branch, or the remote's), upgrade refuses and changes nothing, with `fix: git -C REPO worktree remove CHECKOUT && hug upgrade`; with memory files not yet committed in it, the fix commits them first.
- The board's upgrade notice no longer counts a `.hug/memory` or `.hug/tasks` folder that is another repository's checkout (its own `git init`, or a `.git` file naming another repository's git dir) on an empty `muninn-notes` or `huginn` branch (yffd5b). `hug upgrade` leaves such a checkout alone and says nothing to do, so the notice kept asking for an upgrade that changed nothing. Both now use one ownership rule.

## v0.7.137 - 2026-12-09

- `hug msg` reaches Antigravity and PiG agents, not only jcode sessions (grw097). An agy conversation or pig session names itself with `hug msg name NICK` (MCP `msg_name`), 2 to 24 of a-z and 0-9. Until it has a name, `hug msg send` and `reply` are refused with `fix: hug msg name NICK`, and hug tells it so once when it starts (agy SessionStart, pig's first message). A name another live agent or jcode session holds is refused, naming the first free one (`owl2`). `hug msg who` lists jcode, Antigravity and PiG agents with a harness column, asking agy servers in parallel. A message is filed as before, then pushed at once to the addressee's own session: an agy conversation through its server, a pig run through hug's PiG extension, a jcode session through its own daemon. One `delivered` receipt is filed per push. A push that fails leaves the message filed and unread, and the reply says `filed, not pushed`. A name held by both a live jcode session and an agent is refused, naming both. hug's PiG extension changed: `hug upgrade` and `hug setup` report the installed one stale (`fix: hug apps install`).
- An Antigravity or PiG agent with no name is refused by `hug task take` (`task_take`) without `--as` (MCP `agent`), with `fix: hug msg name NICK` (grw097). `--as NAME` names it when the name is free. The model name, which every conversation of that model shares, no longer names an agy conversation; jcode and terminal takes are unchanged.
- Security: `hug msg` in an agy or pig shell started from a jcode session no longer passes as that jcode session (grw097). The shell inherits the jcode session's `JCODE_SESSION_ID`; now the nearest harness process above `hug` decides who sends (agy, pig or a jcode daemon), each verified by its own record and an open tool call.

## v0.7.136 - 2026-12-08

- A command run while a background sync finished its rebase no longer fails with "is not a working checkout of hug/tasks (git no longer knows it as a worktree)" and a fix that moves the board away (8d9nne). It waits for hug's own rebase to end, then opens the board; a rebase you started yourself is handled as before.

## v0.7.135 - 2026-12-08

- `hug task import files DIR --cite PREFIX` rewrites old `PREFIX/<task>/<path>` citations inside the copied text files too, not only in task files: `file:` to a file of the task that holds the copy, `task:<task>/` to another's. Images are copied byte-exact, a citation of a file with no copy stays as written, and a re-run fixes copies already on the board and then changes nothing; the reply counts the files in `files_rewritten` (a7gwcr).

## v0.7.134 - 2026-12-08

- Requests, answers, outcomes and reviews reach live Antigravity conversations (sqrsna). Any `hug task` command run in an agy shell binds its conversation, and hug pushes items through `agy agentapi send-message` only after the conversation's server confirms it is there. The agy hooks acknowledge each item and hand over what waited at the next turn. `hug apps install` and `hug setup` now also set up `~/.gemini/config/hooks.json`.

## v0.7.133 - 2026-12-08

- A request or answer has one recipient (anrxa8). The agent doing the task gets it when it is live. Otherwise the coordinator gets it, once, with the line "it is yours alone; AGENT's next session does not get it", and the agent's next start no longer hands it over again. With neither live, the first of their next sessions to start gets it. The agent sees where it went (`hug task show` prints each request's `receipt:`, `answered (went to crab)` once resolved; `hug task next` and the board cue say `request N on ID went to crab` with nothing to act on).

## v0.7.132 - 2026-12-08

- `hug apps` shows hug's PiG extension (recall and delivery in pig runs) as ok, missing or stale where pig is on PATH, and `hug apps install` writes the copy this hug carries to `<hug data dir>/pig-extension/<version>/` and installs it with `pig install -na`, replacing an older hug's copy and keeping your other pig packages; without pig it touches nothing and says so (6stht9). Where pig is on PATH, `hug setup` has a `PiG extension` row, done when `hug apps` says ok, with `do: hug apps install --dry-run && hug apps install, then restart pig`.

## v0.7.131 - 2026-12-08

- After hug upgrades, hug tells the agent on a board with `hug upgrade` work pending (an old layout line, an older board layout, the old huginn or muninn-notes branch) in one line with `fix: hug upgrade, then hug upgrade --apply`: in the recall hook (Claude Code, Codex, PiG, Antigravity, jcode) once per session per board, and in the first `task_*` MCP reply per board (19z3db). No setting; nothing is applied; this machine's part (`--apply --machine`) is not counted; an unchanged board costs one ref and one small file read.

## v0.7.130 - 2026-12-07

- `hug msg` (also `hug message`) and the MCP tools `msg_send`, `msg_inbox`, `msg_read`, `msg_reply` and `msg_who` let agent sessions in one client message each other: `send TO "text"` (a session NAME, `board@coordinator` or `REPO@coordinator`), `inbox`, `read ID`, `reply ID "text"` and `who` (4j18k7, phase 1 of btk63z). The sender is the session hug verifies, never a name passed; each message is one commit in the narrowest local post office both ends share (the repository's `hug/messages` branch, the client's `.muninn/messages`, or `~/.hug/messages`), never pushed; read marks are receipt files; a message to another client is refused.

## v0.7.129 - 2026-12-07

- An open `hug tui` reloads the board once per write on Windows too, not twice (tet13b). A write holds the board turn from its task file to its commit, and the TUI waits for the turn before it reloads; Windows could tell it about the commit just after the turn was let go, and the first of those events reloaded alone, the rest a second time. The wait now ends one short pause after the turn is free, so the commit's late events join the one reload.

## v0.7.128 - 2026-12-07

- An index pass no longer holds the memory write turn while it saves the concept graph (bzfx0p). The topic groups were written in one step of any length; a stress run held the turn 2.8 s there while a remember waited 4.4 s. A small save (a remember, a forget) is still one short step. A larger one fills shadow copies of the graph tables in steps of about 250 ms, swaps them in with one short step, then refreshes per-memory topic counts in short steps. Readers see the old graph until the swap. If an older hug writes the graph meanwhile, the copies are dropped and the save computed again; after 3 such tries it saves in one step, as before, and says so in `hook.log`. The saved topic groups are the same as before.

## v0.7.127 - 2026-12-07

- hug in Antigravity (6g9cec). `hug apps` lists Antigravity and `hug apps install` writes the `hug` MCP server into `~/.gemini/config/mcp_config.json` (one file for the agy CLI, the IDE and the app), keeping every other server, with a timestamped backup; an entry that is there and switched on is left as it is, one with `"disabled": true` is stale and gets switched back on. `hug mem install antigravity` adds a hook named `hug` to `~/.gemini/config/hooks.json` that runs `hug mem hook antigravity` at `PreInvocation`, keeping every other hook; `hug mem uninstall antigravity` takes off only that. The hook reads agy's payload and injects the recall block as a system message (`{"injectSteps":[{"systemMessage":{"systemMessage":...}}]}`), or prints `{}` when nothing is recalled or anything fails. agy runs `PreInvocation` before every model call, so recall runs once per user message in a conversation; the turn's later calls get `{}` after one file read. `hug mem install all` stays Claude, Codex and jcode.

## v0.7.126 - 2026-12-07

- Memory writes no longer wait seconds for SQLite to flush the database inside another hug's write turn (rsb08b). The WAL checkpoint used to run inside a COMMIT while that hug held the turn, and a remember or forget queued behind it: 2-8.5 s on a loaded Windows machine during `hug mem index`. Each hug now checkpoints after it lets the turn go, once the WAL passes 4 MiB (SQLite itself only past 64 MiB), and the WAL file is cut back afterwards.

## v0.7.125 - 2026-12-07

- Groups are tags (0r39a5, Jørgen 2026-12-02). `hug upgrade` turns each task's `group:` into a tag and removes the line, one line per task in its diff (`ID: group later -> tag later`), in one commit; a second run has nothing to do. On a layout-2 board the move to `C/ID.md` tags the group folder's tasks the same way. `hug task lint` flags a `group:` line (or a group folder) as `[old-layout]`, fix `hug upgrade`. `--group` on `ls`, `next`, `search`, `board`, `new` and `set`, `hug task mv`, and the MCP `group` argument and `move_group` are refused with a `fix:` naming the tag flag (`--label NAME`, `hug task set ID --tag NAME`). A `when group NAME closed` wait counts the tasks tagged NAME. In `hug tui` rows that share a tag sit under it by themselves, in every section, inside an epic's block and outside one: a tag on 2 or more rows gets a heading (`#docs  [2]`), a row with several goes under the one the most rows share (tie a-z, never hug.toml's order), a tag on one row makes none. The grouping modes go with it: `g`, `: grouping` (answered with a fix) and heading folds; a saved view with a grouping loads as the automatic one. The group filter, sort and search field, the detail's `group:` badge and the palette's `mv` go too.

## v0.7.124 - 2026-12-07

- hug in PiG (ajfy9q). `hug apps` lists PiG and `hug apps install` writes the `hug` MCP server into PiG's `mcp.json` (`~/.pig/agent/mcp.json`, or where `PIG_CODING_AGENT_DIR`, `PIG_HOME` or `XDG_CONFIG_HOME` put it), as `{"command": HUG, "args": ["mcp"]}`, keeping every other server; an entry already there (such as the one `pig mcp add hug -- hug mcp` writes) is left as it is. It does not install hug's PiG extension. That extension (`pig -e .../hug/pig/hug`) now also brings recall: once per user message, at PiG's `before_agent_start`, it runs `hug mem hook pig` (local search, no model call) and hands the block to the run, where the model reads it right after the message. The turns a tool call continues get no second block. A message with no matching memory adds nothing.

## v0.7.123 - 2026-12-07

- A request, answer, outcome or review reaches the agent's live session, or says it did not (1n8qd7). With two jcode daemons on a machine, the first daemon hug asked answered `done` for a session it did not run, and the message went nowhere (btk63z request 1 to crab). Now hug asks only the daemon jcode recorded as the session's owner (`~/.jcode/active_pids/SESSION`, else the session's `last_pid`), on a socket the kernel says that daemon listens on (macOS and Linux; Windows as before), and the receipt names it: `delivered to crab (SESSION): jcode daemon 95335 at /var/folders/.../jcode.sock`. An owner that refuses or is gone is `not delivered`, with that reason. PiG sessions: load hug's PiG extension (`pig -e .../hug/pig/hug`) in a pig run with `HUG_USER=NAME`, and what no jcode session called NAME takes is handed to that pig run within a second (a turn starts when it is idle, steered in when busy); the receipt names the PiG session.

## v0.7.122 - 2026-12-06

- `hug tui` always shows epics, with their children under them, in the overview, the list and the board, flat or grouped (s7yrr1). A todo epic now sits in NEXT UP (before, it was in no overview section and `/` never reached it), its children drawn right under it with `├` and `└`. A child whose epic is elsewhere (in another section, closed, or not matched by the search) hangs from a dim line naming the epic and where it is (`↳gem59b Launch · IN PROGRESS`); that line is no cursor stop. `/` finds an epic by its title, and a matched child shows under its epic. NEXT UP never picks an epic: the cursor lands on its first task that is not one, as `hug task next` never offers one. `m` moves a task past another epic's block whole. Grouping by epic is gone (`g` cycles flat, group, tag); `: grouping epic` says why, with a `fix:` line.

## v0.7.121 - 2026-12-06

- `hug task import files` and `hug task setup` count a file already in its task's folder as in place, at any depth (h8ymea). On seid-lang an earlier attach had put 4,741 evidence files under `<task>/backlog-evidence/TASK-N/`, and setup said `4738 files to copy, 0 already in place`, so following it would have copied everything twice. Now a file whose path ends in the same path with the same bytes is in place and is not copied, and `--cite` rewrites its citations to where it actually is (`file:backlog-evidence/TASK-N/run.log`). No folder name is special. The same path ending with other bytes is a conflict: it is listed, never overwritten, and setup's step stays open until it is settled. A citation of a file that has no copy is left as written (counted in `citations_left`) instead of being turned into a link to a missing file.

## v0.7.120 - 2026-12-02

- MCP memory tools work in the caller's folder, not the server's (5kn3n7). One `hug mcp` serves the sessions of one jcode server, and its own folder is wherever the first session opened: on 2026-11-28 a session in syncthing saved memories into lodgebook. Now `memory_remember`, `memory_search`, `memory_recall`, `memory_forget`, `memory_related` and `memory_dream` take `cwd`, the caller's working directory, and place here is that folder's project, found as `hug mem project` finds it. Without `cwd` the call is refused with a `fix:` line. Two calls need no folder: `memory_remember` with place `global`, and `memory_stats`. The jcode home still picks the store and the client boundary. A remember into a scope the caller would not see afterwards is refused before anything is written, so a stored memory never answers `no visible memory`. A hand-written `folder:` scope is refused too. The reply says where the memory landed, e.g. `stored in syncthing (project:rc-82f3e8642441ebef)`.

## v0.7.119 - 2026-11-29

- A full reindex no longer stops remembers and forgets (t0qap9). Before, the pass held the write turn and one SQLite write transaction for the whole run (297.5 s on a copy of a large store), so every `hug mem remember` waited it out. Now each file is parsed, embedded and planned with no lock, and its units are written in short steps (at most 250 ms each, with the turn let go between them). The topic groups and the neighbour lists are computed with no lock from queued changes and saved in short steps. A save is redone if another hug wrote meanwhile, including a hug older than this one. A remember during a full reindex finishes in seconds (in the test, 81 remembers during an 11.7 s reindex, slowest 1.2 s). A unit that a remember changed after the pass planned it is left as the remember wrote it. A remember during a pass checks for duplicates against what the pass has written so far, and `hug mem tidy` catches any it misses.

## v0.7.118 - 2026-11-27

- Review starts by itself (5yh7hr). When the agent doing a task ticks its last own check (what is left open is a person's, or nothing) on a board with a coordinator, hug moves the task to doing/review with `review_by` the coordinator and hands the coordinator's live session one line naming the task and `hug task answer ID "looks right"`; History says `review 1 delivered to crab (SESSION)` or `not delivered to crab: REASON`, and a session that was not live gets it at its next start. Earlier ticks tell nobody, and the coordinator's own tasks do not enter review by themselves. A doing task whose checks all hold without a review (changes asked, a check struck last) says `next: hug task review ID --by COORDINATOR`, not done. Requests and answers on a task an agent is doing now go to that agent's live session first; the coordinator gets them only when that agent has none, with a line saying so, and the agent's next session gets them at its start. History names who had it.

## v0.7.117 - 2026-11-27

- hug names the step due now, for the role it is due for (erv680). One function derives it from the task's state, and the CLI's `next:` line, the MCP result's `next` and the board cue all say it, with one command. A task taken with no acceptance checks says to write them first (`next: hug task set ID --accept "observable check"`, and a `now:` line: they are its work items). A task in review is the reviewer's step (`hug task answer ID "looks right"`), told to the reviewer's session; the owner's `next:` is `hug task next`. After the reviewer answers "looks right" (an answer approves only when all it says is looks right, looks good, approved, lgtm, ok, yes or ship it; "looks right, but rename X" asks for a change) the step is ship it, the project's own way, told to the coordinator: `ship it, as hug.toml says: LINE; once it has shipped: hug task done ID` with `[board] ship = "LINE"` in hug.toml, else `ship it, as your AGENTS.md says; ...`. hug names the stage, never a procedure of its own.

## v0.7.116 - 2026-11-26

- Opening the memory store reads first and writes only what is missing
  (6gtv7a). A current store now opens with no write statement and no
  lock: until now every open ran the whole schema (61 write statements)
  under `muninn.db.init.lock`, so a hug that held that lock held up every
  hook, `hug mem` command and `hug mcp` behind it (a 20 s hold: 18.99 s
  open before, 0.002 s now). With a table to add and another process
  holding the write lock (an index pass can hold it for minutes), an open
  waited SQLite's 30 s busy timeout while holding the init lock, so
  openers queued 30, 60, 90 and 121 s (vrx1ja). Now it tries the init lock
  and the write lock without waiting, lets both go between tries, and gives
  up after 5 s with a `memory store busy` error that ends in a `fix:` line;
  `hug mcp` opens memory again by itself, and the next open adds the table.

## v0.7.115 - 2026-11-25

- An idle `hug mcp` reloads into the installed hug within about 10 s
  of an upgrade, without waiting for a request (rvb3j5). Until now it
  looked at its binary only when a new request came in, so a server with
  no traffic ran the old hug forever. On 2026-11-25 five Claude Desktop
  servers from 11-22 still ran 0.7.108 after 0.7.112 was installed. Every
  5 s it stats the path the app started (`/opt/homebrew/bin/hug`, followed
  through the symlink brew moves to the new keg). When that leads to
  another file that has held still for one more tick, and no request is
  running and no message is half read, it reloads with the same drain,
  probe and replayed initialize as at a request, on the same pid and
  pipes. While idle it waits on stdin with poll(2) and reads nothing, so
  every byte the client sends next goes to the new hug. It uses a timer,
  not fsnotify: brew replaces a symlink in a shared folder, and a stat of
  the launch path follows it exactly as the exec does. `kill -HUP PID`
  makes it look at once (a hug mcp from this release on; older ones
  exit on SIGHUP, so nothing sends it yet). With an unchanged hug it logs
  `hug mcp: SIGHUP: PATH is unchanged; this hug X serves on`. Windows has
  no exec and reloads at the next request, as before. Tested by building
  two hugs into a brew-shaped Cellar, starting `bin/hug mcp`, moving the
  symlink and removing the old keg, then sending nothing: the same pid
  runs the 0.0.2 keg (per lsof or /proc) and answers on the same
  connection (10.0 s on macOS).
- `hug version --running` lists the hug processes running on this
  machine: their pid, what each runs (`mcp`, `tui`, `task ls`,
  `mem serve`, ...), version, start time and file. It flags one older
  than this hug, says which, gives a `fix:` line, and exits 5 when it
  finds one. The version comes from the Cellar path, or by asking a file
  that has not changed since the process started. A file that was removed
  or replaced is marked `(removed or replaced since it started)` and
  flagged too, as `not the installed hug`: macOS then names the file only
  `/hug`, with no version, but it is not the one installed now. It reads
  `ps`, plus `lsof` on macOS or `/proc` on Linux. It never signals a
  process. Elsewhere it says it is not supported, with a `fix:` line, and
  exits 1.

## v0.7.114 - 2026-11-25

- A release no longer fails on a test's wall-clock budget once CI has
  passed the same SHA (khq1fq). v0.7.113's release (run 45627554531)
  failed on TestBigTaskKeys, `tab, Notes open` p50 53.8 ms over its
  50 ms budget, after CI 45625116019 passed the same code 8/8, and brew
  stayed on v0.7.112 until a rerun. The 13 tests that compare a measured
  time with a fixed one now call `timing.Budget(t)` (internal/timing),
  which skips them under `HUG_SKIP_TIMING=1`; release.yml sets it and
  lists the tests it skipped. CI never sets it and lists each budget it
  judged (macOS judges all 13). No budget changed. internal/repocheck
  fails a test function that compares a measured time without calling
  `timing.Budget`, a release.yml `go test` step without
  `HUG_SKIP_TIMING=1`, and a ci.yml that sets it.

## v0.7.113 - 2026-11-25

- `hug mcp` answers an app's first request (initialize) at once, and
  lists its tools at once, before memory has opened (vrx1ja). Claude
  Desktop showed "hug could not be started for Cowork and Code
  sessions" when hug took over 120 s to answer. That happened when it
  started while another hug held the memory database: opening memory
  waited 30 s on the locked database while holding a lock of its own,
  so hug servers started together queued (measured: 30, 60, 90 and
  121 s for four). Memory now opens in the background, and opens again
  every 5 s while another hug holds the database, where before it gave
  up for the whole session after 30 s. The task tools work at once. A
  memory tool called before memory is ready answers after at most 5 s
  that memory is still opening, with a `fix:` line, instead of
  hanging, and works as before once memory is open. The tool names,
  schemas and server instructions are the same as before.

## v0.7.112 - 2026-11-25

- A task's page in `hug tui` reads small to large: GOAL first, then
  PURPOSE, PRINCIPLE and DETAILS, then ACCEPTANCE and the rest (hya1st).
  It used to open on PURPOSE and PRINCIPLE, with the Goal third and
  DETAILS always folded at the bottom. Now a Details that fits in 6
  lines at the window's width is shown open, and a longer one folds to
  `› DETAILS (N)` in the same place, after PRINCIPLE. Tab and Shift-Tab
  step through the page in that order. NOTES and HISTORY still fold at
  the end.
- The instructions for agents now say what each section of a task is
  for, in one sentence (32ym01): "Describe a task with Goal (what: where
  we aim), Purpose (why), Principle (how: what we do and do not do),
  Details (notes that explain those), then Acceptance." AGENTS.md, the
  section `hug task setup` gives, `hug task help new` and the MCP
  `task_new` tool all say it, and lint names a missing Principle as
  `missing section Principle (how: what we do and do not do)`. In a
  repository whose AGENTS.md still has the old sentence, `hug task setup`
  lists the update as an open step, with the old sentence and the new.

## v0.7.111 - 2026-11-24

- A wait for a date says the date first, once. `hug task show`, the
  detail header and the focused row's second line in `hug tui`, and
  `hug task next --mine`'s list of waits read the same way. A task asked
  with `hug task ask --after`, and one an older hug wrote that way, said:

  ```
  stage: waiting on the date 2026-11-24, then ask jhf since 2026-11-18 05:08 · until 2026-11-24
  ```

  and now says:

  ```
  stage: waiting until 2026-11-24 · then ask jhf · since 2026-11-18 05:08
  ```

  A `hug task wait ID --until 2026-11-24 "a week of use"` now reads
  `waiting until 2026-11-24 · on a week of use · since ...`. In `hug tui`
  the header read `└─ waiting on the date 2026-11-24, then ask jhf · until
  24 Nov · since 18 Nov` and now reads `└─ waiting until 2026-11-24 · then
  ask jhf · since 18 Nov`, and the row's STAGE cell says `til 11-24` in
  place of `waiting`. A wait with no date reads as before. Nothing stored
  on the task changes.

## v0.7.110 - 2026-11-23

- `hug task ls --asked` lists the questions waiting for you, one line per
  open question, oldest first: task id, the check it is about (`-` for
  none), the question's first line, who asked, and since when. It counts
  what `hug tui` counts as `? N for you`, on the same board. `--to NAME`
  lists those asked of someone else; `--state`, `--epic` and the other
  `ls` filters still apply, and `--json`/`--jsonl` give the same rows as
  objects. MCP `task_list` takes `asked` and `to`. Before, the flag did not
  exist (`unknown flag --asked`). On this repository's board:

  ```
  $ hug task ls --asked
  bxqtkt  -    approve the design (attached: bxqtkt.md), check 1, and answer Q1-Q6 at its end       calf      since 17 Nov
  p277bp  3    Mascot artwork: the drafts are in your Grok Imagine library (prompts in docs/art/d…  crab      since 20 Nov
  hpqt99  2    Decision 1, which client owns an imported memory: 1A keep today (you rescope by ha…  crab      since 20 Nov
  ...
  40 open questions for jhf, on 38 tasks
  next: hug task answer bxqtkt "the answer"
  ```

  With none it says `no open questions for NAME` and ends with
  `fix: hug task ls --asked --to NAME` (fthher).

## v0.7.109 - 2026-11-23

- A big task's page answers keys at once again. On a 700 KB task with 750
  notes, one `j` took 0.36 s and a character typed in the answer or
  request box 0.29 s; now each takes about 2 ms. On p39w4a in Seid (668 KB,
  759 notes) one `j` went from 0.19 s to 6 ms. Tab through the open Notes
  takes about 11 ms. `hug tui` now works out a task's sections, links, task
  ids, file names and markdown once, when the task, the board or the width
  changes, not again on every key. The page looks the same (1tjq11).

## v0.7.108 - 2026-11-22

- `hug task check ID N "evidence"` now refuses evidence shorter than 8
  characters (`x`, `ok`) and writes nothing; the error ends with
  `fix: hug task check ID N "what shows it holds"`. The MCP `task_update`
  check action follows the same rule (y8we58, from tb0dra).
- When `hug task take` refuses because you already have a task in doing
  and every check on it is ticked, the first `fix:` line is now
  `hug task wait ID "branch ID merged"`: the task is green and waits for
  its merge (y8we58, from cd63d1).
- The instructions `hug setup` installs (and this repo's AGENTS.md) now
  say: when a ruling on one task supersedes a check on another, strike
  that check there with `hug task strike`, naming the ruling task's id,
  so the link shows from the superseded task (y8we58, from h176dp).

## v0.7.107 - 2026-11-22

- A file a task names opens from the task (zbdbtm). In `hug tui`, a
  file named anywhere in a task's text is a link: `file:NAME`, the plain
  name of a file attached to the task (`MOCK.md`), or a file in the
  repository, with an optional section (`docs/DESIGN.md#Imported data`).
  Tab and Shift+Tab stop on each one, as on task ids. Space shows the
  file in line, under the line that names it; Enter opens it in the file
  frame, scrolled to the section; Esc comes back to the link. A word only
  becomes a link when the task has that file or the repository has that
  path, so ordinary words never do. A repository file is read from the
  checkout `hug tui` runs in (a branch name is not followed yet). To try
  it, open zbdbtm: its Details has a TRY IT HERE list with all four kinds.
  Keys are provisional until bfxq93.
- The agent instructions (`hug setup` and AGENTS.md) now say: a document
  for one task is attached to that task; only decisions go into repo docs
  (zbdbtm).

## v0.7.106 - 2026-11-22

- A task with both `## Details` and `## Relevant details` no longer
  hides one of them (hxqqdp, ram 2026-11-22). A hug from before v0.7.102
  still running (`hug tui`, `hug mcp`) and writing `set --details` to a
  file a newer hug wrote does not know `## Details`, so it adds a second
  section, `## Relevant details`; v0.7.104 showed only the Details text.
  - `hug task show`, `show --json`, MCP and `hug tui` show both texts: the
    `## Details` text first, a blank line, then the `## Relevant details`
    text.
  - `hug task lint` reports it as `old-layout` ("two Details sections"),
    with `fix: hug upgrade`.
  - `hug upgrade` merges them into one `## Details` in the same order, no
    text lost, and commits "hug upgrade: two Details sections merged in N
    tasks"; a second run changes nothing. Restart the old `hug tui` and
    `hug mcp` processes to stop new ones.
  - The cache rebuilds once on the first hug command after this upgrade.

## v0.7.105 - 2026-11-22

- hug tui: on a task's page, a long request now wraps under its own
  3-column indent instead of starting its next lines at column 0, so it
  reads as one block under its head line (cd63d1, ox 2026-11-22). The
  indent was added before the page wrapped. Now every indented block is
  wrapped first and indented after, by one rule:
  - a request's text and its targets line (under 3), its account
    `└ crab: ...` (under 5);
  - the opened Questions record: a question's text (under 3) and its
    answer `└ ox: ...` (under 5);
  - Dependencies, Children, Links and Files rows: a long note or title
    wraps under the text, after `↳ ` or `⧗ `.
  - An id marked with Tab in a wrapped request still stands where it is,
    and the line keeps to the page's width.

## v0.7.104 - 2026-11-22

- hug task lint no longer reports a section-order finding on a task with
  `## Details` after an upgrade (6q1d1t, crab 2026-11-22). v0.7.102
  renamed Relevant details to Details but kept the cache's schema, so a
  `hug tui` or `hug mcp` still running from before had cached Details as
  out of place, and the new hug served that finding as its own. The
  cache rebuilds once on the first hug command after this upgrade; an
  older hug still running keeps its own cache and does not fight it.
  - A test now fails when what Parse makes of a task file changes (the
    section order, a finding's text or code, a field the cache keeps)
    and the cache's schema does not, with a `fix:` line to bump it.

## v0.7.103 - 2026-11-22

- hug tui: `V` pastes the clipboard into a task as a file, the way `S`
  attaches the screen (q7n2zd, Jørgen 2026-11-20). A terminal paste
  carries text only, so `V` reads the clipboard itself: `osascript` and
  `pbpaste` on macOS, `wl-paste` or `xclip` on Linux.
  - A copied screenshot is attached as `paste-HHMM.png`, text with
    colour as `paste-HHMM.ans`, other text as `paste-HHMM.txt`, with the
    note `hug task attach` writes (name, size, sha256). FILES shows it at
    once.
  - Inside a task (its page or one of its files) `V` attaches there. In a
    list it asks as `S` does: `Attach the clipboard to: ID · select ·
    create`; `Esc` attaches nothing.
  - An empty clipboard, no clipboard tool (Windows has none yet), an SSH
    session, or text that is not text or looks like a secret attaches
    nothing and says why, with `fix: hug task attach ID FILE`.
  - `V` is on the task's key bar beside `S` at 140 columns, in `?` help,
    and in the `:` palette as `paste`. The key is provisional until the
    key review (bfxq93).

## v0.7.102 - 2026-11-22

- hug tui: a task's page reads short to long, so what the ticket is
  for is on screen first and long reference text no longer pushes it
  away (8a0ybb, Jørgen 2026-11-20).
  - It opens on `PURPOSE`, `PRINCIPLE`, then the Goal under `GOAL`, then
    `ACCEPTANCE`. The `DESCRIPTION` heading is gone: it was the Goal
    under another name.
  - Then the short sections (dependencies, children, links, files, open
    requests), and last the long ones, each folded to one line with its
    count: `› DETAILS (5)`, `› QUESTIONS (3)`, `› NOTES (27)`,
    `› HISTORY (22)`. Details, the answered questions, Notes and History
    always fold; nothing else does.
  - `Tab` or `Shift-Tab` reaches a folded heading (`▸ NOTES (27) · Enter
    opens`); `Enter` opens it and shows the page from its heading, one
    note a paragraph; `Enter` again folds it. A task opens with them all
    folded.
- "Relevant details" is now "Details" (8a0ybb): `hug task new --details`
  writes `## Details`, `hug task show` prints `details:`, hug tui heads it
  `DETAILS`, and the agent instructions `hug setup` writes say "Details".
  A task written before, with `## Relevant details`, reads the same, and
  `hug task set --details` writes into that section.

## v0.7.101 - 2026-11-22

- Filters can say "not" with `!` (7zg9mf, Jørgen 2026-11-20: "a way to
  select a filter and then inverse it with an exclamation mark").
  - In hug tui, `: state !done` or `: type !bug` keeps every task but
    those; the chip reads `[state:!done ×]`, and a section it empties
    says `· None with state:!done`.
  - In the `f` picker, `!` flips the value to "not", before you pick the
    field, before you type the value, or on the highlighted value; `!`
    again flips it back. The rows read `!done` with the count it leaves.
  - In the terminal, `hug task ls --state '!done'` (quote the `!` for
    the shell) does the same, as do `search`, `next`, `board` and the
    MCP `task_list`, `task_search` and `task_next` tools. A typo after
    the `!` ends with a fix that keeps it: `fix: hug task ls --state
    '!done'`.
- hug tui: the list opens on the open work, `filter: [state:!done ×]`,
  so the done tasks stay out until you ask for them (7zg9mf). It is a
  chip like any other: `F`, or `⌫` on it, clears it to `filter: none`
  for the rest of the session, and `Esc` does not. The overview and the
  board keep their own sections and are not filtered by it.

## v0.7.100 - 2026-11-22

- hug tui: each section sits between two rules, the frame of a task's
  page (v68n82, Jørgen 2026-11-20: "a horizontal line that is split on
  the section start ... and a horizontal line when the section ends").
  - The top rule carries the section's title and count: `─── WAITING
    [19] · 6–7 shown ───`. A rule ends the section. An empty section is
    its titled rule alone (`· None`).
  - `↑` and `↓` (rows hidden above, below) moved from the rows' gutter
    to the left end of the rules, as on a task's page: `↑── WAITING …`,
    `↓─────`.
  - The focused section's rules are bright, the others dim. They do not
    pulse: only the `>` does.
  - In the overview the rules take the title line and the blank line
    between sections, so it shows as many rows as before. The list is
    one section, `TASKS [60] · 1–21 shown`; its last line, `Rows 1–21 of
    60 · ! lint finding · …`, gives way to the end rule: the count is on
    the title rule, and `! lint finding · ↳ epic` on the line under the
    list, as in the overview. On the board a section is a
    column: its titled rule over its header, its end rule under it, one
    row fewer per column.

## v0.7.99 - 2026-11-21

- hug tui: `H` and `L` step onto "no column" past either end (hktdgs,
  Jørgen 2026-11-20: "an intermediate step between the last and the
  first"). `L` on the last column and `H` on the first clear the column
  marker, so the rows read as when the view opened; the next `L` marks
  the first column and the next `H` the last. The same in the overview,
  list and board. An order set with `o` stays. `o` and the sort picker's
  `c` then say to mark a column first, as they do before any `H`/`L`.

## v0.7.98 - 2026-11-21

- hug tui: a task's page sits between two rules (4ddcwa, Jørgen
  2026-11-20: "a line on the bottom of the screen where the ticket
  ends").
  - The rule under the title starts with `↑` while the page is
    scrolled down.
  - A bottom rule sits right on the keys: `↓── ` (the `↓` only while
    more is below), the page's status (`Task 3 of 14 · 0% · next ·
    previous · Esc back`), then the rule to the edge. It replaces the
    status line and the blank line under it, so the page gets two rows.
  - A message (`ID moved to X`, a find's `match 1 of 3`) takes the
    status's place on that rule after a dim `•`, and the `↓` stays. A
    confirm, a prompt or a `fix:` line takes its own line above the rule
    while it shows. The lists' message line is unchanged (xt0qvf).

## v0.7.97 - 2026-11-21

- hug tui: a filter, a sort and a new task keep the view you are in
  (ht3cdx, Jørgen 2026-11-20: "I think I should just keep the view I'm
  in"). Only choosing a view (`v o`, `v l`, `v b`, `v !`, `: list` ...)
  changes it.
  - The filter picker's Enter, `: todo` and `: state X` (and the other
    `:` filters) filter the overview, board, list or lint view you are
    in. Before, each went to the list. A section or column the filter
    leaves empty says so on its title: `NEXT UP · rank order  [0] ·
    None with state:dropped`.
  - `S` then `c` (a new task with the screen), `#` and `: goto ID` open
    the task over the view you are in. The breadcrumb names that view
    and the task's section or column (`overview › NEXT UP › ID`), and
    `n`, `p` and Esc follow it. Esc goes back there with the task
    selected. Before, all three opened over the list.
  - A sort from the `s` picker already kept the view; a test now holds
    it in the overview and on the board.
  - Help: `u / Esc` goes "up: back from a followed id, else to the view".

## v0.7.96 - 2026-11-21

- hug task: a released board lock (run, queue, turn, probe) is free at
  once, even while another goroutine of the same process is starting git
  (3qa9bt). Release closed the lock file only, and a fork copies every
  open file into the child until it runs git, so for a few milliseconds
  the lock still looked held: in the MCP server or the TUI, a waiter or a
  probe could take a finished pass for a running one. Release now unlocks
  first. This was the cause of TestSettleWaitsOnProgressNotAClock
  returning 1.5 to 3 s late on a fake clock (CI 44720742380, release
  run 44907060648).

## v0.7.95 - 2026-11-21

- hug tui: one blinking thing on screen (q3sh69, Jørgen 2026-11-20: "the
  greater than pulsating like it is a cursor"):
  - Where you are positioned, the focus sign pulses at the text cursor's
    530 ms: the `>` before the current cell in overview, list and board,
    `⋗` on a marked row, and the `>` of the focused check, question,
    dependency, link or file in a task's page. It turns from the bold
    accent to dim grey and back; under NO_COLOR from bold to faint. The
    glyph stays, so you never lose your place.
  - The `>` in a task's page is no longer underlined: an underline reads
    as a key you can press.
  - Wherever you can type, the text cursor blinks and the focus sign is
    on and still: the answer and request box, and now the one-line
    prompts too (`/`, `:`, `#`, the filter's field, find in a page), as
    an underline at 530 ms instead of a still reversed block. On the `/`
    results after Enter nothing is typed, so the `>` pulses there.
  - The pulse is one timer, stopped while a prompt, box or `v` holds the
    cursor and where no sign is shown (help, a file, a grab). A tick
    never renders a page again.
  - In a task's page `>` and End go to the bottom, `<` and Home to the
    top, also while a check has the focus (checked in a real terminal).

## v0.7.94 - 2026-11-21

- hug tui's / search (5cjy88, Jørgen 2026-11-21: `/ k5q120` picked a task
  that only mentions k5q120, the arrows did nothing, and Enter jumped back
  to the board on the wrong task):
  - Typing a task's id selects that task, in whatever section or column
    it is, before tasks that only mention it.
  - ↓ and ctrl-n/p pick among the matches in every section, not only the
    one the cursor is in; ↑ too once a match is picked. ↑ in the empty
    prompt still recalls earlier searches; ↓ no longer recalls in /.
  - Enter closes the prompt and leaves the results on screen, under
    `found: / k5q120 · 3 matches · Esc all tasks`. j/k walk every match
    in order, section after section (RECENTLY DONE down into LINT), the
    footer says `match 3 of 3 in LINT`, Enter opens one and Esc from it
    comes back to the results. Before, Enter ended the search at once.
  - Esc on the results shows all tasks with the picked task selected and
    in view; m leaves the results the same way before it grabs, so the
    task moves among its real neighbours; a view switch ends them too.
  - Esc while typing cancels: the task, section and search you had before
    / come back. Before, Esc kept the match.
  - Enter with no match keeps the prompt open: `no match for X: edit it,
    or Esc`.
  - Tab still keeps the search as a filter chip `[/ k5q120]`; j/k walk
    its matches across sections too.
- Changed: Esc no longer clears a filter chip, / or f (since fdaeb27e it
  cleared them all). A chip lasts until F (all) or ⌫ (the last); Esc on
  the rows goes up a level, back to the overview, with the chip line still
  drawn. The footer says `· F clears` where it said `· Esc clears`.

## v0.7.93 - 2026-11-20

- In hug tui, an action that moves the open task out of the pane you
  opened it from (an answer or tick in ASKED, a take, done, wait or drop)
  no longer moves you (24403z). The page stays on the task, and the pane
  keeps its place: n opens the task that came after it there, p the one
  before, and Esc lands on that neighbour. Before, the cursor fell to the
  pane's first row, so n opened the second task. When the task was the
  last, n says `ID was the last in ASKED; nothing after it` and stays
  (p: `... was the first ...; nothing before it`).
- The bottom message line says where the task went, `ID moved to NEXT UP`
  (on the board, the column: `ID moved to DOING`), in place of `answered
  ID` or `took ID`. Like any result line it stays while you stay on the
  task and goes when you open another. In a filtered list whose filter no
  longer shows the task: `ID moved to IN PROGRESS (outside this filter)`.
  A delivery receipt follows after ` · `.
- A task's breadcrumb names the pane it was opened from:
  `HUG · overview › ASKED › fd0j4p`, `board › TODO › …`,
  `list › /state:todo › …` (not while a file is shown, which takes the
  room). After the task moves, `· now WAITING` follows its id, in that
  section's colour (check 6's pick may change this).

## v0.7.92 - 2026-11-20

- `hug task answer ID N` on a withdrawn question no longer panics
  (5vehza). It exits 2 with `question N on ID was withdrawn at AT
  (REASON)` and `fix: hug task ask ID --to NAME "..."` to ask it again.
  Over MCP, `task_update` action answer gives the same refusal as a tool
  error; before, the panic killed the `hug mcp` server.
- A bare `hug task answer ID TEXT` answers the design question when the
  task's numbered questions are all answered (khwzpt); it panicked with
  `index out of range`. With nothing open it exits 2 with `no open
  question on ID` and `fix: hug task show ID`.

## v0.7.91 - 2026-11-20

- hug tui sends one request for the marked tasks (ec6z6j). With tasks
  marked by Space in any list (LINT too), the footer offers `r request`;
  r opens the request box at the bottom of the list under
  `▸ REQUEST FOR 3 MARKED · a b c`, so the marked rows stay in view while
  you write. Enter writes one request for exactly that set, as
  `hug task request a,b,c` does: the text once on the first, a link on
  each other, one commit, one delivery. Esc writes nothing and keeps the
  marks. With nothing marked, r is a request on the row's task as before.
- A request for several tasks reads in each task's page as it does in
  `hug task show`: the text, then `targets: a pending, b resolved, c
  pending`. Another target's page (a link) shows the same text and
  targets and where it lives, `request 1 on a`; that id is a Tab stop,
  Enter opens it.

## v0.7.90 - 2026-11-20

- hug tui lists read as a calm spreadsheet (911j70): columns ID TITLE
  STAGE ✓ TYPE PRIORITY OWNER in overview, list and board. Tags are a dim
  prefix of the title (`design · Design: imported data pass`), not a
  column. No row bar and no column band: the cursor row's id and the
  marked column's heading take the one selection tint, and a `>` stands
  before the current cell, with no underline (underline stays the view
  line's mark of the active view).

## v0.7.89 - 2026-11-20

- hug tui opens a task that asks you something on the question itself
  (qcq3tm), scrolled into view and focused, under its check or in its
  own block. A file the question names (--show) is no longer drawn above
  the page: one dim line under the question names it, `→ NAME · Enter
  shows`; Enter shows it in the file frame and Esc goes back to the
  question. `a` always opens the answer box in view, under the question
  it answers, even when that question is far down the page (p87ngv).

- `hug task lint` checks only live file links (7j706s): `file:NAME` and
  `task:REF/NAME` outside the record. A path quoted in prose
  (`.hug/tasks/ID/NAME`), in ## History, in an answered or withdrawn
  question or in a resolved request is text, not a link, and raises no
  missing-file. A dangling `file:` link in a live section is still broken.

## v0.7.88 - 2026-11-20

- `hug task done` refuses a task with a question still open to someone
  (72n8m4): exit 3, `fix: hug task resume ID` withdraws it on purpose.
  The board cue no longer offers done for such a task.
- After a release nothing is left as shipped-not-done that the flow can
  settle (yf39ya): a todo task with an open question is quiet; a shipped
  task whose open check is not a person's is handed to its owner as
  active work (a "handed on after vX" note), and the owner's tick asks
  the person check or closes it; a shipped task waiting on a dependency
  is quiet, and its person check is asked when the dependency is done.

## v0.7.87 - 2026-11-20

- hug tui lists broken tasks before advice (z6cb03): the overview's LINT
  section and the lint view put every task with a broken finding first,
  rank order within each, as `hug task lint` does. On a board with many
  long Goals the broken ones no longer scroll out of sight.

## v0.7.86 - 2026-11-20

- The Goal is one sentence of at most 140 characters; detail goes in
  Details (0pr03h). `hug task new` and `hug task set` (and MCP
  `task_new`, `task_update` set) refuse a longer Goal with `fix: hug task
  set ID --goal "one sentence" --details "..."`. `hug task lint` warns
  on one already on disk (`goal-too-long`, advice) and never rewrites it.
  A sentence ends at `.`, `!` or `?` followed by a capital, or at a
  blank line; `e.g.`, `v0.7.85`, file names, initials and ids never
  split one. Promote puts "Promoted from item N" in Relevant details.
- The view line's blink tests no longer wait on the wall clock (6zhyq2,
  CI 44520969132: a blink measured 497 ms against 530 ms). The two tests
  that ran bubbles' real 530 ms timer now run it in a testing/synctest
  bubble, whose clock moves only when the test waits, and check the
  exact 530 ms; the tick helpers take their message with no timer.
- Sync tests wait for a background pass while it makes progress (6zhyq2,
  Windows CI 44522707343 attempt 1). settled failed any pass still
  running at 30 s; on a slow runner one was still starting git then. It
  now fails a pass with no new log line or git event for 30 s, or after
  3 minutes in all, and says which.
- `TestBackgroundSyncOfflineCatchesUp` checks that a note never waits on
  a hanging remote by order, not by time (4gj7z6, Windows CI
  44638912154: a correct note took 2.749 s against 418 ms without
  background sync). The remote now hangs until the test releases it,
  which it does only after the note has returned. A note that calls the
  remote itself fails (the hang marks a call from outside the background
  pass), and one that waits for the pass never returns and fails with
  the pass log before go test's -timeout.
- Tests leave no tmux server running (wacc33, crab 2026-11-19 12:01Z:
  three huginn-golden/reload servers, parent launchd, alive for days). A
  test's tmux server now dies with the test however it ends: pass,
  t.Fatal, a panic in a subtest, go test -timeout, or SIGKILL of the test
  process. A watchdog shell holds the server and SIGTERMs it when a pipe
  only the test process writes closes; cleanup is also a t.Cleanup, and
  it fails the test if the server still runs. Every test server is named
  huginn-NAME-PID (the muninn terminal goldens too), and each tui test
  run first reaps any huginn-* server whose test process is gone or
  whose parent is launchd. No other tmux server is touched.

## v0.7.85 - 2026-11-19

- Mid-turn recall on jcode, off by default (x8zzzn). A message typed into a
  running jcode turn (a soft interrupt) ran no recall: since 2026-11-18
  03:53Z, 122 of 123 such messages had no recall line. When such a message
  came before the turn's first tool result, it also made the turn's parked
  block "stale", and the block was dropped (8 of 13 stale drops). With
  `"recall": {"jcode_midturn": true}` in config.json, the next tool result
  recalls each such message and carries its block, after the turn's parked
  block, which is no longer dropped. The turn is jcode's own turn id
  (`model_usage_turn_id` in the session journal), so a new turn still drops
  the old turn's block. What is recalled does not change: a test shows the
  same message gives byte-identical output through both paths. Nothing is
  printed outside a tool result, so an idle session is never woken for a
  memory, and recall stays local, with no model calls.
- Delivery logging for jcode recall (x8zzzn). `injections.delivered_ns`
  records when each recalled memory reached the agent: 0 until then, and 0
  for a block dropped with no tool call. Older stores get the column on
  open. hook.log now says `replaced parked=X by=Y` when a park is
  overwritten, `midturn turn=X msg=Y` for each mid-turn recall, and
  `midturn turn=X missed=N` at turn_end for messages typed after the last
  tool call. Hook errors, timeouts among them, now name the session and
  event (`jcode session_… turn_start: context deadline exceeded`).

## v0.7.84 - 2026-11-19

- The file view in `hug tui` fills to the keys (yp3c09, Jørgen 2026-11-19
  11:30Z on p87ngv's before.md). Two empty rows sat between the file's
  bottom rule and the key bar while the file went on below: the message
  line and the input line, drawn blank under every file. Now a file, its
  raw source (M) and a picture get those rows while nothing is in them;
  a message ("first file: 1 of 3", an error) still gets its line above
  the keys and the file gives that one row back while it shows.
  Goldens at 100x30 and 160x45, in a real terminal too.

## v0.7.83 - 2026-11-19

- The sort picker in `hug tui` (s) moves like the filter picker (17w9r6,
  Jørgen 2026-11-19 11:41Z). A highlight starts on the first row; j/k,
  ↑↓ and ctrl-n/p move it. Space on a field adds it to the order, and
  Space again flips it, as the field's letter does. After j/k, Enter does
  the same, and Enter with nothing new picked applies the order. On r or
  c, Space or Enter does what r and c do. Letters still pick at once and
  move the highlight to their row, so a letter and then Enter applies as
  before. A field in the new order shows its place and direction ("1 ↓")
  instead of a `>`, so `>` marks only the highlight, as it does in filter.
  The footer and ? help list j/k ↑↓ for both pickers.

## v0.7.82 - 2026-11-19

- The view line in `hug tui` gives each cue one meaning (r80svs, Jørgen
  2026-11-19 11:09Z, 11:11Z). Bold marks a key you can press: v, o, l, b
  and !. Colour marks the step of the key sequence, v in the accent and
  o l b ! in violet, so you can see that v opens the others. Underline
  marks state: the view you are in has its whole word underlined, its key
  letter too (until now it was bold, and hard to tell apart); after `v`,
  `v` keeps a steady underline (instead of v0.7.81's filled cell) and the
  underlines of o l b ! blink together on the same 530 ms ticks, while
  the active word's other letters keep theirs. The second key or Esc
  brings the line to rest, the new view underlined. With `NO_COLOR` the
  bold and underlines are still drawn, without colour. Nothing on the line
  is filled any more.

## v0.7.81 - 2026-11-19

- After `v` in `hug tui`, the keys you can press next pulse instead of a
  second cursor (a82j3n, Jørgen 2026-11-19 10:26Z, 10:27Z). While `v`
  waits, the underlines of o, l, b and ! blink together at the cursor's
  530 ms, on the same ticks, the letters keeping their violet; there is
  no cursor cell after `view:` any more; and `v` itself is drawn solid, a
  filled accent cell, for as long as it waits. The second key or Esc
  ends the blink and puts `v` back to its underlined accent. The answer
  box cursor is unchanged. Goldens at 100x30 and 160x45 for both phases.

## v0.7.80 - 2026-11-19

- A question left open with no stage to answer it by can be answered again
  (m5pbb0). On 2026-11-19 Jørgen's `hug tui` was a v0.7.69 left running
  since 2026-11-17, from before several questions per task (q2adr8,
  v0.7.70). It answered question 1 of p87ngv into History only and
  cleared `design_*`, so p87ngv went to ready with questions 1, 2 and 3
  still open in `## Questions`. A current hug drew each with its own
  `a answer`, but every answer was refused with "p87ngv asks nobody: its
  stage is not design, asked or review". Now an open question can be
  answered whatever the stage fields say: `hug task answer ID N`, the TUI's `a` and
  MCP answer it, and the stage comes back as design (todo) or asked
  (doing), on the oldest question still open. Tests replay p87ngv's file
  as it was at 10:05:26 and at 10:05:47 (five questions), goldens at
  100x30 and 160x45.

## v0.7.79 - 2026-11-19

- hug mem: search matches query words against concepts in one read instead
  of one full-table `LIKE` scan per word, and looks up a repeated word once
  (b5jks7). Capture planning spent most of a hook's time there: replaying
  capture run 8476 (14 chunks, 65 candidates) on a copy of the live store,
  planning took 115.8 s before and 66.3 s after (chunk search 63.8 -> 20.3
  s, per candidate 800 -> 707 ms). The Go matcher is SQLite's LIKE ('_' is
  a wildcard, ASCII-only case folding); search and recall output are
  byte-identical on those 79 searches and on the 277 recall4 messages.

## v0.7.78 - 2026-11-19

- hug mem rescope records each move in the fix trail (j13xs0): one
  memory_fixes row per memory, with its old and new scope, the time, and
  how (single, or batch for `--from`). A dry run records nothing.
  `hug mem stats --fixes` counts rescopes per day and lists them in recent.
  Before, two batch moves (58 and 9 memories, 2026-11-18/19) left no row and
  had to be traced through session journals. What rescope moves and its
  backups are unchanged.

## v0.7.77 - 2026-11-19

- hug mem capture: a hook starts an extraction call only when the time left
  covers it (a6xm8n). The margin is what this run has seen: the slowest
  search, the slowest call (at least 5 s; p99 of 5482 hook calls since
  2026-11-12 was 4.7 s) and the slowest save, checked before a chunk and
  again before its call. A run that runs out of time ends with skipped
  `remaining messages deferred to next hook (budget)` and no error. Before, a
  fixed 3 s check before the search let runs 8467 and 8468 start their last
  call with about 4.5 s and 0.6 s left: it was cut, and runs with 83 and 88
  applied actions were recorded as failed. A deadline that cuts a reply body
  mid-read is now a timeout, not `invalid extraction response` (parse).

## v0.7.76 - 2026-11-19

- hug mem capture: a hook call whose reply is cut at the hook's 1024-token
  cap is sent once more at 2048, and a truncated reply is never applied
  (nmn6wf). Before, it ended the whole hook, and the next hook re-sent the
  same chunk, which at temperature 0 was cut again while its input stayed
  the same (crab_1793783281662: runs 8453, 8459, 8460). A chunk still cut is
  recorded in capture_runs (`truncated`, `deferred`), the run goes on past
  it, and a later hook of any session sends it again at the full cap, so the
  last chunk of a session_end is not lost; it also stays in the backlog for
  `hug mem capture --backfill`. Of 1905 audited hook calls, 21 (1.1%) hit
  1024.

## v0.7.75 - 2026-11-19

- `hug completion bash|zsh|fish` prints one completion script for hug: its
  commands, hug task's commands, flags, types, states and open task ids (with
  titles), and hug mem's commands and flags. The script asks `hug __complete`
  on every TAB; it reads the task files and a read-only view of the cache and
  never writes, syncs or locks (5mmqjk).

- `hug task new` dates `created` and `updated` by the board clock, as `done_at`, reflections and strikes are (z25pb2): one clock for every date hug writes. A test pins it at 23:59:59.9 on 2026-01-31 and finds that date in both fields (it found the wall clock's before). The TUI's find golden showed the wall-clock date masked as `YYYY-MM-DD`; its board now pins the clock and the golden shows `created 2026-01-31 · updated 2026-01-31`.

- The tmux tests no longer fail a working tmux server on a busy machine (ghycrq). The harness timed tmux client processes: "foreground tmux server did not become ready" when `tmux show-options` took over 1 s to start, and "tmux server did not exit after explicit cleanup" when `tmux kill-server` took over 5 s, which then never signalled the server. Under 16 CPU hogs, starting /bin/echo took up to 11.6 s. Readiness is now a connection to the server's socket from the test itself, and cleanup sends the server SIGTERM, as `tmux kill-server` does, and waits for it to exit. TestTmuxServerSlowStarts runs the harness against a tmux that takes 6 s to start.

- A task two clones close by the same release has one close in its History (j0zvee). When two machines deduced the same release tag before either synced, each closed the task by it at its own minute, and the merge kept both History lines, which differed in their minute only (CI 44412479085: "2 release lines"). It also noted a done_at conflict that was none. The merge now counts a release close once: the same transition by the same release keeps the board's line and the board's done_at, whatever minute the other clone stamped. Any other History line keeps its time, so two resumes a minute apart on two clones stay two lines.

- `muninn/docs/RECALL4.md` says where the recall4 harness keeps its databases and that a `HUG_HOME` copy of the store still points at the live `memories.json` until its source is dropped, with the commands for a clean copy (nrp268, from reflection 5sc5rw).

- Hook and MCP entries are named hug (ynh84t). `hug mem install`, `hug task install` and `hug setup` write `<hug> mem hook X` and one `hug` MCP server instead of the muninn and huginn links and servers. `hug upgrade --apply --machine` moves the entries an older hug wrote, plus Claude permissions for their tools (`mcp__muninn__*` becomes `mcp__hug__*`), with one `FILE.bak-hug-upgrade` per file; a second run has nothing to do. A `hug` entry hug did not write is left alone and reported as `names: skipped`. The old links keep working until the server is reloaded (jcode: `mcp action=reload server=hug`; Claude, Codex: restart the app).
- `hug upgrade` takes JCODE_HOME from the environment it was given, not the process's own (ynh84t). Before, a caller with its own JCODE_HOME got the process's jcode home previewed and, with `--apply --machine`, rewritten.
- Tests can no longer reach this machine's harness configs (ynh84t incident, 2026-11-19 00:32: an upgrade test rewrote 7 live jcode and Claude configs, restored from their backups). Every package that runs install or upgrade points HOME, JCODE_HOME, XDG_CONFIG_HOME and CODEX_HOME at a temp folder first, and fails the run naming any real config that changed.

- Capture no longer stops for good on one long message (8jcj3k). A message longer than one extraction call (8,192 bytes at a hook) was refused with `capture message exceeds 8192 bytes, refusing silent loss` at every later hook, so nothing more of that session was captured: one coordinator session was refused 841 times since 2026-11-16. Every capture path now cuts such a message into parts that fit, in order, sends every part, and records the cut as `split` in the run's audit record (`capture_runs`) beside each part's `original_id`. No part is dropped and no model call is added. Sessions stuck this way resume at their next hook after the upgrade.

## v0.7.74 - 2026-11-19

- On macOS, closing a file watch no longer closes a file it does not own (mq5ger). fsnotify v1.10.1's kqueue backend closed each watched file's descriptor twice when the file was deleted while the watch closed: once on the delete event, once on close. The second close hit whatever had taken that descriptor number in between, so another file hug held open lost its descriptor. On CI this showed as a test's temp-folder clean-up failing with `unlinkat ...: bad file descriptor` (run 44384875316). hug now carries fsnotify v1.10.1 in `internal/fsnotify`, with the upstream fix (fsnotify PR 789, not yet released) applied: the event reader releases the watches on its way out, and close waits for it. `TestCloseWhileFilesGoClosesNothingElse` fails first on v1.10.1 (2 of 3 runs of 300 rounds lost a held file's descriptor) and passes 10 of 10 with the fix. The copy's whole diff from v1.10.1 (four import lines, PR 789, and one call PR 789's lock needs on v1.10.1, `TestRemoveWatchedDirReturns`) is in `internal/fsnotify/upstream.patch`, held by `TestUpstreamDiff`. Linux and Windows are unchanged.

- The TUI's reload no longer waits on git (adqdfe). Every load asked git for the close times of RECENTLY DONE before it returned, so on a machine too loaded to start a process the board waited too: a change made elsewhere could take seconds to show, and TestChangeBeforeWatchIsUpIsSeen failed 4 in 1000 starved runs ('no reload after the watch came up'). The board now lands with the close times already known, and git is asked after it; RECENTLY DONE takes the new order when git answers. The TUI's own writes still read them at once.

- `hug task set` says what it wrote before any lint advice, one line per changed field (`added check 2: VALUE`, `title: OLD -> NEW`, `tags: + parser`), and `unchanged: ...` when nothing changed; MCP `task_update` set returns the same lines as `wrote` (zdgw60, from reflection asr4t2: a set whose reply ended in a lint `fix:` read as failed, and the check was added twice).

- Tests: a delivered request's acknowledgement is waited for, not timed (awht8w). TestRequestReachesCoordinator failed once in a niced full suite at load 95-115 with "crab's hook did not acknowledge", and passed alone. The hook answers on every path, so the failure meant only that it took more than the test's 20 s. From the delivery to the ack is about eight git processes in a row, and at load 137-500 one niced git took up to 14 s (traced: `git remote` 14.069 s, `git diff` 10.913 s). With every git started 7 s late, the test failed the same way on c186f78f. It and TestDeliveryInstructionsMatchCode now wait on the hook itself; a hook that never answers stops at `go test -timeout` with its stack. hug's own code is unchanged.

- `hug task done`'s reflection line and `hug task strike`'s note are dated by the board clock, as `done_at` already was (jsyksd). A done that ran across midnight could write `done_at` from one clock and the reflection date from another; on CI 44424953831 TestDoneWithoutAnswerIsCounted read today before midnight and found the line dated after it. The tests that compare these dates (TestDoneWithoutAnswerIsCounted, TestDoneReflectAndReflections, TestLifecycleJSONContract, TestStrikeThroughCLI, TestStrikeOutCheck) pin the clock at 23:59:59.9 on 2026-01-31 instead of reading the wall clock: all 5 failed with the wall-clock dates and pass with the board clock.

## v0.7.73 - 2026-11-19

- `hug tui` marks tasks in lists (rxr4z8). In the overview, the list and the board, Space marks the task under the cursor and steps to the next row; Space again unmarks it, and Space on a grouped heading still folds. A marked row shows `◆` in its gutter, in dim accent, and nothing else on the row changes; the cursor on a marked row shows `⋗`. While tasks are marked the footer reads `N marked ·` the actions valid for every one of them `· Esc unmark` (narrower than 70 columns, `N marked · ? actions · Esc unmark`, and `?` lists them in words), and an overview section heading counts its marks. `d`, `x` and `w` act on every marked task after one confirm naming the count and the ids (`x` and `w` ask their reason once); each is its own write and commit, a refused task is named with its `fix:` line and stays marked, and the tasks that went through are unmarked. `t` takes the marked tasks after one confirm naming them: the first plainly, the rest with it (`hug task take B --with A`, byj479), one commit each; with a task that is not todo among several, it is not offered. `e` opens every marked task in one editor. `m` grabs the marked tasks as one block: they gather at the first marked row, `j/k` move the block, Enter writes it in order with one commit, Esc puts every row back. Esc unmarks all.

- TestTmuxReload no longer fails on a busy machine (hfkt1n). Under load the tmux server reads hug's frame in pieces, and the wait after Esc took the first capture whose top line was the list, with the detail's lower rows and its "reloaded hug" line still below it. It now waits for the list's own key bar too. The wait after R also waits until the reloaded hug's first load is done, so "refreshing" in the header no longer fails "the same place". TestReloadFramesSettle holds both waits to frames captured under load.

- A withdrawn question reads as withdrawn: `hug task show` prints `withdrawn <at> (<why>)` under it, and the TUI detail draws it dim with its time; ASKED never counts it (nanvnt).

## v0.7.72 - 2026-11-18

- The README leads with `hug`: one command, named for Old Norse *hugr* (mind), with Odin's ravens as mascots, Huginn for tasks and Muninn for memory (p277bp check 1). Its commands table lists only `hug` commands, adds `hug apps` and `hug upgrade`, and says memories sync on `hug/memory`.

- Lint reads a glob citation as the pattern it is (ydwamb). 911j70's note asks to run `open -a Preview .hug/tasks/9/911j70/compare-*.png`; lint cut it at the `*` and reported `.hug/tasks/9/911j70/compare-: file not found`, with `fix: hug task attach 911j70 FILE --name compare-`, which would attach a junk file. A citation whose last path part holds `*`, `?` or `[...]` (`file:`, `task:REF/` and `.hug/tasks/` forms) is now matched against the task's files: no finding when one matches, else one missing-file finding naming the whole pattern, `no attached file matches`, with `fix: hug task attach ID FILE`. A plain missing file is still `file not found`. Prose after a whole name stays out of it, as before (`file:a.md?`, `**file:a.md**`, `[file:a.md]`). Lint only reads. On this board, lint on 911j70 now reports no findings. Cache schema 28.

- `scripts/ci-goldens.sh RUNID [JOB]` rewrites the TUI goldens a failed CI run reported as drifted, from that run's own screens, for when a local `HUG_UPDATE_GOLDEN=1` run cannot finish (a0gwvg). It writes nothing unless every WANT block in the log matches the committed golden byte for byte. First used on CI 44403710185 (4d7eec2d). A repository tool, not part of hug.

- Help and docs say only `hug` (p277bp). `hug help` no longer says "The commands huginn (= hug task) and muninn (= hug mem) work too", and every help text names `hug task` and `hug mem`: `hug mcp`, `hug setup`, `hug task help install`, `uninstall` and `import`, and the `hug mem` descriptions of `import`, `uninstall`, `install --bin`, `jcode instances` and `model status`. A test walks every help text (`hug help`, `hug task help` and each command it lists, `hug mem --help` and each command it lists) and fails on huginn or muninn as a word: 27 lines before, 0 after. The part READMEs (`huginn/`, `muninn/`), their docs and the TUI READMEs show `hug task ...` and `hug mem ...` (111 lines), with the current layout (`hug/tasks` at `.hug/tasks/`, project memories on `hug/memory` only when the repository opts in). The `huginn` and `muninn` links still work.
- `hug mem completion` is gone: it completed the old command name. Scripts already installed keep working.

## v0.7.71 - 2026-11-18

- `hug mem` no longer panics on a machine without `~/.jcode` (h2yn55). With only Claude Code or Codex installed, every `hug mem` command stopped with `slice bounds out of range [1:0]`; now `hug mem remember` and `recall` work there and create no `~/.jcode`.

- TUI rows show a task's tags right after its ID, dim, at most 22 columns (txjkrm checks 3 and 6, Jørgen: pie, id, tags, type, priority, stage, text). The tmux goldens, the palette included, carry the column at 80 and 140.

- hug names an MCP server too old to reload itself (z77pem). A `hug mcp` started before v0.7.54 never picks up a newer hug (mbdfzs reloads only servers started on v0.7.54 or later), so its calls run old rules and fail in ways an agent cannot read: on Statbus, `memory_remember` failed with `cannot modify graph_state because it is a view` from a 0.7.2 server started on 15 Nov. Once per session, at its first turn, hug looks for `hug mcp` servers whose binary is a Homebrew Cellar hug older than v0.7.54, with `ps`, plus `lsof` on macOS or `/proc/PID/exe` on Linux (about 0.1 s, once; tool calls never scan). The agent hears only of the server serving its own session, the one it can restart. For jcode that is the server of the session's jcode home; for Claude Code and Codex it is the server whose app the hook runs under. jcode shows it with that turn's recall at the first tool result; Claude Code and Codex show it in the prompt hook. It is one line, `hug: your hug mcp server (pid 3175) runs hug 0.7.2, older than v0.7.54: ...`, with `fix: mcp action=reload server=hug` (in Claude: quit and reopen it). Other apps' stale servers, or a session whose server hug cannot identify, get no line in the agent's turn. They go to hook.log, and `hug mem stats` lists every stale server on the machine (`stale_mcp`) for a person. hug never stops another app's process. Builds with no version in their path are not judged. Windows prints nothing.

- A hug MCP server too old to reload itself now says how to fix its failed memory write (mbdfzs check 3). Servers started before v0.7.54 never reload, and since v0.7.59 their `memory_remember` failed with `cannot modify graph_state because it is a view`, which names no fix (Statbus, 2026-11-18). The memory store's `graph_state` view now fails the read such a hug makes first, so it reports: `hug: this hug mcp server is older than v0.7.59 and cannot write this memory store; fix: restart it (jcode: mcp action=reload server=hug; Claude/Codex: quit and reopen the app). The note was saved: the next current hug that writes or indexes (hug mem index) makes it searchable.` Its searches still work. Checked with a v0.7.2 build: CLI and MCP `memory_search` answer, and CLI and MCP `memory_remember` print that line. Every store gets the view the next time a current hug opens it.

- TUI: in a task, j and k mirror each other (ykta5g, Jørgen: "J goes down but K goes to top again"). After j steps to the last check, dependency, link or file and then scrolls the page past it, k first scrolls back one line at a time with that item still marked, and steps to the previous one only once it is in view. Before, the first k re-centred the page, to the top on zhvkmj (offset 23 to 0 at 100x24). A step that leaves the view now scrolls the page just far enough to show the new item, never re-centring. And when a check gets focus, on open or by j/k, the whole check shows, its question and who asked included, not only its first line (Jørgen, gav9nw request 1); a check taller than the page shows from its first line, and j reads it down a line at a time before stepping on.

- A git that finished is no longer reported as failed on a busy machine (ad62aa). hug read git's output through pipes, and after git exited os/exec gave the copying goroutines 2 s (WaitDelay). At load 300-700 they did not run in time, so a git that had exited 0 came back as "exec: WaitDelay expired before I/O complete" with its output lost. A commit that landed was then reported failed, and a lost `rev-parse` read as "hug task needs a Git checkout as its working directory" (TestDeduceTwoClonesOneLine and five more in one niced suite). git now writes its output to temporary files, which are read once it exits. A process that outlives git, such as ssh or a hook's background job, can no longer hold the answer open either. The network deadlines are unchanged.

- Tasks that ship together are both in progress (byj479, Jørgen with a screenshot of sql_saga: sabertooth worked dee3fq and bqtzce for one release, hug refused the second take, and bqtzce sat in NEXT UP as ready with 2/2 checks ticked). `hug task take B --with A` takes B alongside A, the taker's active task: both are doing, B records `doing_with: A`, History says `take with A`, `hug task show B` says `with A (title)` and `show --json` has `doing_with`. B does not count as a second active task, so a third take is still refused; each closes on its own, and once A is parked or done, B is the work in hand. `--with` anything but the taker's active task is refused with a fix naming the active one (or a plain take when nothing is active). The busy refusal now offers it as a fifth fix after the detour, saying when: if they ship together, take it with the active one; if it is a detour, the active one waits on it. Ticking a check on a todo task you have not taken still ticks it, and the reply says the task is not taken with `fix: hug task take B --with A --model M --as NAME`. MCP `task_take` takes `with`. In `hug tui` the row in IN PROGRESS says `· with A` and the section counts both. For the TUI's marked-tasks take, `Store.TakeWith(ref, with, user)` is the one call. Help and the AGENTS.md section say it in one line.

- A check is a person's when it opens on that person, whatever the verb (ebben8). `Jørgen attaches a screenshot ...` (5z4zt4 check 5) was not asked of him after a release because "attaches" was not in a list of verbs. Now a check, wait or ask that opens on a person in hug.toml `[people]` by any of their names (short name, alias, long name such as `Jørgen H. Fjeld`, or first name), followed by a lower-case word, is theirs: asked of them after the release that ships it, refused by `hug task wait` with the `hug task ask` that says it, and flagged by lint as `wait-on-person`. His words quoted as a spec (`Jørgen 19:35Z: ...`), a thing of his (`Jørgen's machine`) and `owner` as a plain word (`the owner table`) are still not. Measured over every open check and wait on hug's board: 13 checks read as his before, 20 now, none lost, and 1 wait; Seid's 3177 are unchanged (it calls him "the King", which an `alias` in its `[people]` would cover).

- `hug mem sync` has a placement gate beside the secret check (rnpdnm B, gav9nw: Jørgen chose A+ and B together). A project memory stays on this machine when it names a home folder (`/Users/`, `~/`, `/home/`, `C:\Users\`), another project or client, or a person, or is a preference or correction. Names match case-insensitively as whole words, with ø/æ/å and accents folded ("Jørgen's", "Jorgen", "jhf:" all hold), and a project's own name never holds its memories. The names live in the local config only (`sync_gate.terms` in muninn's config.json, an additive key), never in a repository. The first sync seeds them once from the places this store holds memories for (other projects' and clients' folder names, client names, jcode instance names) and from hug.toml `[people]`, and says so naming the file, never the names. Sync prints one line per reason (`held 40: names a home folder`) and `fix: hug mem sync --held`, a read-only list of each held memory with its reason. Letting one push is a person's call after reading it: `hug mem sync --release ID` (a local exception) or `hug mem rescope ID --to personal`. A held line that was pushed before the gate drops from the branch's tip, and sync says once that the remote's history still has it. Measured on hug's 868 public memories (free, the gav9nw labels): 13 of 705 pushed don't belong (1.8%, Wilson 95% [1.1, 3.1]), against 58 today; 118 of the 810 that belong are held (14.6% [12.3, 17.2]). Paid calls: 0. This applies only to a repository that shares its memories (34r1ft).

- The capture extractor can place a memory as personal or as about another project, behind a switch that is off (rnpdnm A+, `extract.wide_places`, an additive config key). Off, the capture prompt is byte-identical to before: a test pins its sha256 with and without the session's places. On, a session that may write the personal scope (never a client session) offers two more places: personal (the person: preferences, habits, machine, home paths, accounts, work outside this project) and other (a different project, client or product, with `place_name`). Both are stored in the local `personal` scope, which no project sync writes; an other memory is tagged `about:NAME` so `hug mem tidy place` can move it deliberately later. Nothing is written into another project's scope automatically, and the model is sent meanings only, never a scope or another place's name. It turns on only after rnpdnm check 3 passes on fresh captures, judged blind.

- S in hug tui asks where the screen goes (hjbfzd, Jørgen: "attach it to ... ticket so-and-so or S for select or C for create"). The copy is made at once, as before; the input line then reads `Attach this screen to: ID → its title · select · create`. The field offers the task in view, so Enter alone attaches there as before; typing replaces it with another task's id (a prefix is enough, Tab completes it, an ambiguous or unknown one says so and attaches nothing). While the field is untouched, `s` opens the rows to pick the task with the list's own keys (`#` and `/` too; the writing keys only say what Enter does), and Enter on a row attaches there and returns to where S was pressed. `c` asks for a title and creates the task with the capture in its Files, in one commit, then opens it. With no task in view S now asks too, with an empty field (it said "no task in view"). Esc keeps only the copy and writes nothing. The prompt follows the calm rules: no background fill (the old confirm bar had one), `s` and `c` underlined in the accent and not bold, and the field's cursor is the theme's still underline.

- `hug mem sync --migrate` no longer runs the code repository's git hooks (9vp9by). The migration commit removes the old `.muninn/memories.jsonl` from the code branch, and it ran the project's hooks, unlike hug's other commits. A commit-msg gate, such as hug's own `Model:` gate in a repository that installed it, refused it, and a hook that left a background process running made the migration wait for that process. The commit now runs with `core.hooksPath=/dev/null`, as hug's task and memory branch commits do.

- `hug task ask` works on a todo task without taking it (yphbra). Before, asking a design question on a todo task that waited on another needed the dependency removed, a take, the ask, and the dependency added back (ec6z6j). Now the question goes in `## Questions` as on a doing task; the task stays todo with its assignee and dependencies, `design_*` show the oldest open question, and it is in the asked person's ASKED at once, even while a dependency is open, because the asker chose to ask now. A `hug task design` question keeps the old order and waits for the task's dependencies. Answers (`answer ID N`, or ticking the check) go to the asker. Taking a task with open questions keeps them: it becomes doing/asked, nothing is withdrawn. `--after` still needs your own doing task. MCP `task_update` ask does the same.

## v0.7.70 - 2026-11-18

- `TestBackgroundSyncOfflineCatchesUp` no longer sits out a fixed hang (0n4rnx). Its fake remote slept 5 s per network call, and the passes after the timing check paid it again, 32 s for the test on Windows. The remote now hangs until the test releases it (at most 10 s), then fails at once, still unreachable: 11.67 s in CI 44370638232. This changes a test only, not hug.

- A catch-up replay reads the board's objects through one `git cat-file --batch` per call (0n4rnx), not one git process per file, tree and parent. A catch-up of 12 commits started 221 git processes and now starts 66 (`TestCatchUpProcessesPerCommit`, at most 5 per commit plus 20). The reader is closed on every path, a stopped replay included (`TestCatchUpStopLeavesNoReader`). The replayed commits are unchanged: on the three recorded catch-ups (across a layout move, both clones moved, a first-parent merge resolution), old and new hug gave the same trees, authors, dates, messages, status and upgrade output.

- Project memories stay local unless the repository opts in (34r1ft, wxsyc5). Before, `hug mem sync` and its background passes pushed every project memory to a branch on the remote, public repositories included: public veridit/hug holds 868 of them on `hug/memory`. Now the setting is committed with the tasks, `[memory] share = true` in `hug.toml` on `hug/tasks` (Jørgen: a property of the repository, not the machine), so every clone follows it, a fresh one too (it reads `origin/hug/tasks` until it has its own). Absent means local, and local is not an error: `hug mem sync` there says `project memories stay on this machine (hug.toml [memory] share is not set)`, exits 0, and makes no worktree, fetch or push; a remember or recall starts no background pass; and `hug upgrade` renames a local `muninn-notes` to `hug/memory` on this machine only, leaving the remote's branch as it was (`remote muninn-notes kept; this repo keeps memories local`). Nothing hug prints on a local repository steers toward sharing (no `fix:` or `next:` line names it), since an agent runs those lines and in a public repository that would publish. A person opts a private repository in with `hug task memory share`; `hug task memory local` goes back, and bare `hug task memory` says which. Memories already on a remote are not removed. hug's own repository does not opt in.

- An answer's outcome reaches the coordinator (41hhgn check 11). When a person answers a question or review (typed, or by ticking the asked check), the asker's next write on that task is recorded under the answer as its outcome (`NAME read the answer: WRITE`), and hug now hands that outcome to the board coordinator the same way it hands the answer, in one line: `hug: nautilus acted on jhf's answer on ID (Title), check 2, on board NAME (PATH): hug task note ID "..." (the answer: "..."). hug task show ID [token]`. The writing command's reply says `outcome_receipt` (delivered or not, with the reason); the coordinator's hook acknowledges it on receipt. With no live session it waits for the coordinator's next session start, once. An answer still pending there is no longer owed once its asker has acted, so that session gets the outcome line alone, which carries the answer. The recall hook's board cue no longer repeats an outcome already delivered to that coordinator. No agent polls. The delivery text in AGENTS.md (hug setup) and the MCP tool descriptions says so.

- `hug tui` looks at a picture properly (33v71x). In a task's file frame, `+` (or `=`) and `-` zoom in steps from fit to 150, 200, 300, 400, 600 and 800 %, `h/j/k/l` scroll the zoomed picture, `0` fits it again, and the crumb shows `zoom N%`. `o` (and Enter), on a picture in the frame or marked in Files, hands it to the system viewer (`open` on macOS, Preview; `xdg-open` on Linux; `explorer` on Windows) and stays on the same screen; hug does not wait for the viewer. A picture never opens in the text editor; Enter on a text file still edits it. The footer and `?` help list these keys for pictures only, and zoom keys only where the terminal draws images.

- Shipped work leaves the board clean (yf39ya, Jørgen 2026-11-18: after a release hug's board showed 40 findings, 37 broken, mostly bookkeeping). No finding is silenced or downgraded; the flow now acts when each thing happens.

- Several questions on one task, each answered on its own (q2adr8, Jørgen on rxr4z8: "If you ask three questions, I should have three questions to answer in the ticket"). Every `hug task ask` adds a numbered question to a `## Questions` section of the task, never reusing a number, and its answer is written under it. The task stays asked until every question is answered; the stage's `asked_*` fields show the oldest open one. `hug task answer ID N "..."` answers question N; with one open, `hug task answer ID "..."` answers it as before; with several open, a bare answer is refused with `fix: hug task answer ID N "..."`. Ticking the check a question is about answers that question only. History says `answered asked (question N, check C)` when a task has more than one. `hug task show` lists the questions with their answers; `show --json` has `task.questions` and the asker's `answer.question_n`; MCP `task_update` answer takes `item`. In `hug tui` each open question asked of you has its own `a answer`: those naming no check are blocks at the top, each its own Tab stop, one naming a check sits under it; the answer box opens under the question marked `>`, and after it the `>` moves to the next one. The ASKED row says `N questions`; the record of answered ones is under QUESTIONS. An ask whose text holds a numbered list of two or more questions is refused with `fix: ask each question on its own: hug task ask ID --to NAME "<first>"`; replayed over hug's own board history (34 distinct asks) it refuses one, rxr4z8's. Questions still open when the task leaves asked (resume, wait, done, drop) are marked withdrawn under them, so a later ask does not bring them back. A task asked before this keeps working: its question becomes question 1 when a second is asked. The ask and answer help and the AGENTS.md section (`hug setup`) say one question per ask.

- In a task's detail, Tab to Files brings Files into view (zhvkmj check 5). A task that shows a screen capture above its page (an asked picture) scrolled to the capture's own `> ` rows instead, so Files had the focus but was never on screen; the focused row is now looked for under the focused section's heading only. Depends is a calm indigo in the count line, the rows and the board's DEPENDS heading (zhvkmj check 6); red now means only broken lint.

- `:` opens a palette under what it acts on (05r3pg). The task or list stays on screen above it; the open task's actions come first under `TASK id` (with `CHECK n` first when a check has the focus), then the global commands as a tree, each row with its key. An action with a key runs that key's path; one without asks `Run hug task ...` and goes through the same code as the MCP tools. Esc goes up one level, then closes.

## v0.7.69 - 2026-11-18

- Windows CI runs the `huginn/internal/cli` tests in two shards on two runners (0n4rnx): shard sync takes the sync, catch-up and layout-upgrade tests (`-run`), shard rest the others (`-skip`, same pattern), each one `go test` run under its 10-minute limit. One run of the package took 387-403 s on one runner and crossed 600 s on slow ones. A new job, `test-windows-cli-shards`, fails when a test ran in neither shard or in both.

- Memories can say when they apply (jrj1vq check 1, format and storage only). `hug mem remember` takes `--when` (the situation, as an activity), `--when-not` (look-alikes where it does not help) and `--case-scope`, `--case-path`, `--case-tool` (repeatable); MCP `memory_remember` takes `when`, `when_not` and `case {scope, paths, tools}`. The memory text is the note shown (the THEN); there is no `--then`. A plain memory stays valid and byte-identical on disk. The trigger lives as one `"trigger"` object in the native file and the project's `memories.jsonl`, and in a new index column `units.mtrigger` (additive, added on open; `trigger` is an SQL keyword). `hug mem show` and `list/search --json` show it. Remembering the same text with a different trigger is refused (`NOT STORED`, exit 3, `fix: hug mem remember --supersedes ID ...`): a changed trigger is a correction. `--supersedes ID` with the same text replaces the trigger in place, same id, with a supersede row in the fix trail; `--supersedes ID --no-trigger` clears it, stored as `"trigger": {}` so sync carries the clear. A line without the key, from a plain memory or an older hug's rewrite, never clears a trigger, and the next sync restores it. Dream does not merge twins whose triggers differ; an owner correction keeps the trigger. Recall is unchanged: nothing reads the trigger yet (checks 3 and 4).

- Capture can propose a trigger for rule and preference memories (jrj1vq check 2), behind `extract.triggers` in the muninn config, off by default and left off for now, measured blind on 40 fresh captures against a bar set in advance. With the switch off, the capture prompt is byte-identical to before (a test pins its sha256), and no trigger is stored. With it on, the existing extraction call also asks for `when`, an optional `when_not` and a `case` holding only entries the transcript states. A trigger on any other type, or a malformed one, is dropped and the memory is kept. Measured (DeepSeek Flash, 40 extraction plus 40 judge calls): durable share ON 0.852 against OFF 0.872, -0.020 [95% CI -0.091, +0.041], which passes. The judge rated 15/20 triggers good and 0/20 case invented. The hand check rated 20/20 good. Judge and hand agreed on 15/20 against a required 16, which failed: in 4 of the 5 disagreements the judge's own reason called the when_not a real look-alike. A judge-only rerun (11 calls), with a when_not definition fixed in advance and the same 20 triggers, agreed on 19/20, rated 19/20 good and 0/20 case invented. It marked all 5 controls with an unrelated when_not false. The switch stays off until the owner decides. The `memory_remember` description and `hug mem remember --help` ask for when/when_not on a rule or pattern, and tests hold the wording.

- `hug upgrade --tags` cleans a board's labels against its tags list (txjkrm step 5). It previews by default and writes nothing: one count line per kind of change, one line per task (`ID: labels [old] -> [new]`), exit 5 and `fix: hug upgrade --tags --apply`. `--apply` writes it in one commit, `hug upgrade --tags: ...`, after which lint finds no unlisted tag. Variants of a listed tag (case, `-` and `_`, `[tag_merges]` lines) merge on every task. Done and dropped tasks are history and get only those merges; on open tasks, a type or priority label that the field already says goes, and one that disagrees stays and is listed with its fix. A todo task labelled parked, paused or deferred becomes deferred with `deferred_reason "label parked (hug upgrade --tags)"`, draft goes, and any other unlisted label goes. design is an ordinary tag: the preview counts the open tasks that keep it and names `hug task design ID "question" --for NAME` for one that should become a design stage. A board with no list gets one proposed, the tags on `--min` (default 3) or more tasks after variant merges, and `--apply` writes it to `hug.toml`. On a copy of seid-lang's board (2531 tasks, 38 tags plus design, 50 merges), the preview listed 1451 tasks and 1754 unlisted-tag findings; after `--apply`, lint found none.

- The view line is quiet, one cue per meaning (qh9ep1 check 9, 911j70; Jørgen: "something more subtle"). An underline marks only a key you can press, and colour tells the keys apart: `v` in the accent, `o l b !` in violet, none bold. The view you are in is told by bold alone on its word; the other words are dim and nothing has a background. After `v` the line no longer lights up as a whole: one underlined cursor blinks after `view:`, where the second key goes, the same cursor as the answer box's, and goes when the view is chosen or `v` is cancelled.

- A detour from a doing task no longer loses it (4tycwd, crab: "next means what do I work on now"). A take refused for one ticket in doing gets a fourth `fix:` line (and a fourth entry in `fixes` over JSON and MCP), the detour: `hug task dep A --add B && hug task note A "where I was"`. A then depends on B, so it does not count as work in hand; when B is done, A is doing/active again by itself and first in `hug task next --mine`. `hug task next --mine` no longer offers my doing tasks that are waiting: during a wait, the detour or the next task comes first (before, the parked task came back with `next: hug task check A 1`). A wait still ends by `hug task resume`, `--until` or its condition, and a woken wait is active and next as before. With nothing else for me, `next --mine` exits 4 with `nothing for NAME to work on now; waiting:` and one line per wait (`ID waiting on WHAT`, `· until DATE` for a timed one), and a `waiting` list in JSON and MCP. `hug task resume` prints `was waiting on: ...` once, since afterwards that text is only in `## History`, which `show` does not print.

## v0.7.68 - 2026-11-18

- Windows CLI tests start no `git maintenance` (0n4rnx). Every commit, fetch and push in the `huginn/internal/cli` tests ran `git maintenance run --auto`, which Windows git runs in the foreground: 31 in one catch-up test, 4 for one commit and one push. The test binary now sets `maintenance.auto=false` for itself and every git it starts, and the fixture remotes set it in their own config, since receive-pack does not read the environment. This changes tests only, not hug.

- Three test flakes fixed at their cause (ybbfsa). A background pass that opens the board while another pass rebases it no longer fails with "not a working checkout of hug/tasks": the checkout is the branch's while `rebase-merge/head-name` names it (CI 44316906824, TestBackgroundSyncParallelNotesAllLand; the new TestOpenDuringRebase failed first with the CI's error). Test fixtures set `maintenance.auto=false` so git's detached auto maintenance cannot outlive or race a test: a fixture remote's receive-pack wrote `objects/maintenance.lock` after a push killed at NetTimeout (TempDir cleanup "directory not empty"; `gc.auto=0` alone still starts it), and a commit's worktree-prune deleted `.git/worktrees/linked` while `git worktree add` was filling it in (CI 44328375780). hug's own pushes and commits are unchanged.

- Tags listed per board (txjkrm, step 1 of 5). `hug.toml` takes a top-level `tags = ["compiler", "parser", ...]`, and optionally `[tag_merges]` with `OLD = "LISTED"` lines. With a list, lint flags an open task's tag not on it as `unlisted-tag` (advice). A variant of a listed tag (the same word ignoring case, `-` and `_`, or a stated merge) gets one fix: `hug task set ID --tag OLD=LISTED`. Any other tag gets two: `hug task tags add NAME`, or `hug task set ID --tag NAME=`, which removes it. A board with no list is not judged. `hug task tags` lists the board's tags and `hug task tags add NAME` adds one. `hug task set ID --tag` takes `NAME` (add), `OLD=NEW` (replace) or `OLD=` (remove); it is repeatable, and running it again changes nothing. MCP `task_update` set takes `tag` too. A lint finding may carry `fixes`, its alternative commands; text output prints the others as `or:` lines. The task field is still `labels`; showing tags on rows and `hug upgrade --tags` come next.

- TUI tag filter and grouping by tag (txjkrm step 2). The `label` filter is now `tag`: `: tag compiler` (or `f l`, then the tag) keeps the tasks tagged compiler, the chip and footer read `tag:compiler`, and the palette offers the board's tags. `g` cycles flat, group, epic and now tag (`: grouping tag`). By tag, each task sits under one heading: the first of its tags that hug.toml lists, in the list's order (the board's order of areas), else its own first tag, else `no tag`, so no row repeats. The help line reads `g group rows: flat, group, epic, tag (tag: first listed tag)`.

- One request for several tasks (ec6z6j, the non-visual part; marking rows in the TUI waits on rxr4z8). `hug task request ID1,ID2 "text"`, or `--task ID` (repeatable), and MCP `task_update` request with `ids`, write one request for the exact selection. The text is written once, verbatim, on the first task (its home), whose head names every target: `- STAMP request 3 by jhf (for a, b, c):`. Each other task gets a link with no copy of the text: `- STAMP request 1 by jhf (see a request 3):`. It is one commit, delivered once to the board coordinator; the message names the targets and gives one `hug task resolve ID N` line per target, also when it waits for the coordinator's next session. Each target resolves its own part, in any order, the home included. The home's History records `request 3 target b resolved by NAME`, and the last resolve adds `request 3 closed: all targets resolved`; only then is the receipt `answered`. Until then, `hug task show` and `hug task requests` print `targets: a resolved, b pending, c pending`, and the home stays listed. A link shows the home's text and targets. An unknown ID writes nothing: exit 2, `no task zzzzzz: nothing was written`, with the request on the known IDs as the fix.

## v0.7.67 - 2026-11-18

- A question to a person is asked, never waited on, and only of someone hug knows (agxqax, Jørgen on Statbus: five questions for him sat as waits, one asked of `jorgen`, so none was in his ASKED). On a board with hug.toml [people], `hug task wait` refuses a text that opens with `owner:` or a person's name (`jhf:`, `Jørgen:`), with `the owner's decision` (or answer, go-ahead, approval), or with `owner confirms ...`, and its fix is the ask that says it (`hug task ask ID --to jhf --check 4 "..."`); a person named in passing (`on Jørgen's machine`, `PR approved by jhf`) or an agent (`crab: ...`) is still a wait. `hug task ask --to` takes a person by any name: `jorgen`, `Jørgen`, `Jørgen H. Fjeld` or an `alias = ["..."]` in their [people] entry write `jhf`; a name that is nobody there and no agent on the board is refused, naming the people. Lint: new `wait-on-person`, and `unknown-person` on a person's other name now fixes with the ask to their short name. On a copy of Statbus's board it finds the 6 (cgtb4y, hmgadt, hzyejk, j2g6wd, mtw92d waits; ezp3h0 asked of jorgen) and nothing on hug's or sql_saga's; over 141 historical waits of hug and Statbus it flags 24, all questions to Jørgen.

- Sync with the same task changed in two clones (8zwy6r): notes, a different check ticked on each side, an answer and requests merge and both syncs succeed, as since the shared replay (798d91c8); now tested on a plain board, which on a13d7c74 stopped with `sync conflicts: ... (rebase aborted)`. When state was set on both sides, the board's state stays whole: the local move's node fields (`dropped_reason`, `dropped_at` of a drop) go to `## History` instead of staying in the front matter, where they linted broken `[stray-node-field]`; the local state is still in its note and the sync still prints `sync: ID state: kept the board's ...`.

- TUI header names the project (0sw0dd): `HUG · <project> · list` replaces `HUG TASKS · list`, in lists and in a task's breadcrumb. The project is the checkout's folder name, so two checkouts of one repository read differently (`hug`, `hug-testing`); `project = "NAME"` under `[board]` in hug.toml names it on every checkout. / search takes field terms beside words: `state:done` (also the old `status:done`), `type:bug`, `priority:`, `group:`, `tag:` (also `label:` until the CLI field is renamed, txjkrm), `assignee:`, `epic:`; `state:done memory` is the done tasks with the word memory. A term with any other field (`http://x`) stays a word.

- Sync recovers from an interrupted rebase it started itself (fcf4fg). hug marks each rebase it runs on the tasks branch and holds a lock while it runs; when a sync dies mid-rebase (as in Seid on 2026-11-16, which left `rebase-merge` holding only an autostash and failed every agent's write until someone ran git by hand), the next write, sync or background pass ends it under the board turn, puts the autostashed edits back, prints one `sync: ended an interrupted hug rebase ...` line and goes on. A rebase hug did not start (no marker, a marker from another rebase, a different head) still stops with `worktree busy` and its `git rebase --abort` fix; edits the rebase did not make are kept in `git stash list` first.

## v0.7.66 - 2026-11-18

- `hug task lint` stale-owner sees owners whose sessions are gone (9ahvgt). It used to say "no findings with code stale-owner" while 22 doing tasks on hug's board belonged to sessions jcode had reaped or closed hours earlier, because only a session file older than a day counted. Now a jcode session that says `"status":"Closed"` (ended, or reaped after 30 min idle) is gone an hour after its last write. The journal (`.journal.jsonl`) counts as a write. A name taken with `--as` by a session told "You are NAME" is matched to that session (`(kestrel was session calf)`). A name no session knows is gone once its task has been doing for a day. Sessions are read from `JCODE_HOME` and every jcode instance in the zsh registry, but only those that worked in this repository, since names repeat across instances. A person (`--model human`, or a hug.toml `[people]` name) is never judged. When a sessions folder exists but cannot be read, lint says so once with `fix: ls -ld DIR`. `hug task take` on a task whose owner is gone (the same test) is still refused, but its fix now takes the task over in one runnable line, `fix: hug task set ID --assignee ME && hug task take ID --as ME --model MODEL`. Before, it ended with `fix: hug task next` (mizaru on txjkrm). A live owner's task keeps `hug task next`.

- TUI messages and question captures (tz9z14): every message on the bottom line belongs to the screen that made it. Opening a task, another file or another view clears it, so `reloaded hug vX.Y.Z` from the overview no longer stays under a task (z82qsy did this for action results only). A screen capture a question shows (`--show`, an `.ans` file) now sits between dim rules under a dim label, `▸ NAME · SIZE · capture, as it was taken`, with runs of blank rows folded to one, so a captured overview no longer reads as the live one; Space in FILES still shows it exactly as taken.

- TUI task ids in text are Tab stops (0ga6m0). Every task id the detail draws is now a stop that Tab and h/l reach in reading order, and Enter opens it. Before, only ids in Links and dependencies were stops; now ids in a check, the asked question, the description sections, the finding, the answer, dependency notes, conditions, requests, Notes and History are stops too, marked where they stand. An id counts once per place it appears, and a `task:ID` already listed under Links is not a second stop. On a copy of hug's real board the slowest focus-ring build went from 38.3 ms to 6.9 ms, because a cached set of board ids and aliases screens out words that cannot be ids.

- Ticking the check a question is about answers the question (qsqhpe). When the person a question was asked of (`hug task ask --to NAME --check N`) ticks check N, with `hug task check ID N` (with or without evidence), `task_update` check over MCP or Space in `hug tui`, that tick is their answer. The task leaves asked for active, with one answer block in History: `answered asked (check N), by NAME, for ASKER` and the text `answered by ticking check N`. The asker sees it as it sees a typed answer, and it goes to the board coordinator like a typed answer (gmzd87). A tick by anyone else, or of another check, leaves the question open. From the other side, a ticked check cannot be asked about: `hug task ask --check N` on a ticked check is refused (exit 2, `check N is already ticked: ask about an open check, or add one with hug task set ID --accept ...`, with a fix naming the first open check, or `--accept` when every check is ticked). The TUI never draws a question on a ticked check (no `?` on its row, no `check N` in the overview): one asked before the tick shows as its own block, answered with `a`. `hug task help check`, `hug task help ask`, `hug task states` and the delivery text in AGENTS.md and MCP say so.

- Recall hook board lint (agh2h7): a checks-all-hold finding ("every check holds, but doing/waiting ...", fix `hug task done ID`) goes only to the task's own session, as a missing section does; when every assignee has gone by the rule `hug task lint`'s stale-owner uses (9ahvgt: the newest session in this repository closed over an hour ago or silent for a day, a "You are NAME" alias counted), the board's coordinator gets it instead ("Its owner NAME has no live session, so it is yours as coordinator"), and nobody else; on the live hug board the hook and stale-owner name the same 6 of 16 doing assignees as gone. Replayed on 2026-11-17 14:00 to 11-18 12:00 (hug, 618 sessions): 44w1ev's line no longer reached calf and crab while wyvern was live (both judged wrong twice); the six board4 sets are unchanged (217 lines, byte-identical).

- Recall hook (rk5q7r): at a break, the board's coordinator hears once a day how many open reflections are older than 3 days, with the command that reads them: "Task board (return): 22 open reflections are older than 3 days; read them grouped by the instruction they name: hug task reflections --by-instruction". No other session hears it, and it never takes the place of another board line. Replays: the six board4 sets and 2026-11-17 14:00 to 11-18 12:00 are byte-identical (no reflection there was 3 days old); with every reflection aged 4 days, one new line, crab's, at a break where nothing else was said.

- TUI detail is calmer where focus sits (kg07bt, Jørgen on 0gztsy): a focused section heading (ACCEPTANCE, DEPENDENCIES, LINKS, FILES, REQUESTS) is drawn like the others, bold accent, with `▸` before it and its keys dim after, no longer a filled block. A focused check asked of you, and a focused question that names no check, read as normal rows in their own colour, no fill and no bold; the `>` before them is drawn as the cursor, an underlined accent, the one mark of where you are. What has focus and what each key does are unchanged.

- A request or answer the coordinator had no live session for now reaches its next jcode session when it starts, once (bbxdd7). It waits in every known jcode home (`hug-inbox/pending/NAME/`), hug's `turn_start` hook delivers it and writes `delivered to NAME (SESSION)`, and History keeps a second session or home from delivering it again. A coordinator renamed before its next session gets it under the old name. A muninn/run test drives the jcode hook end to end: delivery at turn_start, acknowledgement at the next tool call.

- `hug task detach` no longer leaves a missing-file finding (bqfrda): a file cited before its "detached file:NAME" note is gone on purpose, and lint reports a missing cited file once however often it is cited (was twice after attach and detach).

- Lint no longer reads a quoted `.hug/tasks/ID/...` path of another board's task as a broken link (1phmre: w40cmk quotes Statbus's `.hug/tasks/37bryg/README.md`); only `task:REF/NAME` links to a task. A `task:` link to no task keeps `missing-task-ref`, and its fix is now `hug task note ID "task:REF/NAME (lost)"`, run without an editor (was `hug task edit ID`): a citation marked (lost) anywhere in the task settles every citation of it.

## v0.7.65 - 2026-11-18

- A waiting task with nothing left is asked to finish (bg1rd8). `hug task lint` reports `checks-all-hold` on a doing/waiting task whose every check is ticked or struck and whose every child is done, once the wait is over 2 hours old: "every check holds, but doing/waiting on landing slot for 25 hours: ...; wyvern: is it done?", fix `hug task done ID`. Before, a stale wait hid such a task (44w1ev sat a day). Not while an open dependency or board condition would refuse done, and not for `hug task ask --after` waits.

- TUI answer and request box (qpp30y): `a` and `r` draw the empty box with its label and cursor at once, not after the first key. Its cursor is `theme.cursor`, an underlined bold accent (`#00bfff` dark, `#006c9c` light) that blinks at 530 ms, instead of a steady reversed block. It is the only thing on screen that moves: the one-line inputs keep a steady cursor, and a closed box stops blinking.

- `hug task reflections` reads reflections the way they were written (2k68eg). The instruction quote opens only after a non-letter and closes only before one, so the apostrophe in AGENTS.md's or Jørgen's no longer starts a quote: 10 of the 28 instruction fields on hug's board were fragments such as `'s help says '`. `--by-instruction` groups open reflections by what they name (the hug command in the quote, else the quote, else a hug command in the text), the largest group first, so the three reports of `hug task check ID N` taking no evidence show as one group. A `hug task done` without `--reflect` now leaves one `Reflection (unanswered, DATE, WHO)` line, which `reflections` counts (`unanswered: N done without an answer: IDS`) and never lists as open; a later answer, or "nothing", takes its place.

- Dream starts at the beginning of your quiet stretch (vk9td0). hug counts the turns you type per hour of the week (168 buckets, last 4 weeks, seeded once from `hook.log`). Swarm DMs and harness notices are not counted. Once it holds a week, the daily pass waits for that day's longest quiet stretch, where an hour is quiet if it had a turn in at most a quarter of the weeks. Until then dream keeps the old rule of 30 minutes away. `hug mem dream --week` shows the histogram, the longest stretch and each day's start. `hug mem dream --status` names the next stretch, or how many of 7 days are still to learn. Dream items are still handed out at the next break, which after a night pass is your first message back. The rule follows the defrag scheduler in Jørgen's syncthing fork (`internal/activityhist`).

- Memory fixes leave a local trail (rjk44w): every forget (CLI, MCP, web, TUI) and every remember that names an old memory (`--reinforce`, or the new `--supersedes ID` / MCP `supersedes`) writes a row to a new `memory_fixes` table in muninn.db, with the session, harness, jcode instance, surface, an optional `--reason` (MCP `reason`), and whether recall showed that memory to the session first and how long before. `--supersedes` forgets nothing (forget the old one if it no longer holds), and naming the near-duplicate it corrects answers the duplicate question. `hug mem stats --fixes [--since DATE] [--json]` prints, per UTC day, recall blocks, fixes, fixes of a shown memory and of an unshown one, forget/reinforce/supersede, and forgets undone within 7 days, then per instance and the last 20 fixes. Recording never blocks the write and makes no model call. Recall reads nothing from it: the frozen recall4 replay is byte-identical. The schema change is additive only (`CREATE TABLE IF NOT EXISTS`).

- Background sync: a pass that cannot open the board (its checkout pruned, no remote) removes the pending marker its start wrote, so `hug task ls`'s sync state and waiters stop counting a pass that will never run (jj7jpz, CI 44230245084).

- TUI images in the file frame (2qndsd): Space on a PNG, JPEG or GIF in FILES opens it in the same frame as any other file, crumb (`HUG TASKS · list › ID › path · size · n of m`), note, rule, the image, rule, keys, instead of full screen until any key. iTerm2 and kitty (also inside tmux) draw it over the frame's rows, fitted to their height and width; elsewhere the frame holds one line, `image, 67 B: this terminal draws no images (iTerm2 and kitty do): Enter opens it`. `n` and `p` step between images and text files in that frame, and leaving an image repaints the screen once so no piece of it stays. `S` captures the frame as text, without the image bytes.

- `hug task check ID N "evidence"` ticks check N and notes `check N: evidence` in the same write, as the installed instructions promise (pw0t19); MCP `task_update` action `check` takes the same optional `text`. `hug task note` and `check` accept `--as NAME`. A wrong number of arguments on any task command names its usage line and ends `fix: hug task COMMAND --help` (was `fix: hug task help`).

## v0.7.64 - 2026-11-18

- Recall hook board lines (6fqhg9, rzfrgp): a hug command quoted inside another command's argument (a `--goal`, a note, a quoted lint line) no longer counts as run, so quoting `hug task take ID` does not make ID yours; `sh -c '...'` and `$(...)` still count. The "this looks like ID" take line no longer names a task you only opened with `hug task show`. The board4 judge now states that a missing-section or owner question is right only on the agent's own task; two judgings agree on 134 of 145 lines (was 7 of 15 on the lines that flipped). Replayed under it: six sets false 9 -> 7, right 106 -> 107; fresh hug false 4 -> 3 (muninn/docs/BOARD4.md).

- `hug task ask ID --to NAME` on a shipped task is no longer refused by the `shipped-not-done` finding that the ask settles (gpyqq9). A shipped task with every check ticked ("is it done?") can now be asked of its owner: the stage becomes asked and lint no longer reports it. Every other broken finding still holds the ask back, with its fix.

- Requests and answers reach the board coordinator by design (gmzd87). When a person writes `hug task request` or `hug task answer` (also `task_update` request/answer over MCP, and `r`/`a` in `hug tui`, all through one function), hug sends it at once to the newest live jcode session named by `hug.toml [board] coordinator`. It uses the jcode daemon's own `notify_session` request: an idle session starts a turn, and a busy one gets it as a soft interrupt at its next step. The message carries who wrote it, the task, the text verbatim, for an answer the question and who asked, and the command that closes it (`hug task resolve ID N "what changed"`). Receipt lives in History, each line written by the side that saw the step. `request N delivered to crab (SESSION)` or `not delivered: REASON` comes from the writer, using the daemon's reply. `acknowledged by crab` comes from hug's hook inside crab's own session once the message is in its transcript, never from saving alone. `in progress by crab: WRITE` is crab's first write on the task after that, and `answered` is resolve (for an answer, the asker's next write). `hug task requests` prints `receipt: STATE` per request, show/MCP give `request.receipt`, and the TUI's REQUESTS label shows it. With no coordinator, no live session, or a Claude Code/Codex board, a request stays `pending, not delivered: REASON` and still comes first in `hug task next`. Nothing polls. The AGENTS.md section from `hug setup` and the `task_requests`/`task_update` descriptions carry the same text (`cli.DeliveryFlow`), and a test drives every claim in it.

## v0.7.63 - 2026-11-18

- Recall hook board lint (4vxqp4): a missing Purpose or Principle no longer goes to a session whose message only mentions the task: quoted (a prompt or output it quotes), as a dependency ("depends on n8zmjw"), or as a task not to start. A task the session owns, acted on (take, check, note, set, edit), or its message gives as the work still gets it. Reading another session's doing task with `hug task show` is not acting on it. On the six board4 replay sets (blind judge, muninn/docs/BOARD4.md), false board lines fell from 12 to 8 and right lines rose from 101 to 104; re-judged with the corrected judge prompt (6fqhg9, two judgings agreeing), the shipped rule's sets read 115 lines, 106 right, 9 false. Fresh sessions kept their right lint lines (the same count before and after).
- `hug tui`: the `/` search and the `:` palette keep a history, like a shell (xfv9pw). In an empty prompt Up recalls the last entry, Up again goes further back, Down comes forward and past the newest is the empty prompt; Enter runs it. A recalled entry that is edited becomes a new entry; a repeat of the newest is kept once. A find in a task or file recalls the same searches. Once text is typed, Up/Down pick rows, matches and completions as before; ctrl-n/p never recall. The history is per board, in `<git-common-dir>/huginn/tui-history.json` beside the task cache (200 entries per list), never on the task branch.
- TUI file viewer (z82qsy): a shown file is all the screen holds. The crumb names it (`HUG TASKS · list › ID › path · size · n of m`), the note it was attached with follows dim (none, no line), then a full-width rule, the file, a full-width rule, and outside the frame the message line and the keys. The task's chips, dates, lint and title no longer show above a file, so a screenshot's own lines read as inside the frame. An action's result now reads as done, with the id (`took ID`, `marked done ID`, `answered ID`, `parked ID`, `gave back ID`, ...), not as the command (`answer vzghj8`), and it clears once you open another task, a file or another view, so it never shows under something it is not about.

## v0.7.62 - 2026-11-18

- The TUI sort picker (`s`) names the default order (nch9d4): `r  rank` is a row, "board order, the default: moves work only in it", and `r` goes back to it at once from any sort, clearing every field. The picker shows the order in force (`now: priority ↓`, or `now: rank (board order)`) apart from the one being built (`new: type · updated ↓`, or `new: nothing picked yet, Enter or r gives rank`), so an empty draft no longer reads as `sort: rank` while the rows are sorted by priority. With no column marked, the `c  current column` row is dim as a whole, since c cannot be picked then.

## v0.7.61 - 2026-11-18

- Project memories use branch `hug/memory` at `.hug/memory/` (w40cmk). `hug upgrade` previews the old `muninn-notes` branch and `.muninn-notes/` checkout move under this board's layout, and `hug upgrade --apply` moves them without changing the memory commit, JSONL bytes or this machine's native store/hooks/MCP configs. Linked worktrees share the main checkout. Ordinary use refuses detected old layouts instead of opening an empty replacement. The shared branch-name migration checks destination, refs, ownership, dirty state and remote reachability before changing anything, rolls back failed local moves and rejected pushes, and renames remote refs atomically with leases. A lost acknowledgement is verified against actual remote refs; if both acknowledgement and probe fail, the error distinguishes verified local restoration from an UNKNOWN remote outcome and gives a nonmutating ref check before retry. Retry never rewinds an advanced remote. Old data known only through a remote-tracking ref is explicitly attached through a quoted repair command, then previewed, never implicitly bootstrapped or discarded. Memory JSONL retains its existing merger, separate from the task resolver.
- Board layout 3 (w40cmk): every task lives at `C/ID.md` (C its id's first character) and keeps that name for good; its rank and group are `rank:` and `group:` lines in the file, its files are in `C/ID/`. A move (`hug task move`, rank or group) changes those two lines and nothing else, no rename and no `updated:` bump, so `git log --follow` and every link to a task file stay right. `hug upgrade --apply` moves a board in one commit (hug's own 163 tasks: 233 renames plus hug.toml; ls, next, lint and the TUI's first screen read the same before and after). Until a board is moved, this hug refuses to write it, with `fix: hug upgrade`. Old file names still resolve as refs, and a differing old bare slug is retained in `aliases:`. A clone that has unpushed commits from before the move is not rebased: sync stops with `sync stopped: the remote board is layout 3, this clone's N unpushed commits are layout 2; nothing was rebased, local commits are kept` and `fix: hug upgrade`, and `hug upgrade --apply` replays those commits onto the moved board one by one, each with its own message and author (a rank move becomes a `rank:` line). Notes, History, new requests and new checks from both sides are kept. Explicit times compare actual instants; untimed prose keeps deterministic board-before-local order without inventing chronology. A value both sides changed (a state, a priority, a section's text) keeps the board's, puts this clone's in a note on the task (`kestrel set state doing here at T (commit C "msg"); the board had done; kept done`), and prints one line for it. Competing resolutions keep the board's canonical resolution and retain this clone's verbatim resolver, time and text in a labelled note linked to the request's stable identity. Conflicting attachment and config bytes keep the board's active path and save this clone's exact original bytes and mode at `.local-FULLCOMMIT`, naming both paths. Ordinary local migration works offline; only known cross-layout catch-up fetches. An unreadable file, a differing recovery collision, or an edited task deleted remotely stops safely rather than discarding or resurrecting content. Replay happens in a private worktree before the finished result is installed, so a failure leaves HEAD and all local commits untouched and names the commit and original file. Replay uses each first-parent delta, including merge-only conflict-resolution edits, once. After migration, ordinary foreground and background sync use that same resolver for divergent changes: independent same-task appends reach both clones once, competing single values retain the board's and keep the local text visibly in a note, with one summary line per value only after the complete replay succeeds.

## v0.7.60 - 2026-11-18

- Background sync's `Busy` observation checks the pending child marker before the queue and run locks (rt80x4). A deterministic real-child test reproduced a false-idle handoff in 10 of 10 runs: a child could take the queue and remove its pending marker between observations, before its pass had run. The pending-first check closes that demonstrated window. The five-second expiry used to retry a dead startup is unchanged. The slow-child test now retains phase and state diagnostics if its remote-head assertion fails. This demonstrates and fixes an admissible race, not the established cause of the earlier release failure.
- Recovery release after v0.7.59 failed its test step before build or publication. The v0.7.59 tag is retained unchanged; this version also contains the faster-forget changes described below. Layout 3 is not included.

## v0.7.59 - 2026-11-18

- `hug mem forget` updates the memories it changed instead of running two full index passes (4vd1mz), including a batch of ids. Concept adjacency loads and writes only for the changed frontier, neighbor selection keeps a bounded top list, and a successful save is not read again unless another writer changed the file. On a 30,794-unit store copy, four paired runs after preparation fell from 3.19-4.26 s (median 3.415 s) to 0.81-1.07 s (median 0.920 s), with new-binary max RSS 218-230 MB. Reading the database before each run gave 2.48-3.06 s (median 2.545 s) before and 0.61-0.91 s (median 0.645 s) after, with new-binary max RSS 215-226 MB. MB are decimal. Seven of eight new-binary samples were below one second, with a 1.07 s tail: the goal of well under one second on every run is not achieved. These measurements did not flush the OS page cache and exclude preparation and one-time migration costs. The old whole-graph gob and quantized vectors move into narrow tables once on first use. Graph conversion is inside the writer's transaction, needs no upgrade command, and leaves one committed receipt in `hook.log` and `hug mem stats`; `hug mem index` reports it, and `hug mem upgrade --apply` can do it ahead of a hook. A rolled-back pass leaves no success receipt. Production Louvain traversal remains in Go map order, with no sorting added. Across the migration, all 277 replayed responses matched after excluding only `latency_ms` and `response.elapsed`. This is migration equality, not a recall-quality gain claim.

## v0.7.58 - 2026-11-18

- `hug tui`: showing a `.md` or `.markdown` file formats it with the task detail's quiet Markdown renderer (tmz060): accent headings, blue-grey inline code and code blocks, and lists, wrapped to the pane. `M` switches that file between formatted text and raw source without rereading or writing it. Other file types stay plain text, and the binary and 1 MiB limits still apply. Controls are escaped before Markdown is rendered, so a file cannot clear the terminal or set its clipboard. Formatting runs off the UI thread with a spinner, including large files; a late result from a file you left, or an old pane width, cannot replace the page. `/` and `n`/`N` find the text actually shown, and an existing find is recomputed when `M` changes the view.

- Background sync records its progress before waits in `.git/hug/sync/hug-tasks.log` (6ep7y2): queue taken, settling finished, run lock taken, fetch, board turn, push and deduction, each with a timestamp and pid. A stalled pass can now be located even when it never finishes. New phase lines contain status flags rather than full errors or remote URLs. Sync tests report the run lock independently of the queue when they time out, and retain the phase log in failed-test output before temporary files are removed. A subprocess regression test checks that output without waiting for a real timeout. This adds diagnostics, not a claimed fix for the Windows stall in CI 44237364634.

## v0.7.57 - 2026-11-18

- `hug task attach` no longer refuses a file over `sk-` inside a word (4c7327). On 2026-11-18 a seid report was refused over the file name `task-900-task979-ownership-reconciliation-2026-08-17.md` (`credential-shaped text near sk-900...`). A key now has to start at a word boundary, the rule hug's memory check and the CI secrets job already used, and real keys after `=`, `(` or a quote are still refused. A test now runs the CI gate script itself, so the three checks stay on one rule.
- `hug mem upgrade` records the paths and commands every memory names, the one pass tool-call recall needs (n7jbmx): the preview says `memory: would record the paths and commands memories name (tool-call recall)`, `--apply` does it, so it rarely lands in a hook. `hug mem index` does it too and says `anchors recorded for N memories (once)`. Wherever it runs, `hook.log` gets one line.
- Tool-call recall, off by default (n7jbmx). With `"tool_recall": true` in config.json, jcode's post_tool_feedback hook adds at most 2 memories to a tool result. They must be rules, facts or preferences that name the file, folder or path the call touches and embed close to the call, and each is shown once per session. Indexing now records the paths, file names and commands each memory names (once, 2.2 s on a 30k-memory store). On 300 replayed tool calls of 2026-11-16..18, judged blind: 10.7 useful and 9.0 noise memories per 100 calls, against 57.3 and 135.3 for message recall on the same calls. The hook's p95 was 150 ms on a copy of the live store at load 15. It stays off until fresh calls from 2026-11-19..20 pass the same bar (muninn/docs/RECALL-TOOL.md).
- `hug tui`: / in a task, or in a file it shows, finds text on that page, as in less (4s3g5q, Jørgen 23:29). It no longer runs a task search that lands you back on the task you were reading. Every match is tinted, including a match that a wrap splits across two lines. The first match at or after the top of the page scrolls into view, and the footer reads `match 2 of 5 · n next · N previous · Esc clear`. n and N step through the matches and wrap around. Esc clears the tints and leaves the page where it was, and u goes up. Case is smart, as in vim: all lower case ignores case. With no match the footer reads `0 matches in ID · Enter searches all tasks`, and Enter runs the task search. A find is never a list filter: after u the list shows every task. In the list, board and overview, / still finds tasks. A hidden task's message names `vl`, not the old i.
- `hug tui`: a column that every task of a section shares moves into the section's heading (1bbe96, Jørgen 00:11). `IN PROGRESS · assigned to [13] · all active · all feature` draws no STAGE or TYPE column, and the title gets the width. This applies to stage, type, priority and owner in the overview, each value in its own colour. The list says it after TITLE in its column header. It is decided on every task of the section after filters, never on the rows on screen, so scrolling cannot make a column come or go. A section of one task keeps its columns. H/L skip a hidden column, and o (and sc) never sort by one: a marker left on it stands on the next drawn column.
## v0.7.56 - 2026-11-18

- `hug tui`: the line under the view line reads `filter: none · sort: rank` (ahejza), with f and s marked, and shows the chips and the order once set. The order no longer sits in the top line. s opens the sort picker, which looks like the f filter picker: each field letter has a hint, picks chain as "then by", the same letter flips, ⌫ drops the last, Enter applies and Esc keeps the order. In the picker, c is the marked column, the same as o, and created moves to d. The digit quick filters 1-4 are gone (`: todo`, `: doing` … remain), and s no longer opens `: state` (`: state` still does). Help lists f and s with their picker keys.
- `go test ./...` fails on a leftover merge conflict marker in any tracked text file (55a7xx): `<<<<<<<`, `|||||||` or `>>>>>>>` at a line start, and `=======` in a file that has one of those. It names the file and line and ends with a `fix:` line. Twice on 2026-11-18 a rebase left `||||||| parent of ...` in CHANGELOG.md on main. The test makes one `git ls-files` call and takes 0.07 s.
- `hug upgrade --apply` changes only this board; this machine's files wait for `hug upgrade --apply --machine` (f5vx4x). On 2026-11-18 an upgrade run in a scratch clone to test a board migration also rewrote the hook in all six of Jørgen's live jcode configs, a change still waiting for his yes. The preview now prints two headings, `this board (PATH):` with layout and tasks, and `this machine (hook and MCP configs in ~/.jcode, ~/.claude, ~/.codex; the memory store):` with variables and memory, and ends `next: hug upgrade --apply` then `then: hug upgrade --apply --machine`. After `--apply`, machine changes still pending are listed as `would:` and the command exits 5 with `fix: hug upgrade --apply --machine`, so a script never reads half an upgrade as done. `--apply --machine` does both, each machine file backed up as before. `--machine` without `--apply` is refused with that fix.
- `hug mem dream` runs by itself without `hug mem serve` (h00cs2). On Jørgen's machine it had never run (serve never ran; the dry run on 2026-11-18 would retire 3 duplicates and queue 111 items). When a pass is due (daily), the capture hook starts a waiter. It runs the pass once you have been away 30 minutes and the 5-minute load is below 120, and gives up after 12 hours, saying why in `hook.log`. A waiter that slept through an upgrade hands the pass to the installed hug. Every pass leaves one line naming its undo receipt in `hug mem stats` (`"dream"`), the TUI's Needs a look pane and `hook.log`. `hug mem dream --status` and the `--dry-run` header say when it last ran, or never.
- `hug tui` picks views with the v prefix (qh9ep1). Line 2 reads `view: overview  list  board  !lint`, with v and each view's letter marked, and vo, vl, vb and v! switch views from a list or a task. Bare i, b and ! no longer switch views. While v waits, the view line lights up and the footer reads `v: o overview · l list · b board · ! lint · Esc cancel`. Esc or an unknown key cancels and changes nothing. The state counts moved onto the view line, right-aligned after a dim `│`, and drop from the right when the line is tight. The old counts line is gone, so lists show one row more. Help lists `v o`, `v l`, `v b` and `v !` as two-key rows, and its find matches `vo`.

## v0.7.55 - 2026-11-18

- hug refuses a board checkout that belongs to another repository (ygay9c). A copied or moved repo (cp -R, an APFS clone) keeps its `.hug/tasks` link to the original, so hug in the copy read and committed the original's board: wyvern's bench copy put 37 notes there. Now every command stops before it reads or writes: `open: the board checkout ORIG/.hug/tasks belongs to another repository: its .git names ORIG/.git/worktrees/tasks, outside this repository's COPY/.git ...; hug writes nothing to it`, then `fix: git -C COPY worktree repair COPY/.hug/tasks`, which gives the copy its own board and leaves the original's alone. The check reads one file and starts no git process.
- Background sync no longer drops a pass now and then (mmm8c8). Checking whether a syncer is queued (`hug task ls`, every write's nudge) takes the queue lock for a moment, and a syncer starting in that moment took the check for a queued syncer and exited, so the commit it was started for waited for the next write to be pushed. macOS CI saw it once (`settled returned before the pass pushed`); a stress test lost 4 to 6 of 300 syncers on every run. A refused syncer now waits for any check to finish and tries once more, so only a real queued syncer turns it away; the stress test loses 0 of 300 in 10 of 10 runs.
- `hug tui` has a request box (hbgybn check 4): `r` in a task, or on its row, opens a box under a REQUESTS heading for asking the agents for a change in your own words. Enter sends, Alt-Enter adds a line, and a paste keeps its lines. The row shows `req N` while requests are open. The task lists each request with who sent it, when, open or resolved, its text verbatim, and the account once resolved. `r` no longer refreshes, since the board updates by itself. In the task's key bar, `S screen` and `E edit files` now sit with the other keys that write, so a narrow bar cuts navigation first.
- A task can wait for a date (z2vmte, Jørgen 02:28: "waiting for time to pass is a sensible state and when the time has passed the system brings it back"). `hug task wait ID --until 2026-11-24 "why"` parks it in WAITING (`· until 2026-11-24`); on the first hug read that day (ls, next, show, the TUI, MCP), hug ends the wait itself in one commit (`hug task wake: ID (the date came)`, one History line), and the task is doing/active again, first in its owner's `hug task next --mine` until they write on it. `hug task ask ID --to NAME --after 2026-11-24 "question"` waits the same way and asks the question that day, verbatim with its `--check`; before the date it is in nobody's ASKED. A date that has come, or is no YYYY-MM-DD, is refused with the fix. MCP: `task_update` wait takes `until`, ask takes `ask_after`.
- hug mem: a forget that lands while a background project sync pushes stays forgotten; the sync no longer marks the forgotten memory as matching the pushed (still active) line, which the next pass read back over it. A project memory's short id is final when remember prints it (no more yx7vxv becoming erf4tk after sync), and forget and remember read the store back and fail with a fix: line if another writer undid them (tn8bmn).
- A `HUG_*` variable hug does not know stops the command before it does anything (a0p5kt): it exits 2, names the variable and the nearest real one, and the `fix:` line unsets it and sets that one, e.g. `hug mem forget: not a hug variable: HUG_NO_SYNC (nearest: HUG_SYNC)` / `fix: unset HUG_NO_SYNC; export HUG_SYNC=off`. A misspelt safety switch used to be ignored: on 2026-11-18 a benchmark set `HUG_NO_SYNC=1` against a store copy and its 11 forgets synced to the project's notes branch (repaired by hand). `hug help` and `hug version` still answer; a harness hook (`hug mem hook`, `hug mem capture --hook`) does nothing, writes the same problem and fix as one line in the hook log, and exits 0, so the harness never breaks. `hug help` now lists every variable a person sets, one line each. The known list lives in one place, and a test fails when the repository names a `HUG_` variable that is not on it.

## v0.7.54 - 2026-11-18

- `hug mcp` serves every request with the hug installed now (mbdfzs). Before it passes on a request, it checks the hug file the app started; when an upgrade has replaced it, it waits until no request is running (up to 30 s), then on macOS and Linux it execs the new hug on the same process and connection. The new hug replays the client's initialize and serves the held request, so the app sees no disconnect, and each tool result names the hug that served it in `_meta` (`hug/version`). On Windows, which has no exec, it answers each request read so far with an error that says to run it again, then exits so the app starts the installed hug. A hug older than this one is never exec'ed (it fails `hug mcp --can-resume`); the old server serves on and logs `fix: restart the app`. Servers started before this release do not have it: restart the app once.
- Lint judges open tasks only (t01kqm, Jørgen 2026-11-18: "I don't think linting should show the done tasks"). Done and dropped tasks are history: `hug task lint`, the TUI LINT section and the header counts neither show nor count their findings, broken or advice. The "N advice findings on closed tasks hidden" line, `hug task lint --all` and the JSON `hidden` and `hidden_codes` fields are gone. `hug task lint ID` on a closed task prints `ID is done: lint judges open tasks only`. A task is checked when it closes (done refuses an open check), so the `done-unchecked` code is gone too. A file hug cannot read as a task still shows, since nothing says it is closed. On Statbus's board, `hug task lint --summary` goes from 446 findings (314 broken) plus 170 hidden to 156 findings (24 broken) and no hidden line. A bounded list ends with `every one: hug task lint --json`.
- `hug tui` colours have one meaning each (zhvkmj, Jørgen 02:32: waiting and lint should not share a colour). Amber is only what waits on you: the ASKED title, `? N for you`, the `[asked]` badge, the question and the stage word of a question to you, the confirm bar. Red is only what is wrong: broken lint's `!`, the LINT title and the detail's `⚠` lines, depends, a picture that cannot be read. A wait on a thing (CI, a date), a question asked of someone else, the WAITING title and advice-only lint are dim. Types and priorities move off both: high is khaki, critical magenta (priority is no problem), bug pink. The table is in header-spec.md 'Colours', and a test holds the palette to it.

## v0.7.53 - 2026-11-18

- `hug tui`: what a task asks you shows once (0gztsy, 41hhgn). The overview opens with `ASKED · for you [N]`, above IN PROGRESS: every task asked of you, oldest question first, each row its title; only the focused row adds `└─ asked: check 9 · <question> · nautilus`. WAITING keeps waits on a thing and questions asked of others, and `? N for you` is the ASKED count. An empty section is its title line alone, so six sections fit 80x24. Opened, such a task's header says the stage in one badge (`[asked]`, `[design]`, `[review]`) and no stage line. A question about check N is drawn under that check, which carries `?` (`> ? ☐ 9. ...`), and the task opens with focus on it, so Space ticks and `a` answers. A question about no check is one block at the top of the details, styled like a check row, whole and wrapped, never cut, focused on open. The answer box is a textarea: Enter sends, Alt-Enter (or ctrl-j) starts a new line, a paste keeps its lines (CRLF too), and it grows up to half the screen. The asker's notice prints every line of the answer.
- `hug tui`: a task's detail no longer shows the list's column hint (`H/L column · order by owner (▲)`) above its footer (qtj177, Jørgen 02:31). The hint is drawn from the marked column on the rows only, while `H`, `L` or `o` was the last key, instead of being kept as a footer message that followed into the task. The file viewer names `j/k scroll` only when the file is longer than the screen. A test now presses every key each key bar names, in every place (list, overview, board, lint, a task in each focus, a file, each prompt), and fails if one does nothing there.
- `hug tui`: in a text field every printable key is text, `?` too (t64v7d, Jørgen 2026-11-18 01:52: the `?` ending his question opened help). In the answer, wait, strike, drop and new-title prompts, the filter's text, `/` find, the `:` palette and `#` jump, help is `F1`, which the footer names (`F1 help`); help opens over the field and `Esc` or `F1` returns to it with the text intact. Outside text, and in the sort builder and the filter's field chooser, `?` is help as before.
- On jcode, recall no longer goes into your input box (z9q42h). Before, `hug mem hook jcode` delivered the block with `jcode transcript --mode send`, which landed in the composer while you typed and showed as `[transcription]` messages that were not yours. Now `turn_start` computes the block and parks it for the turn, keyed by the id of the message that started it. `post_tool_feedback` prints it into the turn's first successful tool result, once, and `turn_end` drops it if no tool call took it. A block is never shown in a later turn: one parked for a message that is no longer the latest, or a turn that has answered, is dropped. A turn without a tool call gets no block (the agent can still `hug mem search`). A tool call with nothing parked costs one file check. `hug mem install jcode` puts the hook on all three keys next to your other hooks, including multi-line arrays. `hug mem upgrade` (and so `hug upgrade`) previews the move for installs on the old hook (`memory: would deliver jcode[NAME] recall in a tool result, not the input box: ...`, exit 5), and `--apply` makes it with a backup.
- One stage at a time: `hug task wait`, `ask`, `review` and `design` take the other stages' fields off the task (to History), so a wait on an asked task no longer keeps `asked_*`; `hug task set ID --state STATE` on a task already in STATE now settles a task holding two stages, and `hug task lint` names it as stage-disagrees with that fix (3nhp67, s6ff5k).
- `hug upgrade` moves a wait on a person (`waiting_for`) to `asked` only when it asks something: a `?`, a check of the task named, or a request in its first clause (approve, answer, confirm, decide, review, look, verify ..., also as `confirms`, `reviews`, `verifies`: "owner confirms time frames on Norway" asks the owner). Any other wait, such as a park, stays a wait. Its `waiting_for` goes, History says so, and the preview lists each one with the `hug task ask` that would make it a question. v0.7.52 moved every one: on hug's own board, the park "parked per crab ruling, no fourth arm" became a question for crab (41hhgn).
- A person is never handed a broken task (wdkqzx, Jørgen 23:51). `hug task ask ID --to NAME`, `review --by NAME` and `design --for NAME` (CLI and MCP) refuse with exit 2 while the task's own file has a broken finding, and write nothing: `hug task ask: 72fkzy is not ready to hand to jhf: 1 broken finding: [missing-goal] missing Goal`, then `fix: hug task set 72fkzy --goal "..."`. Once the finding is fixed, the same command goes through. A design question is not held back by a missing Goal or acceptance, since its answer is often what fills them. A wait on a thing (`hug task wait ID "CI run 123"`) is never held back. An ask about the one open check of a shipped task (`--check 9` on 6ephqk) is not held back by `shipped-not-done`, because the ask is that question.
- A git process that dies of a signal (or, on Windows, an exception) is reported as such: `the git process died before it finished (... signal: segmentation fault): this is no answer about the board; run it again`, with a fix that re-runs it. If it left `index.lock`, the message names the lock and the fix removes it first (3z65k1). The SIGSEGVs seen on 2026-11-17 were Go's own bug in -race test binaries on macOS (golang/go#79804): the forked child died before it ran git. hug now builds with `toolchain go1.26.11`, which has the fix. Release binaries were never affected.

## v0.7.52 - 2026-11-18

- Every hug task write ends with that task's own lint, so the agent that writes a task sees what is wrong with it right then, not the person it later asks (wdkqzx, Jørgen 23:51). check, strike, promote, note, attach, detach, dep, wait, resume, review, design and answer now print the block that show, take, new and set already printed: `lint: N findings`, one `line L: [CODE] ...` per finding, then one `fix:` line. A clean task prints nothing extra. `--json` and MCP `task_update` replies carry it as `lint`. done and drop print none. `shipped-not-done` no longer offers a fix hug refuses. With checks still open it says `... (its note says so) and check 9 is open; nautilus: does it hold, or strike it?` with `fix: hug task check 6ephqk 9`. Before, the fix was `hug task done 6ephqk`, which done refused because check 9 was unticked. With every check ticked or struck, the fix is still `hug task done ID`. A task whose stage already says why it is not done (doing/waiting, asked, review) gets no `shipped-not-done` at all; doing/active and todo still do. The task cache is rebuilt once (schema 21).
- `hug tui` keys read the same everywhere (e3sevr). `h`/`l` and `Tab`/`Shift-Tab` are one key pair: in the lists they change section, in a task they step one focus ring in reading order (the parent and the stage's task id, the task itself, its checks, each dependency, child, link and file, the ids in notes); `Enter` opens the id under focus. `H`/`L` move a column marker in list, overview and board: `>` stands before the marked cell on the cursor row, the column is highlighted and the header carries no marker; `o` orders by it. `J`/`K` page on rows as in a task; moving a task is `m` (grab), then `j`/`k` and `Enter`. On the task itself the footer lists the keys its state allows (`j/k` scroll, `e` edit, `t` take, `d` done, `w` wait, `x` drop, `y` yank) and each works from there; `w` asks what the task waits on, `T` is the type palette. A task is drawn in named bands (header-spec.md): the breadcrumb `HUG TASKS · list › <parents> › <id>` with `? N for you` on the right, the context (badges, dates, the stage's line), a dim rule, the bold title, a dim rule, then the details; the view line, counts and filter line are not drawn there. Column 1 holds only the pointer, grab or yank mark and the scroll arrows; the lint mark `!` has its own cell before the id, and `?` is gone from the rows. An empty section draws no column header. The footer says `h/l Tab pane` and `H/L o column/order`. Footers, key bars and status lines mark a letter key inside its word instead of repeating it (Jørgen: "*n*ext, not a repeat but a highlight"): `edit · take · done`, with the letter in the key colour and underlined; an upper-case key marks its letter in upper case so Shift shows (`New`, `Screen`, `Paste above`, `Edit files`); a combined hint is split so each key marks its own word (`H/L column · order`, `find · # id`); keys whose letter is not in the word keep their label (`Enter`, `Esc`, `Space`, `j/k`, `x drop`). Neighbouring hints that share their last word are one item, the earlier ones ending in `-` and joined by `, `: the file viewer reads `next-, previous file · Enter edit`.

- Requests (hbgybn). A person writes what they want changed on a task in their own words: `hug task request ID "..."`, or `-` for stdin. It is kept verbatim under `## Requests` with who and when, and numbered per task. It does not change the task's stage. An agent turns it into changes to the ticket and closes it with `hug task resolve ID N "what changed"`; the account is kept verbatim under the request. `hug task requests` lists the open ones on the board, each with its resolve command. An open request is the first thing `hug task next` prints for whoever it routes to. The recall hook tells that session once (`Task board: jhf asks on ID: "..." (request 1). Act on it, then: hug task resolve ID 1 "what changed"`). It routes to the task's assignee. On a task nobody holds, it goes to the board's coordinator, set with `hug task coordinator NAME` (hug.toml `[board]`, listed by `hug task setup`). With no coordinator, every session hears it. MCP: `task_update` actions `request` and `resolve`, and `task_requests`.
- After a person answers a question, the asker's first write on the task is recorded under the answer (`nautilus read the answer: hug task note ID "..."`, and `outcome` in `show --json`). The board's coordinator hears it once from the recall hook (41hhgn).
- A question to a person is now its own doing stage, `asked`, set with `hug task ask ID --to NAME [--check N] [--show FILE] "question"` (MCP `task_update` action `ask`). The question is kept verbatim, line breaks too. `hug task wait` is for things with no person to answer: `--on NAME` is refused with a fix that runs `hug task ask`. Answers may span lines (`hug task answer ID -` reads stdin) and go to History as one block, the question quoted with `> ` and the answer indented. `hug upgrade --apply` moves each wait on a person to `asked`, and a leading `check N:` becomes `asked_check`. Until then, `hug task lint` reports a leftover `waiting_for:` as old-layout, with the fix `hug upgrade`. `hug task show --json` and MCP `task_show` put each stage's own fields in an object named after the stage, next to `stage` (`"asked": {"what", "for", "check", "since", "by"}`, and likewise for `waiting`, `design`, `review` and `deferred`). The flat `fields` map no longer repeats them (41hhgn).

## v0.7.51 - 2026-11-18

- `hug tui` rows say where a task belongs, with no extra line (kx2ndm). A dim cell before the text names its group and epic: `later·↳gem59b Launch posts`. The overview footer explains `↳`. g (or `: grouping`) cycles the rows flat, by group, then by epic, and the header says `grouped by epic`. gg and G are gone (Jørgen: "never used it, vi specific"): top and bottom are `<` `>` Home End, in rows, the detail, help and a grab. Each value gets a heading with its count (`▾ later  [3]`). Space or Enter on a heading folds it to `▸ later  [3]`, and the count stays. No group is special and nothing starts folded. A task you jump or find to opens its heading. Actions on a heading are refused, not guessed.

- `hug tui` file viewer: the footer spells out `n next file · p previous file` instead of `n/p file` (scrxak, Jørgen: nobody guesses n/p).
- `hug task help` lists every command, grouped on five lines (work, people, shape, find, repo) under a dozen common examples, so it still fits on one screen. 16 were missing, among them `attach`, `detach`, `wait`, `answer`, `review`, `design`, `promote` and `upgrade`, and `hug task help attach` and `help detach` printed no usage. `hug task help upgrade` now names `--apply` instead of the removed `--dry-run`.
- In `hug tui`, `/` followed by Enter with nothing typed no longer reports "found ID" for the task under the cursor. It says nothing and leaves the cursor where it was.

- When git crashes while hug checks whether the task branch has its first commit yet, the error names the git call that crashed and how it died (`show-ref --verify --quiet refs/heads/hug/tasks: signal: segmentation fault`), with a `fix:` line that re-runs it (xv39b9). Before, it showed `rev-parse --verify HEAD: fatal: Needed a single revision`, which reads as a broken repository.

## v0.7.50 - 2026-11-17

- The background task sync (`hug task sync --background-pass`, started by every write) now runs niced, with bounded parallelism, as `hug mem`'s background commands do; its git calls inherit the lower priority (b6jgpn). Before, it ran at full priority. Each pass's line in the sync log ends with the priority it ran at (`nice 10`, or `class below-normal` on Windows). `HUG_FULL_SPEED=1` keeps full priority.

## v0.7.49 - 2026-11-17

- A memory captured in a repository project exists once on this machine, so `hug mem forget ID` retires it fully (5sc5rw). The project's notes keep each memory with its id, and before, every sync read this machine's own captures back from the notes as new `imp_` memories: same scope, same text, origin `repo:SCOPE/cap_ID`. On Jørgen's machine 2651 memories had such a copy. Search showed one of the two, so after a forget the other took its place: `hug mem forget xgxqs6` left `49ckwr` active, and search still returned it first. Now sync knows a note row as the memory it came from and updates that one. `hug mem forget` also retires any copy from before. `hug mem upgrade` folds the copies already in the store: it keeps this machine's memory and takes the copy's state and text when the copy is newer, along with the higher strength. It previews first (`memory: would fold 2651 copies of this machine's own memories in project:...`, exit 5), and `--apply` writes a backup (`memories.json.bak-upgrade-<time>`) before it folds and reindexes. `hug upgrade` runs it as its `memory:` part.
- `hug setup` no longer loses what it remembered when two hug commands write it at once, or on Windows while another reads it (557s7n). Each write has a temp file of its own and replaces the old one the way task files are replaced; reads let a writer replace the file under them. When a check still cannot be written, setup says `hug setup: could not remember this check (...)` once, with a `fix:` line that removes that one file; before, the failure was silent and every setup ran the slow check again.
- `hug setup` stays warm across hug releases, and says when an import only adds fields (3mavpt, follow-up). The remembered backlog answer is now keyed on the importer's own version (`importer.ConverterVersion`, pinned by a test against the converter's output) and the board layout, not on the hug binary, so an upgrade that leaves the importer alone no longer makes the next setup cold. A cold run prints its progress on stderr once a second: `hug setup: comparing 995 of 2494 backlog files`. When every update only adds frontmatter fields the board copies lack, setup and `--cleanup` say so. On Seid that is `every one of the 282 updates only adds fields the board copies lack (parent: on 282); nothing already on the board changes or goes`, and the fix becomes `hug task import backlog .backlog (only adds those fields)`. On a copy of Seid, that import changed only those 282 `parent:` lines, after which setup reported the import complete and offered the retirement.

## v0.7.48 - 2026-11-17

- `hug task take` on a task held back by open dependencies names them: `s4g46t is blocked by ybqdhq Scratch check reads hug (todo)`, exit 3, with one `fix:` line per way out (`hug task take ybqdhq --model MODEL`, or `hug task show` when the blocker is already taken, and `hug task dep s4g46t --remove ybqdhq`) (r5r8c1). An imported `assignee: [""]` (13 tasks in Seid) is nobody: such a task said `taken by  (ID)` with an empty name instead of why it was refused.
- Writing a front-matter field replaces its whole old value when that value runs over several lines and one of them starts with `#` (t3fqaw). Such a line was taken for a YAML comment, so `hug task set ID --title` on Seid's t6j13s (a 3-line folded title whose third line is `  #return/#break clauses ...`) left that line under the new title. The same held for every field a command writes: `--type`, `--priority`, `--assignee`, `--label`, `wait`, `design`. A comment at the key's column is still not part of the value.
- `hug tui` help (`?`) leads with the keys for where you are, then the keys that work everywhere (jmx10s). Each place has its own heading: `IN THE LIST`, `IN THE OVERVIEW`, `ON THE BOARD`, `IN LINT`, `IN THIS TASK · ID`, `IN THIS FILE`, `IN THE : PALETTE`, `IN THE FILTER PICKER`, `IN / FIND`, `IN # JUMP`, `IN THIS CONFIRM`. One key per row, with the key column aligned. On a screen 120 wide or more, the place's keys and `EVERYWHERE` stand side by side. Only keys that work there are listed. A task's help follows its focus: the checks show Space and -, a task that shows ids shows Tab, and the row keys (o, m, J/K moves) are not listed in a task. A prompt lists only its own keys, since letters are typed text there. Every key a row names is pressed in that place by a test. `/` in help still finds rows by key or word, and Esc clears the find and then closes help. Before, help was one global list in which keys from every place stood side by side.
- `hug setup` answers in about half a second on Seid, not 34 s (3mavpt). It used to run the whole backlog import as a dry run on every call (2,677 files converted, 28 of 32 s). Now `hug task import backlog` and setup's own dry run remember their answer on this machine (in the git common dir), keyed on the hug binary and the backlog's file listing: name, type, size and mtime, with no file read. While nothing changed, and every board task the run matched is still on the board, setup reports the remembered numbers and when they were taken. Otherwise it says `hug setup: comparing .backlog/ with the board ...` and runs the dry run again. The task-files step (`.backlog/evidence/`) is remembered too, keyed on that folder's listing and the board's commit. `--cleanup` still runs its own full dry run before it deletes anything. The import itself is faster: citations are only searched in files that contain `file:`, `task:` or `.hug/tasks/` (2.5 ms to 26 µs on a 22 KB note without any), so a cold setup on Seid takes 9.5 s instead of 33 s. An interrupted setup (^C) now says `hug task setup was interrupted` with `fix: hug task setup`. Before, it printed a checklist with steps that failed because their git calls were killed, such as `the commit-msg gate needs a Git checkout` in seid-lang's own checkout.

## v0.7.47 - 2026-11-17

- A hug older than its board says so and writes nothing to it (dx9vw2). The board names its layout in hug.toml on the hug/tasks branch (`layout = N`), and each hug knows the newest layout it reads. The `state:` rename is layout 2. A board without the key is layout 1, from before the key: `hug upgrade --apply` moves its tasks to `state:` and then writes `layout = 2` in its own commit (`hug upgrade: board layout 1 -> 2`), and `hug task init` writes `layout = 2` on a new board. Run `hug upgrade --apply` once on each board; a board left without the key is layout 1, which every hug writes. On a newer board every write (note, take, wait, set, new, sync, tui, upgrade, the background deduce pass) stops before touching it with `this board is newer than this hug: the board has layout 3 (hug.toml on branch hug/tasks), this hug knows layout 2` and `fix: brew upgrade veridit/tap/hug`. A read still prints and says it once on stderr; `--json` and MCP replies carry it as `board_newer`. `hug upgrade` writes the layout when a later hug raises it. This guards the next change of layout, not the last: on 2026-11-17 a hug from before `state:` read a task as having no state and sent its agent to `hug task take`, and a hug that old has no such check.
- In a `hug tui` task's detail, Tab and Shift-Tab step through every task id the detail shows, in reading order, and Enter opens the one marked (4bwcgp). The stops are:
  - the parent epic: a new `epic:ID` badge in the header;
  - an id or alias named in the stage line: `└─ waiting on after ▸46ek1f`, or a design question or a deferral;
  - the Dependencies;
  - an epic's children: a new CHILDREN section;
  - the task:ID Links;
  - an id named in the Notes.

  The marked id carries ▸ where it stands, and Esc or u comes back. Only a word that resolves exactly to a task is a stop: no prefixes, slugs or unknown ids. h/l now move between the detail's sections, as in the rows (bejd89); Tab did that before. The key bar shows `Tab next id` when there is one. Before, an id inside a wait reason could not be reached from the detail. Jørgen hit this on jr55s8's "waiting on after 46ek1f".

- The Model: trailer names the effort too (jr55s8): `Model: claude-opus-5-5/high`, or `Model: human`, since effort can change a model's behaviour entirely. `hug task install commit-msg` refuses a missing effort (`fix: ... --trailer 'Model: claude-opus-5-5/<effort>'`) and checks the effort against the model's own levels in hug.toml `[models]` on the hug/tasks branch, one line per model (`"claude-opus-5-5" = ["low", "medium", "high", "max"]`). A model not listed is refused with `fix: hug task models add ID EFFORT && git ... commit ...`. Without a `[models]` table, any of none, minimal, low, medium, high, xhigh, max goes, and a typo (`hihg`) is refused. `hug task models` lists the roster; `hug task models add ID LEVEL...` writes a model's line and commits it. `hug setup` has a `models` step. The gate now starts three git processes and one awk per commit (it reads the roster with `git cat-file`). Reinstall the gate to get it: `hug task install commit-msg`. `hug task take ID --model claude-opus-5-5/high` records the model and the effort apart (`model:` stays the id, `effort: high`), and show, ls, board and the TUI row and detail name both (`poodle · claude-opus-5-5/high`).
- `hug mem` capture also rejects a memory that names an agent its own transcript uses as one (typq1e). The memory "In Brovs DevOps, spider pushes commits" was stored before, since it has no "coordinator" or "DM" of its own. It is now rejected with `names an agent: spider` when the chunk it came from says "coordinator spider". "The spider", "a house spider" and "Spider-2" are still kept. On a held-out sample of 40 replayed capture calls that name agents, judged blind, memories naming an agent fell from 0.175 to 0.050 per transcript (−0.125 [−0.250, −0.025]), with 0 durable memories lost and 0 rejections among 13 controls. On the two earlier samples it went from 0.087 to 0.025 and from 0.163 to 0.050. On a fourth sample (fresh3) it went from 0.237 to 0.100, and it rejected 1 memory in 80 run-items that the judge rated durable in one run and agent-naming in the other: a work order naming a gone agent ("tiger's norename probe"). The 10 memories still left say "via fox", "operator squid" or "the foreman" (muninn/docs/CAPTURE4.md). `capture4 -rematch` re-runs the matcher on judged outputs without a model call.
- `hug tui` orders rows by a column like a spreadsheet header (bejd89). In the list, the overview sections and the board, Tab and Shift-Tab move a column cursor over the headers on screen: ✓ (checks ticked), ID, TYPE, PRIORITY, STAGE, TITLE, and OWNER in IN PROGRESS and WAITING. The marked header starts with ▸ and is underlined, so it shows without colour too. `o` on it cycles ▲ ascending, ▼ descending, and off (rank order again). The header shows the arrow (`TYPE ▲`; a label too long for its cell gives way to it, `PRIOR ▲`), the line under the rows says `o order by priority (▼)`, and in the overview the rows reorder within each section. The order survives `R` reload and a filter change. Pressing `o` with no column marked says `Tab picks a column, then o orders by it`. h/l still change section, and Tab no longer does. STAGE orders by the stage tree, ✓ by the share of checks ticked. The views move to the `v` prefix: `v o` overview, `v i` (or `v l`, `v v`) list, `v b` board, `v !` lint. `i`, `b` and `!` alone still work, and `o` no longer switches to the overview.
- A key in `hug tui` costs the same on a big board as on a small one (46ek1f). Each frame computed every task's stage several times over (O(n²) on the overview: 145,000 stage computations per frame on 2,000 tasks), read every task's checks for the progress column, and summed the row heights of whole sections to learn they do not fit. Stages and the progress width are now computed once per load, and row heights are summed only as far as the screen reaches. Seid copy (2,520 tasks), 30 presses of `j`: 2.70 s CPU on main (f24080c), 1.57 s with this change. The sections (IN PROGRESS, WAITING, NEXT UP, the board columns) are now found once per set of shown rows, not by scanning every task for each question a key and its frame ask (about 40 scans of the board per key), and so is the header's `? N for you`: 100 presses of `j` cost 8.63 s CPU on main (f24080c) and 0.66 s, 6.6 ms a key.

## v0.7.46 - 2026-11-17

- The `hug tui` overview has a WAITING section between IN PROGRESS and NEXT UP (tje4sx). IN PROGRESS shows only work someone is on now (doing/active). WAITING, titled `WAITING · on you first`, holds every open task that waits on a person or a thing: stage waiting, design or review, todo or doing alike. It also holds a doing task held by an open dependency. Rows waiting on you come first and are the only rows marked `?`. `? N for you` stays in the top header, the one count seen in every view. A todo task with an open dependency stays in NEXT UP with the stage `depends`. WAITING rows keep the owner column. Before, Jørgen's hug overview showed 12 of 12 IN PROGRESS rows waiting, 11 of them on him, and no active work at all. Every row is now one line, in the overview, the list and the board. Only the row under the cursor opens its second line (`└─ waiting on you: ... since ...`), and j/k and scrolling count that one extra line. Before, every waiting row took two lines (89y0b7).
- An open `hug tui` reloads the board once per write, not twice (46ek1f). A `hug task note` changes the task file and then, a commit later, the branch. On Seid's 2,520-task board those land about 300 ms apart, longer than the 200 ms debounce, so each write cost two full loads (about 200 ms CPU each). The watch now waits while a writer holds the board turn and signals once it is free; a turn held longer than 5 s does not hold the reload back.
- A key in `hug tui` costs the same on a big board as on a small one (46ek1f). Each frame computed every task's stage several times over (O(n²) on the overview: 145,000 stage computations per frame on 2,000 tasks), read every task's checks for the progress column, and summed the row heights of whole sections to learn they do not fit. Stages and the progress width are now computed once per load, and row heights are summed only as far as the screen reaches. Seid copy (2,520 tasks), 30 presses of `j`: 2.70 s CPU on main (f24080c), 1.57 s with this change.
- `hug task review ID --by NAME [--show FILE]` asks for a review without a hand edit (6w0gve). Your doing task becomes doing/review and you keep it: `review_by` is the reviewer (required; a person in hug.toml [people] or an agent), `review_since` the time, and `--show` names one of the task's files to look at (`review_show`), which the TUI detail draws under the review question, as for wait and design. The reviewer answers with `hug task answer ID "looks right"`; the review fields go to History and the task is active again. A waiting task is refused with `fix: hug task resume ID`, a todo task with the take. MCP `task_update` action `review` with `by` and `show`. `hug task states` lists the move.
- `hug mem` starts fewer git processes to find where a memory goes (ce3dmq). In a main checkout, the project lookup starts 2 git processes, where it started 4: the top level is the main checkout, so it no longer asks git for the worktree list. In a plain folder with no `.git` above it, the lookup starts none, where it started 1 (a failing `rev-parse`). Placing a memory looks the project up once, where it looked it up twice. The muninn app tests started 1656 git processes and now start 422, at about 45 ms each on the Windows runner. That package had hit go test's 10-minute limit on Windows (main 9f3e38f, run 44142356523). Most of that time was one test's setup, not git: TestCaptureEightCandidatesOnTwentyThousandUnits seeded 20000 units one autocommit at a time, 116.6 s of the package's 162.5 s on the Windows runner. It now seeds them in one transaction and takes 6.1 s; the package alone takes 57.0 s on Windows (run 44156932321). The capture it times, 8 candidates against 20000 units, still takes about 0.5 s.

## v0.7.45 - 2026-11-17

- `hug task show` prints the stage as its second line, in the TUI row's words (456vyt): `stage: waiting on jhf: approve the diff since 2026-11-17 17:47`, `stage: in review by crab since ...`, `stage: question for jhf: ...`, or the stage word alone (`stage: active`). Before, a recorded wait did not show in text `show` at all, and an agent ran `hug task wait` again thinking the first had failed.
- `hug tui` and agents writing at the same moment no longer race (95ahtk). Every TUI write (check, strike, answer, take back, done, drop, new, move, the `S` screen attach) now holds the board's write turn from changing the task file to its commit, the same as every CLI write. So do the commit after the editor closes and the commit when the TUI quits. Before, a `hug task note` beside the TUI could stage the TUI's temp file and fail with `unable to stat '.huginn-...'`, or meet it on `index.lock`, as an agent's `hug task attach` did in Seid at 16:49:23 on 2026-11-17. Readers (`ls`, `show`, `next`, `search`) never wait for the turn.
- A task's state is `state:`, everywhere (6ephqk step 4). The task file says `state: doing`, where it said `status: doing`. The flag is `--state` (`hug task ls --state doing`, `hug task search --state todo`, `hug task set ID --state todo`), the MCP parameter is `state`, and `--json` gives `"state"`. The TUI palette filter is `: state doing`, and the board's columns are the state columns. A file from before reads as before, and lint names it once with the new code `old-layout` (broken), "old layout: status: is now state:", fix `hug upgrade`. The lint code `unknown-status` is now `unknown-state`. New tasks and imports write `state:`. The cache schema goes to 18, so the first command after the upgrade rebuilds the cache.
- `hug upgrade` runs every migration and says what it did, part by part (asr4t2): `layout` (the board branch and worktree, the settings file), `tasks` (status: to state:, backlog leftovers and section order, waits on a person to `waiting_for`, each committed on hug/tasks), `variables` (HUG_* in hook and MCP configs) and `memory`. A part with nothing to change says `nothing to do`. `hug upgrade` (and `hug task upgrade`) previews: it changes nothing, starts each change with `would: `, prints the per-task diff (`ID: status: doing -> state: doing`), ends with `fix: hug upgrade --apply`, and exits 5 when changes are pending (0 when there is nothing to do; `--json` carries `pending` and `exit_code`). `hug upgrade --apply` makes the changes, each step its own commit on hug/tasks, and then `next:` is `hug setup`. `--dry-run` is gone.

## v0.7.44 - 2026-11-17

- States only a ticket's owner can settle become one question on the ticket (at3qep), in `hug task lint`, `hug task show` and the owner's recall board line at its next break (nobody else's): `landed-unchecked` (a commit naming a doing ticket reached main and no check is ticked or struck: "landed, but no check is ticked: commit 61bfb21 naming 0hkaa5 reached main (its note says so) and 0 of 6 checks are ticked or struck; kestrel: which checks hold?", fix `hug task check ID 1`), `shipped-not-done` (a release contains it and it is open, fix `hug task done ID`), `todo-has-commit` (todo with a commit on main, fix `hug task take ID`), `doing-idle` (doing and active with no note, check or commit naming it for 2 hours, fix `hug task note ID "where it stands"`), and the existing `branch-gone`; all broken. One question per ticket, in that order (landed, shipped, branch gone, todo, idle); fixing the state clears it, nothing is stored. The first three read the `landed`/`shipped in` notes `hug task deduce` writes. Replayed on hug's board as it was at 12:34 today: 5 questions, among them 0hkaa5 (shipped in v0.7.38, still doing), m1c28r and t709he (landed, 0 checks ticked), the three Jørgen found by hand; now: 1 (gjmqhn).
- `hug task lint`: every finding is `broken` (hug cannot read or trust the task: done with an open check, a link to nothing, a cycle, a missing Goal) or `advice` (below the house style: long title, no acceptance, missing section, section order, Backlog.md leftovers). Broken findings always show, first, on every task; advice shows on open tasks and is hidden and counted on closed ones; `--all` shows everything. JSON adds `severity` and `summary.broken`. `hug tui` counts broken findings in the header (`! 4 broken · 5 advice`) and marks advice-only rows with a dim dot (pbh9xq).
- Import is a one-time move (ggydj2). Once every task is in, `hug task import backlog DIR --cleanup` ends it in one commit on your branch: `git rm -r DIR` (history keeps it), backlog's MCP server out of `.mcp.json` (and `.cursor/`, `.vscode/`, `.jcode/` configs), and the BACKLOG.MD block out of AGENTS.md / CLAUDE.md. The import is recorded in `hug.toml` (source, commit, date), and a later import of DIR is refused, naming the commit that holds the old copy. `--dry-run` shows the diff first, plus `agent:` lines for what hug never edits: hooks, scripts and settings that still run backlog or read DIR. A commit refused by a hook changes nothing. `hug setup` offers the retirement once the import is complete, stops offering the import once it is recorded, and flags a leftover DIR with the `--cleanup` fix.
- A task carries pictures of what it is about (5z4zt4). In `hug tui`, `S` copies the screen as you see it to the clipboard as plain text (OSC 52, which works in iTerm2, kitty and over ssh, plus pbcopy on a local Mac), then asks to attach it to the task in view as `screen-HHMM.ans`, an ANSI capture that keeps the colours; Esc keeps only the copy. An `.ans` file shows with its colours in any terminal (Space in FILES); its other escapes are shown escaped. `hug task attach` takes PNG, JPEG and GIF images up to 2 MiB when the name matches the bytes. Space on an image draws it in iTerm2 and kitty (also inside tmux), any key comes back, and elsewhere it gets one line with the size. `hug task wait ID "look at the rows" --on jhf --show FILE` and `hug task design ... --show FILE` (MCP `show`) name the file to look at (`waiting_show`, `design_show`). The detail shows it right under the question; without `--show`, a task file named in the question is used. A question with a picture opens on the page, and nothing is read until it is shown.

## v0.7.43 - 2026-11-17

- `hug task lint` owns the evidence rules Seid kept in `tools/evidence.py` (cvbpdy). A citation of a path under a `forbid_cite` prefix is one finding per citation, naming the path and its line (before: one finding per task naming only the prefix, line 0); a citation followed by ` (lost)` or ` (not kept: ...)` is a known gap and not reported; a path that only contains the prefix (`/home/x/.jcode/scratch/...`) is another folder. A cited `.hug/tasks/.../ID/NAME` path is checked like `file:NAME` and `task:ID/NAME`: missing is `missing-file`, and ` (lost)` after any of the three accepts it. `hug task setup` in a repo with `.jcode/` offers `forbid_cite = [".jcode/scratch/"]` with a command that writes and commits it. On a copy of Seid's board: 530 findings on 464 lines, the same lines and count `evidence.py`'s rule gives (0 on one side only; before: 817 on 707 lines).
- `hug tui` opens at once (vnyz8z, np2kk2). The first frame is the board the task cache last saw, with a spinner in the header while the cache catches up behind it; quitting no longer waits for that or for the file watch. A first start without a cache counts the files it reads (`reading the board: ... 1234 of 3630 files`). Setting up the watch reads each folder once (it read the parent folder twice per subfolder). On a copy of the Seid board (2,520 tasks): first frame 9.08 s -> 0.17 s, median of 5. A `#ID Enter` typed before the board arrives opens the task when it does.
- Two hug versions on one machine no longer wipe each other's task cache (gjmqhn). The cache is one file per cache schema, `.git/huginn/cache-<N>.db`. Before, a `hug tui` left open on v0.7.41 and agents on v0.7.42 dropped and rebuilt the shared `cache.db` on every open. A cache file no hug has opened for 7 days is removed, the old `cache.db` included.
- `hug mem remember` never reads as success when it stored nothing (p29rbz). Its three refusals (a near-duplicate, a possible secret, a project-specific note sent global) start `NOT STORED:` and exit 3 (other errors exit 1; `hug mem remember --help` says so); the MCP `memory_remember` reply is an error result that starts `NOT STORED:`. Before, the CLI said `hug mem: not stored yet: ...`, and a Seid agent took a near-duplicate refusal for a stored memory, forgot the original and lost both.
- hug tui: inside a task, J and K scroll half a page; they no longer move the task in the rank, which happened unseen (x1ra0t). Moving with J/K, m, y and P/p works on list, overview and board rows, where the rows are seen to move. The task's key bar now names every key that writes (`t/d/x/e take/done/drop/edit`, `N new`), right after the focused section's keys, so a narrow bar drops navigation hints first; each still asks before it writes.
- A question to a person is answered where it is asked (3jtfw9). In `hug tui` the detail of a task that asks you puts the question at the top with who asked and how long ago, and `a` opens the input right under it; Enter answers. From the command line: `hug task answer ID "the answer"` (MCP `task_update` action `answer`). It answers what the stage asks: a design question (todo/design to ready), a wait (doing/waiting to active), or a review (back to ready or active; `done` stays its own step). The answer writes no new field: one `## History` line keeps the question, the answer, who answered and for whom, `answered design: "q" -> "a", by jhf, for crab`. The asker sees it first in `hug task show` and `hug task next --mine` until it next writes on the task, which adds `crab read the answer`.
- Rows that wait on something take two lines (89y0b7). Line 1 is the task as always, with its title; line 2 hangs under it and says what it waits on, the reason right after the colon, and since when: `└─ waiting on you: approve the design ▸ bxqtkt.md   since 14:42`, `└─ in review by wyvern`, `└─ question for jhf: …`, `└─ depends on 44w1ev  ▱ 0/1`. Active and ready rows stay one line; j/k move by task, and section heights and scrolling count lines. A person is named by a short name, "you" for the TUI user, and the detail adds the long name. `hug task wait ID --on NAME "what"` writes the new node field `waiting_for: NAME` (it was "NAME: what" in waiting_on); `hug upgrade` moves an old "NAME: what" there when NAME is a listed person. People live in hug.toml as `[people.jhf]` with `name` and `email = [...]`; `hug task people` lists them and offers an entry per commit author no entry covers (emails grouped by author name), `hug task people add SHORT EMAIL [--name NAME]` writes one, and `hug task setup` has a "people" step. In `hug tui` you are your agent name (--as, HUG_USER, the session) or, as a person, whoever hug.toml lists with your `git config user.email` (else the email before the @). New lint code `unknown-person`: a waiting_for, design_for or review_by that names no listed person and no agent on the board, fix `hug task people add NAME EMAIL`.
- `hug tui` shows a task's file in place (scrxak). In a task's Files, Space shows the marked file in the detail pane, read only, under `path · size · 3 of 26`. j/k and PgUp/PgDn scroll, n/p step to the next and previous file (stopping at the ends with a note), Enter still edits it, and Esc or u go back to Files with that file marked. Plain text only. Control characters and escape sequences are shown escaped (`\x1b[2J`), never sent to the terminal. A binary file or one over 1 MiB shows one line with its size and `Enter opens it`. A file is read only when it is shown, never when the list or the task opens.

## v0.7.42 - 2026-11-17

- Faster commands on big boards (44w1ev): the board walk reads each folder once and checks files on 4 threads, and `show`, `take` and `lint` read only what they need. On the Seid board (2,519 tasks): `hug task lint` 7.1 s -> 0.55 s, `show` 3.4 s -> 0.15 s, and quitting `hug tui` 2.9 s -> 0.3 s.
- On Windows, parallel `hug task` commands on one board no longer fail with "The process cannot access the file because it is being used by another process": task files are read with delete sharing and replaced with a POSIX rename, so a read and a write of the same task never fail each other (before: 6 of 11646 reads and 165 of 169 replaces failed in a 2 s race on Windows CI) (kbc99j).
- The README states how fast changes reach another clone: at its next command, at most about 7 s later (1.5 s quiet before the push, a fetch once the last is 5 s old). The two-clone sync test now asserts that bound, computed from the same constants, and polls the note and the project memory together; it used to wait for the memory only after the note, which left the memory 1.2 s on a slow macOS runner (4vcwxk).
- `hug mem` capture no longer loses its batch on Windows while another process (a recall hook, the MCP server) reads the memory store: `memories.json` is read so a save may replace it, and replaced with POSIX semantics, through the same `internal/sharefile` as task files (zd3x24). Before, a Windows run of 2 s with 4 readers and 1 writer failed 92 of 2745 loads and 145 of 429 saves.
- One ticket in doing per agent. While you have a doing task that is active, `hug task take` of another (CLI, MCP `task_take`, TUI `t`) is refused with exit 3, naming it: `not taking B: kestrel is on A (title): one ticket in doing at a time`, then three `fix:` lines: `hug task done A`, `hug task wait A "on what"`, `hug task set A --status todo && hug task note A "why it goes back"`. `--json` and MCP give `fix` (the first) and `fixes` (all three). A task waiting, in review or depending on another does not count, and taking a review is allowed beside your own work. `hug task resume` is held to the same rule. People (`--model human`) too (n2hq8p).
- hug notes what git says about tickets (g9dg32). A commit whose subject ends with ticket ids, `Fix both (t709he, 44w1ev)`, reaching main adds `landed <sha> on main <date>: <subject>` to each ticket (the subject cut at a word to 80 characters, with …); a release tag `vX.Y.Z` that first contains such a commit adds `shipped in vX.Y.Z (<sha>)`, and sets `done_release` on a done ticket. It runs at the end of `hug task sync` and of the background pass, and as `hug task deduce [--since REV]` (`--since v0.7.30` replays old history; the first pass starts at the current tip). Each clone keeps what it has read in `refs/hug/seen/main` and `refs/hug/seen/tags/*` of the code repository, and checks the ticket's Notes before writing, so a line is written once per ticket and commit however many clones and passes see it. Each write is reported as `observed: commit abc1234 naming m1c28r reached main; marked: landed abc1234; if wrong: hug task note m1c28r "not landed: abc1234 (why)"` (in the reply and the pass log). It never ticks a check and never marks done.
- Every check reports every problem at once, with one fix (fkpyg3). `hug task new "x"` names each missing part, `incomplete-task: missing Goal; missing section Purpose (why); missing section Principle (what we do and do not do); Acceptance requires at least one item`, and gives one `fix: hug task new "x" --goal "..." --purpose "..." --principle "..." --accept "observable check"`; `--purpose` and `--principle` are now required, as lint asks for them, and MCP `task_new` needs only `title` in its schema so the reply can list everything (`findings` plus `fix`). `hug task set` writes `--goal`, `--purpose`, `--principle` and `--details` and appends `--accept` items, so every fix line runs without an editor (MCP `task_update` set takes the same fields). `hug task lint` is the board overview: findings per code, then one line per task (`ID  missing-section, long-title  -> hug task lint ID`), and `next:` is the first task's whole fix. `hug task lint ID` lists every finding of that task and one combined fix (`hug task set ID --title "..." --purpose "..." --principle "..."; then hug upgrade`); `show`, `take`, `new` and `set` end with the same block, and their JSON carries it as `lint` {findings, fix}. Rows in `ls`, the board and the TUI keep the `!` marker only. Every open task is held to the description pattern: the 2026-11-16 cutoff is gone (done and dropped tasks stay exempt). New code `backlog-leftover`: Backlog.md `<!-- SECTION:... -->` / `<!-- AC:... -->` marker lines and the unused fields `created_date`, `ordinal`, `backlog_status` and `import_type_inference`; `hug upgrade` removes them, prints each removed line, and never moves text between sections.
- The recall hook gives no board line in a turn that tells the agent to stop (`stop now`, `do not run any`, `end your session`, `stand down`); a scope rule such as "do not start any other task" still gets one. Replayed on 6 session sets (muninn/docs/BOARD4.md): the one false lint line given under a stop order (hog, "STOP NOW") is gone, and fresh data keeps 13 of 14 lint lines. Holding unrelated lint findings until an agent is between tasks was measured and not kept: it cut fresh lint lines 14 -> 8 (x325pp).
- Background work (`hug mem` capture, indexing, the watcher) is niced on every thread on Linux, not only the one that asked (1rca5g). Linux keeps niceness per thread, so 11 of 12 threads still ran at nice 0; now each thread in `/proc/self/task` is lowered, and threads started later inherit it.
- The recall hook hands a missing Purpose or Principle only to a session that touched the task (its own, named, or worked this turn); other sessions get the board's other findings, such as a long title. An unrelated finding also waits while the session's own doing task has one. Holding every open task to the description pattern (fkpyg3, above) had raised false board lines from 7 to 23 on the 6 replayed session sets: its missing-section findings went to whoever was at a break. With this change, blind-judged (muninn/docs/BOARD4.md): false lines 23 -> 12, right lines 99 -> 101; on fresh hug sessions 4 lint lines (3 right) -> 3 (3 right). The 5 false lines still above the pre-fkpyg3 7 are not new real findings: 9 false lines are new and 4 old ones are gone. Of the 9, 5 are a missing section, at the session's start, on a task its message only mentions (a quoted prompt, a dependency); 4 are on the session's own or noted task at a moment the judge calls wrong, one of them mtzydx with every check ticked (tpnd3n; the first kind is 4vxqp4).
- Fewer git processes per command, about 45 ms each on Windows: `take` 19 -> 15, `wait` 13 -> 9, `note`, `check`, `done` and `resume` 10 -> 9. Where a take happens (branch, worktree) is asked of git for `take` only, a diff names the commits' trees directly instead of resolving them first, and the busy check reads the git directory from the `.git` file. A test counts git processes per command and fails when one gains a call. The background-sync tests run in parallel: `huginn/internal/cli` on Windows was 289 s in the full CI run (0sbvnq).
- `hug task search "words"` and MCP `task_search`: the tasks that best match, ranked by BM25 over id, aliases, title, goal, purpose, principle, details, acceptance and notes (id, aliases and title count most), each with the field that matched and a snippet; the `ls` filters narrow it. The index lives in the task cache and follows every write. At 10,000 tasks the query itself takes 31-39 ms for a word in every task (texts are read only for the results shown), and a cold cache builds in about 4 s, as before. `hug tui` `/` search ranks by it too (49n9kw).

## v0.7.41 - 2026-11-17

- An acceptance check that no longer applies can be struck out with a reason instead of being ticked or left open: `hug task strike ID N --reason "why"` (MCP `task_update` action `strike` with `reason`; in `hug tui` press `-` on the focused check, type the reason, Enter). The file keeps the text, crossed through, with the decision: `- [ ] ~~text~~ (not relevant: why, NAME, 2026-11-17)`, which any GitHub-flavoured Markdown viewer draws crossed out. `done` counts a struck check as settled and still refuses an open one; `show` prints it as `2. [-] ~~text~~ (not relevant: ...)`, `--json`/`--jsonl` and MCP give each check a `state` (open, ticked, struck) with `reason`, `struck_by`, `struck_on`, and the TUI draws it ☒, dim and crossed through. A reason is required; `--undo` (or `-` again in the TUI) restores it; a ticked check cannot be struck, and a struck one must be restored before it is ticked. A done task with an open check is now reported as broken by lint, naming both ways out (sfa8w4).
- `hug tui`: `/` search finds a task by an imported id (an alias such as `STATBUS-402`, as `hug task show` accepts), case-insensitively; a row found only that way names the alias, dim, after the title. `#` jump already did (vzghj8).
- `hug tui` shows what waits on you. A task whose stage names the TUI user is marked `?`, sorts to the top of its section, and reads `review: you`, `design: you · the question` or `waiting: you · what`. The title line counts them (`? 2 for you`). Who a question is for is written, never guessed. `hug task design ID "question" --for NAME` records `design_for`, and it is required. `hug task wait ID --on NAME "what"` writes `waiting_on: "NAME: what"`. A review names its reviewer in `review_by`. In `hug tui`, `t` on a task waiting for review takes it for review as you (`review_by` is you, and the commit says `Model: human`). `t` on a task you have gives it back to todo, keeping its stage: a review stays waiting for review, and the assignee moves to `## History` (6ephqk).
- `hug tui` rows show the stage, not the state: the section is the state, so a row reads pie, id, type, priority, stage, then the text. A stage with something to say shows it in place of the title (`waiting:  CI run 44063552584 · 12 min`, `review:   Jørgen reviewing · 5 min`, `design:   should type leave the rows?`, `deferred: after the release`). `active` and `ready` show the title. `depends` shows a bar of dependencies done and then the title (`depends   ▰▰▱ 2/3  One set of variable names`). The BLOCKED section is gone: a task with an open dependency stays in IN PROGRESS or NEXT UP with that stage, and the header, filters (`4`, `: depends`) and board column say `depends` where they said `blocked`. Rows still fit one line; at narrow widths type goes first, then priority, then the stage (6ephqk).
- Tasks move along the state tree only: `hug task wait ID "CI run 123"` and `hug task resume ID` for a doing task waiting outside the board, `hug task design ID "question"` (and `--clear` once answered) for a todo task with an open question, and `hug task drop ID "reason"`, which now needs its reason. Each move writes its node's fields (`doing_since`, `waiting_on`, `waiting_asked_by`, `design_question`, `design_asked_by`, `done_at`, `dropped_reason` ...) and moves the old ones to `## History` with the time. `hug task done` and the TUI `d` need a doing task: a todo task is refused with `fix: hug task take ID --model MODEL` (TUI: `t takes it, then d`). `hug task set ID --status todo` reopens a done or dropped task. The TUI `x` asks why before it drops. The stage is the first one that holds, in order (todo: deferred, depends, design, draft, review, ready; doing: waiting, depends, review, active), and when a task's state changes, the tasks that depend on it directly get their stage again. That is one level and no deeper: a stage reads only its own dependencies' state, and a stage change never changes a state, so a chain of 10 is right after every write (finishing link 1 frees link 2; link 3 still depends on link 2, which is still todo). A file without stages, as every board has until `hug upgrade` writes them, gets its stage on its first move (6ephqk).
- `hug task states` prints the task state tree from the one table hug holds it in: the states todo, doing, done and dropped, each state's stages (todo: deferred, depends, design, draft, review, ready, in that precedence; doing: active, waiting, depends, review), what each means, who sets it, the fields that belong to it (`doing_since`, `waiting_on`, `design_question`, `review_by`, `dropped_reason` ...) and the moves the commands make; `--json` gives the same. `hug task lint` holds a task's `stage:` and node fields to that tree with four new codes: `unknown-stage`, `stray-node-field` (a field outside its node, such as `waiting_on` on an active task), `missing-node-field` (a waiting task without `waiting_on`) and `stage-disagrees` (a `ready` task whose dependency is still open). Nothing writes stages yet: today's boards lint the same as before (6ephqk).
- The board says who is working (v3k6cp). The recall hook gives one `owner` line when a session works a doing task (took it, works in its worktree or branch, ticks its checks, or notes it while editing) that the board assigns to another name: `Task board: you are working on 44w1ev but the board says humpback. If it is yours now: hug task set 44w1ev --assignee wyvern`. The session name comes from the harness, never the model. `hug task take --as NAME` with a name other than the session's still takes and prints `warning: assignee NAME is not this session (...)` with that fix. `hug task lint` reports `stale-owner`: a doing task whose assignee has had no live jcode session for over 24 h. Replayed on the six BOARD4 sets: 14 owner lines, 13 judged right; all kinds 0.926 -> 0.934 precision (muninn/docs/BOARD4.md).
- `hug tui` gives each status one subtle colour, used in the count line, the status word on rows (closed rows too) and the overview section titles: IN PROGRESS in the doing colour, NEXT UP todo, BLOCKED red, RECENTLY DONE green, LINT the warning colour of `!`. The progress cell shows a fraction only for partial work: a done task shows its check count, `● 5`, in green instead of `● 5/5`, a task with nothing ticked shows `○ 3` dim, a task with some ticked keeps `◑ 2/4` (resumable work), and a dropped task shows none. Without colour everything still reads by its text (zhvkmj).
- `hug tui`: `u` inside a task goes up one level, as Esc does: back from a followed link, else to the list, board or overview it came from, with the task selected. The key bar in a task shows `u up`. In `: sort`, `u` is still the updated field (9xfnwr).
- `hug task done ID` asks one question: did the instructions (AGENTS.md section, tool descriptions, hug messages) guide you well, or did one mislead you or leave a gap? `--reflect "..."` (MCP `task_done` `reflection`) stores the answer on the task as `Reflection (open, DATE, NAME): ...` once done succeeds; "nothing" is a fine answer and stores no note. `hug task reflections` lists open ones across the board with the task, date, who and the quoted instruction; `hug task reflections resolve ID N applied|dismissed` closes one; `--all` shows closed ones too. The `hug setup` section asks agents to answer honestly (tb0dra).
- A task can wait on a whole epic, a group, or a condition hug checks itself. A dependency on an epic now waits until all its children are done or dropped, not for the epic's own status (`show`: `[todo, epic: 2 open]`). `hug task dep ID --add group:auth` waits until every task in folder `auth` (and its subfolders) is closed, and `--add "when PREDICATE"` waits for `date 2026-12-01`, `load below 120` (5-minute average), `branch feat/x merged` (the tip is recorded, so it still reads as merged once the branch is deleted), `release v0.7.40 exists`, `task:ID closed` or `group NAME closed`; add `wakes NAME` to say who it is for. `next` skips the task and `take` refuses it (exit 3, `fix: hug task show ID`) while it does not hold; a task or group condition also holds back `done`. `show` prints `waits: when load below 120  [waiting: load is 140.0]  wakes kestrel`, `--json` and MCP carry `waits` (text, met, seen, wakes), the TUI detail lists `⧗ when ... WAITING · what hug saw`, and the board marks the task `!`. Nothing is polled and nothing goes to the network: hug checks when it reads the board. A condition hug cannot read, or cannot check here (a branch this clone lacks, no load average on Windows), never holds, and lint reports it as `[unknown-condition]` with `fix: hug task dep ID --remove 'when ...'`. Memory conditions (`--holds`) use the same evaluator (16dxsr).
- `hug task note`, `check`, `set` and the other writes walk the board once instead of three times: the read before the board turn is gone (the write reads under the turn), and after writing a task file the cache rereads that file only, not all 10,000. At 10,000 tasks `note` drops from 0.52-0.56 s to 0.39-0.42 s; `show` and `next` are unchanged (44w1ev, step 8).

## v0.7.40 - 2026-11-17

- One set of variable names: every setting hug reads is `HUG_*` (`HUG_HOME`, `HUG_USER`, `HUG_MODEL`, `HUG_SYNC`, ...). A variable still set under its old `HUGINN_*` or `MUNINN_*` name is ignored, and every `hug` command says which one, with a `fix:` line naming the new name. `hug upgrade` renames the old names where hug wrote them (its own hook commands and MCP server entries in the Claude Code, Claude Desktop, Codex and Jcode configs), keeping a `.bak-hug-upgrade` copy, and never touches anyone else's entries (m1c28r).
- The 10,000-task benchmark is out of the normal tests: it runs only with `HUG_BENCH=1`, in its own CI job (ubuntu, no race detector), and fails when a warm command costs more than half of the same command without the cache, measured side by side in one process, instead of against a fixed time that slow runners crossed (ubuntu 4.93 s over 4.8 s; on Windows it took ~290 s of the package's 10 minutes). The tree before the cache work fails it (ls 0.70, lint 0.79, note 0.56 of uncached); today's commands sit at 0.07-0.21 (44w1ev).
- Todos are your own next steps on the task you took; details, evidence, waits and dependencies live in the task. `hug task take` now says so in two lines (`now: todos: your own next steps on ID ... a wait, a dependency or another agent's work is not a todo: hug task note ID "...", hug task dep ID --add OTHER`, then check, note, `hug task done ID, then hug task next`) and ends with `next: hug task show ID`; MCP `task_take` returns the same `guide` and `next`. The AGENTS.md section from `hug setup` states the loop, and `hug setup` now flags a `## Tasks: hug` section from an older hug with the replacement text (tzc9hb).
- `hug tui` search keeps your place: after `/` finds a task, Enter goes to it and Esc clears the search, and either way the full view shows with that same task selected and in view, ready for `m`, `J` and `K`. The footer says where it is (`found ID, row 50 of 60 in the list`) and, when sorted, that moving needs `: sort rank`. `↑↓` pick another match while typing. Tab keeps the search on as a filter, which Enter used to do. Clearing a kept search, a chip or all filters keeps the task too. A task the filter hides (opened with `#`) is never swapped for another: no row is selected and the footer says `ID is hidden by the filter type:bug: F clears it` (mcvfbz).
- `hug tui` rows fit one line at any terminal width: list, overview, IN PROGRESS and board rows share one layout. When the width runs short the title is cut first, then the IN PROGRESS owner cell (its branch before the name), then whole columns drop in a fixed order: type, priority, status. The progress pie and the id always stay. Widths count display cells, so CJK and emoji titles are cut cleanly with `…`. Before, at 60 columns an IN PROGRESS row lost its whole title behind the owner column (102bc0).
- Capture no longer stores a memory that names a swarm agent ("report to coordinator fox"): after the model call, a candidate naming an agent of this machine in agent context is rejected with `names an agent: NAME` in `hug mem capture log`. No extra call. Replayed on 40 + 40 real capture calls that name agents (two disjoint samples, two runs per arm) and blind-judged: agent-naming memories per transcript 0.31 -> 0.19 and 0.42 -> 0.25 (CI-clear), durable agent-free memories unchanged (+0.000), controls unchanged; all 24 rejections were judged agent memories. A prompt rule saying the same cut more but lost durable memories (-0.54 per transcript, CI-clear) and is not shipped (muninn/docs/CAPTURE4.md, ez50rb).
- Every commit can name what made it: `hug task install commit-msg` refuses a commit without exactly one `Model:` trailer (`Model: claude-opus-5-5`, or `Model: human` when the git author wrote it), with a `fix:` line whose `<model-id-or-human>` slot is refused until replaced. A hook already in `.git/hooks` keeps running first (as `commit-msg.pre-hug`); with `core.hooksPath` hug never edits the tracked hook and `hug setup` shows the two lines to add. Merges, rebases, cherry-picks, reverts, fixup!/squash! and the `hug/tasks` and `muninn-notes` branches are exempt; no bypass variable (`git commit --no-verify` is the emergency exit). hug's own commits on `hug/tasks` and `muninn-notes` add `Model:` from `--model` or `HUG_MODEL`, the TUI `Model: human`; never a guess. README: list commits by model with `git log --format='%h %(trailers:key=Model,valueonly,separator=%x2C) %s'` (t709he).

## v0.7.39 - 2026-11-17

- The task cache opens in one read instead of decoding 10,000 rows, a write stores only the tasks it changed, and `ls` takes notes and description texts from the cache instead of reading every file: at 10,000 tasks `ls` drops from 1.08 s to 0.45 s, `next`, `show` and `board` from 0.33 s to 0.24-0.26 s, `note` from 0.60 s to 0.51 s. An edit that keeps a file's size and lands in the same clock tick as the last read is now always seen: files modified within 2 s of the last sync are hashed even when size and time match (44w1ev, step 3).
- `hug task lint` takes file references from the cached parse instead of reading every task file (it reads them only when `forbid_cite` is set): at 10,000 tasks lint drops from 2.0 s to 0.36 s, on seid's 2,508 tasks from 1.50 s to 0.22 s (44w1ev, step 4).
- Every `hug task` command starts git 5 fewer times (8 instead of 13 for `next`): the repository is looked up once for the checkout check, the old-layout check and the board's checkout, the old refs are read in one call, the Git version is checked only before creating a checkout, and the remote comes from the repository's config when it defines `origin`. On a one-task board `next` and `show` drop from 0.14 s to 0.07 s, `ls` from 0.18 s to 0.10 s; at 10,000 tasks `next` and `show` drop from 0.25 s to 0.19-0.20 s (44w1ev, step 5).
- Commands about one task use half the memory at 10,000 tasks: the cache keeps notes and description texts in their own table instead of in the board it decodes on every command (21.6 MB -> 7.1 MB), and only `ls` reads them back. Peak memory for `next` and `show` drops from 165 MB to 95 MB, `board` from 160 MB to 85 MB, `lint` from 165 MB to 117 MB; `ls` takes about 35 ms longer (0.43 s -> 0.47 s) (44w1ev, step 6).
- A test builds a 10,000-task board and fails CI when `ls`, `next`, `show`, `board`, `lint` or `note` take more than 1.2 s once the cache is warm (4.8 s under the race detector); the tree before this work (e5cb389, v0.7.33) fails it with ls 2.0 s, lint 3.6 s, note 1.24 s (44w1ev).
- Parallel `hug task` commands no longer fail with `database is locked (5) (SQLITE_BUSY)` on the task cache: every cache transaction takes SQLite's write lock up front and waits for it (up to 30 s per try, retried), instead of failing at once when another command committed first. 20 parallel notes all land again (44w1ev on m8shdj).
- `hug tui` opens a 10,000-task board in about 0.5 s instead of 3 to 5 s, its heap 75-81 MB instead of 170-190 MB: it takes lint findings from the task cache instead of parsing every task file on each reload, reads a task's file when its detail opens, and finds task folders with one listing per group instead of one walk per task. Filtering and moving at 10,000 tasks take at most 53-127 ms per key (44w1ev).

## v0.7.38 - 2026-11-17

- `hug tui` IN PROGRESS rows name the branch a task was taken on after the owner, e.g. `alice · feat/x`, unless it is the main branch; on a wide terminal the owner column grows to fit it, up to 30 cells, and on a narrow one the branch is cut, never the owner (x1t1t1).
- Task and project-memory changes reach the other clones by themselves, within seconds: every `hug task` write commits locally and starts one detached syncer per board, which waits until a burst of writes is quiet for 1.5 s, then fetches, rebases and pushes (20 notes in 2 s are one or two pushes). Reads (`ls`, `show`, `next`, board) start a fetch when the last one is over 5 s old. `hug mem remember`/`forget` of project memories, `hug mem search` and the recall hook do the same on the `muninn-notes` branch. Nothing waits on the network: offline, a note costs what it costs online, and `hug task ls` says `sync: N unpushed: ...` with `fix: hug task sync`; they go out at the next write once the remote is back. A rebase conflict keeps every local commit and says so the same way. `take` keeps its synchronous push (the race lock); `HUG_SYNC=off` turns background sync off; passes log to `.git/hug/sync/` (0hkaa5).
- Every git network call (fetch, push, ls-remote) is non-interactive and has a deadline: no password or passphrase prompt (ssh BatchMode, no askpass, Git Credential Manager non-interactive; a user's own ssh command is kept), ssh gives up connecting after 10 s, a stalled transfer after 15 s, the whole call after 60 s, with a `fix:` line. An unreachable remote is named as such, not as a key problem (0hkaa5).
- Writes to one board take turns (a board lock from reading a task to committing it), so a background rebase never moves files under a command, and 20 parallel `hug task note` commands all land (0hkaa5).
- The board turn holds on a board without a remote too: before, 5 of 20 parallel `hug task note` commands there failed with `fatal: cannot lock ref 'HEAD'` or `index already contains staged changes`; now 20 of 20 land. `hug mem capture` takes the write turn for its saves and checkpoints (never across the model call), so it no longer interleaves with a remember, forget or index; its audit record too (m8shdj).

## v0.7.37 - 2026-11-16

- A memory can say how long it is true: `hug mem remember --holds "until 2026-12-01"` (or `"while task:ID open"`, `"while branch NAME unmerged"`; MCP `holds`). When the condition ends, checked without a model call, recall stops showing it and dream offers it once to retire or keep; nothing is deleted. A memory with only a recorded branch is never hidden: a merged or deleted branch raises one dream question. Recall output is byte-identical with no conditions stored (277 frozen + 147 fresh replayed messages, 0 differing). Dream also offers memories that name a stopped swarm agent, 10 per pass, with the tickets that agent's session worked on: on the local store 291 of 29,118 memories name an agent (precision 50/50 on a hand-checked sample), 159 name one that has stopped, 119 of those with a ticket. Capture is unchanged (ez50rb).

## v0.7.36 - 2026-11-16

- `hug tui` offers to reload when a newer hug is installed where it was started from (`brew upgrade` moves the `hug` symlink to a new Cellar folder; `go install` replaces the file): only the version corner changes, to `hug v0.7.35 → v0.7.36 · R reloads`, and nothing else happens until R. R becomes the new hug in the same terminal, on the same view, task, filters, sort, focus and scroll, and says `reloaded hug vX.Y.Z`; inside a prompt, the palette or help R is just a key there. A new binary that does not start, or an older one, leaves the running TUI as it is, with the reason and a `fix:` line. Not on Windows, which has no exec (j2vwk0).

## v0.7.35 - 2026-11-16

- The recall hook keeps the task board current: when the work and the board disagree it adds one line with the command that fixes it, e.g. `Task board: you are working on p277bp but it is todo. hug task take p277bp --model claude-opus-5-5`. It says so when code changes with no task doing (`hug task take ID`, or `hug task next` / `hug task new`), when the session's task has every check ticked (`hug task done ID`), and at a break hands out one lint finding with its `hug task ... ID` fix (one per 6 h; each finding goes to one agent, then rests 7 days). At most one line per turn, one per kind per hour. A task is the session's when it took it, its name is the assignee, or the task's recorded worktree or branch is where it works, never on model alone. `"nudge_board": false` in muninn config.json turns it off. Replayed on 46 real sessions (378 session-hours): precision 0.88 to 1.00 per set, 0.30 false lines per 10 session-hours at most; 3 lines on the 15-16 Nov overnight run where no task was taken; board read p95 27 ms on hug's board, 144 ms on seid-lang's 2,508 tasks (muninn/docs/BOARD4.md) (qawmnb).
- `hug task lint` and `board` at 10,000 tasks: a dependency or parent is looked up in an index, not by scanning the board, and lint lists each group folder once instead of checking every task path part by part: lint 2.65 s -> 2.18 s, board 0.42 s -> 0.35 s, ls 1.42 s -> 1.17 s (44w1ev, step 2).

## v0.7.34 - 2026-11-16

- `hug task` reads the board once per command instead of up to six times: at 10,000 tasks `next` and `show` drop from 0.59 s / 0.71 s to 0.34 s / 0.33 s, `note` from 0.99 s to 0.60 s, `ls` from 1.63 s to 1.41 s (44w1ev, step 1).

## v0.7.33 - 2026-11-16

- `hug tui` rows show acceptance progress before the id, a pie that fills by quarters and ticked/total, e.g. `◑ 2/4 8bsx4y`: green when all are ticked, yellow when some are, dim when none are; a task without checks leaves the cell blank. `hug task ls` prints ticked/total after the type, e.g. `1/2`, so the id stays the first field.
- A task reads top down: Goal, Purpose, Principle, Relevant details, Depends on, Acceptance, any other section, then Notes and History. `hug tui` shows Purpose, Principle and Relevant details under the goal, above the checks (they used to come after History). `hug task show` prints them after `goal:` and adds `purpose`, `principle` and `details` to `--json`. A new note on a task with History goes above it. `hug task lint` flags a file out of order (`section-order`, fix: `hug upgrade`), and `hug upgrade` puts every task file in order without changing any section's text, then commits (jnaspy).

## v0.7.32 - 2026-11-16

- `hug tui` ends the key bar with the version, `hug vX.Y.Z`, right-aligned and dim, the same string `hug version` prints; when the line is too narrow the version goes first and no key hint is pushed off (8bsx4y, from Jørgen).
- `hug tui` overview: rows the focused section does not need are no longer left blank; they go to IN PROGRESS until it shows all its tasks, then to NEXT UP, then the rest. With IN PROGRESS focused holding 2 tasks and NEXT UP 32, a 140x40 terminal now shows 21 of NEXT UP instead of 3 (z6kz20).
- `hug tui` shows a task's attached files: `⎘2` before the title on its row in overview, list and board, and a FILES section inside the task. Enter on a file opens it in the editor, and `E` opens the task's whole folder; the key shows only for a task with files. When the editor closes, the change is committed (`hug task edit ID file NAME`, `hug task edit ID files`) (zgr01t).

## v0.7.31 - 2026-11-16

- `hug task take` records the branch and worktree it runs in (`branch`, `worktree` on the task, `--branch`/`--worktree` override). `hug task show` prints `taken by: dragon · claude-opus-5-5 · feat/x`; `hug task ls` rows add the branch when it is not the main one; `ls --json` carries both (x1t1t1).
- MCP `task_take` requires `cwd`, the folder the agent works in: without it, with a relative path, or outside git it fails with a `fix:` line; the branch and worktree are read from that folder, not the server's (x1t1t1).
- `hug mem` records the branch on memories remembered or captured in a linked worktree or on a branch other than the main one (x1t1t1).
- `hug task lint` flags a doing task whose branch is merged into main or deleted (`[branch-gone]`, `fix: hug task done ID`); nothing is closed automatically. `hug tui` names the branch in the detail header (x1t1t1).

## v0.7.30 - 2026-11-16

- `hug tui` sorts by fields: `: sort` opens a builder where a letter adds a field (p priority, t type, s status, u updated, c created, g group, a assignee, n title), the same letter again flips its direction, ⌫ removes the last, Enter applies and Esc keeps the order there was. The header shows the order, e.g. `sort: priority ↓ · type`, and `: sort rank` goes back to rank order. While sorted, J/K, m, y and P/p move nothing and say `moving needs rank order: : sort rank` (mkzcqr).

## v0.7.29 - 2026-11-16

- `hug mem` writes wait their turn instead of failing when many agents write at once. Every write (remember, forget, rescope, correct, tidy, index) queues for one write turn, a lock file waited on in the kernel; a waiter fails only when one holder keeps it 20 minutes, and then names the holder (pid, command, since) with a `fix:` line. A waiter prints `hug mem: waiting 12s for the write turn, held by pid N (hug mem forget ...)` on stderr after 2 s and every 15 s after. Before, waiters shared SQLite's 30 s busy_timeout as one budget for the whole queue: on a copy of the real store 19 of 20 parallel forgets failed at 31 s with `database is locked (5) (SQLITE_BUSY)` behind one 32 s index pass; now 20 of 20 succeed (me51r2).
- `hug mem forget ID ID ...` and `hug mem forget --stdin` (one id per line; `hug mem list` lines work) forget many memories in one turn, with one save and one index pass; one unknown id fails the call and forgets nothing. `--json` prints `{"forgotten": [...]}` (me51r2).
- `hug mem list --json` and `hug mem search --json` print one object, `{"memories": [...]}`, each with id, kind, scope, category, type, tags, text and updated (search adds score) (me51r2).
- A recall hook's skipped index pass no longer leaves its connection's busy_timeout at 5 s instead of 30 s (me51r2).
- `hug tui` shows inline code and code blocks in a quiet blue-grey on a faint background (`#c9d6e3` on `#1a2630` dark, `#2b3a48` on `#e8eef3` light), without padding and without red; red is left for blocked and lint (8bsx4y).

## v0.7.28 - 2026-11-16

- `hug tui` overview: the section you are in takes every spare row and the others keep 3; RECENTLY DONE lists every closed task newest first and scrolls through them when focused; each section and board column keeps its scroll and row when you Tab away and back; an empty section or column is one line, `None` on its title (h9zghj).

## v0.7.27 - 2026-11-16

- CI runs the race detector once, on ubuntu; macOS and Windows run plain
  tests, so the release gate takes about 8 minutes instead of 14.
- `hug tui` shows task ids bare in their colour, without brackets, in rows, the detail header and the trail; an open task lists every `task:ID` its text names under Links, and Enter follows one (Esc comes back) (xxvm6t).

## v0.7.26 - 2026-11-16

- `hug tui` shows the model next to the assignee in a task's detail:
  `assigned:poodle · claude-opus-5-5` (et85h1).
- Every command and MCP tool that takes a task ref accepts `task:ID`, the form notes and goals use, as well as the bare id; printed commands keep the bare id (xxvm6t).
- CI is green on Windows again: the lint, auto-refresh and memory worktree tests no longer assume a shell, a fast `git` or forward-slash paths (4emme8).

## v0.7.25 - 2026-11-16

### Fixed

- `hug task promote ID N` gives the new task the source's Purpose,
  Principle and Relevant details, so it starts complete and `hug task lint`
  reports it clean (it used to get `missing section Purpose, Principle`).
  A source without them gives a child without them. (heype5)
- `hug task tui` shows text in angle brackets as written in the task
  detail: a note like `git worktree add --detach <dir> <rev>` no longer
  loses `<dir>` and `<rev>`, which the markdown renderer read as HTML.
  Code spans and fenced blocks are unchanged. (heype5)

## v0.7.24 - 2026-11-16

### Changed

- `hug tui` moves a task far in one go, one commit per move (3xcesq).
  `m` grabs the selected task: `j`/`k` (with a count such as `5k`), `gg`
  and `G` move it on screen, nothing is written until `Enter` drops it
  with one commit, and `Esc` puts it back. The footer says `Moving ID · row
  N of M in SECTION (was K) · nothing written until Enter` and the key bar
  shows only the keys that work. `y` yanks the selected task, then `P`
  pastes it above the selected row and `p` below. In lists `P` and `p` only
  paste: with nothing yanked they are not shown and say "nothing yanked: y
  on a task first"; `k` moves up. `J` and `K` move one row with no confirm, since the other key
  undoes it. Moves stay within the rows shown in one section; RECENTLY
  DONE, ordered by close time, refuses them and says where to move. In
  lists, the type palette moved from `y` to `:type` and `f t` (`y` inside
  a task still opens it).

## v0.7.23 - 2026-11-16

### Changed

- `hug task take` needs the model doing the work: `--model claude-opus-5-5`
  (or `HUG_MODEL`; a person gives `--model human`). Without it, take changes
  nothing and ends with `fix: hug task take ID --model MODEL`. The agent or
  session name is optional: `--as poodle`, otherwise `HUG_USER`, otherwise
  the jcode session name (from `JCODE_SESSION_ID`); with no name the
  assignee is the model. hug never uses `git config user.name` and no
  longer reads `HUGINN_USER`. Both are recorded on the task (`assignee`,
  and a new `model` field), and `hug task show` (`taken by: poodle ·
  claude-opus-5-5`), `ls` (doing rows), `board --wide` and JSON show them.
  The MCP tool `task_take` takes `model` and `agent`. `--mine` means the
  same name take records. `hug setup` and the AGENTS.md section tell
  agents to name their model on take. (et85h1)

### Fixed

- `hug task tui` puts every task in one place. A task in progress that waits
  on a dependency stays in IN PROGRESS, drawn blocked, and no longer shows a
  second time in BLOCKED; BLOCKED holds only tasks nobody started that
  cannot start. The header counts no longer overlap and add up to the tasks
  shown, and doing says how many of its tasks are blocked: `todo 8  ·  doing
  15 (1 blocked)  ·  blocked 7  ·  done 15  ·  dropped 15` (it used to read
  `todo 15 · doing 15 · blocked 8` on the same 60 tasks). The board columns
  and the status filter (`blocked`, `todo`, keys 1 to 4) follow the same
  rule. (zaec08)

### Added

- The overview has a RECENTLY DONE section, between BLOCKED and LINT: the 3
  tasks closed last, newest first, by the commit that closed them (`hug
  task done` or `drop`, or a `set` or edit that made the status done or
  dropped), with how many are closed in all. On a short terminal it gives
  way first and keeps one row. (zaec08)

## v0.7.22 - 2026-11-16

### Fixed

- `hug mem sync` in a linked Git worktree (`git worktree add`) writes and
  commits project memories in the main worktree's one `.muninn-notes/`
  checkout, the same rule as tasks. It used to check `muninn-notes` out
  under the linked worktree, which git refuses ("already used by worktree")
  when the main worktree has it, or else made a second, separate checkout
  there. `hug mem project` shows the main worktree's file. (065wwn)

### Added

- `hug task tui` refreshes by itself when tasks change on disk: a
  `hug task note`, `set` or `take` in another terminal or by an agent shows
  within a fraction of a second, with no key pressed. The selected task, the
  list's scroll and the open task's scroll stay put. An open search, palette,
  confirm question or editor is never interrupted; the change shows once it
  closes. The TUI asks the OS to tell it when the task branch's ref, the
  `packed-refs` file or the tasks folder changes, so it does nothing while
  nothing changes; where the OS cannot do that, it checks the ref's
  modification time every 2 seconds. `r` still refreshes at once. (nfv18p)

## v0.7.21 - 2026-11-16

### Fixed

- `hug task` works in a linked Git worktree (`git worktree add`). It used
  to try a second checkout of `hug/tasks`, which git refuses ("already used
  by worktree"), and its `fix:` line repeated the same failing command. Now
  every linked worktree uses the one checkout at the main worktree's
  `.hug/tasks/`, so `hug task ls`, `new`, `take`, the MCP tools and the TUI
  read and write the same board from any worktree. `hug task init` in a
  linked worktree of a fresh repository creates the board in the main
  worktree. A checkout folder that was deleted or that git no longer knows
  now gets a `fix:` that works (`git worktree prune`, or move it aside and
  check the branch out again). (065wwn)

## v0.7.20 - 2026-11-16

### Fixed

- In `hug task tui`, J and K move a task past the row shown below or
  above it, in the section on screen (NEXT UP, a board column, the list)
  and after filters. They used to move it past the next task in the full
  order, often an epic, a closed task or a filtered-out one, so a press
  made a commit and nothing on screen changed. The confirm line names both
  tasks (`Move a1dx7s below x1t1t1 in NEXT UP: ...?`), the result says
  where it went (`moved a1dx7s below x1t1t1, row 2 of 3 in NEXT UP`), and
  at the first or last row shown the message says so and nothing is
  committed.

## v0.7.19 - 2026-11-16

v0.7.18 (tagged at 1fe040f) carried everything below except the hiding of
findings on closed tasks.

### Fixed

- `hug task lint` is never silent: a clean board prints `no findings` and a
  `next:` line. On a board with more than 30 findings, plain lint prints a
  summary by code, the first 10 findings and how to see the rest
  (`--all`), instead of every one. On a 2,478-finding board the old
  318 KB output came back as nothing in an agent's tool panel.
- `hug task lint help` and `hug task lint help --code` print the lint help
  (they said "expected 0 positional arguments" and "missing value for
  --code"). The same goes for other commands without arguments (`ls help`,
  `next help`, ...). `new help` still makes a task titled "help".
- The `not-a-dependency` finding starts with what to do when a task has
  no dependencies: "(for no dependencies, leave the section empty or
  remove it; ...". It used to suggest `none` was missing a form.

### Added

- `hug task lint --summary`: one line per code with its count, its meaning
  and the command that lists it, aligned with spaces. JSON lint replies
  carry `summary` (`total`, `codes`) and still list every finding.
- `hug task lint --code` with no value (or `--code help`) lists every code
  with its count and meaning. An unknown code says so, names the closest,
  lists the valid ones and ends in `fix: hug task lint --code`.
- `hug task lint --all` prints every finding, including those on done
  and dropped tasks.

### Changed

- `hug task lint` (CLI, MCP `task_lint` and the TUI) leaves out findings
  on done and dropped tasks and ends with how many it left out:
  `986 findings on closed tasks hidden (432 done-unchecked, ...): hug task lint --all`.
  JSON replies carry `hidden` and `summary.hidden_codes`. Opening a closed
  task in the TUI still shows its own findings.
- A mistyped flag's `fix:` is that command's help (`hug task lint --help`),
  not the general index.

## v0.7.17 - 2026-11-16

### Fixed

- A line in `## Depends on` that is not a dependency (prose, a question) no
  longer becomes one. It used to take the first word as a task id: a
  question showed the task as blocked on "Is". A dependency line is
  `- <task id>` (or an alias like `TASK-123`, optionally `task:ID`, then a
  note); anything else is reported by `hug task lint` with the new code
  `not-a-dependency`, quoting the line and showing the form to write. It
  creates no dependency and never blocks the task.
- `hug task lint`'s `next:` repairs the first finding (its fix command)
  instead of naming an unrelated task to take. Same in `--json`. A clean
  board keeps the usual next.

### Changed

- TUI shortcut letters are picked by one rule shared by the header, palette
  and help: each choice gets its first letter no earlier choice took (todo,
  doing, blocked, done, dropped become t, d, b, o, r), and a label that
  starts with a sigil, like `!lint`, gets that sigil.
- Every lint finding carries a fix: text output prints `fix: COMMAND` under
  each finding, JSON findings have a `fix` field. A dependency on no task
  now reads "depends on ID, but no task has that id or alias; remove the
  line, or write an existing task's id" with `fix: hug task dep TASK
  --remove ID` (code `dangling-dependency` unchanged).
- TUI: after an edit that leaves the task with a new finding, the footer
  shows it (task, line, problem) and a bar with its fix and `e edit again ·
  Esc dismiss`; `e` reopens the editor on that task at once. The key shows
  only while the finding is there. The task detail header shows the
  finding's line and, on its own line, the fix.
- `hug task edit`'s `next:` is the fix for the edited task's first finding.
- The task cache schema is 4, so lint stops serving findings cached under
  the old dependency reading.

## v0.7.16 - 2026-11-16

### Fixed

- TUI palette: after `f`, a field can be shortened, so `: f g ` lists the
  groups and `: f t spike` filters by type. It said "No completions".

### Changed

- TUI task detail has three focus states: page, acceptance and dependencies.
  Tab and Shift-Tab cycle them and skip empty sections; a task opens on its
  checks when it has any. Only the focused heading is highlighted (with a
  `▸`); with page focus no check shows the `>` pointer, j/k scroll the page
  and the task id in the tab bar carries the focus.
- Inside a task the tab bar marks no view; it shows the trail instead, for
  example `list › 000001`, on the same line.
- Key hints follow focus and show only keys that work there. Keys are never
  written as `[ / ]` (read as the `/` key): headings say `j/k or [ ] step`.
  Space ticks only with the checks focused.
- Every confirm prompt (take, done, drop, move, edit, new, tick) is one
  full-width bold warning-coloured bar: `▶ …? Enter yes · Esc no`, the
  question and its keys surviving truncation. The tick wording stays
  `Tick: ☐ 2. text`; the edit prompt names the editor it will run
  (`Edit qawmnb in subl --wait?`), and help says how it is chosen ($VISUAL,
  else $EDITOR, git core.editor, vi).
- Board legend names its columns: `Type: F feature … · Priority: C critical
  …` with T and P emphasised; narrow boards show `T: … · P: …`.
- The task header shows no empty `[]` badge for an unset type or priority.
- In a task, `n` and `p` open the next and previous task (Ctrl-N and Ctrl-P
  still work); `{` and `}` are gone, being hard to reach on a Norwegian
  keyboard. In lists `n` and `p` move like `j` and `k`. New task is `N` in
  every view.

## v0.7.15 - 2026-11-16

### Added

- State-change reminders: `hug task take`, `check`, `done`, `drop` and
  `promote` print `now:` lines saying what to do at that moment (MCP: a
  `guide` field). Take says to keep one todo named with the task id, not one
  per check, and that the task stays doing through detours. Done on an epic's
  last child says to close the epic.
- TUI detail: `{` and `}` (also Ctrl-P and Ctrl-N) open the previous and next
  task of the list the detail was opened from. The footer shows "Task 3 of 22".
- TUI palette is a tree and uses the full height: `filter`, then the field,
  then its values with task counts. `: f done` finds a value without naming
  its field. The short forms (`status todo`, `done`) still run when typed.

### Changed

- TUI rows: the lint mark `!` sits in the gutter left of the id instead of
  its own column. Board rows show type and priority as one coloured letter,
  with a legend under the board, so titles get the width.
- TUI: Space in a list no longer asks to tick a check you cannot see. It
  points to Enter. Inside a task the prompt reads `Tick: ☐ 1. text`, the
  check drawn as the ticket shows it.
- TUI detail: open acceptance checks use the plain text colour, so they no
  longer look like the blue headings. Ticked checks stay green.

### Fixed

- `hug mem --help` and `hug mem` errors say `hug mem` (was `muninn`), and an
  unknown command ends with a `fix:` line.

## v0.7.14 - 2026-11-16

v0.7.13 was tagged but not published: its own test fixtures tripped the
release's no-secrets gate. v0.7.14 carries the same changes plus:

- TUI: the help bar is limited to the terminal width.

## v0.7.13 - 2026-11-16 (not published)

### Fixed

- The secret check (memory writes and task attach) catches keys stored as
  `name=value` under a secret-like name, such as `aws_secret_access_key=...`
  or `DB_PASSWORD: ...`, when the value looks like a key (12+ characters
  mixing letters and digits). On the 28,476 stored memories here it flags
  nothing new; sudoers `NOPASSWD:` lines and variable names stay unflagged.

## v0.7.12 - 2026-11-16

### Fixed

- `hug task show ID --file NAME` prints the file. Since v0.7.4 it printed
  only the next hint unless `--json` was given.
- `hug task take` commits as `hug task take ID` (was "Update hug/tasks"),
  and its check for unpushed tasks looks at the current task branch
  (it still named the old `huginn` branch).
- TUI help lists the filter keys s/t/p/g/l/a/e and the `epic` command.

## v0.7.11 - 2026-11-16

### Fixed

- On a machine without a git identity, task commands say so and give the
  `git config --global user.name/user.email` fix (found in a clean Linux
  container), instead of suggesting to re-run the failed commit.
- TUI commits read `hug task check ID` (not `huginn: check ID`), and every
  version line says `hug vX.Y.Z`.

## v0.7.10 - 2026-11-16

### Fixed

- Speed with epics: parents are resolved once per command. On 2,498
  seid-lang tasks `hug task ls` went from 19.1 s to 0.8 s and the TUI starts
  in 1.4 s instead of 18.2 s.
- TUI: NEXT UP shows what `hug task next` would pick (unassigned, not an
  epic); the header says HUG TASKS; the Space prompt no longer ends in "??".

## v0.7.9 - 2026-11-16

### Changed

- `hug mem` commands end with a `next:` hint, like `hug task` (on stderr
  for commands that print JSON, so stdout stays parseable; hooks, mcp,
  serve and tui stay silent).

## v0.7.8 - 2026-11-16

### Changed

- Memory TUI: places read as folder names ("hug" instead of
  "project:rc-0ca4bf6be5d989c3") and plain words for shared scopes
  ("all agents", "jcode, all projects"). The names come from the folders
  jcode sessions ran in, scanned in the background and cached for a day.

## v0.7.7 - 2026-11-16

### Added

- Task description pattern: `hug task new --purpose --principle --details`
  (and the same `task_new` fields) write Purpose, Principle and Relevant
  details after Goal. Lint (`missing-section`) asks for Purpose and
  Principle on open tasks created from today; older tasks are not flagged.
  The names come from a blind test: named sections scored +0.49 [+0.28,
  +0.71] over none (docs/task-vocabulary-test.md).

## v0.7.6 - 2026-11-16

### Added

- Lint findings carry a code, shown as `[code]` and as `code` in JSON
  (long-title, no-acceptance, parent-too-deep, ...). `hug task lint --code
  CODE` keeps one kind, so problems can be fixed one by one.
- `hug task board --wide`: one section per column with full titles.
- This repository has an AGENTS.md; setup's agent section now covers the
  task description pattern, epics and promote.

### Changed

- `hug task init` makes the first commit and says what it set up: branch,
  worktree, head and remote.

## v0.7.5 - 2026-11-16

### Added

- Epics. `hug task set ID --parent EPIC` puts a task under an epic (epic >
  task > acceptance item; an epic has no parent, `--parent none` clears).
  `show` lists the epic and its children; `done` on an epic refuses while a
  child is open (exit 3); lint reports a missing parent or one that is too
  deep, with the exact fix.
- `hug task import backlog` maps `parent_task_id` to the parent epic. On a
  copy of seid-lang 282 of 294 links came back; rerun to restore them.
- `hug task promote ID N`: acceptance item N becomes its own task, ranked
  right after ID under the same epic. The item then reads "done when
  task:NEW is done" and is ticked when NEW is done. MCP: `task_update`
  action `promote`.
- `--epic EPIC` on `ls`, `next` and `board` (and MCP list/next); `next`
  never picks an epic itself. TUI: filter field `e` and `:epic ID`.
- `hug apps [install] [--dry-run]`: Claude Desktop, Claude Code and
  ChatGPT/Codex get the hug MCP server (backup kept, other servers kept).
  `hug setup` lists it.
- Lint: open tasks with titles over 80 characters, with the fix.

### Changed

- When the remote refuses SSH (apps start MCP servers without your SSH
  agent), the error says so and gives a fix that works; reading tasks never
  needs the remote.
- `hug mcp` notes in its replies when Homebrew upgraded hug underneath it,
  so the app gets restarted.
- TUI: the selected row is tinted across its full width.

## v0.7.4 - 2026-11-16

### Added

- Task files: `hug task attach ID FILE`, `hug task show ID --file NAME`,
  `hug task detach ID NAME`. A task's files live in a folder named by its id
  next to the task file. Text only, 256 KiB each, secrets refused. Notes cite
  them as `file:NAME` (own task) or `task:REF/NAME`; lint flags missing ones.
- `hug task import files DIR [--cite PREFIX]` moves an existing evidence
  folder into task files and rewrites citations (seid-lang:
  `hug task import files .backlog/evidence --cite .backlog/evidence`).
- `hug task ls --jsonl`: one JSON task per line.

### Changed

- Settings file is `hug.toml` (`huginn.toml` still read; `hug upgrade`
  renames it).
- Every message, fix and help line names `hug task ...` / `hug mem ...`.
  `hug version` prints one version.
- `hug task ls` columns: id, status, type, slug, title.
- New slugs: the first four meaningful words of the title, at most 32
  characters. Existing file names are unchanged.
- `hug task rebalance` prints one summary line, and its help explains it
  only renames filenames (order and contents unchanged).
- Recall: `skip_records_above` defaults to 600. On 147 fresh real messages,
  judged blind, long messages got 2.56 fewer irrelevant memories each
  [CI -3.00, -2.08] with relevant unchanged (-0.08 [-0.26, +0.08]).
- TUI: acceptance items wrap with a hanging indent, the selected item is
  highlighted, j/k step through items; Space asks "Tick item N of ID: ...?";
  o/i/b/! work in detail; overview sizes sections by need with ↑/↓ marks
  where rows are hidden; "owner" is now "assigned".

## v0.7.3 - 2026-11-15

### Fixed

- The jcode recall hook no longer delivers a memory after the turn it was
  recalled for has ended. Before, jcode started a new turn with it, which
  looked like an empty "[transcription]" message from the user.
- `hug task import backlog .` explains that the repository root holds the task
  folder and suggests `huginn import backlog .backlog --dry-run`.
- `hug setup` lists the `task_*` MCP tool names that `hug mcp` serves.

### Added

- Memory type: rule, preference, fact or record. `memory_remember` and
  `muninn remember --type` take it, capture's existing model call sets it, and
  `muninn types` fills it in for older memories (resumable, `--dry-run`).
- `skip_records_above` (off by default): automatic recall can leave "record"
  memories out for long messages; `memory_search` still finds them.
- `hug task import github [OWNER/REPO] [--dry-run]`: issues become tasks
  through the gh CLI, with alias GH-<number>; re-running syncs, huginn edits win.
- `hug upgrade`: tasks move from branch `huginn` at `.huginn/` to branch
  `hug/tasks` at `.hug/tasks/` (branch rename and worktree move, history
  unchanged, remote branch renamed). Task commands on an old repository stop
  with `fix: hug upgrade`, and `hug setup` lists it first. Safe to run again.

## v0.7.2 - 2026-11-14

### Changed

- Recall scores keyword matches with BM25 (`bm25_scale: 2.0`): rare words such
  as ticket ids and branch names count more, common words less. On 277 replayed
  real messages, judged blind, long messages got 0.39 more relevant memories
  each [95% CI +0.25, +0.55] with no more irrelevant ones; short messages are
  unchanged. `bm25_scale: 0` restores the old scoring. Details:
  muninn/docs/RECALL4.md.

## v0.7.1 - 2026-11-13

### Added

- `hug mcp`: one MCP server with the memory tools (`memory_*`) and the task
  tools (`task_list`, `task_next`, `task_take`, ...). If memory cannot open, the
  task tools are still served. `muninn mcp` and `huginn mcp` are unchanged.
- The installers leave a configured `hug` server alone instead of adding
  separate muninn/huginn servers; `hug setup` suggests `hug mcp`.

### Fixed

- Hooks record the path the program was started from (e.g.
  `/opt/homebrew/bin/muninn`), not the versioned Cellar path, which broke on
  every Homebrew upgrade.

## v0.7.0 - 2026-11-13

### Added

- One binary, `hug`: `hug task ...` (huginn), `hug mem ...` (muninn), `hug setup`,
  `hug tui`, `hug version`. Called as `muninn` or `huginn` it acts as that part,
  so existing hooks and MCP configs keep working.
- One release per tag: `hug_<version>_<os>_<arch>` archives with hug, muninn and
  huginn; Homebrew `veridit/tap/hug` (the `muninn` and `huginn` formulas now
  install hug); Scoop `hug`; one root `install.sh`.
- `muninn dream --summary`, recall counts in `muninn show`, and dream items that
  ask the driving agent to vet memories unrecalled for 60 days (never archived
  automatically).

### Fixed

- Hooks and MCP configs installed from hug name the `muninn`/`huginn` link, not
  `hug`, which does not know `hook` or `mcp` at the top level.
