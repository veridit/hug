#!/usr/bin/env bash
# Tests scripts/ci-shard.sh and scripts/ci-shard-check.sh on fake unit lists:
# no go, no CI. Usage: scripts/test-ci-shard.sh   (PASS/FAIL per case; exit 1 on any FAIL)
set -uo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
T="$(mktemp -d)"; trap 'rm -rf "$T"' EXIT
fail=0
check() { # NAME WANT GOT
  if [ "$2" = "$3" ]; then echo "PASS $1"; else echo "FAIL $1: want [$2] got [$3]"; fail=1; fi
}
S="$here/ci-shard.sh"; C="$here/ci-shard-check.sh"
P=github.com/veridit/hug
{ for p in muninn/internal/index huginn/internal/tui muninn/internal/app cmd/hug huginn/gitbranch a b c d e f g h; do echo "pkg $P/$p"; done
  for i in $(seq 1 60); do echo "cli TestA$i"; done; } > "$T/units"
export CI_SHARD_UNITS="$T/units"

"$S" all > "$T/all"
check "all lists every unit once" 73 "$(wc -l < "$T/all" | tr -d ' ')"
{ cat "$T/units"; echo "cli TestA7"; } > "$T/dup"
check "a unit listed twice is planned once" "$(CI_SHARD_UNITS="$T/dup" "$S" plan 1 1 | wc -l | tr -d ' ')" 73
for n in 1 2 3 5 8; do
  : > "$T/cat"; for k in $(seq 1 "$n"); do "$S" plan "$k" "$n" >> "$T/cat"; done
  check "N=$n: shards together are every unit, each once" "$(cat "$T/all")" "$(sort "$T/cat")"
done
check "plan is the same on a second run" "$("$S" plan 2 3)" "$("$S" plan 2 3)"
# Weight: the five heavy packages must not share a shard when N=5.
heavy="$(for k in 1 2 3 4 5; do "$S" plan "$k" 5 | grep -cE '/(index|tui|app|hug|gitbranch)$'; done | tr '\n' ' ')"
check "N=5: the five heavy packages are one per shard" "1 1 1 1 1 " "$heavy"
for i in $(seq 1 60); do echo "cli TestA$i"; done > "$T/cli-only"
# Shard 1 vets, so it starts 60 s loaded: 10 tests of 1.5 s fill it to 75, shard 2 gets 50.
check "N=2: a cli-only list is spread evenly, shard 1 lighter by its vet" "10 50" "$(CI_SHARD_UNITS="$T/cli-only" "$S" plan 1 2 | wc -l | tr -d ' ') $(CI_SHARD_UNITS="$T/cli-only" "$S" plan 2 2 | wc -l | tr -d ' ')"
out="$("$S" plan 0 3 2>&1)"; rc=$?; check "plan 0 3 refuses" 2 "$rc"; check "plan 0 3 ends with fix:" fix "$(echo "$out" | tail -1 | cut -c1-3)"
out="$("$S" plan 4 3 2>&1)"; rc=$?; check "plan 4 3 refuses" 2 "$rc"
out="$("$S" plan x 3 2>&1)"; rc=$?; check "plan x 3 refuses" 2 "$rc"
out="$("$S" nope 2>&1)"; rc=$?; check "unknown command refuses" 2 "$rc"; check "unknown command ends with fix:" fix "$(echo "$out" | tail -1 | cut -c1-3)"

# The live lists, through a fake go: every Test, Example and Fuzz name of cli is a unit
# (an Example or Fuzz missing here would run on no OS, finch 7s66md MUST 1); Benchmarks and go's ok line are not.
# Only cli itself leaves the pkg list: a package below it (cli/sub) stays a pkg (agwrct, finch A5).
mkdir "$T/fakebin"
cat > "$T/fakebin/go" <<'G'
#!/usr/bin/env bash
case "$1 $2" in
  "list ./...") [ "${FAKE_GO_FAIL:-}" = list ] && { echo "go: list broke"; exit 1; }
    printf '%s\n' github.com/veridit/hug/a github.com/veridit/hug/huginn/internal/cli github.com/veridit/hug/huginn/internal/cli/sub ;;
  "test -list") [ "${FAKE_GO_FAIL:-}" = test ] && { echo "cli.go:1: syntax error"; exit 1; }
    printf '%s\n' TestA ExampleB FuzzC BenchmarkD "ok  	github.com/veridit/hug/huginn/internal/cli	0.01s" ;;
esac
G
chmod +x "$T/fakebin/go"
live() { env -u CI_SHARD_UNITS PATH="$T/fakebin:$PATH" "$S" "$@"; }
check "live list: pkgs, and cli Test, Example and Fuzz" "cli ExampleB
cli FuzzC
cli TestA
pkg github.com/veridit/hug/a
pkg github.com/veridit/hug/huginn/internal/cli/sub" "$(live all)"
check "live plan 1 1 plans Example and Fuzz too" "cli ExampleB
cli FuzzC
cli TestA
pkg github.com/veridit/hug/a
pkg github.com/veridit/hug/huginn/internal/cli/sub" "$(live plan 1 1)"
out="$(FAKE_GO_FAIL=list live plan 1 2 2>&1)"; rc=$?; check "plan: go list failing is exit 2" 2 "$rc"
check "plan: go list failing says so" 1 "$(echo "$out" | grep -c '^ci-shard: go list failed')"
check "plan: go list failing ends with fix:" fix "$(echo "$out" | tail -1 | cut -c1-3)"
out="$(FAKE_GO_FAIL=test live plan 1 2 2>&1)"; rc=$?; check "plan: a cli that does not compile is exit 2" 2 "$rc"
check "plan: a cli that does not compile ends with a fix: that runs" "fix: go vet ./huginn/internal/cli/" "$(echo "$out" | tail -1)"
out="$(FAKE_GO_FAIL=test live all 2>&1)"; rc=$?; check "all: a cli that does not compile is exit 2, not an empty list" 2 "$rc"
out="$("$S" plan 1 2>&1)"; rc=$?; check "plan 1 (no N) refuses" 2 "$rc"
check "plan 1 (no N): fix: is a command that runs" "fix: scripts/ci-shard.sh plan 1 4" "$(echo "$out" | tail -1)"
out="$("$S" plan 1 x 2>&1)"; rc=$?; check "plan 1 x refuses" 2 "$rc"
out="$("$S" plan 1 0 2>&1)"; rc=$?; check "plan 1 0 refuses" 2 "$rc"
check "plan 1 0 says shard 1 is not in 1..0" 1 "$(echo "$out" | grep -c 'shard 1 is not in 1..0')"

# ran: package lines and cli RUN lines of go test -v logs, CRLF too.
printf 'ok  \t%s/a\t0.1s\r\n?   \t%s/b\t[no test files]\nFAIL\t%s/c\t0.2s\n--- FAIL: TestX\nFAIL\n' $P $P $P > "$T/pk.log"
printf '=== RUN   ExampleThree\n=== RUN   FuzzFour\n=== RUN   FuzzFour/seed#0\n=== RUN   TestOne\n=== RUN   TestOne/sub\r\n=== RUN   TestTwo\r\n--- PASS: TestOne\n' > "$T/cli.log"
check "ran reads packages and top-level cli tests, Examples and Fuzzes; a bare FAIL is no unit" "cli ExampleThree
cli FuzzFour
cli TestOne
cli TestTwo
pkg $P/a
pkg $P/b
pkg $P/c" "$("$S" ran "$T/pk.log" "$T/cli.log")"

# The check: a fake artifact directory per case.
mk() { rm -rf "$T/d"; mkdir "$T/d"; for os in ubuntu windows; do cp "$T/all" "$T/d/all-$os.txt"; for k in 1 2 3; do "$S" plan $k 3 > "$T/d/ran-$os-$k.txt"; done; done; }
mk; out="$("$C" "$T/d" ubuntu windows 2>&1)"; rc=$?; check "check: a full split passes" 0 "$rc"
check "check: says what ran" "ubuntu: all 73 units ran, each in one of 3 shards" "$(echo "$out" | head -1)"
mk; sed -i.bak '/TestA7$/d' "$T/d/ran-windows-2.txt" "$T/d/ran-windows-1.txt" "$T/d/ran-windows-3.txt"
out="$("$C" "$T/d" ubuntu windows 2>&1)"; rc=$?; check "check: a unit no shard ran fails" 1 "$rc"
check "check: names the missing unit" 1 "$(echo "$out" | grep -c 'windows: no shard ran: .*TestA7 ')"
mk; echo "cli TestA7" >> "$T/d/ran-ubuntu-1.txt"; echo "cli TestA7" >> "$T/d/ran-ubuntu-2.txt"
out="$("$C" "$T/d" ubuntu windows 2>&1)"; rc=$?; check "check: a unit in two shards fails" 1 "$rc"
check "check: names the doubled unit" 1 "$(echo "$out" | grep -c 'ubuntu: ran in two shards: .*TestA7')"
mk; echo "cli TestGhost" >> "$T/d/ran-ubuntu-1.txt"
out="$("$C" "$T/d" ubuntu windows 2>&1)"; rc=$?; check "check: an unlisted unit fails" 1 "$rc"
check "check: names the unlisted unit" 1 "$(echo "$out" | grep -c 'ubuntu: ran but not listed: cli TestGhost')"
mk; rm "$T/d/ran-windows-"*.txt; out="$("$C" "$T/d" ubuntu windows 2>&1)"; rc=$?; check "check: an OS with no ran list fails" 1 "$rc"
check "check: says no shard uploaded" 1 "$(echo "$out" | grep -c 'windows: no shard uploaded a ran list')"
mk; cat "$T/d/ran-windows-3.txt" >> "$T/d/ran-windows-1.txt"; : > "$T/d/ran-windows-3.txt"; out="$("$C" "$T/d" ubuntu windows 2>&1)"; rc=$?; check "check: a shard that ran nothing fails, though every unit ran" 1 "$rc"
check "check: names the empty shard" 1 "$(echo "$out" | grep -c 'ran-windows-3.txt: a shard ran no unit')"
mk; rm "$T/d/all-windows.txt"; out="$("$C" "$T/d" ubuntu windows 2>&1)"; rc=$?; check "check: a missing all list fails" 1 "$rc"
check "check: says the all list is missing" 1 "$(echo "$out" | grep -c 'windows: all-windows.txt is missing or empty')"
check "check: failures end with fix:" fix "$(echo "$out" | tail -1 | cut -c1-3)"
mk; out="$("$C" "$T/d" 2>&1)"; rc=$?; check "check: no OS named fails" 1 "$rc"
mk; sed -i.bak 's/$/\r/' "$T/d/ran-windows-1.txt" "$T/d/all-windows.txt"; "$C" "$T/d" windows >/dev/null 2>&1; check "check: CRLF lists (Windows) pass" 0 "$?"

# scripts/lib-land.sh expects as many jobs as ci.yml makes: the top-level
# jobs, the test job once per matrix entry.
yml="$here/../.github/workflows/ci.yml"
top="$(awk '/^jobs:/ {j = 1; next} /^[a-z]/ {j = 0} j && /^  [a-z][a-z-]*:$/ {n++} END {print n}' "$yml")"; entries="$("$here/ci-matrix.sh" | wc -l | tr -d ' ')"
want=$((top - 1 + entries))   # the test job counts once per entry
check "lib-land.sh default job count is ci.yml's ($want)" "$want" "$(sed -n 's/^EXPECT_JOBS="${LAND_CI_JOBS:-\([0-9]*\)}".*/\1/p' "$here/lib-land.sh")"

# mgph0a: lib-land.sh's list of job names is the names ci.yml gives: the top-level
# jobs but test, and the test job once per matrix entry, named by filling the
# test job's own `name:` template (matrix.os, matrix.shard, matrix.shards) in.
tmpl="$(awk '/^  test:$/ {t = 1; next} t && /^    name: / {sub(/^    name: /, ""); print; exit}' "$yml")"
yml_names="$({ awk '/^jobs:/ {j = 1; next} /^[a-z]/ {j = 0} j && /^  [a-z][a-z-]*:$/ {sub(/^  /, ""); sub(/:$/, ""); if ($0 != "test") print}' "$yml"
  "$here/ci-matrix.sh" | while read -r os runner shard shards; do
    printf '%s\n' "$tmpl" | sed -e "s|\${{ matrix.os }}|$os|; s|\${{ matrix.shards }}|$shards|; s|\${{ matrix.shard }}|$shard|"
  done; } | sort)"
lib_names="$(LAND_CI_NAMES='' bash -c '. "$1"; ci_job_names' x "$here/lib-land.sh" | sort)"
check "lib-land.sh ci_job_names are ci.yml's job names" "$yml_names" "$lib_names"

# The team texts every fresh member reads and the land/release scripts name
# the job count as ci.yml has it, or none (vnn2f6 S4): a count of 8 after the
# workflow grew to $want is what misled them before.
root="$here/.."
stale="$(grep -noE '[0-9]+ (of [0-9]+|jobs)|[0-9]+/[0-9]+ success|\b[0-9]+/[0-9]+\b' "$root"/huginn/internal/team/texts/*.md "$root/scripts/land" "$root/scripts/release" | grep -vE "\b$want( of $want| jobs|/$want)" || true)"
check "team texts and land/release name no job count but ci.yml's ($want)" "" "$stale"
# zttqf5: every setup-go installs go.mod's toolchain version (never setup-go's go.mod file option,
# which reads the go line and makes go download the toolchain mid-job).
gosetup="$(grep -c 'uses: actions/setup-go' "$root"/.github/workflows/*.yml | awk -F: '{n+=$2} END{print n}')"
gopinned="$(grep -c 'go-version: \${{ steps.go.outputs.version }}' "$root"/.github/workflows/*.yml | awk -F: '{n+=$2} END{print n}')"
check "every setup-go installs go.mod's toolchain ($gosetup)" "$gosetup" "$gopinned"
check "no workflow uses go-version-file" "" "$(grep -ln 'go-version-file' "$root"/.github/workflows/*.yml || true)"
check "go.mod has a toolchain line" 1 "$(grep -c '^toolchain go' "$root/go.mod")"
# rcsaf2: when GitHub has no Mac, hug land runs the test-shards job here (scripts/ci-local-shards):
# every scripts/test-*.sh that job runs in ci.yml is run there too, and no other.
ci_tests="$(awk '/^  test-shards:/ {t = 1; next} /^  [a-z][a-z-]*:$/ {t = 0} t' "$yml" | grep -oE 'run: scripts/test-[a-z0-9-]+\.sh' | sed 's/^run: //' | sort)"
local_tests="$(grep -oE '^run scripts/test-[a-z0-9-]+\.sh' "$here/ci-local-shards" | sed 's/^run //' | sort)"
check "test-shards runs scripts/test-*.sh (the list is read)" 1 "$([ -n "$ci_tests" ] && echo 1 || echo 0)"
check "scripts/ci-local-shards runs the same scripts/test-*.sh as ci.yml's test-shards job" "$ci_tests" "$local_tests"
exit $fail
