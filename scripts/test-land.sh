#!/usr/bin/env bash
# Tests scripts/land and scripts/release in a scratch clone of a scratch bare
# remote, with a fake gh/brew/hug on PATH. Touches no real repo, board or CI.
# The operator clone runs merge.conflictStyle=zdiff3 (the style that writes
# ||||||| lines, as on the operator's machine).
# Usage: scripts/test-land.sh      (prints PASS/FAIL per case; exit 1 on any FAIL)
set -uo pipefail
unset HUG_USER RELEASE_LOG
here="$(cd "$(dirname "$0")" && pwd)"
T="$(mktemp -d)"; trap 'rm -rf "$T"' EXIT
export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@t GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@t
# The fake runs have 8 jobs (jobs8); the real default is ci.yml's count.
export LAND_CI_JOBS=8
# ...and these names (the real list is ci.yml's, lib-land.sh's ci_job_names; mgph0a).
export LAND_CI_NAMES='secrets
bench
test (ubuntu-latest 1/1)
test (windows-latest 1/1)
test (macos-latest 1/2)
test (macos-latest 2/2)
test-shards
z'
export MODEL=test-model/none LAND_POLL_SLEEP=0 LAND_BREW_SLEEP=0 LAND_POLL_TRIES=2 LAND_REPO=x/y RELEASE_DATE=2030-01-02
export FAKE="$T/fake"; mkdir -p "$FAKE/bin"
export T

# gh answers per commit: ids-SHA lists the ci runs on SHA, jobs-ID its jobs,
# status-ID its "status conclusion" (default completed success), json-ID the
# whole run (headSha, jobs with steps; --json headSha is answered by jq on it, as gh --jq does). `run view`
# first runs $FAKE/on-view once, if there is one: a hook for "main moves after
# the checks, before the push".
cat > "$FAKE/bin/gh" <<'G'
#!/usr/bin/env bash
# pop FILE: a file of several lines answers one line per call; the last stays.
pop() { [ -f "$1" ] || return 1; if [ "$(wc -l < "$1")" -gt 1 ]; then head -1 "$1"; tail -n +2 "$1" > "$1.t"; mv "$1.t" "$1"; else cat "$1"; fi; }
arg() { local k="$1"; shift; while [ $# -gt 0 ]; do [ "$1" = "$k" ] && { echo "$2"; return; }; shift; done; }
case "$1 $2" in
  "run list")
    if [[ "$*" == *release.yml* ]]; then cat "$FAKE/release-ids" 2>/dev/null
    elif [[ "$*" == *--branch* ]]; then cat "$FAKE/land-ids" 2>/dev/null
    else cat "$FAKE/ids-$(arg --commit "$@")" 2>/dev/null; fi ;;
  "run view")
    if [ -f "$FAKE/on-view" ]; then bash "$FAKE/on-view"; rm -f "$FAKE/on-view"; fi
    if [[ "$*" == *"--json headSha"* ]]; then echo "$*" >> "$FAKE/gh-json.log"; jq -r "$(arg --jq "$@")" "$FAKE/json-$3"
    elif [[ "$*" == *"--json status"* ]]; then pop "$FAKE/status-$3" 2>/dev/null || echo "completed success"
    else cat "$FAKE/jobs-$3"; fi ;;
  "run watch") echo "watched $3"; exit "$(pop "$FAKE/watch-rc" 2>/dev/null || echo 0)" ;;
esac
exit 0
G
# brew: prints and logs its arguments; an `upgrade` exits with the next line of $FAKE/brew-upgrade-rc (the last stays; default 0) (cd9ydt).
cat > "$FAKE/bin/brew" <<'B'
#!/bin/sh
[ "$1" = "--repository" ] && { echo "$FAKE/tap"; exit 0; } # the folder, and only that
[ "$1" = "--cache" ] && { echo "$FAKE/cache/hug.tar.gz"; exit 0; }
echo brew "$@"; echo "$*" >> "$FAKE/brew.log"
[ "$1" = upgrade ] && echo "NO_AUTO_UPDATE=${HOMEBREW_NO_AUTO_UPDATE:-unset} $*" >> "$FAKE/brew.env"
[ "$1" = upgrade ] || exit 0
f="$FAKE/brew-upgrade-rc"; [ -f "$f" ] || exit 0
if [ "$(wc -l < "$f")" -gt 1 ]; then head -1 "$f"; tail -n +2 "$f" > "$f.t"; mv "$f.t" "$f"; else cat "$f"; fi | { read rc; exit "$rc"; }
B
# hug: version prints 3001.0.0; every call is logged; upgrade prints $FAKE/upgrade-out (z5v6fs).
cat > "$FAKE/bin/hug" <<'H'
#!/bin/sh
echo "$*" >> "$FAKE/hug.log"
case "$1" in
  upgrade) cat "$FAKE/upgrade-out" 2>/dev/null; exit 0 ;;
  apps) echo "hug apps: fake"; exit 0 ;;
  msg) if [ -f "$FAKE/msg-fail" ]; then echo "hug: no live session cx" >&2; exit 1; fi; exit 0 ;;
esac
# version: one line of $FAKE/hug-version per call, the last stays (a formula that lags the tag serves old lines first).
f="$FAKE/hug-version"; v=3001.0.0
if [ -f "$f" ]; then v="$(head -1 "$f")"; [ "$(wc -l < "$f")" -gt 1 ] && { tail -n +2 "$f" > "$f.t"; mv "$f.t" "$f"; }; fi
echo "hug $v"
H
# caffeinate: logs its arguments and its pid, then sleeps until killed (xq5eyn).
cat > "$FAKE/bin/caffeinate" <<'C'
#!/bin/sh
echo "$*" >> "$FAKE/caffeinate.log"
echo $$ > "$FAKE/caffeinate.pid"
exec sleep 3600
C
chmod +x "$FAKE/bin/"*
export PATH="$FAKE/bin:$PATH"

# mover MODE: someone else pushes to origin/main from the worker clone.
cat > "$T/mover" <<'M'
#!/bin/bash
cd "$T/work" || exit 1
git fetch -q; git checkout -q -B mv origin/main
case "${1:-plain}" in
  release) sed -i.b 's/^## Unreleased$/## v0.9.0 - 2030-01-05/' CHANGELOG.md; rm -f CHANGELOG.md.b; git rm -q -f --ignore-unmatch changelog.d/*.md ;;
  fragzz) mkdir -p changelog.d; echo "- entry ZZ" > changelog.d/zz.md; git add -A ;;
  fragmv) mkdir -p changelog.d; echo "- entry MM" > changelog.d/mm.txt; git add -A; git commit -qm "mover mm.txt"; git mv changelog.d/mm.txt changelog.d/mm.md ;;
  fragaa) mkdir -p changelog.d; echo "- entry AA" > changelog.d/aa.md; git add -A ;;
  plain) echo "$RANDOM$RANDOM" > "mv-$RANDOM.txt"; git add -A ;;
  empty) awk '/^## /{f=($0=="## Unreleased")} f&&/^- /{next} {print}' CHANGELOG.md > c.tmp; mv c.tmp CHANGELOG.md; git rm -q -f --ignore-unmatch changelog.d/*.md ;;
  restore) awk '/^## Unreleased$/{u=1} {l[NR]=$0} END{for(i=1;i<=NR;i++){ if(!u&&l[i]~/^## v/&&!d){print "## Unreleased\n\n- restored entry\n";d=1} print l[i]; if(u&&l[i]=="## Unreleased"){print "\n- restored entry"}}}' CHANGELOG.md > c.tmp; mv c.tmp CHANGELOG.md ;;
esac
git commit -qam "mover $1"; git push -q origin mv:main
M
chmod +x "$T/mover"

fail=0
check() { if "${@:2}"; then echo "PASS $1"; else echo "FAIL $1"; fail=1; fi; }
jobs8() { printf 'secrets\tsuccess\nbench\tsuccess\nr\tsuccess\nw\tsuccess\ns\tsuccess\nm\tsuccess\nu\tsuccess\nz\tsuccess\n'; }
RUN=100
green() { RUN=$((RUN+1)); echo "$RUN" > "$FAKE/ids-$1"; jobs8 > "$FAKE/jobs-$RUN"; rm -f "$FAKE/status-$RUN"; }

# Fixture: bare origin, a worker clone that makes branches, an operator clone (detached).
git init -q --bare -b main "$T/origin.git"
git clone -q "$T/origin.git" "$T/work" 2>/dev/null
cd "$T/work"
printf '# Changelog\n\n## Unreleased\n\n- base entry\n\n## v0.7.1 - 2030-01-01\n\n- old\n' > CHANGELOG.md
printf 'one\ntwo\nthree\n' > code.txt
git add -A; git commit -q -m base; git push -q origin HEAD:main
bf() { git checkout -q -B "$1" origin/main; }
frag() { mkdir -p changelog.d; printf '%s\n' "$2" > "changelog.d/$1.md"; git add "changelog.d/$1.md"; }
addentry() { sed -i.bak "s/^- base entry\$/- base entry\n$1/" CHANGELOG.md; rm CHANGELOG.md.bak; }
git fetch -q
bf a; printf 'one\nA\nthree\n' > code.txt; frag a "- entry A"; git commit -qam A; git push -q origin a
bf b; printf 'one\nB\nthree\n' > code.txt; git commit -qam B; git push -q origin b
bf c; frag c "- entry C"; printf 'new\n' > c.txt; git add c.txt; git commit -qam C; git push -q origin c
bf cl; addentry "- entry CL"; git commit -qam CL; git push -q origin cl
bf m; printf '<<<<<<< x\nq\n>>>>>>> y\n' > mark.txt; git add mark.txt; git commit -qam M; git push -q origin m
bf n; printf 'x\n||||||| base\ny\n' > mark3.txt; git add mark3.txt; git commit -qam N; git push -q origin n
git clone -q "$T/origin.git" "$T/op" 2>/dev/null; cd "$T/op"; git checkout -q --detach origin/main
git config user.name t; git config user.email t@t; git config merge.conflictStyle zdiff3
main0="$(git rev-parse origin/main)"
O="$T/origin.git"
L="$here/land"; R="$here/release"
out() { "$@" >"$T/o" 2>&1; echo $? >"$T/rc"; }
rc() { [ "$(cat "$T/rc")" = "$1" ]; }
has() { grep -qF -- "$1" "$T/o"; }
remote_has() { git -C "$O" rev-parse -q --verify "$1" >/dev/null; }
mainis() { [ "$(git -C "$O" rev-parse main)" = "$1" ]; }
nochange() { mainis "$main_before"; }

# --- land a: no ci run appears -> refuses; then promote a land merge
out "$L" a; check "land a: no run appears: refuses" rc 1
check "land a: says no ci run appeared, fix line" bash -c "grep -q 'no ci run appeared' '$T/o' && grep -q '^fix: gh run list' '$T/o'"
a_sha="$(git -C "$O" rev-parse ci/a-land)"
git checkout -q --detach origin/main
green "$a_sha"
out "$L" --promote "$a_sha"; check "promote a (land merge, 8/8): exit 0" rc 0
check "promote a: main is a" mainis "$a_sha"

# --- land b: code conflict
echo 5 > "$FAKE/land-ids"
out "$L" b; check "land b (code conflict): refuses exit 1" rc 1
check "land b: names code.txt" has "conflict in code.txt"
check "land b: fix line" has "fix: "
check "land b: nothing pushed to ci/b-land" bash -c "! git -C '$O' rev-parse -q --verify refs/heads/ci/b-land"
check "land b: worktree clean, no merge in progress" bash -c "[ -z \"\$(git status --porcelain)\" ] && ! git rev-parse -q --verify MERGE_HEAD"

# --- land c: a fragment next to the fragment of a, under zdiff3: no conflict (1d313y)
check "operator clone is zdiff3" test "$(git config merge.conflictStyle)" = zdiff3
out "$L" c; check "land c (fragment beside a's fragment, zdiff3): exit 0" rc 0
c_sha="$(git -C "$O" rev-parse ci/c-land)"
check "land c: the tree has both fragments" bash -c "git -C '$O' show $c_sha:changelog.d/a.md | grep -qx -- '- entry A' && git -C '$O' show $c_sha:changelog.d/c.md | grep -qx -- '- entry C'"
check "land c: CHANGELOG.md is what main had" bash -c "git -C '$O' diff --quiet $a_sha $c_sha -- CHANGELOG.md"
check "land c: Model trailer" bash -c "git -C '$O' log -1 --format=%B $c_sha | grep -q '^Model: test-model/none'"
check "land c: prints ci run" has "ci run: 5"
check "land c: no model refused" bash -c "env -u MODEL '$L' c >'$T/o2' 2>&1; grep -q '^fix: MODEL=' '$T/o2'"
green "$c_sha"
out "$L" --promote "$c_sha"; check "promote c: exit 0" rc 0
check "promote c: main is c" mainis "$c_sha"
git checkout -q --detach origin/main

# --- land refusals: CHANGELOG shape, markers committed on a branch
out "$L" cl; check "land cl (the branch edits CHANGELOG.md): refuses" rc 1
check "land cl: says it touches CHANGELOG.md" has "touches CHANGELOG.md"
check "land cl: fix line names changelog.d/ID.md" bash -c "grep -q '^fix: .*changelog.d/ID.md' '$T/o'"
check "land cl: nothing pushed" bash -c "! git -C '$O' rev-parse -q --verify refs/heads/ci/cl-land"
check "land cl: worktree clean, no merge in progress" bash -c "[ -z \"\$(git status --porcelain)\" ] && ! git rev-parse -q --verify MERGE_HEAD"
out "$L" m; check "land m (<<<<<<< committed on branch): refuses" rc 1
check "land m: names markers and file" has "conflict markers in mark.txt"
check "land m: nothing pushed" bash -c "! git -C '$O' rev-parse -q --verify refs/heads/ci/m-land"
out "$L" n; check "land n (||||||| committed on branch): refuses" rc 1
check "land n: names markers and file" has "conflict markers in mark3.txt"
out "$L" nosuch; check "land nosuch: refuses with fix" rc 1
out "$L" a; check "land a again (already in main): refuses saying what git said" rc 1
check "land a again: quotes git" has "Already up to date"

# --- land names the task (e1mrhw): 'Land BRANCH on main (ID)' when BRANCH holds exactly
# one 6-char token that is a task file on origin/hug/tasks; else the subject is unchanged
cd "$T/work"; git fetch -q
git checkout -q --orphan hugtasks; git rm -rq --cached . >/dev/null 2>&1; rm -rf ./* 
mkdir k j; echo t > k/k7m2qx.md; echo t > j/j9j9j9.md; git add k j; git commit -qm tasks; git push -q origin hugtasks:hug/tasks
git checkout -q -f main 2>/dev/null || git checkout -q -f -B main origin/main
for b in crab-k7m2qx crab-zzzzzz two-k7m2qx-j9j9j9; do bf "$b"; printf '%s\n' "$b" > "$b.txt"; git add "$b.txt"; git commit -qm "$b"; git push -q origin "$b"; done
cd "$T/op"; git fetch -q; git checkout -q --detach origin/main
subj() { git -C "$O" log -1 --format=%s "$(git -C "$O" rev-parse "ci/$1-land")"; }
out "$L" crab-k7m2qx; check "land crab-k7m2qx: exit 0" rc 0
check "land crab-k7m2qx: subject names the task" test "$(subj crab-k7m2qx)" = "Land crab-k7m2qx on main (k7m2qx)"
out "$L" crab-zzzzzz; check "land crab-zzzzzz: exit 0" rc 0
check "land crab-zzzzzz: no task, subject unchanged" test "$(subj crab-zzzzzz)" = "Land crab-zzzzzz on main"
out "$L" two-k7m2qx-j9j9j9; check "land two-k7m2qx-j9j9j9: exit 0" rc 0
check "land with two tasks in the name: subject unchanged" test "$(subj two-k7m2qx-j9j9j9)" = "Land two-k7m2qx-j9j9j9 on main"

# --- promote only a land merge
cd "$T/work"; git fetch -q; bf p; printf 'p\n' > p.txt; git add p.txt; git commit -qm P; git push -q origin p; p_sha="$(git rev-parse HEAD)"; cd "$T/op"
green "$p_sha"
out "$L" --promote "$p_sha"; check "promote: a descendant that is no land merge refuses" rc 1
check "promote: says not a land merge, fix line" bash -c "grep -q 'is not a land merge' '$T/o' && grep -q '^fix: MODEL=' '$T/o'"
check "promote: main unchanged" mainis "$c_sha"

# --- promote refusals on a real land merge f
cd "$T/work"; bf f; printf 'f\n' > f.txt; git add f.txt; git commit -qm F; git push -q origin f; cd "$T/op"
out "$L" f; check "land f: exit 0" rc 0
f_sha="$(git -C "$O" rev-parse ci/f-land)"
main_before="$c_sha"
RUN=$((RUN+1)); echo $RUN > "$FAKE/ids-$f_sha"
jobs8 | sed '3s/success/cancelled/' > "$FAKE/jobs-$RUN"
out "$L" --promote "$f_sha"; check "promote: 7 of 8 success refuses" rc 1
check "promote: says 7 of 8 and names the job" bash -c "grep -q '7 of 8 jobs success' '$T/o' && grep -q 'r=cancelled' '$T/o'"
check "promote: fix line" has "fix: gh run list"
check "promote: main unchanged (7/8)" nochange
{ jobs8; printf 'extra\tfailure\n'; } > "$FAKE/jobs-$RUN"
out "$L" --promote "$f_sha"; check "promote: 9 jobs, 8 success, 1 failure refuses" rc 1
check "promote: says 8 of 8 jobs of 9" has "8 of 8 jobs success (9 jobs)"
jobs8 > "$FAKE/jobs-$RUN"; echo "in_progress " > "$FAKE/status-$RUN"
out "$L" --promote "$f_sha"; check "promote: 8 success jobs but run not completed: refuses" rc 1
check "promote: says run is not completed success" has "not 'completed success'"
rm -f "$FAKE/status-$RUN"
LAND_CI_JOBS=0 out "$L" --promote "$f_sha"; check "promote: LAND_CI_JOBS=0 refuses" rc 1
check "promote: says LAND_CI_JOBS is not 1 or more" has "LAND_CI_JOBS=0"
: > "$FAKE/jobs-$RUN"; LAND_CI_JOBS=1 out "$L" --promote "$f_sha"; check "promote: a run with no jobs is never green" rc 1
check "promote: main unchanged (no jobs)" nochange
jobs8 > "$FAKE/jobs-$RUN"
rm -f "$FAKE/ids-$f_sha"; green "$c_sha"
out "$L" --promote "$f_sha"; check "promote: green run on ANOTHER sha only: refuses" rc 1
check "promote: says no ci run on this sha" has "no ci run on $f_sha"
check "promote: main unchanged (other sha)" nochange
green "$f_sha"

# --- main moves after the checks, before the push
printf '#!/bin/bash\n"$T/mover" plain\n' > "$FAKE/on-view"
out "$L" --promote "$f_sha"; check "promote: main moved after the check: refuses, no force" rc 1
check "promote: main is the mover's commit, not f" bash -c "[ \"\$(git -C '$O' rev-parse main)\" != '$f_sha' ] && [ \"\$(git -C '$O' log -1 --format=%s main)\" = 'mover plain' ]"
check "promote: fix line" has "fix: git fetch"
out "$L" --promote "$f_sha"; check "promote: later, main moved (first parent): refuses" rc 1
check "promote: says main moved, naming the first parent" has "the first parent of"
check "promote: fix line (land again)" has "fix: MODEL=NAME/EFFORT scripts/land BRANCH"

# --- release
# the version is computed (1yx6qj): vYYMM.MINOR.PATCH, RELEASE_DATE=2030-01-02 -> 3001
out "$R" --next; check "release --next: exit 0" rc 0
check "release --next: no tag this month -> v3001.0.0" bash -c "[ \"\$(cat '$T/o')\" = v3001.0.0 ]"
check "release --next: needs no MODEL" bash -c "MODEL= '$R' --next | grep -qx v3001.0.0"
git fetch -q; m1="$(git rev-parse origin/main)"
printf 'secrets\tsuccess\nbench\tsuccess\nx\tin_progress\n' > "$FAKE/jobs-1"; echo 1 > "$FAKE/ids-$m1"
out "$R"; check "release: not 8/8 refuses" rc 1
check "release: names the SHA and jobs" has "$m1"
check "release: fix line" has "fix: gh run list"
check "release: nothing tagged" bash -c "! git -C '$O' rev-parse -q --verify refs/tags/v3001.0.0"
rm -f "$FAKE/ids-$m1"; green "$a_sha"
out "$R"; check "release: green run on ANOTHER sha only: refuses" rc 1
check "release: says no ci run on main's sha" has "no ci run on $m1"
check "release: nothing tagged (other sha)" bash -c "! git -C '$O' rev-parse -q --verify refs/tags/v3001.0.0"
green "$m1"
out "$R" "$main0"; check "release: main moved (given SHA stale) refuses" rc 1
check "release: says main moved" has "main moved"
out "$R" 0.7.143; check "release: bad version refuses" rc 1
# 3cxk52: a release started detached tells HUG_USER at its end, on a die too: the last line and the log's path
check "release: no HUG_USER, no message" bash -c "! grep -q '^msg send' '$FAKE/hug.log'"
: > "$FAKE/hug.log"
HUG_USER=cx RELEASE_LOG="$T/rel.log" out "$R" 0.7.143; check "release: a die with HUG_USER still refuses" rc 1
check "release: a die sends one message to HUG_USER with the reason, the fix and the log path" bash -c "[ \"\$(grep -c '^msg send cx ' '$FAKE/hug.log')\" = 1 ] && grep -q 'is not vX.Y.Z' '$FAKE/hug.log' && grep -q '^fix: ' '$FAKE/hug.log' && grep -qF 'log: $T/rel.log' '$FAKE/hug.log'"
check "release: bad version says vX.Y.Z" has "is not vX.Y.Z"
# Unreleased empty on main
"$T/mover" empty; git fetch -q; m2="$(git rev-parse origin/main)"; green "$m2"
out "$R"; check "release: no non-empty ## Unreleased refuses" rc 1
check "release: says nothing to release, fix line" bash -c "grep -q 'nothing to release' '$T/o' && grep -q '^fix: .*changelog.d/ID.md' '$T/o'"
check "release: nothing tagged (empty Unreleased)" bash -c "! git -C '$O' rev-parse -q --verify refs/tags/v3001.0.0"
"$T/mover" restore
# a fragment on a branch made before zz.md but landed after it, and two direct commits: the
# release joins them in the order they reached main (zz, g, aa), not by name; mm.md
# arrives by a rename, which no commit adds, so it comes after them (nothing is dropped).
cd "$T/work"; git fetch -q; bf g; frag g "- entry G"; git commit -qm G; git push -q origin g; cd "$T/op"
"$T/mover" fragzz
out "$L" g; check "land g (a fragment): exit 0" rc 0
g_sha="$(git -C "$O" rev-parse ci/g-land)"; green "$g_sha"
out "$L" --promote "$g_sha"; check "promote g: exit 0" rc 0
"$T/mover" fragaa; "$T/mover" fragmv
git fetch -q; m3="$(git rev-parse origin/main)"; green "$m3"
# main moves after the checks (fake gh side effect): release must see it before pushing
printf '#!/bin/bash\n"$T/mover" plain\n' > "$FAKE/on-view"
out "$R"; check "release: main moved while releasing: refuses" rc 1
check "release: says main moved while releasing" has "main moved while releasing"
check "release: no tag on the remote" bash -c "! git -C '$O' rev-parse -q --verify refs/tags/v3001.0.0"
check "release: main is the mover's commit" bash -c "[ \"\$(git -C '$O' log -1 --format=%s main)\" = 'mover plain' ]"
# main moves between the last check and the push (pre-push hook): tag and main go together or not at all
git fetch -q; m4="$(git rev-parse origin/main)"; green "$m4"
printf '#!/bin/sh\n"$T/mover" plain\n' > "$T/op/.git/hooks/pre-push"; chmod +x "$T/op/.git/hooks/pre-push"
out "$R"; check "release: main moved at the push: refuses" rc 1
check "release: no tag on the remote without its main" bash -c "! git -C '$O' rev-parse -q --verify refs/tags/v3001.0.0"
check "release: main is the mover's commit (not the release)" bash -c "[ \"\$(git -C '$O' log -1 --format=%s main)\" = 'mover plain' ]"
rm -f "$T/op/.git/hooks/pre-push"
# gh run watch drops while the run is going, then the run succeeds (50zfjv):
# the release goes on to brew. Run as part of the real release below.
# cd9ydt: the tap lags the tag: brew upgrade fails once, then hug version prints the old version twice, then the new one
printf '1\n0\n' > "$FAKE/brew-upgrade-rc"; printf '3000.9.9\n3000.9.9\n3001.0.0\n' > "$FAKE/hug-version"
printf '1\n0\n' > "$FAKE/watch-rc"; printf 'in_progress \ncompleted success\n' > "$FAKE/status-9"
# a4mcvd: the tap is a clone; origin gets a formula commit the release must pull
git init -q --bare -b main "$FAKE/tap-origin"; git clone -q "$FAKE/tap-origin" "$FAKE/tap" 2>/dev/null
git -C "$FAKE/tap" commit -q --allow-empty -m "formula 0"; git -C "$FAKE/tap" push -q origin HEAD:main 2>/dev/null; git -C "$FAKE/tap" branch -q -u origin/main 2>/dev/null
# the local archive (a4mcvd): a fake build writes dist/NAME with fixed bytes; the formula lists its sha256
cat > "$FAKE/local-build" <<'LB'
#!/bin/sh
os=$(uname -s | tr '[:upper:]' '[:lower:]'); arch=amd64
case "$(uname -m)" in arm64|aarch64) arch=arm64 ;; esac
echo "GOMAXPROCS=$GOMAXPROCS GOFLAGS=$GOFLAGS nice=$(ps -o ni= -p $$ | tr -d " ")" > "$FAKE/build.env"
mkdir -p dist; printf 'the archive bytes of %s' "$1" > "dist/hug_${1#v}_${os}_${arch}.tar.gz"
LB
chmod +x "$FAKE/local-build"; export LOCAL_BUILD="$FAKE/local-build"
case "$(uname -m)" in arm64|aarch64) larch=arm64 ;; *) larch=amd64 ;; esac; los="$(uname -s | tr '[:upper:]' '[:lower:]')"
formula() { # VERSION SHA: a formula that lists this platform's archive
  mkdir -p "$T/tap2/Formula"; printf 'class Hug < Formula\n  on_x do\n    on_y do\n      url "https://x/releases/download/v%s/hug_%s_%s_%s.tar.gz"\n      sha256 "%s"\n    end\n  end\nend\n' "$1" "$1" "$los" "$larch" "$2" > "$T/tap2/Formula/hug.rb"
  git -C "$T/tap2" add -A; git -C "$T/tap2" commit -q -m "formula $1"; git -C "$T/tap2" push -q origin HEAD:main 2>/dev/null
}
git clone -q "$FAKE/tap-origin" "$T/tap2" 2>/dev/null
formula 3001.0.0 "$(printf 'the archive bytes of v3001.0.0' | { shasum -a 256 2>/dev/null || sha256sum; } | cut -d' ' -f1)"
# the real release
git fetch -q; m5="$(git rev-parse origin/main)"; green "$m5"; echo 9 > "$FAKE/release-ids"
HUG_USER=cx RELEASE_LOG="$T/rel2.log" out "$R"; check "release: 8/8, current, Unreleased and fragments filled: exit 0" rc 0
check "release: success sends one message to HUG_USER with the last line and the log path" bash -c "[ \"\$(grep -c '^msg send cx ' '$FAKE/hug.log')\" = 2 ] && tail -3 '$FAKE/hug.log' | grep -q '^msg send cx scripts/release: released v3001.0.0: hug upgrade reports no stale' && tail -1 '$FAKE/hug.log' | grep -qF 'log: $T/rel2.log'"
check "release: tag pushed" remote_has refs/tags/v3001.0.0
check "release: main is the merge" bash -c "git -C '$O' log -1 --format=%s main | grep -q 'Release v3001.0.0'"
git -C "$O" show main:CHANGELOG.md > "$T/cl2"
check "release: Unreleased became version+date" grep -q '^## v3001.0.0 - 2030-01-02$' "$T/cl2"
check "release: no ## Unreleased left" bash -c "! grep -q '^## Unreleased' '$T/cl2'"
check "release: the Unreleased line, then the fragments in landing order, in the new section" bash -c "[ \"\$(awk '/^## v3001.0.0/{f=1;next} /^## /{f=0} f&&NF' '$T/cl2' | tr '\n' '|')\" = '- restored entry|- entry ZZ|- entry G|- entry AA|- entry MM|' ]"
check "release: the new section sits above v0.7.1" bash -c "[ \$(grep -n '^## v3001.0.0' '$T/cl2' | cut -d: -f1) -lt \$(grep -n '^## v0.7.1' '$T/cl2' | cut -d: -f1) ]"
check "release: the fragments are deleted on main" bash -c "[ -z \"\$(git -C '$O' ls-tree -r --name-only main -- changelog.d)\" ]"
check "release: CHANGELOG commit has trailer" bash -c "git -C '$O' log -2 --format=%B main | grep -q '^Model: test-model/none'"
check "release: a dropped watch is watched again" has "gh run watch stopped while run 9 is 'in_progress '; watching again"
rm -f "$FAKE/watch-rc" "$FAKE/status-9" "$FAKE/brew-upgrade-rc" "$FAKE/hug-version"
check "release: brewed and hug version checked" bash -c "grep -q 'brew upgrade veridit/tap/hug' '$T/o' && grep -q 'prints 3001.0.0' '$T/o'"
check "release: a lagging tap: says which version it printed, twice" bash -c "[ \"\$(grep -c 'prints hug 3000.9.9, not 3001.0.0; trying again' '$T/o')\" = 2 ]"
check "release: a lagging tap: brew upgrade ran on each of the 3 tries" bash -c "[ \"\$(grep -c '^upgrade veridit/tap/hug\$' '$FAKE/brew.log')\" = 3 ]"
check "release: the local archive matches the formula: placed in brew's cache" bash -c "grep -q 'built here matches the formula' '$T/o' && [ \"\$(cat '$FAKE/cache/hug.tar.gz')\" = 'the archive bytes of v3001.0.0' ]"
check "release: the local archive is copied beside the cache path and moved in (no .part left)" bash -c "ls '$FAKE'/cache | grep -qv part && ! ls '$FAKE'/cache | grep -q part"
check "release: the local build runs niced, on 2 cores" bash -c "grep -qxE 'GOMAXPROCS=2 GOFLAGS=-p=2 nice=(19|20)' '$FAKE/build.env'"
check "release: says it builds here, niced" has "building hug_3001.0.0_${los}_${larch}.tar.gz here"
rm -rf "$FAKE/cache"
check "release: never runs brew update (a4mcvd)" bash -c "! grep -q '^update' '$FAKE/brew.log'"
check "release: every brew upgrade runs with HOMEBREW_NO_AUTO_UPDATE=1" bash -c "[ \"\$(grep -c '^NO_AUTO_UPDATE=1 upgrade' '$FAKE/brew.env')\" = 3 ] && ! grep -q 'unset' '$FAKE/brew.env'"
check "release: the tap was pulled (its head is origin's formula commit)" bash -c "[ \"\$(git -C '$FAKE/tap' rev-parse HEAD)\" = \"\$(git -C '$FAKE/tap-origin' rev-parse main)\" ]"
check "release: a lagging tap: a failed brew upgrade is a try, not the end" has "brew upgrade exited 1"
check "release: a lagging tap: ends released" has "hug version prints 3001.0.0: released"
check "release: hug apps install ran after brew" grep -qx 'apps install' "$FAKE/hug.log"
check "release: says no stale PiG extension" has "hug upgrade reports no stale PiG extension"
# xq5eyn: the release holds itself awake: -i -s, tied to its own pid, gone when it ends
check "release: caffeinate -i -s -w PID was started" bash -c "grep -qE '^-i -s -w [0-9]+\$' '$FAKE/caffeinate.log'"
check "release: caffeinate ended with the release" bash -c "[ -s '$FAKE/caffeinate.pid' ] && ! kill -0 \$(cat '$FAKE/caffeinate.pid') 2>/dev/null"
out "$R" v3001.0.0; check "release: existing tag refuses" rc 1
check "release: tag fix names release --next" has "fix: scripts/release --next"
out "$R" --next; check "release --next: same month, no Breaking -> v3001.0.1" bash -c "[ \"\$(cat '$T/o')\" = v3001.0.1 ]"
RELEASE_DATE=2030-02-11 out "$R" --next; check "release --next: next month -> v3002.0.0" bash -c "[ \"\$(cat '$T/o')\" = v3002.0.0 ]"
cd "$T/work"; git fetch -q; bf brk; frag brk "- Breaking: hug task foo is now hug task bar"; git commit -qm brk; git push -q origin brk; brk_sha="$(git rev-parse HEAD)"
bf brk2; awk '/^## v/&&!d{print "## Unreleased\n\n- Breaking: hug task foo is now hug task bar\n";d=1} {print}' CHANGELOG.md > c.tmp; mv c.tmp CHANGELOG.md; git commit -qam brk2; git push -q origin brk2; brk2_sha="$(git rev-parse HEAD)"
cd "$T/op"
out "$R" --next "$brk_sha"; check "release --next SHA: a Breaking: line in a fragment -> v3001.1.0" bash -c "[ \"\$(cat '$T/o')\" = v3001.1.0 ]"
out "$R" --next "$brk2_sha"; check "release --next SHA: a Breaking: line under Unreleased -> v3001.1.0" bash -c "[ \"\$(cat '$T/o')\" = v3001.1.0 ]"
# a red release.yml
"$T/mover" restore; git fetch -q; m6="$(git rev-parse origin/main)"; green "$m6"; echo 1 > "$FAKE/watch-rc"
out "$R" v3001.1.0; check "release: a version that is not the next one refuses" rc 1
check "release: names the next one, fix line" bash -c "grep -q 'not the next release: v3001.0.1' '$T/o' && grep -q '^fix: MODEL=test-model/none scripts/release v3001.0.1' '$T/o'"
check "release: nothing tagged (wrong version)" bash -c "! git -C '$O' rev-parse -q --verify refs/tags/v3001.1.0"
echo "completed failure" > "$FAKE/status-9"
out "$R"; check "release: red release.yml refuses" rc 1
check "release: says run did not succeed" has "release.yml run 9 did not succeed (completed failure)"
check "release: red release.yml fix line" has "fix: gh run view 9 --repo x/y --log-failed"
rm -f "$FAKE/status-9"
# --- branches cut before a release (crab's f8gk0k): main then has no '## Unreleased'
"$T/mover" restore
cd "$T/work"; git fetch -q
bf pre; frag pre "- entry of pre"; git commit -qm PRE; git push -q origin pre
bf preold; sed -i.bak 's/^- restored entry$/- restored entry\n- entry of preold/' CHANGELOG.md; rm CHANGELOG.md.bak; git commit -qam PREOLD; git push -q origin preold
cd "$T/op"
"$T/mover" release; git fetch -q
check "main after the release has no ## Unreleased and no fragment" bash -c "! git -C '$O' show main:CHANGELOG.md | grep -q '^## Unreleased' && [ -z \"\$(git -C '$O' ls-tree -r --name-only main -- changelog.d)\" ]"
out "$L" preold; check "land preold (cut before the release, edits CHANGELOG.md): refuses, not silent" rc 1
check "land preold: says it touches CHANGELOG.md, with a fix line" bash -c "grep -q 'touches CHANGELOG.md' '$T/o' && grep -q '^fix: ' '$T/o'"
check "land preold: nothing pushed, worktree clean" bash -c "! git -C '$O' rev-parse -q --verify refs/heads/ci/preold-land && [ -z \"\$(git status --porcelain)\" ] && ! git rev-parse -q --verify MERGE_HEAD"
out "$L" pre; check "land pre (cut before the release, a fragment): exit 0" rc 0
pre_sha="$(git -C "$O" rev-parse ci/pre-land)"
check "land pre: the fragment is in the tree, CHANGELOG.md still has no Unreleased" bash -c "git -C '$O' show $pre_sha:changelog.d/pre.md | grep -qx -- '- entry of pre' && ! git -C '$O' show $pre_sha:CHANGELOG.md | grep -q '^## Unreleased'"
check "land pre: worktree clean" bash -c "[ -z \"\$(git status --porcelain)\" ] && ! git rev-parse -q --verify MERGE_HEAD"
# the next release finds the fragment alone (no Unreleased)
green "$pre_sha"; out "$L" --promote "$pre_sha"; check "promote pre: exit 0" rc 0
out "$R" --next; check "release --next: a fragment alone is enough (v3001.0.1 was the red release), v3001.0.2" bash -c "[ \"\$(cat '$T/o')\" = v3001.0.2 ]"

# --- the guards that keep the scripts out of a working checkout
git clone -q "$O" "$T/onbranch" 2>/dev/null
head_b="$(git -C "$T/onbranch" rev-parse HEAD)"
(cd "$T/onbranch" && out "$L" p); check "land in a clone on a branch: refuses" rc 1
check "land on a branch: names the branch, fix line" bash -c "grep -q 'is on branch main' '$T/o' && grep -q '^fix: cd your own detached worktree' '$T/o'"
(cd "$T/onbranch" && out "$R"); check "release in a clone on a branch: refuses" rc 1
check "release on a branch: fix line" has "fix: cd your own detached worktree"
check "branch clone: HEAD and branch unchanged" bash -c "[ \"\$(git -C '$T/onbranch' rev-parse HEAD)\" = '$head_b' ] && [ \"\$(git -C '$T/onbranch' symbolic-ref --short HEAD)\" = main ]"
git clone -q "$O" "$T/dirty" 2>/dev/null; git -C "$T/dirty" checkout -q --detach origin/main
echo changed >> "$T/dirty/code.txt"; head_d="$(git -C "$T/dirty" rev-parse HEAD)"; sum_d="$(cksum < "$T/dirty/code.txt")"
(cd "$T/dirty" && out "$L" p); check "land with an uncommitted change: refuses" rc 1
check "land dirty: says uncommitted, fix line" bash -c "grep -q 'uncommitted changes' '$T/o' && grep -q '^fix: git -C' '$T/o'"
(cd "$T/dirty" && out "$R"); check "release with an uncommitted change: refuses" rc 1
check "release dirty: says uncommitted" has "uncommitted changes"
check "dirty clone: HEAD and file unchanged" bash -c "[ \"\$(git -C '$T/dirty' rev-parse HEAD)\" = '$head_d' ] && [ \"\$(cksum < '$T/dirty/code.txt')\" = '$sum_d' ]"
# --- z5v6fs: a release whose hug upgrade still reports the PiG extension stale fails
cd "$T/op"; git checkout -q --detach origin/main; git fetch -q; "$T/mover" restore; git fetch -q
m7="$(git rev-parse origin/main)"; green "$m7"; echo 9 > "$FAKE/release-ids"; rm -f "$FAKE/watch-rc" "$FAKE/status-9"
git checkout -q --detach origin/main
echo "pig: hug's PiG extension is stale (an older hug's extension: x); fix: hug apps install" > "$FAKE/upgrade-out"
out "$R" --next; nv="$(cat "$T/o")"; echo "${nv#v}" > "$FAKE/hug-version"; out "$R" "$nv"; check "release: a stale PiG extension after brew fails" rc 1
check "release: names the stale extension, fix line" bash -c "grep -q 'still reports the PiG extension stale' '$T/o' && grep -q '^fix: hug upgrade' '$T/o'"
rm -f "$FAKE/upgrade-out" "$FAKE/hug-version"
# cd9ydt: a tap that never catches up: LAND_BREW_TRIES tries, then the same die and fix: line
"$T/mover" restore; git fetch -q; m7b="$(git rev-parse origin/main)"; green "$m7b"; git checkout -q --detach origin/main
echo 9 > "$FAKE/release-ids"; echo 0.0.1 > "$FAKE/hug-version"; rm -f "$FAKE/brew.log"
out "$R" --next; nv="$(cat "$T/o")"; formula "${nv#v}" 0000000000000000000000000000000000000000000000000000000000000000; LAND_BREW_TRIES=3 out "$R" "$nv"
check "release: a local archive that is not the formula's is not placed, brew downloads" bash -c "grep -q 'not the published archive, brew downloads' '$T/o' && [ ! -e '$FAKE/cache/hug.tar.gz' ]"; check "release: a tap that never catches up: refuses" rc 1
check "release: never-caught-up: tried exactly LAND_BREW_TRIES times" bash -c "[ \"\$(grep -c '^upgrade veridit/tap/hug\$' '$FAKE/brew.log')\" = 3 ]"
check "release: never-caught-up: same die as before" has "hug version does not print ${nv#v}"
check "release: never-caught-up: the fix line pulls the tap and upgrades without update" has "fix: git -C \"\$(brew --repository veridit/tap)\" pull --ff-only && HOMEBREW_NO_AUTO_UPDATE=1 brew upgrade veridit/tap/hug"
rm -f "$FAKE/hug-version" "$FAKE/brew.log"

# --- awqd2c: a macOS job that passed on this Mac counts (the land recorded it)
# mkrun RUN SHA SPEC: the run RUN on SHA, jobs as in testdata/judgemac.tsv
# (NAME@CONCLUSION@STEPS joined by |); gh lists it on SHA and says it is not green.
mkrun() {
  jq -n --arg sha "$2" --arg spec "$3" '{headSha:$sha, status:"completed", conclusion:"failure",
    jobs:($spec|split("|")|map(split("@")|{name:.[0],conclusion:.[1],steps:[range(0;(.[2]|tonumber))|{}]}))}' > "$FAKE/json-$1"
  jq -r '.jobs[]|[.name,.conclusion]|join("\t")' "$FAKE/json-$1" > "$FAKE/jobs-$1"
  echo "$1" > "$FAKE/ids-$2"; echo "completed failure" > "$FAKE/status-$1"
}
# record TASK TEXT: a note line on the task, on origin/hug/tasks (what hug land writes).
record() {
  (cd "$T/work" && git fetch -q && git checkout -q -f -B hugtasks origin/hug/tasks && mkdir -p "${1:0:1}" &&
    printf 'notes:\n%s\n' "$2" >> "${1:0:1}/$1.md" && git add -A && git commit -qm "note $1" && git push -q origin hugtasks:hug/tasks)
}
MAC1='test (macos-latest 1/2)'; MAC2='test (macos-latest 2/2)'
specmac() { printf 'secrets@success@3|bench@success@3|test (ubuntu-latest 1/1)@success@9|test (windows-latest 1/1)@success@9|%s|%s|test-shards@skipped@0|z@success@2' "$1" "$2"; }
cd "$T/op"; git checkout -q --detach origin/main; "$T/mover" fragaa; git fetch -q
m8="$(git rev-parse origin/main)"; other="$(git rev-parse "$m8^")"
rec() { printf 'on main %s (CI RUN %s, 6 jobs green on GitHub); macOS tests ran on testmac (macOS shards, and test-shards checks over every OS artifacts), not on GitHub' "$1" "$2"; }
out "$R" --next; nv="$(cat "$T/o")"; echo "${nv#v}" > "$FAKE/hug-version"
rm -f "$FAKE/watch-rc" "$FAKE/status-9"; echo 9 > "$FAKE/release-ids"
untagged() { ! git -C "$O" rev-parse -q --verify "refs/tags/$nv" >/dev/null; }
# no record: today's rule and message stay, plus the jobs that had no runner and the fix
mkrun 301 "$m8" "$(specmac "$MAC1@cancelled@0" "$MAC2@cancelled@0")"
out "$R"; check "release: macOS jobs without a runner and no record: refuses" rc 1
check "release: no record, names the jobs that had no runner" bash -c "grep -qF 'no runner: $MAC1, $MAC2' '$T/o'"
check "release: no record, fix is hug land" bash -c "grep -q '^fix: hug land' '$T/o'"
check "release: no record, nothing tagged" untagged
# a record for another commit, or without the macOS words, is no record
record k7m2qx "$(rec "$other" 301)"
out "$R"; check "release: a record for another commit: refuses" rc 1
check "release: other commit's record, says no record for this commit" has "no land record for $m8"
record k7m2qx "on main $m8 (CI RUN 301, 6 jobs green on GitHub); the macOS jobs were not run"
out "$R"; check "release: a record without 'macOS tests ran on': refuses" rc 1
check "release: no macOS words, nothing tagged" untagged
record k7m2qx "$(rec "$m8" 301)"
# the record is there; the run must still be judged
mkrun 301 "$m8" "$(specmac "$MAC1@cancelled@0" "$MAC2@failure@6")"
out "$R"; check "release: a macOS job that ran a step and failed: refuses" rc 1
check "release: names the failed macOS job" has "$MAC2=failure"
check "release: failed macOS job, fix line" has "fix: gh run view 301"
check "release: failed macOS job, nothing tagged" untagged
# mgph0a (4): a refusal is two lines, the reason then fix:, both in a file the caller merged with 2>&1
check "release: a refusal is two lines in the merged file" test "$(grep -c . "$T/o")" = 2
check "release: the first line is the reason" bash -c "head -1 '$T/o' | grep -q '^release: ci is not 8/8 success on $m8: '"
check "release: the second line is fix:" bash -c "sed -n 2p '$T/o' | grep -q '^fix: '"
mkrun 301 "$m8" "$(specmac "$MAC1@cancelled@0" "$MAC2@cancelled@0" | sed 's/test (ubuntu-latest 1\/1)@success/test (ubuntu-latest 1\/1)@failure/')"
out "$R"; check "release: a ubuntu job failed beside the covered macOS jobs: refuses" rc 1
check "release: names the failed ubuntu job" has "test (ubuntu-latest 1/1)=failure"
mkrun 301 "$other" "$(specmac "$MAC1@cancelled@0" "$MAC2@cancelled@0")"; echo 301 > "$FAKE/ids-$m8"
out "$R"; check "release: the recorded run is for another commit: refuses" rc 1
check "release: says the run is on another head" has "run 301 is on $other"
mkrun 301 "$m8" "$(specmac "$MAC1@cancelled@0" "$MAC2@cancelled@0" | sed 's/|z@success@2//')"
out "$R"; check "release: a job missing from the run: refuses" rc 1
check "release: names the missing job, not only a count" has "z is missing"
mkrun 301 "$m8" "$(specmac "$MAC1@cancelled@0" "$MAC2@cancelled@0")|extra@success@2"
out "$R"; check "release: a job ci.yml does not give: refuses" rc 1
check "release: says 9 jobs, not 8" has "9 jobs, not $LAND_CI_JOBS"
mkrun 301 "$m8" "$(specmac "$MAC1@success@9" "$MAC2@success@9" | sed 's/|test-shards@skipped@0//')"
out "$R"; check "release: test-shards absent, every macOS job green: refuses" rc 1
check "release: names test-shards as the missing job" has "test-shards is missing"
mkrun 301 "$m8" "$(specmac "$MAC1@cancelled@0" "$MAC2@@0" | sed 's/|test-shards@skipped@0//; s/|z@success@2//')"
out "$R"; check "release: test-shards and z absent, macOS queued: refuses" rc 1
check "release: names the absent z, not test-shards alone" has "z is missing"
check "release: nothing tagged after all refusals" untagged
# the accepted case (mgph0a, the real run 51207220095): the record, the run on that commit, a macOS job
# that never ran a step, test-shards not listed (GitHub lists it only when the jobs it needs ended)
mkrun 301 "$m8" "$(specmac "$MAC1@cancelled@0" "$MAC2@@0" | sed 's/|test-shards@skipped@0//')"
: > "$FAKE/gh-json.log"
out "$R"; check "release: macOS jobs with no runner, test-shards not listed, the land recorded them passing here: exit 0" rc 0
check "release: tag pushed" remote_has "refs/tags/$nv"
check "release: says macOS passed on testmac" has "macOS passed on testmac"
check "release: never says 8/8 for it" bash -c "! grep -q '8/8' '$T/o'"
check "release: the recorded run was read once from gh" test "$(grep -c . "$FAKE/gh-json.log")" = 1
rm -f "$FAKE/hug-version"

# the same rule, case by case, as the Go test reads it (huginn/internal/land/testdata/judgemac.tsv)
tab="$here/../huginn/internal/land/testdata/judgemac.tsv"
cd "$T/op"; git fetch -q; tsha="cccccccccccccccccccccccccccccccccccccccc"
record t4bl3x "$(rec "$tsha" 700)"; git fetch -q
cases=0
while IFS='~' read -r name spec red covered pending names; do
  case "$name" in '#'*|'') continue ;; esac
  cases=$((cases+1)); n="$(printf '%s' "$spec" | tr '|' '\n' | grep -c .)"
  mkrun 700 "$tsha" "$spec"
  want=1; [ -z "$red" ] && [ "$pending" = false ] && want=0
  nm="$(printf '%s' "$spec" | tr '|' '\n' | cut -d@ -f1)"; [ -z "$names" ] || { n=18; nm=""; }   # ci.yml, shell: the real 18 names
  got="$(LAND_CI_JOBS=$n LAND_CI_NAMES="$nm" bash -c '. "$1"; if ci_green "$2"; then echo ok; else echo "refused: $CI_REPORT"; fi' x "$here/lib-land.sh" "$tsha" 2>&1)"
  if [ "$want" = 0 ]; then check "table: $name: accepted" test "$got" = ok
  else
    check "table: $name: refused" bash -c "case \$1 in refused:*) exit 0;; *) exit 1;; esac" x "$got"
    if [ -n "$red" ]; then check "table: $name: names the red job" bash -c "IFS='|'; for r in \$2; do case \$1 in *\"\$r\"*) ;; *) exit 1;; esac; done" x "$got" "$red"; fi
  fi
done < <(tr '\t' '~' < "$tab")   # a tab as IFS would drop the empty columns
check "table: the file has its cases" test "$cases" -ge 10
check "table: the real run 51207220095 is a case" bash -c "grep -q '^real run 51207220095' '$tab'"

# vgpbbf: a ref the scripts do not use moves, or is locked, while they fetch (agents push
# hug/tasks every minute, and hug fetches it into the same .git): the full `git fetch origin` failed
# with "cannot lock ref". land and release fetch only main, the branch and tags; hug/tasks, which
# they only read, is tried once and a failure is no refusal.
cd "$T/work"; git fetch -q; git push -q origin origin/main:refs/heads/unrelated
cd "$T/op"; git checkout -q --detach origin/main; git fetch -q
gd="$(git rev-parse --git-dir)"; mkdir -p "$gd/refs/remotes/origin/hug"
: > "$gd/refs/remotes/origin/unrelated.lock"; : > "$gd/refs/remotes/origin/hug/tasks.lock"
"$T/mover" plain
cd "$T/work"; git fetch -q; git push -q -f origin origin/main:refs/heads/unrelated origin/main:refs/heads/hug/tasks; cd "$T/op"   # both moved on the remote: a full fetch must lock both
out "$R" --next; check "fetch races: release --next with a locked unrelated ref and a locked hug/tasks: exit 0" rc 0
check "fetch races: release --next prints a version" grep -qE '^v[0-9]+\.[0-9]+\.[0-9]+$' "$T/o"
out "$L" c; check "fetch races: land does not fail at the fetch" bash -c "! grep -q 'git fetch .* failed' '$T/o'"
check "fetch races: land read the moved main" bash -c "git rev-parse -q --verify origin/main >/dev/null && [ \"\$(git rev-parse origin/main)\" = \"\$(git -C '$O' rev-parse main)\" ]"
out "$R" --next HEAD; check "fetch names: release --next HEAD: exit 0" rc 0
out "$R" --next "$(git rev-parse --short origin/main)"; check "fetch names: release --next SHORT-SHA: exit 0" rc 0
out "$R" --next origin/main; check "fetch names: release --next origin/main: exit 0" rc 0
out "$R" --next nosuchname; check "fetch names: release --next nosuchname: refuses, not a fetch failure" bash -c "grep -q 'no commit' '$T/o' && ! grep -q 'git fetch .* failed' '$T/o'"
rm -f "$gd/refs/remotes/origin/unrelated.lock" "$gd/refs/remotes/origin/hug/tasks.lock"
# 3cxk52: a message that cannot be sent is said in the log, or the foreman sleeps for ever
touch "$FAKE/msg-fail"
HUG_USER=cx RELEASE_LOG="$T/rel3.log" out "$R" 0.7.143; check "release: a failed message does not change the exit code" rc 1
check "release: a failed message is one line in the output: could not message cx: ..." bash -c "grep -q '^release: could not message cx: .*no live session cx' '$T/o'"
rm -f "$FAKE/msg-fail"
exit $fail
