# Shared by scripts/land and scripts/release (sourced, not run).
# Every refusal is `NAME: what went wrong` then `fix: a command that works`,
# exit 1. Nothing here reruns CI or pushes main.

REPO="${LAND_REPO:-veridit/hug}"     # the GitHub repo gh asks about
REMOTE="${LAND_REMOTE:-origin}"      # the git remote that is that repo
EXPECT_JOBS="${LAND_CI_JOBS:-18}"     # jobs a green ci run has (ci.yml)
POLL_TRIES="${LAND_POLL_TRIES:-12}"
POLL_SLEEP="${LAND_POLL_SLEEP:-5}"
ME="$(basename "$0")"

die() { # die WHAT FIX
  printf '%s: %s\nfix: %s\n' "$ME" "$1" "$2" >&2
  exit 1
}

# The job count is for the test only; a run is never green with fewer than 1.
case "$EXPECT_JOBS" in ''|*[!0-9]*|0) die "LAND_CI_JOBS=$EXPECT_JOBS is not a number of 1 or more" "unset LAND_CI_JOBS (a ci run has 18 jobs)" ;; esac

# git writes conflicts as it is told (this machine: merge.conflictstyle=zdiff3
# adds ||||||| lines); every script pins the style and refuses these lines.
MARKERS='^(<<<<<<<|\|\|\|\|\|\|\||>>>>>>>)( |$)'

need_model() {
  [ -n "${MODEL:-}" ] || die "no model for the Model: trailer every commit carries" \
    "MODEL=claude-sonnet-5-5/high $0 $*   (the model you are, as in hug task take --model)"
}

# branch_task BRANCH prints the task id BRANCH names (e1mrhw): the one 6-char
# token of 0-9 a-z in it (split at - _ / .) that is a task file on
# $REMOTE/hug/tasks (crab-vm3vm8, mech-f8gk0k, sqmry3). Prints nothing when
# there is none, or more than one: the subject then stays as it was.
branch_task() {
  local t found="" n=0
  for t in $(printf '%s\n' "$1" | tr '_/.-' '\n\n\n\n' | grep -E '^[0-9a-z]{6}$' | awk '!s[$0]++'); do
    if git cat-file -e "$REMOTE/hug/tasks:${t:0:1}/$t.md" 2>/dev/null; then found="$t"; n=$((n+1)); fi
  done
  [ "$n" = 1 ] && printf '%s' "$found"
  return 0
}

# The operator's own detached worktree: never a checkout on a branch (Jørgen's).
need_clean_detached() {
  git rev-parse --git-dir >/dev/null 2>&1 || die "not in a git worktree" \
    "cd /Users/jhf/.jcode/scratch/op-tern   (the operator's detached worktree)"
  if git symbolic-ref -q HEAD >/dev/null; then
    die "this worktree is on branch $(git symbolic-ref --short HEAD); the script moves HEAD" \
      "cd your own detached worktree: git worktree add --detach /Users/jhf/.jcode/scratch/op-tern $REMOTE/main"
  fi
  if [ -n "$(git status --porcelain)" ]; then
    die "this worktree has uncommitted changes" \
      "git -C $(git rev-parse --show-toplevel) status   (commit or discard them yourself, or use a clean worktree)"
  fi
}

# fetch [BRANCH...] brings in only the refs a run uses: main, each BRANCH and the
# tags (vgpbbf). A full `git fetch origin` also updates refs/remotes/origin/hug/tasks,
# which agents push every minute and hug itself fetches into the same .git: it failed
# with "cannot lock ref". hug/tasks is only read here (task ids, the macOS record), so
# it is tried once and a failure is a warning, the last one fetched is used.
fetch() {
  local b refs=("+refs/heads/main:refs/remotes/$REMOTE/main")
  local shas=()
  for b in "$@"; do
    case "$b" in
      [0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f]) shas+=("$b") ;;
      "") ;;
      *) refs+=("+refs/heads/$b:refs/remotes/$REMOTE/$b") ;;
    esac
  done
  git fetch --quiet --tags "$REMOTE" "${refs[@]}" || die "git fetch $REMOTE failed" "git fetch $REMOTE main ${*:-}   (read its error; network or ssh key)"
  # A full SHA named on the command line (a land merge to promote, a commit to release) is
  # fetched by itself, when it is not here already: it may sit on a ci/ branch only.
  for b in ${shas[@]+"${shas[@]}"}; do
    git cat-file -e "$b^{commit}" 2>/dev/null || git fetch --quiet "$REMOTE" "$b" 2>/dev/null || true
  done
  git fetch --quiet "$REMOTE" "+refs/heads/hug/tasks:refs/remotes/$REMOTE/hug/tasks" 2>/dev/null ||
    echo "$ME: $REMOTE/hug/tasks was not refreshed (missing, locked or moving); the one fetched before is used" >&2
}

# ci_green SHA: succeeds when one ci run on SHA has EXPECT_JOBS jobs, all success.
# Otherwise CI_REPORT says what it saw.
ci_green() {
  local sha="$1" ids id jobs total ok
  CI_REPORT=""; CI_FIX=""; CI_NOTE=""
  ids="$(gh run list --repo "$REPO" --commit "$sha" --workflow ci.yml --json databaseId --jq '.[].databaseId' 2>&1)" ||
    { CI_REPORT="gh run list failed: $ids"; return 1; }
  [ -n "$ids" ] || { CI_REPORT="no ci run on $sha"; return 1; }
  for id in $ids; do
    st="$(gh run view "$id" --repo "$REPO" --json status,conclusion --jq '.status+" "+.conclusion' 2>&1)" ||
      { CI_REPORT="gh run view $id failed: $st"; return 1; }
    if [ "$st" != "completed success" ]; then CI_REPORT="run $id is '$st', not 'completed success'"; continue; fi
    jobs="$(gh run view "$id" --repo "$REPO" --json jobs --jq '.jobs[]|[.name,.conclusion]|join("\t")' 2>&1)" ||
      { CI_REPORT="gh run view $id failed: $jobs"; return 1; }
    total="$(printf '%s\n' "$jobs" | grep -c .)" || true
    ok="$(printf '%s\n' "$jobs" | awk -F'\t' '$2=="success"{n++} END{print n+0}')"
    if [ "$total" = "$EXPECT_JOBS" ] && [ "$ok" = "$EXPECT_JOBS" ]; then
      CI_RUN="$id"; return 0
    fi
    CI_REPORT="run $id: $ok of $EXPECT_JOBS jobs success ($total jobs); not success: $(printf '%s\n' "$jobs" | awk -F'\t' 'NF&&$2!="success"{printf "%s=%s ", $1, ($2==""?"pending":$2)}')"
  done
  mac_record_ok "$sha" "$ids" && return 0
  return 1
}

# awqd2c: GitHub may give a macOS job no runner. hug land then ran the macOS
# tests on its own Mac, on the same commit, and wrote on each landed task
#   on main FULLSHA (CI RUN N, J jobs green on GitHub); macOS tests ran on HOST (...), not on GitHub
# (huginn/internal/cli/land.go). That line is the evidence, never a flag.
# mac_record_ok SHA IDS: succeeds when the line for SHA is on $REMOTE/hug/tasks
# and run N it names is judged as judgeMac (huginn/internal/land/macos.go)
# does; the table huginn/internal/land/testdata/judgemac.tsv holds both
# languages to one rule. Then CI_RUN is N and CI_NOTE says "macOS passed on
# HOST". Otherwise CI_REPORT says why and CI_FIX is the command that helps.
# Why shell and not a hidden hug subcommand: the operator runs the brew hug,
# which is older than the commit being released and may not have it.
mac_record_ok() {
  local sha="$1" ids="$2" lines n host seen="" runs why="" none
  lines="$(git grep -hE "on main $sha \(CI RUN [0-9]+,.*macOS tests ran on " "$REMOTE/hug/tasks" 2>/dev/null || true)"
  runs="$(printf '%s\n' "$lines" | sed -nE "s/.*on main $sha \(CI RUN ([0-9]+),.*/\1/p" | awk '!s[$0]++')"
  if [ -z "$runs" ]; then
    none="$(no_runner "$(printf '%s\n' "$ids" | head -1)")"
    if [ -n "$none" ]; then
      CI_REPORT="$CI_REPORT; no land record for $sha that macOS tests ran on this Mac (hug land writes it on the task); no runner: $none"
      CI_FIX="hug land TASK   (the task of this commit: it runs the macOS jobs here and writes the record; a red job is never rerun)"
    fi
    return 1
  fi
  for n in $runs; do
    host="$(printf '%s\n' "$lines" | grep -F "CI RUN $n," | head -1 | sed -E 's/.*macOS tests ran on //; s/ \(.*//; s/,? not on GitHub.*//; s/ on that commit.*//')"
    if mac_run_judged "$sha" "$n"; then
      CI_RUN="$n"; CI_NOTE="run $n: macOS passed on $host (the land record), the other jobs on GitHub"; return 0
    fi
    why="$why; $MAC_WHY"
  done
  CI_REPORT="$CI_REPORT; the land record names run $runs but it does not count:${why#;}"
  CI_FIX="gh run view ${runs%%$'\n'*} --repo $REPO   (a red job is never rerun; fix the defect and land again)"
  return 1
}

# no_runner RUN prints the macOS test jobs of RUN that never ran a step.
no_runner() {
  [ -n "$1" ] || return 0
  gh run view "$1" --repo "$REPO" --json headSha,jobs --jq '[.jobs[]|select((.name|startswith("test")) and (.name|contains("macos")) and .conclusion!="success" and (.steps|length)==0)|.name]|join(", ")' 2>/dev/null || true
}

# ci_job_names prints the job names a green ci run lists, one per line: ci.yml's
# secrets, bench and test-shards, and its test job once per matrix entry
# (scripts/test-ci-shard.sh holds this list to ci.yml). LAND_CI_NAMES, when set,
# is the list instead (newline separated; the tests' fake runs).
ci_job_names() {
  if [ -n "${LAND_CI_NAMES:-}" ]; then printf '%s\n' "$LAND_CI_NAMES"; return; fi
  local i
  printf '%s\n' secrets bench test-shards
  for i in 1 2 3 4; do echo "test (ubuntu $i/4)"; done
  for i in 1 2 3; do echo "test (macos $i/3)"; done
  for i in 1 2 3 4 5 6 7 8; do echo "test (windows $i/8)"; done
}

# mac_run_judged SHA RUN: one gh read; MAC_WHY says why not. Every job of
# ci_job_names is accounted for: listed (and green, or a macOS job the land's
# own run covers: one that never ran a step or has not ended), or absent. The
# one job that may be absent is test-shards, and only while a macOS test job is
# covered that way: GitHub lists test-shards when the jobs it needs have ended
# (mgph0a, run 51207220095; a running macOS job leaves it out too).
mac_run_judged() {
  local sha="$1" run="$2" raw head total red cov pend unrun missing allowed
  raw="$(gh run view "$run" --repo "$REPO" --json headSha,jobs --jq '.headSha, (.jobs[]|[.name,.conclusion,(.steps|length|tostring)]|join("\t"))' 2>&1)" ||
    { MAC_WHY="gh run view $run failed: $raw"; return 1; }
  head="$(printf '%s\n' "$raw" | head -1)"
  [ "$head" = "$sha" ] || { MAC_WHY="run $run is on $head, not on $sha"; return 1; }
  {
    read -r total; read -r red; read -r cov; read -r pend; read -r unrun
  } < <(printf '%s\n' "$raw" | tail -n +2 | awk -F'\t' '
    NF { n++; name=$1; c=$2; st=$3+0; i=index(name, " ("); id=(i ? substr(name, 1, i-1) : name)
      if (c == "success") next
      if (id == "test" && index(name, "macos") > 0) { if (st > 0 && c != "") red = red name "=" c " (it ran on GitHub), "; else { cov = cov name ", "; u++ }; next }
      if (id == "test-shards") { cov = cov name ", "; next }
      if (c == "") pend = pend name "=pending, "; else red = red name "=" c ", " }
    END { print n+0; print red; print cov; print pend; print u+0 }')
  missing="$(ci_job_names | grep -vxF -f <(printf '%s\n' "$raw" | tail -n +2 | cut -f1) || true)"
  allowed=0   # test-shards absent while a macOS job has not run: one job fewer
  if [ "${unrun:-0}" -gt 0 ] && printf '%s\n' "$missing" | grep -qx test-shards; then
    allowed=1; missing="$(printf '%s\n' "$missing" | grep -vx test-shards || true)"
  fi
  missing="$(printf '%s\n' "$missing" | grep . | paste -sd, - | sed 's/,/, /g' || true)"
  if [ -n "$missing" ]; then
    case "$missing" in *,*) missing="$missing are missing" ;; *) missing="$missing is missing" ;; esac
    MAC_WHY="run $run has $total jobs, not $EXPECT_JOBS: $missing"; return 1
  fi
  [ "$total" = "$((EXPECT_JOBS - allowed))" ] || { MAC_WHY="run $run has $total jobs, not $EXPECT_JOBS"; return 1; }
  [ -z "$red" ] || { MAC_WHY="run $run: ${red%, }"; return 1; }
  [ -z "$pend" ] || { MAC_WHY="run $run is still going: ${pend%, }"; return 1; }
  return 0
}

# release_entries SHA prints the changelog lines SHA would release (1d313y):
# the `## Unreleased` body (the transition: while a main still has one), then
# each changelog.d/ID.md in the order it first reached main (first parent;
# a fragment git log does not list follows, by name, so none is dropped).
release_entries() {
  local sha="$1" f listed
  git show "$sha:CHANGELOG.md" 2>/dev/null | awk '/^## Unreleased$/{f=1;next} /^## /{f=0} f&&NF'
  listed="$(git log --first-parent -m --reverse --diff-filter=A --name-only --format= "$sha" -- changelog.d | grep -E '^changelog\.d/[^/]+\.md$' | awk '!s[$0]++' || true)"
  {
    printf '%s\n' "$listed"
    git ls-tree --name-only "$sha" changelog.d/ | grep -E '^changelog\.d/[^/]+\.md$' | sort
  } | grep . | awk '!s[$0]++' | while IFS= read -r f; do
    git cat-file -e "$sha:$f" 2>/dev/null && git show "$sha:$f" | awk 'NF{for(;b>0;b--)print ""; print; seen=1; next} seen{b++}' || true
  done || true
}

# next_version DATE SHA prints the release after the newest vX.Y.Z tag on
# $REMOTE (1yx6qj, jhf 2026-12-19): vYYMM.MINOR.PATCH, the year and month of
# DATE in place of a major number. A new month starts at YYMM.0.0; in the same
# month a `- Breaking:` line in what SHA would release (release_entries) bumps
# MINOR, anything else PATCH.
next_version() {
  local yymm tags last a b c brk
  yymm="$(printf '%s\n' "$1" | sed -nE 's/^[0-9]{2}([0-9]{2})-([0-9]{2})-[0-9]{2}$/\1\2/p')"
  [ -n "$yymm" ] || die "date '$1' is not YYYY-MM-DD" "unset RELEASE_DATE   (the release date is today's, UTC)"
  tags="$(git ls-remote --tags --refs "$REMOTE" 2>&1)" || die "git ls-remote --tags $REMOTE failed: $tags" "git ls-remote --tags $REMOTE   (read its error; network or ssh key)"
  last="$(printf '%s\n' "$tags" | sed -nE 's#.*refs/tags/v([0-9]+\.[0-9]+\.[0-9]+)$#\1#p' | sort -t. -k1,1n -k2,2n -k3,3n | tail -1)"
  IFS=. read -r a b c <<<"${last:-0.0.0}"
  brk="$(release_entries "$2" | grep -c '^- Breaking:' || true)"
  if [ "$((10#$a))" -gt "$((10#$yymm))" ]; then
    die "the newest tag v$last is from after $1" "git ls-remote --tags $REMOTE   (a tag from the future; check RELEASE_DATE and the clock)"
  elif [ "$((10#$a))" -lt "$((10#$yymm))" ]; then echo "v$yymm.0.0"
  elif [ "$brk" -gt 0 ]; then echo "v$yymm.$((b + 1)).0"
  else echo "v$yymm.$b.$((c + 1))"; fi
}
