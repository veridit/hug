# Shared by scripts/pretest and scripts/ci-local-macos (sourced, not run) (jtjv0k).
# On a Mac, /usr/bin/git is Apple's stub, which asks xcrun for the real git on
# every call: 14 ms a call against 7 ms. The cli tests start about 65,000 git
# processes. prefer_real_git puts a folder holding a link to the git that
# `xcrun --find git` names first on PATH, once per script run. It changes
# nothing when this is not a Mac, xcrun is missing or fails, it names no
# executable, or the git that PATH finds is not the stub (a Homebrew git, or a
# fake a test put in front). The link lives in one lasting folder of its own,
# ${TMPDIR:-/tmp}/hug-real-git-UID, not the Xcode folder: that one holds a
# compiler, make and more that would shadow the caller's. REAL_GIT_STUB names the stub (default /usr/bin/git) for the test.
prefer_real_git() {
  local found real dir
  [ "$(uname -s 2>/dev/null)" = Darwin ] || return 0
  found="$(command -v git 2>/dev/null)" || return 0
  [ "$found" = "${REAL_GIT_STUB:-/usr/bin/git}" ] || return 0
  command -v xcrun >/dev/null 2>&1 || return 0
  real="$(xcrun --find git 2>/dev/null)" || return 0
  [ -x "$real" ] || return 0
  dir="${TMPDIR:-/tmp}/hug-real-git-$(id -u)"
  mkdir -p "$dir" || return 0
  # One lasting folder; the link is made again only when it is missing or names
  # another git, under a temporary name and then mv -f: two runs can start together.
  if [ "$(readlink "$dir/git" 2>/dev/null)" != "$real" ]; then
    ln -s "$real" "$dir/git.$$" || return 0
    mv -f "$dir/git.$$" "$dir/git" || { rm -f "$dir/git.$$"; return 0; }
  fi
  PATH="$dir:$PATH"; export PATH; hash -r
  REAL_GIT_DIR="$dir"
}
