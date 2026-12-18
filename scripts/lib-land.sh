# Shared by scripts/land and scripts/release (sourced, not run).
# Every refusal is `NAME: what went wrong` then `fix: a command that works`,
# exit 1. Nothing here reruns CI or pushes main.

REPO="${LAND_REPO:-veridit/hug}"     # the GitHub repo gh asks about
REMOTE="${LAND_REMOTE:-origin}"      # the git remote that is that repo
EXPECT_JOBS="${LAND_CI_JOBS:-17}"     # jobs a green ci run has (ci.yml)
POLL_TRIES="${LAND_POLL_TRIES:-12}"
POLL_SLEEP="${LAND_POLL_SLEEP:-5}"
ME="$(basename "$0")"

die() { # die WHAT FIX
  printf '%s: %s\nfix: %s\n' "$ME" "$1" "$2" >&2
  exit 1
}

# The job count is for the test only; a run is never green with fewer than 1.
case "$EXPECT_JOBS" in ''|*[!0-9]*|0) die "LAND_CI_JOBS=$EXPECT_JOBS is not a number of 1 or more" "unset LAND_CI_JOBS (a ci run has 17 jobs)" ;; esac

# git writes conflicts as it is told (this machine: merge.conflictstyle=zdiff3
# adds ||||||| lines); every script pins the style and refuses these lines.
MARKERS='^(<<<<<<<|\|\|\|\|\|\|\||>>>>>>>)( |$)'

need_model() {
  [ -n "${MODEL:-}" ] || die "no model for the Model: trailer every commit carries" \
    "MODEL=claude-sonnet-5-5/high $0 $*   (the model you are, as in hug task take --model)"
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

fetch() {
  git fetch --quiet "$REMOTE" || die "git fetch $REMOTE failed" "git fetch $REMOTE   (read its error; network or ssh key)"
}

# ci_green SHA: succeeds when one ci run on SHA has EXPECT_JOBS jobs, all success.
# Otherwise CI_REPORT says what it saw.
ci_green() {
  local sha="$1" ids id jobs total ok
  CI_REPORT=""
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
  return 1
}
