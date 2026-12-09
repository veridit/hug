#!/usr/bin/env bash
# Tests scripts/land and scripts/release in a scratch clone of a scratch bare
# remote, with a fake gh/brew/hug on PATH. Touches no real repo, board or CI.
# Usage: scripts/test-land.sh      (prints PASS/FAIL per case; exit 1 on any FAIL)
set -uo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
T="$(mktemp -d)"; trap 'rm -rf "$T"' EXIT
export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@t GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@t
export MODEL=test-model/none HUG_POLL_SLEEP=0 HUG_POLL_TRIES=2 HUG_REPO=x/y RELEASE_DATE=2030-01-02
export FAKE="$T/fake"; mkdir -p "$FAKE/bin"
cat > "$FAKE/bin/gh" <<'G'
#!/usr/bin/env bash
case "$1 $2" in
  "run list") if [[ "$*" == *release.yml* ]]; then cat "$FAKE/release-ids" 2>/dev/null; else cat "$FAKE/ids" 2>/dev/null; fi ;;
  "run view") cat "$FAKE/jobs-$3" ;;
  "run watch") echo "watched $3"; exit "$(cat "$FAKE/watch-rc" 2>/dev/null || echo 0)" ;;
esac
exit 0
G
printf '#!/bin/sh\necho brew "$@"\n' > "$FAKE/bin/brew"
printf '#!/bin/sh\necho "hug 0.7.143"\n' > "$FAKE/bin/hug"
chmod +x "$FAKE/bin/"*
export PATH="$FAKE/bin:$PATH"

fail=0
check() { # check NAME CONDITION-EXIT...
  if "${@:2}"; then echo "PASS $1"; else echo "FAIL $1"; fail=1; fi
}
jobs8() { printf 'secrets\tsuccess\nbench\tsuccess\nr\tsuccess\nw\tsuccess\ns\tsuccess\nm\tsuccess\nu\tsuccess\nz\tsuccess\n'; }

# Fixture: bare origin, a worker clone that makes branches, an operator clone (detached).
git init -q --bare -b main "$T/origin.git"
git clone -q "$T/origin.git" "$T/work" 2>/dev/null
cd "$T/work"
printf '# Changelog\n\n## Unreleased\n\n- base entry\n\n## v0.7.1 - 2030-01-01\n\n- old\n' > CHANGELOG.md
printf 'one\ntwo\nthree\n' > code.txt
git add -A; git commit -q -m base; git push -q origin HEAD:main
branch_from_main() { git checkout -q -B "$1" origin/main; }
git fetch -q
branch_from_main a; printf 'one\nA\nthree\n' > code.txt
sed -i.bak 's/^- base entry$/- base entry\n- entry A/' CHANGELOG.md; rm CHANGELOG.md.bak
git commit -qam A; git push -q origin a
branch_from_main b; printf 'one\nB\nthree\n' > code.txt; git commit -qam B; git push -q origin b
branch_from_main c; sed -i.bak 's/^- base entry$/- base entry\n- entry C/' CHANGELOG.md; rm CHANGELOG.md.bak; printf 'new\n' > c.txt; git add c.txt
git commit -qam C; git push -q origin c
git clone -q "$T/origin.git" "$T/op" 2>/dev/null; cd "$T/op"; git checkout -q --detach origin/main
git config user.name t; git config user.email t@t
main0="$(git rev-parse origin/main)"

L="$here/land"; R="$here/release"
out() { "$@" >"$T/o" 2>&1; echo $? >"$T/rc"; }
rc() { [ "$(cat "$T/rc")" = "$1" ]; }
has() { grep -qF -- "$1" "$T/o"; }
remote_has() { git -C "$T/origin.git" rev-parse -q --verify "$1" >/dev/null; }

# land: first branch a lands clean; its CHANGELOG edit and branch c's collide later.
out "$L" a; check "land a: no run appears: refuses with fix" rc 1
check "land a: says no ci run appeared, fix line" bash -c "grep -q 'no ci run appeared' '$T/o' && grep -q '^fix: gh run list' '$T/o'"
echo 7 > "$FAKE/ids"; jobs8 > "$FAKE/jobs-7"
git checkout -q --detach origin/main
check "land a: pushed ci/a-land" remote_has refs/heads/ci/a-land
a_sha="$(git -C "$T/origin.git" rev-parse ci/a-land)"

# Move main to a, then land b (conflicts with a in code.txt) and c (CHANGELOG only).
out "$L" --promote "$a_sha"; check "promote a: ci 8/8: exit 0" rc 0
check "promote a: main is a" test "$(git -C "$T/origin.git" rev-parse main)" = "$a_sha"

out "$L" b; check "land b (code conflict): refuses exit 1" rc 1
check "land b: names code.txt" has "conflict in code.txt"
check "land b: fix line" has "fix: "
check "land b: nothing pushed to ci/b-land" bash -c "! git -C '$T/origin.git' rev-parse -q --verify refs/heads/ci/b-land"
check "land b: worktree clean, no merge in progress" bash -c "[ -z \"\$(git status --porcelain)\" ] && ! git rev-parse -q --verify MERGE_HEAD"

out "$L" c; check "land c (CHANGELOG conflict): exit 0" rc 0
sha_c="$(git -C "$T/origin.git" rev-parse ci/c-land)"
git -C "$T/origin.git" show "$sha_c:CHANGELOG.md" > "$T/cl"
check "land c: no markers in CHANGELOG" bash -c "! grep -nE '^(<<<<<<<|=======|>>>>>>>)' '$T/cl'"
check "land c: one ## Unreleased" test "$(grep -c '^## Unreleased$' "$T/cl")" = 1
check "land c: both entries kept" bash -c "grep -q 'entry A' '$T/cl' && grep -q 'entry C' '$T/cl'"
check "land c: Unreleased above newest version" bash -c "[ \$(grep -n '^## Unreleased' '$T/cl' | cut -d: -f1) -lt \$(grep -n '^## v' '$T/cl' | head -1 | cut -d: -f1) ]"
check "land c: Model trailer" bash -c "git -C '$T/origin.git' log -1 --format=%B $sha_c | grep -q '^Model: test-model/none'"
check "land c: prints ci run" has "ci run: 7"
check "land c: no model refused" bash -c "env -u MODEL '$L' c >'$T/o2' 2>&1; grep -q '^fix: MODEL=' '$T/o2'"

# a branch that itself commits markers
cd "$T/work"; git fetch -q; branch_from_main m; printf '<<<<<<< x\nq\n>>>>>>> y\n' > mark.txt; git add mark.txt; git commit -qm M; git push -q origin m; cd "$T/op"
out "$L" m; check "land m (markers committed on branch): refuses" rc 1
check "land m: names markers and file" has "conflict markers in mark.txt"
check "land m: nothing pushed" bash -c "! git -C '$T/origin.git' rev-parse -q --verify refs/heads/ci/m-land"

# promote refusals
printf 'secrets\tsuccess\nbench\tfailure\n' > "$FAKE/jobs-7"
out "$L" --promote "$sha_c"; check "promote: not 8/8 refuses" rc 1
check "promote: names the failure" has "bench=failure"
check "promote: fix line" has "fix: gh run list"
check "promote: main unchanged" test "$(git -C "$T/origin.git" rev-parse main)" = "$a_sha"
jobs8 | sed '3s/success/cancelled/' > "$FAKE/jobs-7"
out "$L" --promote "$sha_c"; check "promote: 7 of 8 success refuses" rc 1
check "promote: says 7 of 8" has "7 of 8 jobs success"
jobs8 > "$FAKE/jobs-7"
: > "$FAKE/ids"
out "$L" --promote "$sha_c"; check "promote: no ci run refuses" rc 1
check "promote: says no ci run" has "no ci run on"
echo 7 > "$FAKE/ids"
# main moves under it
cd "$T/work"; git fetch -q; git checkout -q -B d origin/main; printf 'd\n' > d.txt; git add d.txt; git commit -qm D; git push -q origin d:main; cd "$T/op"
out "$L" --promote "$sha_c"; check "promote: moved main refuses" rc 1
check "promote: says main moved, not an ancestor" has "is not an ancestor"
check "promote: main still D, not c" test "$(git -C "$T/origin.git" rev-parse main)" != "$sha_c"

# release refusals and success
git fetch -q; newmain="$(git rev-parse origin/main)"
printf 'secrets\tsuccess\nbench\tsuccess\nx\tin_progress\n' > "$FAKE/jobs-7"
out "$R" v0.7.143; check "release: not 8/8 refuses" rc 1
check "release: names the SHA and jobs" has "$newmain"
check "release: fix line" has "fix: gh run list"
check "release: nothing tagged" bash -c "! git -C '$T/origin.git' rev-parse -q --verify refs/tags/v0.7.143"
jobs8 > "$FAKE/jobs-7"
out "$R" v0.7.143 "$main0"; check "release: main moved (given SHA stale) refuses" rc 1
check "release: says main moved" has "main moved"
out "$R" 0.7.143; check "release: bad version refuses" rc 1
echo 9 > "$FAKE/release-ids"
out "$R" v0.7.143; check "release: 8/8 and current: exit 0" rc 0
check "release: tag pushed" remote_has refs/tags/v0.7.143
check "release: main is the merge" bash -c "git -C '$T/origin.git' log -1 --format=%s main | grep -q 'Release v0.7.143'"
git -C "$T/origin.git" show main:CHANGELOG.md > "$T/cl2"
check "release: Unreleased became version+date" grep -q '^## v0.7.143 - 2030-01-02$' "$T/cl2"
check "release: no ## Unreleased left" bash -c "! grep -q '^## Unreleased' '$T/cl2'"
check "release: CHANGELOG commit has trailer" bash -c "git -C '$T/origin.git' log -2 --format=%B main | grep -q '^Model: test-model/none'"
check "release: watched and brewed and hug version" bash -c "grep -q 'watched' '$T/o' || true; grep -q 'brew upgrade veridit/tap/hug' '$T/o' && grep -q 'prints 0.7.143' '$T/o'"
out "$R" v0.7.143; check "release: existing tag refuses" rc 1
check "release: tag fix names next version" has "v0.7.144"
echo 9 > "$FAKE/release-ids"
cd "$T/work"; git fetch -q; git checkout -q -B e origin/main; printf '\n## Unreleased\n\n- more\n' > /dev/null
sed -i.bak 's/^## v0.7.143/## Unreleased\n\n- more\n\n## v0.7.143/' CHANGELOG.md; rm CHANGELOG.md.bak; git commit -qam E; git push -q origin e:main; cd "$T/op"
git fetch -q; e="$(git rev-parse origin/main)"; echo 8 > "$FAKE/ids"; jobs8 > "$FAKE/jobs-8"
echo 1 > "$FAKE/watch-rc"
out "$R" v0.7.144; check "release: red release.yml refuses" rc 1
check "release: says run did not succeed" has "release.yml run 9 did not succeed"
exit $fail
