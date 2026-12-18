#!/usr/bin/env bash
# Splits the test suite into shards for CI (7s66md). A unit is one package
# (pkg), or one top-level test of huginn/internal/cli (cli): the cli package
# alone is as slow as ten others. Shard K of N gets its units by weight
# (longest first, onto the lightest shard), so the split is the same on every
# runner of one OS and every unit lands in exactly one shard.
#
#   scripts/ci-shard.sh all        every unit, "kind name" per line, no weights
#   scripts/ci-shard.sh plan K N   the units of shard K (1..N)
#   scripts/ci-shard.sh ran PKGLOG CLILOG
#                                  the units a shard's go test -v logs ran
#
# CI_SHARD_UNITS=FILE replaces the live lists ("kind name" per line), for
# scripts/test-ci-shard.sh. Weights are rough seconds from CI run
# 50221072934; a package not named is 10, a cli test 1.5 (4 for the two-clone sync tests). A wrong weight
# makes a shard slower, never a test missing: scripts/ci-shard-check.sh
# proves every unit ran once.
set -uo pipefail
export LC_ALL=C
CLI=github.com/veridit/hug/huginn/internal/cli
die() { echo "ci-shard: $1" >&2; echo "fix: $2" >&2; exit 2; }

units() {
  if [ -n "${CI_SHARD_UNITS:-}" ]; then cat "$CI_SHARD_UNITS"; return; fi
  local pk cl
  pk="$(go list ./...)" || die "go list failed: $pk" "run it from the repository root and fix what it prints: go list ./..."
  cl="$(go test -list '.*' "$CLI")" || die "go test -list failed (huginn/internal/cli does not compile?): $cl" "go vet ./huginn/internal/cli/"
  printf '%s\n' "$pk" | grep -vx "$CLI" | sed 's/^/pkg /'
  # Every name go test -list prints that go test -run selects: Test, Example,
  # Fuzz (a Benchmark is run by the bench job, never by -run).
  printf '%s\n' "$cl" | grep -E '^(Test|Example|Fuzz)' | sed 's/^/cli /'
}

weighted() {
  awk '
    BEGIN {
      w["muninn/internal/index"] = 380; w["huginn/internal/tui"] = 450
      w["muninn/internal/app"] = 300; w["cmd/hug"] = 250
      w["huginn/gitbranch"] = 200; w["muninn/run"] = 190
      w["muninn/internal/index/scale"] = 150; w["muninn/internal/index/neighbors"] = 150
      w["huginn/internal/tui/tmux"] = 140; w["huginn/internal/mcp"] = 90
      w["muninn/internal/project"] = 80; w["muninn/internal/recall"] = 55
      w["muninn/internal/mcpserver"] = 50; w["huginn/internal/msg"] = 50
      w["muninn/internal/store"] = 50; w["muninn/internal/tui"] = 45
      w["huginn/internal/task"] = 40
    }
    # Tests with two clones and a remote are several times slower on Windows
    # than the rest (0sbvnq, the old sync shard).
    $1 == "cli" { print ($2 ~ /^Test(CatchUp|OrdinarySync|BackgroundSync|ReadOnlyClone|SyncMerges|SyncBothSides|WriteEndsInterruptedSyncRebase|Deduce|Settled|Upgrade)/ ? 4 : 1.5), $1, $2; next }
    { p = $2; sub(/^github.com\/veridit\/hug\//, "", p); print (p in w ? w[p] : 10), $1, $2 }'
}

case "${1:-}" in
  all) u="$(units)" || exit 2; printf '%s\n' "$u" | sort -u ;;
  plan)
    k="${2:-}"; n="${3:-}"
    case "$k" in ''|*[!0-9]*) die "plan needs K and N as numbers, K is '$k'" "scripts/ci-shard.sh plan 1 4" ;; esac
    case "$n" in ''|*[!0-9]*) die "plan needs K and N as numbers, N is '$n'" "scripts/ci-shard.sh plan $k 4" ;; esac
    [ "$k" -ge 1 ] && [ "$k" -le "$n" ] || die "shard $k is not in 1..$n" "scripts/ci-shard.sh plan 1 $n"
    u="$(units)" || exit 2
    printf '%s\n' "$u" | sort -u | weighted | sort -k1,1nr -k2,2 -k3,3 |
      awk -v k="$k" -v n="$n" '
        BEGIN { if (n > 1) load[1] = 60 }   # shard 1 also vets (up to 70 s on Windows)
        { best = 1; for (s = 2; s <= n; s++) if (load[s] < load[best]) best = s
          load[best] += $1; if (best == k) print $2, $3 }' | sort ;;
  ran)
    # PKGLOG: go test -v over packages (a package's last line names it);
    # CLILOG: go test -v of the cli package (each top-level test's RUN line).
    { tr -d '\r' < "${2:?PKGLOG}" | awk '$1 == "ok" || $1 == "FAIL" || $1 == "?" { if ($2 ~ /^github/) print "pkg", $2 }'
      tr -d '\r' < "${3:?CLILOG}" | awk '$1 == "===" && $2 == "RUN" && $3 ~ /^(Test|Example|Fuzz)/ && $3 !~ /\// { print "cli", $3 }'; } | sort -u ;;
  *) die "usage: ci-shard.sh all | plan K N | ran PKGLOG CLILOG" "scripts/ci-shard.sh plan 1 4" ;;
esac
