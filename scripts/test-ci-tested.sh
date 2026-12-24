#!/usr/bin/env bash
# Tests scripts/ci-tested.sh (rcsaf2): the word ci.yml's "already passed" step reads,
# with a fake gh on PATH (the green-run count per SHA comes from $FAKE/green/SHA)
# and small scratch git repositories. Touches no real repo, board or CI. No sleeps.
# Usage: scripts/test-ci-tested.sh      (prints PASS/FAIL per case; exit 1 on any FAIL)
set -uo pipefail
# matches is grep -q that reads all of its input: grep -q leaves at the first match,
# and under pipefail the writer's SIGPIPE then fails the check at random (bhw8he).
matches() { local r=0; grep -q "$@" || r=$?; cat >/dev/null; return $r; }
here="$(cd "$(dirname "$0")" && pwd)"
T="$(mktemp -d)"; trap 'rm -rf "$T"' EXIT
export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@t GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@t
export FAKE="$T/fake"; mkdir -p "$FAKE/bin" "$FAKE/green" "$FAKE/status"
cat > "$FAKE/bin/gh" <<'G'
#!/usr/bin/env bash
# gh api repos/R/actions/runs?head_sha=SHA&... --jq EXPR: log the call, print the
# green count of SHA (a file in $FAKE/green, 0 when absent); FAKE_GH_FAIL makes it fail.
echo "$*" >> "$FAKE/gh.log"
[ -z "${FAKE_GH_FAIL:-}" ] || { echo "gh: HTTP 500" >&2; exit 1; }
# repos/R/commits/SHA/statuses?... --jq EXPR: EXPR run by jq over the statuses of SHA (a JSON array in $FAKE/status/SHA, [] when absent)
case "$2" in */commits/*/statuses*)
  sha="$(printf '%s' "$2" | sed -n 's|.*/commits/\([0-9a-f]*\)/statuses.*|\1|p')"
  [ ! -e "$FAKE/failsha" ] || ! grep -qx "$sha" "$FAKE/failsha" || { echo "gh: HTTP 502" >&2; exit 1; }
  [ "$3" = --jq ] || { echo "gh: no --jq" >&2; exit 1; }
  { cat "$FAKE/status/$sha" 2>/dev/null || echo '[]'; } | jq -r "$4"; exit 0 ;;
esac
sha="$(printf '%s' "$2" | sed -n 's/.*head_sha=\([0-9a-f]*\).*/\1/p')"
[ ! -e "$FAKE/failsha" ] || ! grep -qx "$sha" "$FAKE/failsha" || { echo "gh: HTTP 502" >&2; exit 1; }
cat "$FAKE/green/$sha" 2>/dev/null || echo 0
G
chmod +x "$FAKE/bin/gh"; export PATH="$FAKE/bin:$PATH"
export REPO=o/r RUN=777 GH_TOKEN=x

fails=0; n=0
check() { n=$((n+1)); if eval "$2"; then echo "PASS $1"; else echo "FAIL $1"; fails=$((fails+1)); [ -n "${OUT:-}" ] && printf '%s\n' "$OUT" | sed 's/^/    | /'; fi; }
green() { echo "${2:-1}" > "$FAKE/green/$(git rev-parse "$1")"; }
c() { git add -A; git commit -qm "$1"; }   # commit what is staged in the work tree
# say: the word the script prints for HEAD, in the repository at $PWD
say() { rm -f "$FAKE/gh.log"; export SHA; SHA="$(git rev-parse HEAD)"; OUT="$("$here/ci-tested.sh" 2>"$T/err")"; RC=$?; ERR="$(cat "$T/err")"; }
fresh() { rm -rf "$T/r" "$FAKE/green"/* "$FAKE/status"/*; git init -q -b main "$T/r"; cd "$T/r" || exit 1; mkdir -p changelog.d src; echo a > src/a.go; echo "# c" > CHANGELOG.md; echo x > changelog.d/old.md; c base; }

# 1: this very SHA has a green run: yes, as today, and no ancestor is asked
fresh; green HEAD; say
check "1 the SHA itself has a green run: yes" '[ "$OUT" = yes ] && [ "$(wc -l < "$FAKE/gh.log" | tr -d " ")" = 1 ]'
check "1b the query leaves this run out (id != RUN) and asks for status=success" 'grep -q "id != 777" "$FAKE/gh.log" && grep -q "status=success" "$FAKE/gh.log"'

# 2: only CHANGELOG.md and changelog.d/ moved since the green parent: text
fresh; green HEAD; echo more >> CHANGELOG.md; echo y > changelog.d/new.md; c rel; say
check "2 a green parent, changelog text only: text" '[ "$OUT" = text ]'
fresh; green HEAD; git rm -q changelog.d/old.md; mkdir -p changelog.d; echo y > changelog.d/new.md; c rel; say
check "2b a changelog.d file removed and one added: text" '[ "$OUT" = text ]'

# 3: one more file: no
fresh; green HEAD; echo more >> CHANGELOG.md; echo b >> src/a.go; c rel; say
check "3 changelog text and one code file: no" '[ "$OUT" = no ]'
for f in docs/CHANGELOG.md changelog.dx/y.md .github/workflows/ci.yml scripts/land; do
  fresh; green HEAD; mkdir -p "$(dirname "$f")"; echo z > "$f"; c rel; say
  check "3b only $f changed: no" '[ "$OUT" = no ]'
done

# 4: no green run anywhere: no
fresh; echo more >> CHANGELOG.md; c rel; say
check "4 no green run on any ancestor: no" '[ "$OUT" = no ]'

# 5: the newest ancestor with a green run, not only the parent
fresh; green HEAD; echo m >> CHANGELOG.md; c mid; echo n >> CHANGELOG.md; c rel; say
check "5 the green commit is two back, both steps changelog text: text" '[ "$OUT" = text ]'
fresh; green HEAD; echo b >> src/a.go; c mid; echo n >> CHANGELOG.md; c rel; say
check "5b a code change in the commit between: no" '[ "$OUT" = no ]'
fresh; echo b >> src/a.go; c mid; green HEAD; echo n >> CHANGELOG.md; c rel; say
check "5c a code change older than the newest green ancestor does not count: text" '[ "$OUT" = text ]'

# 6: a release merge: first parent green, the release branch brings changelog text only
fresh; green HEAD; git checkout -q -b relbr; echo r >> CHANGELOG.md; c relbr; git checkout -q main
git merge -q --no-ff --no-edit relbr; say
check "6 a merge commit: its first parent is green, the side branch changed changelog text only: text" '[ "$OUT" = text ]'
fresh; green HEAD; git checkout -q -b relbr; echo r >> CHANGELOG.md; echo b >> src/a.go; c relbr; git checkout -q main
git merge -q --no-ff --no-edit relbr; say
check "6b a merge whose side branch changed code: no" '[ "$OUT" = no ]'
fresh; git checkout -q -b side; echo b >> src/a.go; c sidec; green HEAD; git checkout -q main; echo m >> CHANGELOG.md; c mainc
git merge -q --no-ff --no-edit side; say
check "6c only the first-parent line counts: a green commit on the side branch is not one: no" '[ "$OUT" = no ]'

# 7: a doubt runs in full
fresh; green HEAD; echo more >> CHANGELOG.md; c rel; FAKE_GH_FAIL=1 say
check "7 gh fails: no (and says why on stderr)" '[ "$OUT" = no ] && [ -n "$ERR" ]'
fresh; green HEAD; echo more >> CHANGELOG.md; c rel; git clone -q --depth 1 "file://$T/r" "$T/shallow"; cd "$T/shallow" || exit 1; say
check "7b a history too shallow to reach the green commit: no" '[ "$OUT" = no ]'
cd "$T/r" || exit 1
fresh; green HEAD; echo more >> CHANGELOG.md; c rel; cd "$T" || exit 1; mkdir -p "$T/nogit"; cd "$T/nogit" || exit 1; OUT="$(SHA=0123456789abcdef0123456789abcdef01234567 "$here/ci-tested.sh" 2>/dev/null)"
check "7c not a git repository (git fails): no" '[ "$OUT" = no ]'
cd "$T/r" || exit 1
fresh; green HEAD; for i in $(seq 1 31); do echo $i >> CHANGELOG.md; c "t$i"; done; say
check "7d a green commit more than 30 back: no (the search is bounded)" '[ "$OUT" = no ]'
fresh; green HEAD; for i in $(seq 1 29); do echo $i >> CHANGELOG.md; c "t$i"; done; say
check "7e a green commit 29 back: text" '[ "$OUT" = text ]'
fresh; green HEAD 0; echo more >> CHANGELOG.md; c rel; say
check "7f a count of 0 is not green: no" '[ "$OUT" = no ]'

fresh; green HEAD; echo m >> CHANGELOG.md; c mid; echo n >> CHANGELOG.md; c rel; git rev-parse HEAD~1 > "$FAKE/failsha"; say; rm -f "$FAKE/failsha"
check "7g gh fails on one ancestor (not on the SHA): no, never skipped over" '[ "$OUT" = no ] && [ -n "$ERR" ]'

# 10: hug land's commit status (2x8cw1) counts as green, beside the green-run count
# recorded REV [CONTEXT [STATE]]: a status on REV (default hug/land, success)
recorded() { printf '[{"context":"%s","state":"%s"}]\n' "${2:-hug/land}" "${3:-success}" > "$FAKE/status/$(git rev-parse "$1")"; }
fresh; recorded HEAD; say
check "10 no green run, a hug/land status on the SHA: yes" '[ "$OUT" = yes ]'
check "10b the status query asks for the hug/land context in state success" 'grep -q "commits/$SHA/statuses" "$FAKE/gh.log" && grep -q "hug/land" "$FAKE/gh.log" && grep -q "success" "$FAKE/gh.log"'
fresh; green HEAD; say
check "10c a green run alone still says yes in one gh call (the status is asked only when the run count is 0)" '[ "$OUT" = yes ] && [ "$(wc -l < "$FAKE/gh.log" | tr -d " ")" = 1 ]'
fresh; recorded HEAD; echo more >> CHANGELOG.md; echo y > changelog.d/new.md; c rel; say
check "10d a release commit over a status-only parent, changelog text only: text" '[ "$OUT" = text ]'
fresh; recorded HEAD; echo more >> CHANGELOG.md; echo b >> src/a.go; c rel; say
check "10e a status on the parent but a code file changed: no" '[ "$OUT" = no ]'
fresh; recorded HEAD ci/other; say
check "10f a success status of another context is not hug land's record: no" '[ "$OUT" = no ]'
fresh; recorded HEAD hug/land failure; say
check "10f2 a hug/land status that is not success: no" '[ "$OUT" = no ]'
fresh; recorded HEAD; git rev-parse HEAD > "$FAKE/failsha"; say; rm -f "$FAKE/failsha"
check "10g gh fails on the status query: no, with the reason on stderr" '[ "$OUT" = no ] && [ -n "$ERR" ]'
fresh; echo b >> src/a.go; c other; recorded HEAD~1 ; say
check "10h a status on another commit, not on this SHA, and a code change since: no" '[ "$OUT" = no ]'

# 8: the workflow uses it
yml="$here/../.github/workflows/ci.yml"
check "8 ci.yml's tested step calls scripts/ci-tested.sh" 'grep -q "scripts/ci-tested.sh" "$yml"'
check "8b the checkout of the secrets job has history for it (fetch-depth)" 'awk "/^  secrets:/ {s=1; next} /^  [a-z]/ {s=0} s && /fetch-depth: / {f=1} END {exit !f}" "$yml"'
check "8c ci.yml's matrix is include: fromJSON of the secrets job's matrix, and has no exclude (GitHub applies exclude before include: it would remove nothing)" 'grep -qE "^ +include: .*fromJSON\(needs.secrets.outputs.matrix" "$yml" && ! grep -qE "^ +exclude:" "$yml" && ! grep -qE "^ +- \{os: " "$yml"'
check "8d the secrets job gives the matrix on every event, from scripts/ci-matrix.sh, outside the main-only step" 'grep -q "scripts/ci-matrix.sh --json" "$yml" && grep -q "matrix: \${{ steps.matrix.outputs.matrix }}" "$yml"'
check "8d2 test-shards checks the OS list the secrets job gives, not a fixed one" 'grep -q "needs.secrets.outputs.oses" "$yml"'
check "8f ci.yml's token may read statuses (the step reads hug/land's)" 'awk "/^permissions:/ {p=1; next} /^[a-z]/ {p=0} p && /statuses: read/ {f=1} END {exit !f}" "$yml"'
check "8e the test job and bench still wait for tested != yes" '[ "$(grep -c "needs.secrets.outputs.tested != .yes." "$yml")" -ge 3 ]'

# 11: release.yml asks the same script before its Test step (j64zmq). The words are run
# through the real step: its run block is cut out of the workflow and executed in a scratch
# checkout whose scripts/ci-tested.sh is a stub, then the Test step's if is evaluated on
# what the step wrote to GITHUB_OUTPUT.
rel="$here/../.github/workflows/release.yml"
# stepfield FILE NAMEREGEX run|if: the step whose name matches; its run block or its if line
stepfield() {
  awk -v pat="$2" -v want="$3" '
    /^      - / { on = 0; inrun = 0 }
    /^      - name: / { on = ($0 ~ pat) }
    on && inrun { if ($0 ~ /^          / || $0 ~ /^$/) { sub(/^          /, ""); print; next } inrun = 0 }
    on && want == "run" && /^        run: \|[ ]*$/ { inrun = 1; next }
    on && want == "if" && /^        if: / { sub(/^        if: /, ""); sub(/^\$\{\{ */, ""); sub(/ *\}\}$/, ""); print }
  ' "$1"
}
# release_runs WORD_MODE: run the tested step with a stub ci-tested.sh; echo "run" or "skip" for the Test step
release_runs() {
  local d="$T/rel" cond word
  rm -rf "$d"; mkdir -p "$d/scripts"; : > "$d/out"
  case "$1" in
    fail) printf '#!/usr/bin/env bash\necho boom >&2\nexit 1\n' ;;
    empty) printf '#!/usr/bin/env bash\nexit 0\n' ;;
    *) printf '#!/usr/bin/env bash\necho "%s"\n' "$1" ;;
  esac > "$d/scripts/ci-tested.sh"; chmod +x "$d/scripts/ci-tested.sh"
  stepfield "$rel" '^      - name: Already tested' run > "$d/step.sh"
  [ -s "$d/step.sh" ] || { echo run; return; }
  # bash -e as GitHub runs a step: a failing script that the step does not catch fails the release
  (cd "$d" && GITHUB_OUTPUT="$d/out" SHA=0 REPO=o/r RUN=1 GH_TOKEN=x bash -e "$d/step.sh" >/dev/null 2>&1) || { echo stepfailed; return; }
  word="$(sed -n 's/^tested=//p' "$d/out" | tail -n 1)"
  cond="$(stepfield "$rel" '^      - name: Test$' if)"
  [ -n "$cond" ] || { echo run; return; }
  cond="${cond//steps.tested.outputs.tested/\"\$word\"}"
  if eval "[[ $cond ]]"; then echo run; else echo skip; fi
}
check "11 release.yml asks scripts/ci-tested.sh in a step before Test" '[ -n "$(stepfield "$rel" "^      - name: Already tested" run)" ] && stepfield "$rel" "^      - name: Already tested" run | matches "scripts/ci-tested.sh"'
check "11b the Test step has an if on the tested word" 'stepfield "$rel" "^      - name: Test\$" if | matches "steps.tested.outputs.tested"'
for w in yes text; do
  check "11c the word $w: the Test step is skipped" '[ "$(release_runs $w)" = skip ]'
done
for w in no fail empty maybe "yes please" Yes; do
  check "11d the word '$w': the Test step runs" '[ "$(release_runs "$w")" = run ]'
done
check "11e the history and permissions the script needs: fetch-depth 50, actions: read, statuses: read, contents: write kept" 'grep -q "fetch-depth: 50" "$rel" && awk "/^permissions:/ {p=1; next} /^[a-z]/ {p=0} p && /actions: read/ {a=1} p && /statuses: read/ {s=1} p && /contents: write/ {w=1} END {exit !(a && s && w)}" "$rel"'
check "11f the no-secrets gate, the build and the publish have no if (only Test is conditional)" '! awk "/^      - / {on=0} /^      - name: (No-secrets gate|Build all platforms|Publish)/ {on=1} on && /^        if:/ {f=1} END {exit !f}" "$rel"'
check "11g the tested step hands the script SHA, REPO and GH_TOKEN, and an error means no word, not a failed release" 'stepfield "$rel" "^      - name: Already tested" run | matches "ci-tested.sh" && awk "/^      - name: Already tested/ {on=1; next} /^      - / {on=0} on && /SHA:/ {a=1} on && /REPO:/ {b=1} on && /GH_TOKEN:/ {c=1} END {exit !(a&&b&&c)}" "$rel"'

# 9: the matrix script (include takes its output)
m="$here/ci-matrix.sh"
check "9 no word: 15 entries, 4 ubuntu, 3 macos, 8 windows" '[ "$("$m" | wc -l | tr -d " ")" = 15 ] && [ "$("$m" | grep -c "^ubuntu ")" = 4 ] && [ "$("$m" | grep -c "^macos ")" = 3 ] && [ "$("$m" | grep -c "^windows ")" = 8 ]'
check "9b text: the 4 ubuntu entries, no macos, no windows" '[ "$("$m" text | wc -l | tr -d " ")" = 4 ] && [ "$("$m" text | grep -vc "^ubuntu ")" = 0 ]'
check "9c yes, no and an empty word keep everything" '[ "$("$m" yes | wc -l | tr -d " ")" = 15 ] && [ "$("$m" no | wc -l | tr -d " ")" = 15 ] && [ "$("$m" "" | wc -l | tr -d " ")" = 15 ]'
check "9d --oses: all three, or ubuntu for text" '[ "$("$m" --oses)" = "ubuntu macos windows" ] && [ "$("$m" --oses text)" = ubuntu ]'
check "9e --json is a valid array of the entries (jq), os and shard of the last entry as listed" '[ "$("$m" --json | jq length)" = 15 ] && [ "$("$m" --json text | jq length)" = 4 ] && [ "$("$m" --json | jq -r ".[14] | .os + \" \" + (.shard|tostring) + \" \" + (.shards|tostring)")" = "windows 8 8" ] && [ "$("$m" --json | jq -r "[.[] | select(.os == \"macos\")] | length")" = 3 ]'
check "9f --json is one line" '[ "$("$m" --json | wc -l | tr -d " ")" = 1 ]'
check "9g an unknown flag exits 1 with a fix: line" '[ "$("$m" --nope 2>&1 >/dev/null | grep -c "^fix: ")" = 1 ]'

echo "$n cases checked, $fails failed"
[ "$fails" = 0 ]
