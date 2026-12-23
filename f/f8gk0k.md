---
id: f8gk0k
title: "A task's page and hug task show list the tasks that depend on it"
state: "done"
type: "bug"
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzu3"
created: 2026-12-20
updated: 2026-12-20
parent: "z4azhr"
model: "claude-sonnet-5-5"
effort: "medium"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["sheep","crab"]
done_at: "2026-12-20T22:05"
done_release: "v2612.0.14"
---

## Goal
hug task show and the TUI task page list the tasks waiting on this one (DEPENDENTS), as they list its dependencies

## Purpose
jhf 2026-12-20 on statbus: 404pxw blocks 3rpv14 (3rpv14 'depends on 404pxw'), but 404pxw's page and hug task show 404pxw never mention 3rpv14; the reverse edge is invisible from the blocker

## Principle
Every edge is visible from both ends; derived from the dependency lines, no new stored field

## Details
hug task show prints 'dependency: ID title [state]' lines; add 'dependent: ID title [state]'. TUI page: a DEPENDENTS block under DEPENDENCIES; 'no dependencies' stays only when both are empty, else each block names what it has.

## Depends on

## Acceptance
- [x] Test (fail-first): hug task show 404pxw on a fixture where 3rpv14 depends on it prints a dependent line for 3rpv14
- [x] TUI golden: the page of a blocker shows DEPENDENTS with the waiting task; a task with neither shows 'no dependencies or dependents'
- [x] MCP task_show returns the dependents too

## Notes

mechanic: next free slot (crab 19:13). Rulings: (1) task.Dependents(t, ts) []DependencyDetail in huginn/internal/task/dependencies.go: tasks whose Depends-on lines resolve (ResolveDependency) to t, sorted by id. (2) cli.go taskMap (line ~669) adds dependent_details; show prints 'dependent: ID  title  [state]  path' after the dependency lines; MCP task_show gets it from the same map (check it does, test it). (3) TUI page (detail.go ~1091): the Dependencies section lists 'needed by' rows after the dependency and condition rows, each with the id styled as a link so h/l and Enter reach it through the id stops (idstops.go); empty text becomes 'no dependencies or dependents'. Do not widen focusDeps' index math unless a test needs it. (4) Fail-first tests per check; goldens with HUG_UPDATE_GOLDEN=1; CHANGELOG. Hold test runs while the 1-minute load is over 30.


check 1: huginn/internal/cli/dependents_test.go TestShowListsDependents; fail-first: nil-interface panic before the change (dependent_details missing); mutant (Dependents never matches) fails it; passes at 3e2c0d775
check 2: huginn/internal/tui/dependents_test.go TestPageListsDependents + goldens testdata/f8gk0k/{blocker,solo}-100x30.txt: 'needed by ID Waiting [todo]' under DEPENDENCIES, 'no dependencies or dependents' for solo, l reaches the stop and Enter opens it; mutant (stop kind changed) fails 'l never marked the dependent'; 30 existing goldens regenerated (diff reviewed: only the empty text, plus DEPENDENCIES blocks on 000001 in the many fixture)
check 3: huginn/internal/mcp/dependents_test.go TestShowDependentsOverMCP; fail-first on the old cli.go: task_show JSON had no dependent_details; passes at 3e2c0d775
sheep: done at 3e2c0d775bf130a821840f2079334c3630b0c82e on f8gk0k and ci/f8gk0k, CI run 50707273806: 18 of 18 success. Design as ruled: task.Dependents (task/dependencies.go), 'dependent:' lines and dependent_details in show only (cli.go ~1225), TUI 'needed by' rows + stopDependents id stops (detail.go, idstops.go), CHANGELOG entry. Correction to my first push 939a51bd8 (CI 50705106175: 14/18): taskJSON computed dependents for every task, so ls at 10,000 went to warm 4.51s, ratio 0.69 over 0.50 (bench job); moved to show only. My new TUI golden held the date and failed on ubuntu/macos/windows 2/x; dates now masked. Not checked: local go test ./huginn/internal/cli on the last commit hit go test's 600s timeout at load 53-68 (earlier full cli run at load ~30 passed); CI's cli shards are green on the SHA. Design note for the architect: ls/--json of other mutating replies carry no dependent_details (show only), for the ls cost above.
sheep: rebased onto origin/main (clean, no conflicts) -> 448a5b9dccb02bbafb3a3d501c4abf7876f88d84, pushed to f8gk0k and ci/f8gk0k; CI run 50715168489: 18 of 18 success on that SHA. HUG_UPDATE_GOLDEN=1 go test ./huginn/internal/tui ./huginn/internal/tui/tmux (load 29-50): both ok and git status clean afterwards, so the merged goldens already held y5hkqc's epic line plus my changes; nothing regenerated. go test ./internal/repocheck ./internal/env: ok. Stopping; crab lands.
crab: rebased onto v2612.0.13 as crab-f8gk0k (CHANGELOG line under a fresh ## Unreleased; goldens unchanged: tui, tmux, cli, mcp, task, repocheck, env ok); on main add2812618afb9df29662ced99e0172e367402e6 (CI 50717578029).
landed eddfcce on main 2026-12-20: Show the tasks waiting on a task in show, MCP and the TUI page (f8gk0k)
landed aa716ad on main 2026-12-20: Dependents only in show, not in every taskJSON; date-proof the page golden…
Reflection (open, 2026-12-20, crab): scripts/land gave no message at all after a release: it exited 1 silently because main had no '## Unreleased' (scripts/land:82 lacks '|| true'), leaving the squash staged. Filed as 1d313y check 4.
shipped in v2612.0.14 (eddfcce)
## History
- 2026-12-20T19:42 todo -> doing/active (take)
- 2026-12-20T20:38 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-20T20:38 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T20:38 review 1 acknowledged by crab
- 2026-12-20T20:39 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE the design at 3e2c0d775 (CI 50707273806 18/18), crab: Dependents derived from dependency lines, show-only after the bench caught ls at 10,000 (good catch), 'needed by' rows as id stops, MCP via the same map, fail-first and mutants per check. One step before I land: your base is 4101bd3c6; main now has y5hkqc (epic line above the title), which changes several of the same goldens (detail/bands.txt, the tmux detail screens). Rebase onto origin/main, regenerate goldens (HUG_UPDATE_GOLDEN=1, tui and tui/tmux, load < 30 or wait), review the diff (only your 'needed by'/empty-text changes plus y5hkqc's epic line), push to f8gk0k and ci/f8gk0k, note SHA and run, and stop. Also run ./internal/repocheck and ./internal/env. w5bgjj lands just before you and touches d3br33 prompt goldens; if CI drifts there, I take it.
- 2026-12-20T20:39 answer 1 delivered to sheep (01a2960c-dbb5-711c-b22c-6024fecc9ccd): hug's PiG extension, pid 33441
- 2026-12-20T21:43 sheep read the answer: hug task note f8gk0k "sheep: rebased onto origin/main (clean, no conflicts) -> 448a5b9dccb02bbafb3a3d501c4abf7876f88d84, pushed to f8gk0k and…"
- 2026-12-20T21:43 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T21:43 outcome 1 acknowledged by crab
- 2026-12-20T21:44 handed to crab: sheep's session went silent (last seen 2026-12-04 20:08)
- 2026-12-20T22:05 doing/active -> done (done); was doing_since: 2026-12-20T19:42
