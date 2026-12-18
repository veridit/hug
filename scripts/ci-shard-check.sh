#!/usr/bin/env bash
# Every test unit ran exactly once on each OS (7s66md). DIR holds, per OS,
# all-OS.txt (scripts/ci-shard.sh all, from one runner) and ran-OS-K.txt
# (scripts/ci-shard.sh ran, one per shard). Fails on a unit no shard ran, a
# unit two shards ran, a unit that is not listed, an OS with no shard.
# Usage: scripts/ci-shard-check.sh DIR OS...
set -uo pipefail
export LC_ALL=C
die() { echo "ci-shard-check: $1" >&2; echo "fix: $2" >&2; exit 1; }
dir="${1:?DIR}"; shift
[ $# -gt 0 ] || die "no OS named" "scripts/ci-shard-check.sh DIR ubuntu macos windows"
for os in "$@"; do
  [ -s "$dir/all-$os.txt" ] || die "$os: all-$os.txt is missing or empty" "the shard-1 job of $os uploads it; look at its artifact"
  set -- "$dir"/ran-"$os"-*.txt
  [ -e "$1" ] || die "$os: no shard uploaded a ran list" "look at the artifacts of the $os test jobs"
  for f in "$@"; do tr -d '\r' < "$f" | sort -u > "$f.s"; [ -s "$f.s" ] || die "$f: a shard ran no unit" "look at that job's log"; done
  tr -d '\r' < "$dir/all-$os.txt" | sort -u > "$dir/all-$os.s"
  twice="$(sort "${@/%/.s}" | uniq -d)"
  [ -z "$twice" ] || die "$os: ran in two shards: $(echo "$twice" | tr '\n' ' ')" "the shard plan must give each unit to one shard: scripts/ci-shard.sh plan K N"
  sort -u "${@/%/.s}" > "$dir/ran-$os.s"
  missing="$(comm -13 "$dir/ran-$os.s" "$dir/all-$os.s")"
  extra="$(comm -23 "$dir/ran-$os.s" "$dir/all-$os.s")"
  [ -z "$missing" ] || die "$os: no shard ran: $(echo "$missing" | tr '\n' ' ')" "the shards must cover every unit: scripts/ci-shard.sh plan K N"
  [ -z "$extra" ] || die "$os: ran but not listed: $(echo "$extra" | tr '\n' ' ')" "compare scripts/ci-shard.sh all with the ran lists"
  echo "$os: all $(wc -l < "$dir/all-$os.s" | tr -d ' ') units ran, each in one of $# shards"
done
