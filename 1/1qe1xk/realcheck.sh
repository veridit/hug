#!/bin/bash
# 1qe1xk check 3 on a copy of the real store (crab 22:32Z). Never in place:
# store-copy/data is copied twice into realcheck/{base,new}. v0.7.136 answers
# on base; the new code moves new (index-000001.db) and answers there. Both
# embed through countproxy (Ollama, local, free), which counts embed requests.
set -u
B=$JCODE_SCRATCH_DIR/1qe1xk
R=$B/realcheck
SRC=$B/store-copy/data
rm -rf "$R"; mkdir -p "$R"
for h in base new; do
  mkdir -p "$R/$h/data" "$R/$h/config"
  cp "$SRC/memories.json" "$SRC/legacy-folders.json" "$SRC/project-labels.json" "$R/$h/data/"
  sqlite3 "$SRC/muninn.db" ".backup '$R/$h/data/muninn.db'"
  sqlite3 "$R/$h/data/muninn.db" "UPDATE sources SET path='$R/$h/data/memories.json' WHERE kind='native'"
  printf '{"embedder":"ollama","ollama_url":"http://127.0.0.1:18940"}' > "$R/$h/config/config.json"
done
export HUG_SYNC=off TZ=UTC HUG_NO_EMBED=
"$B/countproxy/countproxy" 127.0.0.1:18940 "$R/embeds.log" & PP=$!
trap 'kill $PP 2>/dev/null' EXIT
sleep 0.5
: > "$R/embeds.log"
echo "== v0.7.136 catches up on its copy first (hug mem index), so both stores start from the same memories"
HUG_HOME=$R/base nice -n 19 "$B/bin/hug-base" mem index 2>&1 | sed -n 2p
sqlite3 "$R/base/data/muninn.db" ".backup '$R/new/data/muninn.db'"
sqlite3 "$R/new/data/muninn.db" "UPDATE sources SET path='$R/new/data/memories.json' WHERE kind='native'"
: > "$R/embeds.log"
echo "== the move (new code, first open: hug mem stats)"
t0=$(python3 -c 'import time;print(time.time())')
HUG_HOME=$R/new nice -n 19 "$B/bin/hug-new" mem stats > "$R/move.out" 2>&1; echo "exit $?"
t1=$(python3 -c 'import time;print(time.time())')
echo "move took $(python3 -c "print(round($t1-$t0,1))") s; embed requests during the move: $(wc -l < "$R/embeds.log" | tr -d ' ')"
echo "index.current: $(cat "$R/new/data/index.current")"
G=$R/new/data/$(cat "$R/new/data/index.current")
echo "v0.7.136 muninn.db: $(sqlite3 "$R/base/data/muninn.db" "select count(*)||' units, '||sum(active)||' active' from units; select count(*)||' vectors' from embeddings" | tr '\n' ' ')"
echo "new $(basename "$G"): $(sqlite3 "$G" "select count(*)||' units, '||sum(active)||' active' from units; select count(*)||' vectors' from embeddings" | tr '\n' ' ')"
# Probes: 20 queries, related of 8 ids, tidy scan and dupes.
Q=$R/queries.txt
printf '%s\n' "sqlite wal checkpoint" "release checklist" "swarm worker model" "hug task take" "recall benchmark" \
  "brew upgrade" "jcode mcp reload" "firefox browser" "youtrack ticket" "commit trailer model" \
  "golden test update" "windows crlf" "bash 3.2" "embedding model ollama" "tidy duplicates" \
  "deadline report" "mutant test" "tui golden" "statbus backlog" "never edit by hand" > "$Q"
sqlite3 "$R/base/data/muninn.db" "select sid from units where active=1 and kind='memory' order by id limit 8 offset 1000" > "$R/related.txt"
n=0; same=0; total=0
: > "$R/embeds.log"
while read -r q; do
  n=$((n+1)); total=$((total+1))
  HUG_HOME=$R/base nice -n 19 "$B/bin/hug-base" mem search --all --json -n 10 "$q" > "$R/base.s$n" 2>&1
  HUG_HOME=$R/new nice -n 19 "$B/bin/hug-new" mem search --all --json -n 10 "$q" > "$R/new.s$n" 2>&1
  if cmp -s "$R/base.s$n" "$R/new.s$n"; then same=$((same+1)); else echo "   search differs: $q"; fi
done < "$Q"
while read -r id; do
  total=$((total+1))
  HUG_HOME=$R/base nice -n 19 "$B/bin/hug-base" mem related --all "$id" > "$R/base.r$id" 2>&1
  HUG_HOME=$R/new nice -n 19 "$B/bin/hug-new" mem related --all "$id" > "$R/new.r$id" 2>&1
  if cmp -s "$R/base.r$id" "$R/new.r$id"; then same=$((same+1)); else echo "   related differs: $id"; fi
done < "$R/related.txt"
for c in scan dupes; do
  total=$((total+1))
  extra=""; [ $c = scan ] && extra="--majority 4 --min-sim 0.5 --own-max 6"
  for h in base new; do
    b=$B/bin/hug-new; [ $h = base ] && b=$B/bin/hug-base
    (cd "$R" && HUG_HOME=$R/$h nice -n 19 "$b" mem tidy $c --out "$R/$h.$c.json" $extra > /dev/null 2>&1)
    python3 -c "import json,sys;m=json.load(open(sys.argv[1]));[m.pop(k,None) for k in('created','database')];print(json.dumps(m,sort_keys=True))" "$R/$h.$c.json" > "$R/$h.$c.norm" 2>&1
  done
  if cmp -s "$R/base.$c.norm" "$R/new.$c.norm"; then same=$((same+1)); else echo "   tidy $c differs"; fi
done
echo "CHECK3-REAL: $same of $total probes ($n searches top 10, $(wc -l < "$R/related.txt" | tr -d ' ') related, tidy scan and dupes) byte-equal between v0.7.136 and the moved store"
echo "embed requests during the probes (query vectors, both binaries): $(wc -l < "$R/embeds.log" | tr -d ' ')"
