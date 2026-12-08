#!/bin/bash
# 1qe1xk ruling 6, crab's check (DM 19:22Z): the real v0.7.136 binary run
# against a store migrated by the new code must end with the fix line (or a
# refusal containing it), leave muninn.db's sqlite_master byte-identical and
# add no row anywhere. Synthetic fixture only (testdata/v136), throwaway
# HUG_HOME under $JCODE_SCRATCH_DIR. bash 3.2 compatible.
# usage: oldhug-guard.sh OLD_HUG NEW_HUG
set -u
OLD=$1
NEW=$2
WT=/Users/jhf/.jcode/scratch/wt-1qe1xk
ROOT=$JCODE_SCRATCH_DIR/1qe1xk/guardcheck
rm -rf "$ROOT"
mkdir -p "$ROOT/home/data" "$ROOT/home/config"
export HUG_HOME=$ROOT/home
export HUG_NO_EMBED=1
export HUG_SYNC=off
D=$HUG_HOME/data
cp "$WT/muninn/run/testdata/v136/memories.json" "$D/memories.json"
gunzip -c "$WT/muninn/run/testdata/v136/muninn.db.gz" > "$D/muninn.db"
sqlite3 "$D/muninn.db" "UPDATE sources SET path='$D/memories.json' WHERE kind='native'"
echo "== migrate with the new code: hug mem stats"
"$NEW" mem stats > "$ROOT/new-stats.out" 2>&1; echo "exit $?"
echo "index.current: $(cat "$D/index.current")"
snap() {
  sqlite3 "$D/muninn.db" "SELECT type, name, tbl_name, sql FROM sqlite_master ORDER BY type, name" > "$ROOT/$1.master"
  sqlite3 "$D/muninn.db" "SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name" | while read -r t; do
    printf '%s %s\n' "$t" "$(sqlite3 "$D/muninn.db" "SELECT count(*) FROM \"$t\"" 2>&1)"
  done > "$ROOT/$1.rows"
  for f in "$D"/index-*.db; do
    printf '%s %s\n' "$(basename "$f")" "$(sqlite3 "$f" "SELECT (SELECT count(*) FROM units)||' units '||(SELECT count(*) FROM sources)||' sources '||(SELECT count(*) FROM embeddings)||' vectors'")"
  done >> "$ROOT/$1.rows"
  ls "$D" | sort > "$ROOT/$1.files"
}
snap before
fails=0
run() {
  label=$1; shift
  echo "== v0.7.136: $label"
  "$OLD" "$@" > "$ROOT/out.txt" 2>&1
  code=$?
  sed 's/^/   | /' "$ROOT/out.txt" | cut -c1-260 | head -8
  if grep -q "fix: restart it" "$ROOT/out.txt" && [ $code -ne 0 ]; then
    echo "   -> exit $code, ends with the moved-store fix line: OK"
  else
    echo "   -> exit $code, no moved-store fix line: FAIL"; fails=$((fails+1))
  fi
}
run "hug mem stats (startup schema path, store.Open)" mem stats
run "hug mem search x" mem search x
run "hug mem remember" mem remember --new-reason "guard check" "1qe1xk guard check note quartz"
run "hug mem index" mem index
snap after
for k in master rows files; do
  if cmp -s "$ROOT/before.$k" "$ROOT/after.$k"; then
    echo "== $k: identical before and after ($(wc -l < "$ROOT/before.$k" | tr -d ' ') lines, sha1 $(shasum "$ROOT/before.$k" | cut -c1-12))"
  else
    echo "== $k: CHANGED"; diff "$ROOT/before.$k" "$ROOT/after.$k" | head -20; fails=$((fails+1))
  fi
done
echo "== memories.json untouched: $(shasum "$WT/muninn/run/testdata/v136/memories.json" | cut -c1-12) vs $(shasum "$D/memories.json" | cut -c1-12)"
cmp -s "$WT/muninn/run/testdata/v136/memories.json" "$D/memories.json" || { echo "memories.json CHANGED"; fails=$((fails+1)); }
echo "== new code reads the store after the old binary ran:"
"$NEW" mem search --all -n 1 quartz 2>&1 | head -2
echo "RESULT: $fails failures"
