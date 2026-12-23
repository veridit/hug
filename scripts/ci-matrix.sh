#!/usr/bin/env bash
# The test matrix of .github/workflows/ci.yml, in one place (rcsaf2): the secrets job
# gives it to the test job as `include: ${{ fromJSON(...) }}`, because GitHub applies
# matrix.exclude before matrix.include, so excluding entries that only `include` makes
# removes nothing.
#
#   scripts/ci-matrix.sh [--json|--oses] [WORD]
#
# WORD is scripts/ci-tested.sh's word: "text" keeps the ubuntu entries only (a release
# commit that moved changelog text only); anything else, or none, keeps all of them.
# Default: one entry a line, "OS RUNNER SHARD SHARDS". --json: the JSON array include
# takes, on one line. --oses: the OS names, one line, space separated.
set -uo pipefail
mode=list; word=""
for a in "$@"; do
  case "$a" in
    --json) mode=json ;;
    --oses) mode=oses ;;
    -*) echo "ci-matrix: unknown flag $a" >&2; echo "fix: scripts/ci-matrix.sh [--json|--oses] [text]" >&2; exit 1 ;;
    *) word="$a" ;;
  esac
done
entries() {
  for k in 1 2 3 4; do echo "ubuntu ubuntu-latest $k 4"; done
  for k in 1 2 3; do echo "macos macos-latest $k 3"; done
  for k in 1 2 3 4 5 6 7 8; do echo "windows windows-latest $k 8"; done
}
sel() { if [ "$word" = text ]; then entries | grep '^ubuntu '; else entries; fi; }
case "$mode" in
  list) sel ;;
  oses) sel | awk '!s[$1]++ {printf "%s%s", (n++ ? " " : ""), $1} END {print ""}' ;;
  json) sel | awk 'BEGIN {printf "["} {printf "%s{\"os\":\"%s\",\"runner\":\"%s\",\"shard\":%d,\"shards\":%d}", (NR > 1 ? "," : ""), $1, $2, $3, $4} END {print "]"}' ;;
esac
