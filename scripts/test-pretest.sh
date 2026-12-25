#!/usr/bin/env bash
# Tests scripts/pretest in a scratch clone of a scratch bare remote holding a
# tiny Go module, with a fake `go test` on PATH that records its arguments
# (`go list` is the real one). Touches no real repo, board or CI. Nothing here
# sleeps: PRETEST_SLEEP is a fake that records.
# Usage: scripts/test-pretest.sh      (prints PASS/FAIL per case; exit 1 on any FAIL)
set -uo pipefail
# matches is grep -q that reads all of its input: grep -q leaves at the first match,
# and under pipefail the writer's SIGPIPE then fails the check at random (bhw8he).
matches() { local r=0; grep -q "$@" || r=$?; cat >/dev/null; return $r; }
here="$(cd "$(dirname "$0")" && pwd)"
CALLER_TMP="${TMPDIR:-/tmp}"
# what the caller's shared real-git folder links to now; case 16 reads it again (amq7p7)
real_git_link() { readlink "$CALLER_TMP/hug-real-git-$(id -u)/git" 2>/dev/null || echo none; }
LINK_BEFORE="$(real_git_link)"
T="$(mktemp -d)"; trap 'rm -rf "$T"' EXIT
# Everything below, and every script it runs, writes under $T only.
export TMPDIR="$T/tmp"; mkdir -p "$TMPDIR"
export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@t GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@t
export FAKE="$T/fake"; mkdir -p "$FAKE/bin"
REAL_GO="$(command -v go)"; export REAL_GO

cat > "$FAKE/bin/go" <<'G'
#!/usr/bin/env bash
# list: the real go. test: record the arguments, the folder, the environment and
# the niceness, then answer ok (or FAIL when FAKE_GO_FAIL is set).
if [ "$1" = list ]; then exec "$REAL_GO" "$@"; fi
if [ "$1" = test ]; then
  shift
  { echo "args: $*"; echo "cwd: $(pwd -P)"; echo "env: GOMAXPROCS=$GOMAXPROCS GOFLAGS=$GOFLAGS nice=$(ps -o ni= -p $$ | tr -d ' ')"; [ -e moved.txt ] && echo "moved.txt: present"; [ -e branch.txt ] && echo "branch.txt: present"; } > "$FAKE/go.log"
  if [ -n "${FAKE_GO_SKIP:-}" ]; then # a strict tmux run that skipped screen tests (hx6xj7)
    echo "hug: 2 screen tests skipped: CPU busy: TestTmuxGolden, TestTmuxReload"
    echo "fix: go test ./huginn/internal/tui/tmux/ -run '^(TestTmuxGolden|TestTmuxReload)\$' -v"
    [ -z "${FAKE_GO_FAIL:-}" ] || echo "--- FAIL: TestDefect (0.00s)"
    [ -z "${FAKE_GO_BUILDFAIL:-}" ] || echo "FAIL	example.com/m/a [build failed]"
    echo "FAIL	example.com/m/huginn/internal/tui/tmux	0.01s"; exit 1
  fi
  for p in "$@"; do
    if [ -n "${FAKE_GO_FAIL:-}" ]; then echo "FAIL	$p	0.01s"; else echo "ok  	$p	0.01s"; fi
  done
  [ -z "${FAKE_GO_FAIL:-}" ]; exit $?
fi
if [ "$1" = run ]; then # the shared idle helper (r1vgmr): record, then answer FAKE_IDLE
  echo "run: $*" >> "$FAKE/idle.log"
  [ -z "${FAKE_IDLE_FAIL:-}" ] || { echo "cpuidle: cannot read" >&2; exit 1; }
  echo "$FAKE_IDLE"; exit 0
fi
exec "$REAL_GO" "$@"
G
# git: everything passes to the real git, except that a fetch is logged to
# $FAKE/fetches and fails (with $FAKE/fetchmsg) while $FAKE/failfetch holds a number above 0.
REAL_GIT="$(command -v git)"; export REAL_GIT
cat > "$FAKE/bin/git" <<'G'
#!/usr/bin/env bash
case " $* " in
  *" fetch "*)
    if [ -n "${FAKE_FETCH_LOG:-}" ]; then
      echo "$*" >> "$FAKE/fetches"
      n="$(cat "$FAKE/failfetch" 2>/dev/null || echo 0)"
      if [ "$n" -gt 0 ]; then echo $((n-1)) > "$FAKE/failfetch"; cat "$FAKE/fetchmsg" >&2; exit 128; fi
    fi ;;
esac
exec "$REAL_GIT" "$@"
G
chmod +x "$FAKE/bin/git"
printf '#!/bin/sh\necho slept "$@" >> "$FAKE/sleeps"\n' > "$FAKE/sleep"
chmod +x "$FAKE/bin/go" "$FAKE/sleep"
export PATH="$FAKE/bin:$PATH"
export PRETEST_SLEEP="$FAKE/sleep" FAKE_IDLE=100

# The scratch module: a <- b <- aa (imports; aa sorts before b), c alone, the guards, tui and tmux.
git init -q --bare "$T/origin.git"
git clone -q "$T/origin.git" "$T/work" 2>/dev/null
cd "$T/work" || exit 1
git checkout -q -b main
mkdir -p a aa b c e internal/env internal/repocheck huginn/internal/tui/tmux huginn/internal/tui/testdata scripts
printf 'module example.com/m\n\ngo 1.21\n' > go.mod
echo 'package a' > a/a.go
printf 'package b\n\nimport _ "example.com/m/a"\n' > b/b.go
echo 'package c' > c/c.go
printf 'package aa\n\nimport _ "example.com/m/b"\n' > aa/aa.go
echo 'package env' > internal/env/env.go
printf 'package e\n\nimport _ "example.com/m/internal/env"\n' > e/e.go
echo 'package repocheck' > internal/repocheck/r.go
echo 'package tui' > huginn/internal/tui/tui.go
echo 'package tmux' > huginn/internal/tui/tmux/tmux.go
echo 'package tmux' > huginn/internal/tui/tmux/tmux_test.go
echo golden > huginn/internal/tui/testdata/g.txt
printf '#!/bin/bash\necho ran > "$FAKE/land-ran"\n' > scripts/test-land.sh
echo '#!/bin/bash' > scripts/other.sh
git add -A; git commit -qm base; git push -q origin main
M="example.com/m"

fails=0; n=0
check() { # check NAME 'shell test'
  n=$((n+1)); if eval "$2"; then echo "PASS $1"; else echo "FAIL $1"; fails=$((fails+1)); [ -n "${OUT:-}" ] && printf '%s\n' "$OUT" | sed 's/^/    | /'; fi
}
has() { printf '%s\n' "$FAKEARGS" | matches -w -- "$M$1"; }       # the go test line names package $1
hasnt() { ! has "$1"; }
# run [ENV=...]: a fresh branch of main with the change in $CHANGE, then scripts/pretest.
branch() { git checkout -q -B "t$n" origin/main; }
commit() { git add -A; git commit -qm "t$n"; }
run() { rm -f "$FAKE/go.log" "$FAKE/sleeps" "$FAKE/idle.log" "$FAKE/land-ran"; OUT="$("$@" 2>&1)"; RC=$?; FAKEARGS="$(grep '^args:' "$FAKE/go.log" 2>/dev/null)"; }

# 1: a diff touching only a tmux test file runs the guards
branch; echo '// x' >> huginn/internal/tui/tmux/tmux_test.go; commit
run "$here/pretest"
check "1 tmux test file: internal/env and internal/repocheck run" 'has /internal/env && has /internal/repocheck && has /huginn/internal/tui/tmux && hasnt /c && hasnt /a && [ $RC = 0 ]'
check "1b it prints the package list before go test's ok lines" '[ "$(printf "%s\n" "$OUT" | grep -n "packages:" | cut -d: -f1)" -lt "$(printf "%s\n" "$OUT" | grep -n "^ok" | head -1 | cut -d: -f1)" ]'

# 2: a diff touching huginn/internal/tui runs its tmux package too
branch; echo '// x' >> huginn/internal/tui/tui.go; commit
run "$here/pretest"
check "2 tui change: tui and tui/tmux and the guards" 'has /huginn/internal/tui && has /huginn/internal/tui/tmux && has /internal/env && has /internal/repocheck && hasnt /c'
# 2b: a golden under tui/testdata counts for tui, so tmux too
branch; echo more >> huginn/internal/tui/testdata/g.txt; commit
run "$here/pretest"
check "2b tui testdata change: tui and tui/tmux" 'has /huginn/internal/tui && has /huginn/internal/tui/tmux'

# 3: reverse dependencies: a change to a runs b; c stays out
branch; echo '// x' >> a/a.go; commit
run "$here/pretest"
check "3 a changed: a, its importer b, b's importer aa (transitive), the guards, not c" 'has /a && has /b && has /aa && has /internal/env && hasnt /c && hasnt /e'

# 4: a file in testdata counts for the package that owns the folder
branch; mkdir -p c/testdata; echo x > c/testdata/f.txt; commit
run "$here/pretest"
check "4 c/testdata change: package c" 'has /c && hasnt /a && hasnt /b'

# 5: only scripts/: test-land.sh plus the guards, no other package
branch; echo '# x' >> scripts/other.sh; commit
run "$here/pretest"
check "5 scripts only: test-land.sh ran, the guards ran, nothing else" '[ -f "$FAKE/land-ran" ] && has /internal/env && has /internal/repocheck && hasnt /a && hasnt /c && hasnt /huginn/internal/tui'
branch; echo '// x' >> a/a.go; commit
run "$here/pretest"
check "5b no scripts change: test-land.sh does not run" '[ ! -f "$FAKE/land-ran" ]'

# 6: the diff decides on the replayed merge: main moved after the branch point
branch; echo '// x' >> c/c.go; echo x > branch.txt; commit
git checkout -q -B mv origin/main; echo moved > moved.txt; git add -A; git commit -qm moved; git push -q origin mv:main; git checkout -q "t$n"
run "$here/pretest"
check "6 tests run in a worktree that holds main's newer file and the branch's own, not your folder" 'grep -q "moved.txt: present" "$FAKE/go.log" && grep -q "branch.txt: present" "$FAKE/go.log" && ! grep -q "cwd: $T/work" "$FAKE/go.log"'
check "6b the temporary worktree is gone after" '[ "$(git worktree list | wc -l | tr -d " ")" = 1 ]'
# Judged by what pretest adds: under an inherited nice (the test run niced, as
# hug land runs it, p9eehn) the levels add up and macOS caps them at 20, so the
# level is 19 when this script runs at 0 and at least 19 when it is niced.
nice_of() { sed -n 's/.*nice=\([0-9]*\).*/\1/p' "$FAKE/go.log"; }
base_nice="$(ps -o ni= -p $$ | tr -d ' ')"
niced_ok() { lv="$(nice_of)"; [ -n "$lv" ] && [ "$lv" -ge 19 ] && { [ "$base_nice" != 0 ] || [ "$lv" = 19 ]; }; }
check "6c go test runs niced and bounded" 'grep -q "env: GOMAXPROCS=2 GOFLAGS=-p=2 nice=" "$FAKE/go.log" && niced_ok'
git fetch -q origin

# 6d: a slow machine is not a FAIL: go's 10-minute per-package default is lifted
check "6d go test gets -timeout 30m (go's default 10m read a slow niced run as FAIL)" 'grep -q "^args: -timeout 30m " "$FAKE/go.log"'

# 6e: pretest run under an inherited nice 19 (hug land runs it so) still runs go test niced
run nice -n 19 "$here/pretest"
check "6e pretest started niced still runs go test at nice 19 or more, exit 0" '[ $RC = 0 ] && nice_of | matches "^[0-9]" && [ "$(nice_of)" -ge 19 ]'

# 7: a conflict with the moved base refuses, with a fix line
git fetch -q origin; git checkout -q -B c-conflict origin/main
echo 'package c // branch' > c/c.go; git add -A; git commit -qm c-branch
git checkout -q -B mv origin/main; echo 'package c // main' > c/c.go; git add -A; git commit -qm c-main; git push -q origin mv:main
git checkout -q c-conflict
run "$here/pretest"
check "7 a merge conflict exits 1 with a fix: line" '[ $RC = 1 ] && printf "%s\n" "$OUT" | matches "^fix: "'
git fetch -q origin

# 8: a FAIL from go test exits non-zero and shows it
branch; echo '// x' >> a/a.go; commit
FAKE_GO_FAIL=1 run "$here/pretest"
check "8 FAIL: exit 1 and the FAIL line printed" '[ $RC = 1 ] && printf "%s\n" "$OUT" | matches "^FAIL"'

# 9: the CPU busy (idle under 20%), faked: waits 6 x 30 s (fake sleeps), skips, exit 2
branch; echo '// x' >> a/a.go; commit
FAKE_IDLE=5 run "$here/pretest"
check "9 idle 5%: exit 2, each package named skipped, go test never ran" '[ $RC = 2 ] && printf "%s\n" "$OUT" | matches "skipped: '$M'/a$" && printf "%s\n" "$OUT" | matches "skipped: '$M'/b$" && printf "%s\n" "$OUT" | matches "skipped: '$M'/internal/env$" && [ ! -f "$FAKE/go.log" ]'
check "9b it waited 6 times 30 s first (3 minutes), by the fake sleep" '[ "$(wc -l < "$FAKE/sleeps" | tr -d " ")" = 6 ]'
check "9c the refusal ends with a fix: line and names the idle share" 'printf "%s\n" "$OUT" | matches "^fix: " && printf "%s\n" "$OUT" | matches "CPU 5[.0]*% idle"'
FAKE_IDLE=5 run "$here/pretest" --allow-skip
check "9d --allow-skip: exit 0, still says skipped, go test not run" '[ $RC = 0 ] && printf "%s\n" "$OUT" | matches "skipped: " && [ ! -f "$FAKE/go.log" ]'
FAKE_IDLE=20 run "$here/pretest"
check "9e idle exactly 20% runs (the bound is idle >= 20)" '[ $RC = 0 ] && has /a && [ ! -f "$FAKE/sleeps" ]'
FAKE_IDLE=19.9 run "$here/pretest"
check "9g idle 19.9% waits and exits 2" '[ $RC = 2 ] && [ -f "$FAKE/sleeps" ]'
FAKE_IDLE=5 run "$here/pretest" --nope
check "9f an unknown flag exits 1 with a fix: line" '[ $RC = 1 ] && printf "%s\n" "$OUT" | matches "^fix: "'

# 10: fetch only the base branch; network errors and ref locks are waited out, one line each; others stop.
failfetch() { echo "$1" > "$FAKE/failfetch"; printf '%s\n' "$2" > "$FAKE/fetchmsg"; rm -f "$FAKE/fetches"; }
branch; echo '// x' >> a/a.go; commit
failfetch 0 ""; FAKE_FETCH_LOG=1 run "$here/pretest"
check "10 the fetch names the base branch, not every ref" '[ "$(grep -c "fetch --quiet origin main$" "$FAKE/fetches")" = 1 ] && [ "$(grep -c "fetch" "$FAKE/fetches")" = 1 ]'
failfetch 2 "ssh: connect to host github.com port 22: Operation timed out"; FAKE_FETCH_LOG=1 run "$here/pretest"
check "10b two connect errors then success: exit 0, one retry line each, waited twice" '[ $RC = 0 ] && [ "$(printf "%s\n" "$OUT" | grep -c "network error, retry ")" = 2 ] && [ "$(wc -l < "$FAKE/sleeps" | tr -d " ")" = 2 ] && has /a'
failfetch 1 "error: cannot lock ref 'refs/remotes/origin/hug/tasks': is at 1 but expected 2"; FAKE_FETCH_LOG=1 run "$here/pretest"
check "10c cannot lock ref is retried" '[ $RC = 0 ] && [ "$(printf "%s\n" "$OUT" | grep -c "network error, retry ")" = 1 ]'
failfetch 1 "git@github.com: Permission denied (publickey)."; FAKE_FETCH_LOG=1 run "$here/pretest"
check "10d an auth error stops at once: exit 1, says git fetch failed, a fix: line, no wait, no test" '[ $RC = 1 ] && printf "%s\n" "$OUT" | matches "git fetch failed" && printf "%s\n" "$OUT" | matches "^fix: " && [ ! -f "$FAKE/sleeps" ] && [ ! -f "$FAKE/go.log" ] && ! printf "%s\n" "$OUT" | matches "FAIL"'
failfetch 100000 "ssh: connect to host github.com port 22: Operation timed out"; FAKE_FETCH_LOG=1 run "$here/pretest"
check "10e a network that never comes back: 60 waits of 30 s (30m), then exit 1, git fetch failed and a fix: line" '[ $RC = 1 ] && [ "$(wc -l < "$FAKE/sleeps" | tr -d " ")" = 60 ] && printf "%s\n" "$OUT" | matches "git fetch failed" && printf "%s\n" "$OUT" | matches "30m" && printf "%s\n" "$OUT" | matches "^fix: "'
failfetch 0 ""

# 11 (r1vgmr): the load average is not read; the idle share decides
FAKE_IDLE=45 run env PRETEST_LOAD5=170 "$here/pretest"
check "11 load 170 but CPU 45% idle: runs, exit 0, no wait" '[ $RC = 0 ] && has /a && [ ! -f "$FAKE/sleeps" ]'
FAKE_IDLE=5 run env PRETEST_LOAD5=1 "$here/pretest"
check "11b load 1 but CPU 5% idle: waits 6 times, exit 2" '[ $RC = 2 ] && [ "$(wc -l < "$FAKE/sleeps" | tr -d " ")" = 6 ] && [ ! -f "$FAKE/go.log" ]'
check "11c pretest read the idle share through the shared helper (go run ./internal/cpuidle/cmd/cpuidle)" 'grep -q "^run: run ./internal/cpuidle/cmd/cpuidle" "$FAKE/idle.log"'
FAKE_IDLE_FAIL=1 run "$here/pretest"
check "11d a helper that cannot read: exit 1 with a fix: line, never a silent run" '[ $RC = 1 ] && printf "%s\n" "$OUT" | matches "^fix: " && [ ! -f "$FAKE/go.log" ]'

# 12 (sjcxpj): --extras runs only the script tests: no Go package, no CPU wait
branch; echo '# x' >> scripts/other.sh; echo '// x' >> a/a.go; commit
FAKE_IDLE=5 run "$here/pretest" --extras
check "12 --extras with scripts changed: test-land.sh ran, go test never ran, no wait, exit 0" '[ $RC = 0 ] && [ -f "$FAKE/land-ran" ] && [ ! -f "$FAKE/go.log" ] && [ ! -f "$FAKE/sleeps" ] && [ ! -f "$FAKE/idle.log" ]'
branch; echo '// x' >> a/a.go; commit
run "$here/pretest" --extras
check "12b --extras with no scripts change: nothing runs, exit 0" '[ $RC = 0 ] && [ ! -f "$FAKE/land-ran" ] && [ ! -f "$FAKE/go.log" ]'
branch; echo '# x' >> scripts/other.sh; commit
run "$here/pretest"
check "12c without --extras the same diff still runs the Go packages and the idle wait" '[ -f "$FAKE/land-ran" ] && has /internal/env && [ -f "$FAKE/idle.log" ]'

# 13 (ed2rtb): a tree in the middle of an operation, or with unmerged files, is refused before anything
# costs time: no fetch, no go, no wait. Uncommitted work alone is fine.
# conflict K: leaves the tree on branch "other" with K files that both "side" and "other" add.
conflict() {
  git fetch -q origin
  git checkout -q -B side origin/main; mkdir -p x; for i in $(seq 1 "$1"); do echo side > "x/f$i.txt"; done; git add -A; git commit -qm side
  git checkout -q -B other origin/main; mkdir -p x; for i in $(seq 1 "$1"); do echo other > "x/f$i.txt"; done; git add -A; git commit -qm other
}
refused() { # refused: no fetch, no go test, no idle read, no sleep
  [ $RC = 1 ] && [ ! -f "$FAKE/fetches" ] && [ ! -f "$FAKE/go.log" ] && [ ! -f "$FAKE/idle.log" ] && [ ! -f "$FAKE/sleeps" ]
}
finish() { git "$@" --abort >/dev/null 2>&1; git reset -q --hard; git checkout -q -f main; }
rm -f "$FAKE/fetches"
conflict 2; git rebase side >/dev/null 2>&1
FAKE_FETCH_LOG=1 run "$here/pretest"
check "13 a stopped rebase with conflicts: exit 1, no fetch, no go test, no wait" 'refused'
check "13a it says rebase and names both files" 'printf "%s\n" "$OUT" | matches "rebase" && printf "%s\n" "$OUT" | matches "x/f1.txt" && printf "%s\n" "$OUT" | matches "x/f2.txt"'
check "13b one fix: line for a rebase: git rebase --continue, or --abort" '[ "$(printf "%s\n" "$OUT" | grep -c "^fix: ")" = 1 ] && printf "%s\n" "$OUT" | grep "^fix: " | matches "git rebase --continue" && printf "%s\n" "$OUT" | grep "^fix: " | matches "git rebase --abort"'
finish rebase
conflict 2; git merge side >/dev/null 2>&1
FAKE_FETCH_LOG=1 run "$here/pretest"
check "13c a merge in progress: refused, says merge, fix: git merge --abort" 'refused && printf "%s\n" "$OUT" | matches "merge" && printf "%s\n" "$OUT" | grep "^fix: " | matches "git merge --abort"'
finish merge
conflict 2; git cherry-pick side >/dev/null 2>&1
FAKE_FETCH_LOG=1 run "$here/pretest"
check "13d a cherry-pick in progress: refused, says cherry-pick, fix: git cherry-pick --abort" 'refused && printf "%s\n" "$OUT" | matches "cherry-pick" && printf "%s\n" "$OUT" | grep "^fix: " | matches "git cherry-pick --abort"'
finish cherry-pick
git checkout -q -B rv origin/main; mkdir -p x; echo a > x/f1.txt; git add -A; git commit -qm a; A="$(git rev-parse HEAD)"; echo b > x/f1.txt; git add -A; git commit -qm b
git revert --no-edit "$A" >/dev/null 2>&1
FAKE_FETCH_LOG=1 run "$here/pretest"
check "13e a revert in progress: refused, says revert, fix: git revert --abort" 'refused && printf "%s\n" "$OUT" | matches "revert" && printf "%s\n" "$OUT" | grep "^fix: " | matches "git revert --abort"'
finish revert
# a stopped rebase with no conflict left (an edit stop) is still an operation in progress
conflict 1; git rebase side >/dev/null 2>&1; echo resolved > x/f1.txt; git add -A
FAKE_FETCH_LOG=1 run "$here/pretest"
check "13f a rebase stopped with every conflict resolved but not continued: still refused" 'refused && printf "%s\n" "$OUT" | matches "rebase"'
finish rebase
# unmerged files with no operation (a stash pop that conflicts)
git checkout -q -B sp origin/main; echo base > c/c.go; git add -A; git commit -qm sp-base
echo stashed > c/c.go; git stash -q; echo other > c/c.go; git add -A; git commit -qm sp-other
git stash pop >/dev/null 2>&1
FAKE_FETCH_LOG=1 run "$here/pretest"
check "13g unmerged files without any operation: refused, names the file, fix: line" 'refused && printf "%s\n" "$OUT" | matches "c/c.go" && [ "$(printf "%s\n" "$OUT" | grep -c "^fix: ")" = 1 ]'
git reset -q --hard; git stash drop -q 2>/dev/null; git checkout -q -f main
# twelve unmerged files: ten named, then a count
conflict 12; git merge side >/dev/null 2>&1
FAKE_FETCH_LOG=1 run "$here/pretest"
check "13h twelve unmerged files: ten named, then a count of the other two" 'refused && [ "$(printf "%s\n" "$OUT" | grep -c "x/f[0-9]*.txt")" = 10 ] && printf "%s\n" "$OUT" | matches "2 more"'
finish merge
# a linked worktree has its own rebase state: ask git where it is
git checkout -q -B wtb origin/main; git worktree add -q "$T/wt" -b wtb2 origin/main
( cd "$T/wt" && mkdir -p x && echo other > x/f1.txt && git add -A && git commit -qm wt-other )
git -C "$T/work" checkout -q -B side2 origin/main; mkdir -p x; echo side > x/f1.txt; git add -A; git commit -qm side2
( cd "$T/wt" && git rebase side2 >/dev/null 2>&1 )
rm -f "$FAKE/fetches"
FAKE_FETCH_LOG=1 run bash -c 'cd "$1" && exec "$2"' _ "$T/wt" "$here/pretest"
check "13i a rebase stopped in a linked worktree is refused too" 'refused && printf "%s\n" "$OUT" | matches "rebase"'
( cd "$T/wt" && git rebase --abort >/dev/null 2>&1 )
git worktree remove --force "$T/wt"; git checkout -q -f main
# uncommitted work alone: runs as today
branch; echo '// x' >> a/a.go; commit
echo '// dirty' >> c/c.go; echo scratch > untracked.txt
run "$here/pretest"
check "14 a dirty tree and an untracked file, no operation: runs, exit 0, go test saw package a" '[ $RC = 0 ] && has /a && printf "%s\n" "$OUT" | matches "uncommitted changes are not tested"'
git checkout -q -- c/c.go; rm -f untracked.txt

# 15 (jtjv0k): scripts/real-git.sh puts the git xcrun names first, only on a Mac, only
# when PATH's git is the stub, once; otherwise PATH is untouched. Fakes: uname, xcrun, a stub git.
mkdir -p "$T/rg/stub" "$T/rg/x" "$T/rg/real"
printf '#!/bin/sh\necho stub\n' > "$T/rg/stub/git"; printf '#!/bin/sh\necho real\n' > "$T/rg/real/git"
printf '#!/bin/sh\necho "$FAKE_UNAME"\n' > "$T/rg/x/uname"
printf '#!/bin/sh\n[ -z "$FAKE_XCRUN_FAIL" ] || exit 1\necho "$FAKE_XCRUN_OUT"\n' > "$T/rg/x/xcrun"
chmod +x "$T/rg/stub/git" "$T/rg/real/git" "$T/rg/x/uname" "$T/rg/x/xcrun"
# rg_git ENV...: the first git on PATH after sourcing the helper, run once, as "stub", "real" or other.
rg_git() { env REAL_GIT_STUB="$T/rg/stub/git" PATH="$T/rg/stub:$T/rg/x:/usr/bin:/bin" "$@" bash -c ". '$here/real-git.sh'; prefer_real_git; echo \"\${REAL_GIT_DIR:+dir}:\$(git)\""; }
check "15a a Mac whose git is the stub gets the git xcrun names" '[ "$(rg_git FAKE_UNAME=Darwin FAKE_XCRUN_OUT=$T/rg/real/git)" = dir:real ]'
check "15b not a Mac: PATH untouched" '[ "$(rg_git FAKE_UNAME=Linux FAKE_XCRUN_OUT=$T/rg/real/git)" = :stub ]'
check "15c xcrun fails: PATH untouched" '[ "$(rg_git FAKE_UNAME=Darwin FAKE_XCRUN_FAIL=1)" = :stub ]'
check "15d xcrun names no executable: PATH untouched" '[ "$(rg_git FAKE_UNAME=Darwin FAKE_XCRUN_OUT=$T/rg/none)" = :stub ]'
check "15e PATH's git is not the stub (a Homebrew git, a fake): PATH untouched" '[ "$(rg_git FAKE_UNAME=Darwin FAKE_XCRUN_OUT=$T/rg/real/git REAL_GIT_STUB=/nonexistent/git)" = :stub ]'
check "15f both scripts source the helper and call it" 'grep -q "real-git.sh\"; prefer_real_git" "$here/pretest" && grep -q "real-git.sh\"; prefer_real_git" "$here/ci-local-macos"'
check "15g two runs leave one folder, and a changed xcrun answer gives the new git" 'a="$(rg_git FAKE_UNAME=Darwin FAKE_XCRUN_OUT=$T/rg/real/git)"; b="$(rg_git FAKE_UNAME=Darwin FAKE_XCRUN_OUT=$T/rg/real/git)"; mkdir -p "$T/rg/real2"; printf "#!/bin/sh\necho real2\n" > "$T/rg/real2/git"; chmod +x "$T/rg/real2/git"; c="$(rg_git FAKE_UNAME=Darwin FAKE_XCRUN_OUT=$T/rg/real2/git)"; [ "$a" = dir:real ] && [ "$b" = dir:real ] && [ "$c" = dir:real2 ] && [ "$(ls -d "$TMPDIR"/hug-real-git-* | wc -l | tr -d " ")" = 1 ] && [ "$(ls "$TMPDIR"/hug-real-git-*/ | wc -l | tr -d " ")" = 1 ]'
# 16 (amq7p7): every other test run on this Mac takes its git from that folder.
check "16 the caller's shared real-git folder does not link into this test's folder" 'l="$(real_git_link)"; echo "$l" | matches -vF "$T" || { echo "it was $LINK_BEFORE, now $l"; false; }'

# 17 (hx6xj7): a strict tmux run that skipped screen tests follows the busy rule.
branch; echo '// x' >> huginn/internal/tui/tmux/tmux_test.go; commit
run env FAKE_GO_SKIP=1 "$here/pretest"
check "17a screen tests skipped: exit 2, names them, not 'go test failed'" '[ $RC = 2 ] && printf "%s\n" "$OUT" | matches "skipped: .*TestTmuxGolden, TestTmuxReload" && ! printf "%s\n" "$OUT" | matches "go test failed"'
run env FAKE_GO_SKIP=1 "$here/pretest" --allow-skip
check "17b --allow-skip: exit 0, says the tests were not run" '[ $RC = 0 ] && printf "%s\n" "$OUT" | matches "NOT run"'
run env FAKE_GO_SKIP=1 FAKE_GO_FAIL=1 "$here/pretest"
check "17c a defect and a skip together: exit 1, the defect shown" '[ $RC = 1 ] && printf "%s\n" "$OUT" | matches "FAIL: TestDefect"'

run env FAKE_GO_SKIP=1 FAKE_GO_BUILDFAIL=1 "$here/pretest"
check "17d a build failure beside a skip: exit 1" '[ $RC = 1 ]'
run env FAKE_GO_SKIP=1 FAKE_GO_BUILDFAIL=1 "$here/pretest" --allow-skip
check "17e a build failure beside a skip: exit 1 also with --allow-skip" '[ $RC = 1 ] && ! printf "%s\n" "$OUT" | matches "NOT run"'
branch; echo '// x' >> huginn/internal/tui/tmux/tmux_test.go; echo '# x' >> scripts/other.sh; commit
run env FAKE_GO_SKIP=1 "$here/pretest"
check "17f a changed script beside a skip: its test still runs, then exit 2" '[ $RC = 2 ] && [ -f "$FAKE/land-ran" ]'
run env FAKE_GO_SKIP=1 "$here/pretest" --allow-skip
check "17g the same with --allow-skip: its test runs, then exit 0" '[ $RC = 0 ] && [ -f "$FAKE/land-ran" ] && printf "%s\n" "$OUT" | matches "NOT run"'

echo "$((n)) cases checked, $fails failed"
[ "$fails" = 0 ]
