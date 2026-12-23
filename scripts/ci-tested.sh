#!/usr/bin/env bash
# The word ci.yml's "already passed" step reads for a push to main (rcsaf2):
#   yes   this SHA has a green ci run (a land branch's run: the same test twice)
#         or a hug/land success status (hug land's record of that pass, 2x8cw1)
#   text  the newest ancestor on the first-parent line with a green ci run differs
#         from this SHA only in CHANGELOG.md and changelog.d/ (a release commit):
#         the ubuntu jobs run, the macOS and Windows jobs do not
#   no    anything else, and any doubt (gh or git fails, history too shallow, no
#         green ancestor within 30 commits): everything runs
# Environment: SHA, REPO, RUN (this run, left out of the count), GH_TOKEN for gh.
# Run in the checkout. Diagnostics go to stderr, the word alone to stdout.
# Usage: SHA=... REPO=owner/name RUN=id scripts/ci-tested.sh
set -uo pipefail
: "${SHA:?SHA}"; : "${REPO:?REPO}"; RUN="${RUN:-0}"
LIMIT=30   # ancestors searched
say() { echo "$1"; exit 0; }
why() { echo "ci-tested: $1" >&2; }

# green SHA: the number of green ci runs on SHA, or, when there are none, the
# number of success statuses hug/land wrote on it (2x8cw1: hug land writes one
# on the SHA it pushes to main, after CI passed there and the macOS tests ran
# here). The status is trusted without asking who wrote it: only an account
# that can push to this repository can write a commit status on it. Or fails.
green() {
  local n
  n="$(gh api "repos/$REPO/actions/runs?head_sha=$1&status=success&per_page=100" \
    --jq "[.workflow_runs[] | select(.path == \".github/workflows/ci.yml\" and .id != $RUN)] | length")" || return 1
  case "$n" in ''|*[!0-9]*) echo "$n"; return 0 ;; esac
  [ "$n" -gt 0 ] && { echo "$n"; return 0; }
  gh api "repos/$REPO/commits/$1/statuses?per_page=100" \
    --jq '[.[] | select(.context == "hug/land" and .state == "success")] | length'
}

n="$(green "$SHA" 2>&1)" || { why "gh failed on $SHA: $n"; say no; }
case "$n" in ''|*[!0-9]*) why "gh answered '$n' on $SHA"; say no ;; esac
why "green ci runs on $SHA: $n"
[ "$n" -gt 0 ] && say yes

ancestors="$(git rev-list --first-parent --max-count=$((LIMIT + 1)) "$SHA" 2>&1)" || { why "git rev-list failed: $ancestors"; say no; }
base=""
for a in $(printf '%s\n' "$ancestors" | tail -n +2); do
  n="$(green "$a" 2>&1)" || { why "gh failed on $a: $n"; say no; }
  case "$n" in ''|*[!0-9]*) why "gh answered '$n' on $a"; say no ;; esac
  if [ "$n" -gt 0 ]; then base="$a"; break; fi
done
[ -n "$base" ] || { why "no ancestor within $LIMIT commits has a green ci run"; say no; }

files="$(git diff --name-only --no-renames "$base" "$SHA" 2>&1)" || { why "git diff $base $SHA failed: $files"; say no; }
other="$(printf '%s\n' "$files" | grep -vE '^(CHANGELOG\.md|changelog\.d/.+)$' | grep . || true)"
if [ -n "$other" ]; then why "since green $base: $(printf '%s' "$other" | head -3 | tr '\n' ' ')changed"; say no; fi
why "green $base differs from $SHA only in changelog text"
say text
