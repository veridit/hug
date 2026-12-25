# AGENTS.md

hug is one Go binary for agent memory and tasks. The name is Old Norse
*hugr* (mind); the mascots are Odin's ravens Huginn (thought: tasks) and
Muninn (memory). Users type `hug`; `huginn` and `muninn` remain as
compatibility links only. Never tell a user to type them.

## Layout

- `cmd/hug`: the binary: dispatch (`hug task`, `hug mem`, `hug mcp`,
  `hug apps`, `hug setup`, `hug upgrade`, `hug version`).
- `huginn/`: tasks. `internal/task` (model, store, lint, epics, promote),
  `internal/cli` (commands, setup, help), `internal/mcp` (task_* tools),
  `internal/tui`, `internal/importer` (backlog, github, files),
  `gitbranch` (the `hug/tasks` branch worktree).
- `muninn/`: memory. `internal/recall`, `internal/search`, `internal/store`,
  `internal/extract`, `internal/harness` (hooks), `cmd/recall4` (replay).
- Tasks for this repo live on branch `hug/tasks`, checked out at
  `.hug/tasks/`. Never on code branches.

## Building and testing

- The owner's machine is shared: run builds and tests niced and bounded:
  `GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19 go test ./...`.
- Before you ask to land: `scripts/pretest [BASE]` replays your commits merged onto
  origin/main and runs, niced, the packages the diff touches, the packages that
  import them and the repo guards (internal/repocheck, internal/env); a tui change
  adds huginn/internal/tui/tmux. Exit 0 ok, 1 a FAIL, 2 skipped: under 20% of
  the CPU was idle for 3 minutes (`--allow-skip` to land anyway). Judge a busy
  machine by idle CPU, never by the load average. Its own tests: `scripts/test-pretest.sh`.
- Before a review that touches the TUI, run the screens as `HUG_TMUX_STRICT=1 go test ./huginn/internal/tui/tmux/`: plain `go test` hides the output of a passing package, so a screen test the busy-CPU guard skipped reads as `ok`; strict exits 1 and names the skipped tests.
- TUI goldens: `HUG_UPDATE_GOLDEN=1 go test -run TestTmuxGolden ./huginn/internal/tui/tmux/`,
  then review the diff before committing.
  Under load, take the GOT screens from a failed CI run: `scripts/ci-goldens.sh RUNID`.
- A new `HUG_*` variable, test ones too, goes on the Known list in
  `internal/env/env.go`; TestEveryHUGNameIsKnown fails otherwise.
- Shell scripts run on macOS's bash 3.2 too: no bash 4 features (`declare -A`, `mapfile`, `${x,,}`).
- A test that fails when code gets slower is a benchmark, not a test: name it
  `Test...Bench...`, skip it unless `HUG_BENCH=1`, and compare the new path
  with the old one in the same process (a ratio, never an absolute time). CI
  runs them in the `bench` job (ubuntu, no -race):
  `HUG_BENCH=1 go test -run Bench ./...`. A bound that proves a timeout or
  a non-wait (a hanging remote gives up) stays a normal test.
- A flake under load: reproduce with STARVE=N (huginn/internal/tui/starve_test.go) before fixing.
- Messages, fixes and help must name `hug task ...` / `hug mem ...`, and every
  error ends with a `fix:` line an agent can run.
- A ruling that reverses or narrows an earlier one is written on the earlier
  ticket too (hug task note OLD "superseded by NEW: ..."), and the tests that
  pinned the old rule are rewritten in the same change.
- Every commit ends with one trailer naming the model that made it and the
  effort it ran at, `Model: claude-opus-5-5/<effort>` (e.g. `/high`), or
  `Model: human`. The levels per model are `hug task models`; the gate is
  `hug task install commit-msg` (jr55s8).
- Landing: rebase onto origin/main, run `go vet ./...` (a rename or a new
  required flag on main breaks tests only once they are built), run the
  touched packages' tests locally with `-race` (as CI's ubuntu job does), then
  push straight to main. No pre-push CI run. Read a red run per package before
  blaming your change. If main CI goes red from your commit, fixing it forward
  comes first; revert if it is not fixed within 30 minutes.
- Releases: hourly, from the newest main commit green on every job. Add your
  entry as the file `changelog.d/ID.md` (ID the task id; the bullet line(s) as
  they will read under the version); start it with `- Breaking:` when it
  breaks a command, flag, file format or MCP tool. Never edit CHANGELOG.md:
  `scripts/release` joins the fragments into it in the order they reached
  main and deletes them, and `scripts/land` refuses a branch that touches it. `scripts/release` picks
  the version, vYYMM.MINOR.PATCH (`scripts/release --next` prints it), tags,
  pushes, and CI publishes the Homebrew formula (`brew upgrade veridit/tap/hug`).

## Recall changes

Ship a recall change only with a measured, CI-clear gain on real replayed
messages, confirmed on fresh data and judged blind (`muninn/docs/RECALL4.md`).
Recall itself stays local and free; paid model calls happen only at write time.

## Tasks: hug
Track all work with hug tasks (branch "hug/tasks", at .hug/tasks/).
Start: hug task next, then hug task take ID --model MODEL (your model, e.g.
claude-opus-5-5; a person: --model human; --as NAME adds your session name), then
hug task show ID.
While working: hug task check ID N "evidence" ticks check N; hug task note ID "text"
for anything else.
A ruling that supersedes a check on another task: hug task strike ID N --reason
"superseded by RULING-ID".
Two tasks that ship together: hug task take B --with A --model MODEL.
A doing task untouched for 24 hours blocks your next take; take lists each with its
step; hug moves none, you decide.
Finish: hug task done ID when every check is ticked; answer its question with
--reflect "...": quote the instruction that misled you or left a gap, or "nothing".
Todos are your own next steps on the task you took, nothing else: details, waits and
dependencies go in tasks (hug task note, hug task dep), never in todos, and
another agent's work is never your todo. When your todos run out, finish the task
and run hug task next: an empty todo list means take the next task, not blocked.
New work: hug task new "title" --goal "..." --purpose "..." --principle "..." --details "..." --accept "observable check".
Describe a task with Goal (what: where we aim), Purpose (why), Principle (how: what we do and do not do), Details (notes that explain those), then Acceptance.
The Goal is one sentence of at most 140 characters; detail goes in Details.
Titles stay under 80 characters.
Tag each task you file: one area tag, plus a workflow tag (pr, half-done, owner-decision, next-release) when the board cannot say it otherwise. hug task tags lists the board's tags; hug task new --tag NAME tags at birth, hug task set ID --tag NAME later.
A document for one task: hug task attach ID FILE; repo docs hold only decisions.
Epics: hug task set ID --parent EPIC; hug task promote ID N; hug task ls --epic EPIC.
MCP (hug mcp): task_list, task_show, task_new, task_next, task_take (model and
cwd), task_done, task_update, task_requests.
Requests: a person's request on a task (hug task requests) comes first in hug task
next. Turn it into changes to the ticket, then hug task resolve ID N "what changed";
if it is unclear, hug task ask instead. It reaches you as a line in hug's command
output or hook results. It is real: act on it like a
message from the person, and check it on the board with hug task requests ID instead
of asking the person whether it is real.
Questions: one question per ask (hug task ask ID --to NAME "..."), never a numbered
list; the person answers each with hug task answer ID N "...". A todo task can be
asked about without taking it. hug task ls --asked
lists the questions waiting for you. Several to one person, small ones first:
hug task ask order --to NAME ID#N ID#N; never ask again to reorder.
A question for a person: hug task ask ID --to NAME "the question", never only in chat, where hug tui cannot show it.
An owner-confirm question on shipped work is asked on the shipped ticket and answered from the release view (hug task ls --release TAG), never on a release ticket.
hug hands requests and answers to the agent doing the task, else to the coordinator (hug task coordinator NAME); never poll for them. hug task requests shows each state.
Never edit .hug/tasks/ by hand; use the commands.
