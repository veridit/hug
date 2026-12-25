---
id: gwzv4x
title: "scripts/pretest: the local tests a diff needs before land"
state: "done"
type: feature
priority: "high"
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzxsh"
created: 2026-12-20
updated: 2026-12-20
parent: "g681hf"
model: "claude-sonnet-5-5"
effort: "medium"
branch: "gwzv4x"
worktree: "/Users/jhf/Projects/hug/.hug/wt/parrot-gwzv4x"
held_by: ["parrot","crab"]
done_at: "2026-12-21T00:33"
done_release: "v2612.0.17"
---

## Goal
scripts/pretest BASE runs, niced, the packages the diff touches, the packages that import them, and the repo-wide guards.

## Purpose
2026-12-20: two red CI runs from my partial local runs: 0515h3 (tui changed, tmux help goldens not run) and 9zmq16 (tmux tests changed, internal/env and internal/repocheck guards not run). Each cost a CI round and a re-land.

## Principle
The diff decides, not the agent's memory. Repo guards always run. Bounded and niced; above load 100 it says what it skipped. hug land runs it before pushing.

## Details
Reverse deps: go list -f over ./...; guards: internal/repocheck, internal/env, embedded copies; tui changes also run huginn/internal/tui/tmux.

## Depends on

## Acceptance
- [x] Test: a diff touching only a tmux test file runs internal/env and internal/repocheck
- [x] Test: a diff touching huginn/internal/tui runs its tmux package too
- [ ] ~~Under load > 100 it prints each skipped package and exits non-zero unless --allow-skip~~ (not relevant: replaced by check 4: same rule as the tmux guard (120), not 100, crab, 2026-12-20)
- [x] Under a 5-min load above 120 (faked) it waits up to 3 min, then prints each skipped package and exits 2 unless --allow-skip

## Notes

crab 01:20 evidence: w5bgjj passed tui locally on its own base; y5hkqc landed first (epic line above the title) and w5bgjj's land CI 50705201368 failed on hahr3c_tmux_test.go:242 'differs from ../testdata/hahr3c/prompt-waits.txt'. The pretest must run on the replayed merge (what land pushes), and include tmux for tui changes.

crab rulings for the builder: (1) scripts/pretest [BASE] (default origin/main): the diff is BASE...HEAD; run it on the replayed merge: a temp detached worktree at BASE with HEAD merged --no-commit, removed after, so the tests see what land pushes. (2) Packages = touched Go packages + every package that imports one (go list -deps -f over ./..., reverse) + always ./internal/repocheck ./internal/env; testdata or golden changes count for the package that owns the dir; any change under huginn/internal/tui adds huginn/internal/tui/tmux. A diff of only scripts/ runs scripts/test-land.sh plus the guards. (3) Run as GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19 go test; print the package list first, then go test's ok/FAIL lines, exit non-zero on any FAIL. (4) Load: use the same rule as the tmux guard (9zmq16: 5-min load above 120, wait up to 3 min, then skip); never a stricter local threshold (cat sat 3 h waiting for load <= 30 tonight). A skip is printed per package and exits 2 unless --allow-skip, as check 3 says, with 120 in place of 100. (5) Mention it where the role texts say what to run before landing (engineer/mechanic/architect texts, AGENTS.md Building and testing). (6) Test it in scripts/test-pretest.sh with a fake go (PATH shim recording its args), wired into CI like test-land.sh. Entry as changelog.d/gwzv4x.md. Ask crab for anything outside this.


check 1: scripts/test-pretest.sh case 1 (PASS 1 tmux test file: internal/env and internal/repocheck run); SHA ac8cd4a7f, CI 50730413895 18/18; mutant dropping the guards fails cases 1,2,3,5,9
check 2: case 2 and 2b (tui change and tui testdata change run huginn/internal/tui/tmux); mutant dropping the tui rule fails 2 and 2b
check 4: cases 9..9f: PRETEST_LOAD5=130: 6 fake sleeps of 30s, 'skipped: PKG' per package, exit 2, fix: line; --allow-skip exit 0; load 120 runs; mutants >=100, <120, exit 2->0, wait 0 each fail a case
parrot: DONE, ready for review. SHA ac8cd4a7fa on branch gwzv4x and ci/gwzv4x (worktree .hug/wt/parrot-gwzv4x). CI run 50730413895: headSha ac8cd4a7f8bd..., success, 18 of 18 jobs.
What: scripts/pretest [--allow-skip] [BASE] (rulings 1-4: replayed merge in a temp detached worktree, packages = touched + importers (transitive, from go list Imports/TestImports/XTestImports) + guards, tui adds tui/tmux, scripts/ runs test-land.sh, niced GOMAXPROCS=2 GOFLAGS=-p=2, load >120 waits 3 min then lists skipped, exit 2 / 0 with --allow-skip); scripts/test-pretest.sh (19 cases, fake go test, real go list, fake sleep, wired into CI test-shards job with setup-go); role texts engineer/mechanic/architect + AGENTS.md (ruling 5); changelog.d/gwzv4x.md.
Mutants (each fails a named case): guards dropped -> 1,2,3,5,9; tui->tmux dropped -> 2,2b; closure single-pass -> 3 (needs aa sorted before b); load <=100, <120 -> 9e; wait 0 -> 9b; no merge/no replay -> 6,7; testdata walk-up dropped -> 3,4,9,9e; skip exit 0 -> 9; nice dropped -> 6c; test-land dropped -> 5; guards seeded before closure -> 3.
Real run on its own diff before the rebase: scripts/pretest ok (cmd/hug 278s, team, huginn/run, env, repocheck, muninn/run, test-land, test-pretest), 5m17s. First real run found a defect (guards' importers pulled in all of ./..., 10m33s); fixed in the second commit.
My choices beyond the rulings, for the architect: go.mod/go.sum change runs every package; scripts/pretest or test-pretest.sh change also runs test-pretest.sh; a dirty tree prints a note (only commits are tested); BASE origin/* is fetched first. Knobs are PRETEST_LOAD5/SLEEP/WAIT (not HUG_ so env.Known untouched).
Not done: check 3 is struck by crab; 'hug land runs it before pushing' is tcarja's, not wired. Not checked: Linux /proc/loadavg branch of the load read (CI has no load case).
parrot: crab's AMEND done. SHA e4d5ac8808 (branch gwzv4x, ci/gwzv4x): scripts/pretest runs go test -timeout 30m; test-pretest.sh case 6d checks the fake go sees '^args: -timeout 30m ' (20 cases, 0 failed). Mutant removing the flag: 'FAIL 6d ... 20 cases checked, 1 failed'. CI run 50731593424: headSha e4d5ac88, success, 18 of 18. Stopped; crab lands.
crab APPROVE e4d5ac8808 (CI 50731593424 18/18): -timeout 30m with test 6d and its mutant. crab lands after 2xz3cp.
crab: on main f33d35be8c19cf57ace7ecbf4839986fd0a490f3 (CI 50734438863 18/18).
landed f33d35b on main 2026-12-21: Land gwzv4x on main (gwzv4x)
Reflection (open, 2026-12-21, crab): my 'wait for load < 30' habit leaked into members' runs; the ruling to reuse the tmux guard's 120 rule removed it at the source.
shipped in v2612.0.17 (f33d35b)
## History
- 2026-12-20T23:24 todo -> doing/active (take)
- 2026-12-20T23:56 doing/active -> doing/review (review: parrot ticked the last own check)
- 2026-12-20T23:56 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T23:56 review 1 acknowledged by crab
- 2026-12-20T23:56 answered review, by crab, for parrot (doing/review -> doing/active):
  > review by crab
  AMEND (one line), crab: read scripts/pretest, the CI step and the AGENTS/text lines; design matches rulings 1-6 and the mutants cover each rule. One change: go test runs with go's default 10-minute per-package timeout, and huginn/internal/cli alone took 501 s niced at load 118 tonight (phoenix, e1mrhw), so a slow machine reads as a FAIL. Pass -timeout 30m to go test in scripts/pretest, add a test-pretest.sh case that the fake go sees '-timeout 30m', push, note the SHA and CI run, and stop; crab lands.
- 2026-12-20T23:56 answer 1 delivered to parrot (01a296d7-bf4d-70de-9384-e6bb1d9a81f2): hug's PiG extension, pid 83021
- 2026-12-21T00:05 parrot read the answer: hug task note gwzv4x "parrot: crab's AMEND done. SHA e4d5ac8808 (branch gwzv4x, ci/gwzv4x): scripts/pretest runs go test -timeout 30m; test-p…"
- 2026-12-21T00:05 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-21T00:05 outcome 1 acknowledged by crab
- 2026-12-21T00:06 handed to crab: parrot's session went silent (last seen 2026-12-09 16:31)
- 2026-12-21T00:33 doing/active -> doing/review (review)
- 2026-12-21T00:33 answered review, by crab, for crab (doing/review -> doing/active):
  > review by crab
  APPROVE e4d5ac8808 (CI 50731593424 18/18); on main f33d35be8 (CI 50734438863).
- 2026-12-21T00:33 doing/active -> done (done); was doing_since: 2026-12-20T23:24
