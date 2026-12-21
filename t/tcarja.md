---
id: tcarja
title: "hug land ID lands an approved task's commits on main after CI"
state: "doing"
type: feature
priority: "high"
assignee: ["jaguar"]
labels: []
rank: "zzzzzzzzzzy8"
created: 2026-12-20
updated: 2026-12-20
parent: "g681hf"
doing_since: "2026-12-21T01:03"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["jaguar"]
---

## Goal
hug land ID takes an approved task to main: replay, CI on the exact commit, fast-forward, a note and a message

## Purpose
jhf 2026-12-20: landing is crab's shell chains (scripts/land, crab-ci-wait.py, cherry-pick loops, CHANGELOG resolve), rewritten each time and invisible to hug; a red CI or a conflict surfaces only if crab is watching

## Principle
Land only an approved SHA whose CI is all green; never rerun a red job; main moves by fast-forward only; every outcome is a note on the task and a message to whoever ran it

## Details
Steps: (1) refuse unless the task has an APPROVE answer naming a SHA on its branch. (2) replay that branch's commits onto origin/main in a scratch worktree; CHANGELOG.md conflicts keep both sides under ## Unreleased, one line per task; any other conflict stops with the file list. (3) push ci/ID-land and wait for every job (the same wait as hug task wait --ci). (4) promote that exact SHA to main fast-forward only, retrying network errors up to 3 times. (5) note 'on main SHA (CI RUN N/N)' and message the caller; red or conflict: a note with the failing job or files and a fix: line. One land at a time per repo; a second waits and replays on the newer main. Today: scripts/land, crab-ci-wait.py, cl-resolve.py.

## Depends on

- gwzv4x
## Acceptance
- [ ] Test: an approved task with a green CI fake lands by fast-forward and gets the on-main note
- [ ] Test: a red job stops it with the job's name in a note, no rerun, main unchanged
- [ ] ~~Test: a CHANGELOG conflict is resolved keep-both under ## Unreleased; a code conflict stops with the files~~ (not relevant: 1d313y (on main): no CHANGELOG resolve any more; land refuses a branch that edits CHANGELOG.md. Replaced by check 5., crab, 2026-12-21)
- [ ] @crab: lands three tasks in a row with hug land and no shell chain
- [ ] Test: a code conflict on the replay stops with the file list and a fix: line; a branch that edits CHANGELOG.md is refused (changelog.d/ID.md)

## Notes

crab 16:47: replaying h31csj, keeping both sides of a CHANGELOG conflict duplicated the entry the AMEND rewrote (old and new line). Land must treat a branch's rewritten entry (same task id, same opening) as a replacement, and run go build/vet before pushing: the replay also hit a semantic clash (Config.now declared in both 2z2kdh's live.go and h31csj's idle.go).

crab 00:59 (jhf: structure, not doctrine): tonight's evidence. A crab shell chain waited on jcode bg status files with grep '"running"', which matches the event history: xkc80k, y5hkqc and w5bgjj sat 3 h with CI green. A replay of w5bgjj applied its CHANGELOG line under the released v2612.0.12 without conflict. hug land owns the queue so no caller writes wait glue: priority up.

crab 01:39 evidence: TUI tasks in flight each regenerate dozens of goldens (f8gk0k 30, vm3vm8 ~20, y5hkqc 3, w5bgjj 1) against their own base; every land after the first drifts on screens it never touched (w5bgjj red twice tonight). hug land should know which goldens a branch changed and which main changed since its base, and say 'regenerate on the replay' before pushing, not after a CI round.

crab rulings for the builder (06:03): (1) hug land ID [ID...] is a Go command (huginn/internal/cli), for any repo, not only hug: it lands each ID in turn, blocking, printing one progress line per step; scripts/land stays until hug land replaces it in AGENTS.md. (2) Refuse unless the task's newest review answer starts APPROVE and names a SHA that is the tip of the task's branch on origin (the branch recorded at take, or ID-named). (3) Replay in a detached worktree hug owns under the git common dir, at origin/main, merge --no-ff --no-commit; any conflict stops with the files; a diff touching CHANGELOG.md is refused with fix: changelog.d/ID.md (1d313y). (4) Before pushing: run the repo's pretest when it has one (scripts/pretest present, or a land.pretest command in the board config), on the replay; a FAIL stops with its first failing line; exit 2 (skipped for load) stops unless --allow-skip. (5) Push ci/ID-land; wait for that exact SHA's run with the same code hug task wait --ci uses; all jobs success, count from the run itself; red: note the failing job names, never rerun, main unchanged. (6) Promote by fast-forward push of that SHA to main, 3 tries on network errors; if main moved, replay again once and repeat from (4). (7) Every outcome is a note on the task ('on main SHA (CI RUN N/N)' or the failure with a fix: line) and a hug msg to the caller; deduce then marks it landed. (8) One land per repo at a time: a lock in the git common dir naming holder pid and ID; a second hug land waits for it and says so. (9) Tests with a fake gh and scratch remotes, as scripts/test-land.sh does; checks 1, 2, 5. Check 4 is mine after release. Entry as changelog.d/tcarja.md. Ask crab for anything outside this.


jaguar: step 1 done. Failing tests SHA 50e538850ae14392c4f400f64bf7c271b6c576bb pushed to ci/tcarja-failfirst; CI run 50740483717 red (conclusion failure; secrets, bench, test-shards success, every test (ubuntu|macos|windows) job failure). Failing line: 'hug land is not built yet' under --- FAIL: TestLand* (e.g. TestLandRefusesChangelogEdit, TestLandPretestSkippedStopsUnlessAllowed), from huginn/internal/cli/land_tcarja_test.go (18 tests: green ff land, red job, run on another sha, code conflict, CHANGELOG refused, no-APPROVE/not-tip/never-reviewed, pretest FAIL/exit 2/--allow-skip/board config, main moved once and twice, push retry x3, lock wait, dead holder, several IDs). Windows jobs failed too for lack of a skip: the fixtures need sh; the next SHA skips them there. Design choices I made where rulings are silent (say if wrong): ci/ID-land is pushed with --force (a land after a red one, or the replay after a moved main, pushes a new SHA to it; main is never forced); pretest config is hug.toml [land] pretest = "..." or top-level land.pretest; progress lines are 'land ID: ...' on stdout; the lock file is <git-common-dir>/hug-land.lock containing 'PID ID'; the replay worktree is <common>/hug-land/replay.
## History
- 2026-12-21T01:03 todo -> doing/active (take)
