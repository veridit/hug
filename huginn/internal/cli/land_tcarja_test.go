package cli

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/veridit/hug/internal/gitquiet"
)

// tcarja: hug land ID [ID...], end to end in scratch repositories: a bare
// origin, a project clone with a board, a second clone that moves main, and
// a fake gh that answers from files. No real remote, board or CI is touched.

type landFix struct {
	t      *testing.T
	a      *App
	root   string
	origin string // the bare repository
	other  string // a second clone that moves main
	fake   string // the fake gh's files
	waits  int
	onWait func(n int) // runs at each LandWait, n from 1
	msgs   []string    // "to|task|text"
	// prefix is put before the id to name each task's branch ("" : the id).
	prefix string
}

func lgit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	return git(t, dir, args...)
}

const fakeGH = `#!/bin/sh
echo "$*" >> "FAKE/calls"
echo "$PWD" >> "FAKE/cwds"
if [ "$1" = api ]; then
  [ "$2" = --allow-escape-sequences ] && shift
  case "$2" in */actions/jobs/*/logs) cat "FAKE/job-log-$(basename "$(dirname "$2")")" 2>/dev/null; exit $? ;; esac
  case "$2" in */statuses/*) # 2x8cw1: a commit status; log where main stood when it was written
    git --git-dir "ORIGIN" rev-parse main >> "FAKE/status-main-at"
    if [ -f "FAKE/status-fail" ]; then echo "HTTP 403: Resource not accessible by integration" >&2; exit 1; fi
    echo '{}'; exit 0 ;;
  esac
  f="FAKE/annotations-$(basename "$(dirname "$2")").json"
  if [ -f "$f" ]; then cat "$f"; else echo '[]'; fi
  exit 0
fi
case "$1 $2" in
"run cancel")
  if [ -f "FAKE/cancel-fail" ]; then echo "HTTP 502: bad gateway" >&2; exit 1; fi
  git --git-dir "ORIGIN" for-each-ref refs/heads/ci/ >> "FAKE/cancel-saw"; exit 0 ;;
"run download")
  d=; pats=; while [ $# -gt 0 ]; do [ "$1" = -D ] && d=$2; [ "$1" = -p ] && pats="$pats $2"; shift; done
  mkdir -p "$d/shard-ubuntu-1" && cp FAKE/artifacts/* "$d/shard-ubuntu-1/" 2>/dev/null
  # 3qqbwm: a macOS shard artifact is only there when it was asked for by name
  # and the test put it in FAKE/artifacts-gh/NAME; gh fails when none matches.
  for x in $pats; do # the unquoted shard-ubuntu-* matches no file in the cwd
    case "$x" in shard-macos-*)
      [ -d "FAKE/artifacts-gh/$x" ] || { echo "no artifact matches any of the names or patterns provided" >&2; exit 1; }
      mkdir -p "$d/$x" && cp FAKE/artifacts-gh/$x/* "$d/$x/" ;;
    esac
  done
  exit 0 ;;
"run rerun") n=$(cat "FAKE/reran" 2>/dev/null || echo 0); echo $((n+1)) > "FAKE/reran"; exit 0 ;;
"run list")
  sha=; br=; while [ $# -gt 0 ]; do [ "$1" = --commit ] && sha=$2; [ "$1" = --branch ] && br=$2; shift; done
  if [ -n "$br" ]; then
    f="FAKE/runs-$(echo "$br" | tr / _).json"
    if [ -f "$f" ]; then cat "$f"; else echo '[]'; fi
    exit 0
  fi
  echo "$sha" >> "FAKE/shas"
  n=$(wc -l < "FAKE/shas" | tr -d ' ')
  printf '[{"databaseId":%s,"headSha":"%s"}]\n' "$((700+n))" "$sha" ;;
"run view")
  for a in "$@"; do [ "$a" = --log-failed ] && { echo "run $3 is still in progress; logs will be available when it is complete" >&2; exit 1; }; done
  id=$3; sha=$(sed -n "$((id-700))p" "FAKE/shas")
  if [ -s "FAKE/pending-$id" ]; then
    n=$(cat "FAKE/pending-$id")
    if [ "$n" -gt 0 ]; then
      echo $((n-1)) > "FAKE/pending-$id"
      printf '{"status":"in_progress","conclusion":"","headSha":"%s","jobs":[]}\n' "$sha"; exit 0
    fi
  fi
  c=$(cat "FAKE/viewcalls" 2>/dev/null || echo 0); c=$((c+1)); echo $c > "FAKE/viewcalls"
  v="FAKE/view.json"; n=$(cat "FAKE/reran" 2>/dev/null || echo 0)
  if [ -f "FAKE/view-after-main.json" ] && [ "$(git --git-dir "ORIGIN" rev-parse main)" != "$(cat "FAKE/main-start")" ]; then sed "s/@SHA@/$sha/" "FAKE/view-after-main.json"; exit 0; fi
  # sbbwt5: served once the board's notes hold both local green steps, macos and extras
  if [ -f "FAKE/view-after-greens.json" ] && grep -rqE 'step: local green [0-9a-f]{40} macos' "BOARD" && grep -rqE 'step: local green [0-9a-f]{40} extras' "BOARD"; then sed "s/@SHA@/$sha/" "FAKE/view-after-greens.json"; exit 0; fi
  if [ -f "FAKE/view-call-$c.json" ]; then sed "s/@SHA@/$sha/" "FAKE/view-call-$c.json"; exit 0; fi
  if [ -f "FAKE/view-rerun-$n.json" ]; then v="FAKE/view-rerun-$n.json"; elif [ "$n" -gt 0 ] && [ -f "FAKE/view-rerun.json" ]; then v="FAKE/view-rerun.json"; fi
  sed "s/@SHA@/$sha/" "$v" ;;
esac
exit 0
`

const viewGreen = `{"status":"completed","conclusion":"success","headSha":"@SHA@","jobs":[{"name":"lint","status":"completed","conclusion":"success"},{"name":"test (ubuntu)","status":"completed","conclusion":"success"},{"name":"race","status":"completed","conclusion":"success"}]}`
const viewRed = `{"status":"completed","conclusion":"failure","headSha":"@SHA@","jobs":[{"name":"lint","status":"completed","conclusion":"success"},{"name":"test (ubuntu)","status":"completed","conclusion":"failure"},{"name":"race","status":"completed","conclusion":"success"}]}`

// newLandFix: origin with main (base.txt, CHANGELOG.md, and scripts/pretest
// when pretest is not ""), the project clone with a board, the fake gh.
func newLandFix(t *testing.T, pretest string) *landFix {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake gh, the pretest scripts and the hooks are sh scripts")
	}
	a := app(t)
	// git and hug name paths with links followed, and on a Mac the system's
	// temp folder has one (/var -> /private/var): the fixture's paths are the
	// followed ones, so a test compares like with like (sggx9p).
	real := func(p string) string {
		r, err := filepath.EvalSymlinks(p)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	a.Cwd = real(a.Cwd)
	root := real(t.TempDir())
	f := &landFix{t: t, a: a, root: root, origin: filepath.Join(root, "origin.git"), other: filepath.Join(root, "other"), fake: filepath.Join(root, "fake")}
	write := func(p, s string, mode os.FileMode) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), mode); err != nil {
			t.Fatal(err)
		}
	}
	if plainClock() {
		landTreeFor(t, pretest, a.Cwd, root)
	} else {
		buildLandTree(t, pretest, a, root) // a set clock: this test's own commits
	}
	write(filepath.Join(f.fake, "main-start"), lgit(t, f.origin, "rev-parse", "main"), 0o644)
	gh := filepath.Join(root, "bin", "gh")
	write(gh, strings.NewReplacer("FAKE", f.fake, "ORIGIN", f.origin, "BOARD", filepath.Join(a.Cwd, ".hug", "tasks")).Replace(fakeGH), 0o755)
	write(filepath.Join(f.fake, "view.json"), viewGreen, 0o644)
	a.GH = gh
	a.LandOS = "linux"                                       // never the host's: a Mac would run the macOS tests locally (p9eehn)
	a.LandIdle = func() (float64, error) { return 100, nil } // never the host's CPU (sjcxpj)
	a.LandWait = func() {
		f.waits++
		if f.onWait != nil {
			f.onWait(f.waits)
		}
	}
	a.Msg = func(to, id, text string) error {
		f.msgs = append(f.msgs, to+"|"+id+"|"+text)
		return nil
	}
	return f
}

// landTrees: the repositories every landFix starts from, built once per test
// binary for each pretest script and copied (hptg9a): bare origin, project
// clone with its board, a second clone. About 40 git processes a test
// otherwise. Paths in the copy (remote urls, worktree links) name the
// template's folders; copyLandTree rewrites them to the test's own.
var landTrees struct {
	sync.Mutex
	m map[string]*landTree
}

type landTree struct {
	once       sync.Once
	proj, root string
	err        error
}

// landTreeFor is the one place a test of the package writes landTrees, under
// its mutex: not a seam.
func landTreeFor(t *testing.T, pretest, proj, root string) {
	t.Helper()
	landTrees.Lock()
	if landTrees.m == nil {
		landTrees.m = map[string]*landTree{}
	}
	lt := landTrees.m[pretest]
	if lt == nil {
		lt = &landTree{}
		landTrees.m[pretest] = lt
	}
	landTrees.Unlock()
	lt.once.Do(func() {
		// A t.Fatal in the work ends this goroutine and Once counts it as done:
		// the error stays set until the work has finished.
		lt.err = errors.New("the land template was not finished by the test that began it")
		repoTemplateOnce.Do(buildRepoTemplate)
		if repoTemplateErr != nil {
			lt.err = repoTemplateErr
			return
		}
		base, err := os.MkdirTemp(repoTemplateDir, "land")
		if err != nil {
			lt.err = err
			return
		}
		base = resolvedPath(base)
		lt.proj, lt.root = filepath.Join(base, "proj"), filepath.Join(base, "root")
		for _, d := range []string{lt.proj, lt.root} {
			if lt.err = os.Mkdir(d, 0o755); lt.err != nil {
				return
			}
		}
		copyTree(filepath.Join(repoTemplateDir, "repo"), lt.proj, nil)
		buildLandTree(t, pretest, appIn(lt.proj), lt.root)
		lt.err = nil
	})
	if lt.err != nil {
		t.Fatal(lt.err)
	}
	from := []string{lt.proj, proj, lt.root, root}
	copyTreeRewriting(t, lt.proj, proj, strings.NewReplacer(from...))
	copyTreeRewriting(t, lt.root, root, strings.NewReplacer(from...))
}

// copyTreeRewriting copies src into dst; a small file outside objects/ that
// names the template's folders is written with the test's.
func copyTreeRewriting(t *testing.T, src, dst string, r *strings.Replacer) {
	t.Helper()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		to := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(to, 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		info, _ := d.Info()
		if len(b) < 1<<16 && !strings.Contains(rel, "objects") && !strings.HasSuffix(rel, ".db") && !strings.HasSuffix(rel, "index") {
			b = []byte(r.Replace(string(b)))
		}
		return os.WriteFile(to, b, info.Mode().Perm())
	})
	if err != nil {
		t.Fatal(err)
	}
}

// buildLandTree: origin with main (base.txt, CHANGELOG.md, and scripts/pretest
// when pretest is not ""), the project clone with a board, a second clone.
func buildLandTree(t *testing.T, pretest string, a *App, root string) {
	t.Helper()
	origin, other := filepath.Join(root, "origin.git"), filepath.Join(root, "other")
	lgit(t, root, "init", "-q", "--bare", "-b", "main", origin)
	gitquiet.Remote(t, origin)
	write := func(p, s string, mode os.FileMode) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), mode); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(a.Cwd, "base.txt"), "one\n", 0o644)
	write(filepath.Join(a.Cwd, "CHANGELOG.md"), "# Changelog\n", 0o644)
	// The real workflow's needs graph in miniature (10485m): test-shards
	// runs after the test shards, and even when one is lost (always()).
	write(filepath.Join(a.Cwd, ".github", "workflows", "ci.yml"), "name: ci\njobs:\n  secrets:\n    runs-on: ubuntu-latest\n  test:\n    needs: secrets\n    runs-on: ubuntu-latest\n  test-shards:\n    needs: [secrets, test]\n    if: always()\n    runs-on: ubuntu-latest\n  bench:\n    needs: secrets\n    runs-on: ubuntu-latest\n", 0o644)
	if pretest != "" {
		write(filepath.Join(a.Cwd, "scripts", "pretest"), "#!/bin/sh\n"+pretest+"\n", 0o755)
	}
	lgit(t, a.Cwd, "add", "-A")
	lgit(t, a.Cwd, "commit", "-q", "-m", "base")
	lgit(t, a.Cwd, "remote", "add", "origin", origin)
	lgit(t, a.Cwd, "push", "-q", "origin", "main")
	lgit(t, a.Cwd, "fetch", "-q", "origin")
	lgit(t, a.Cwd, "branch", "-q", "--set-upstream-to=origin/main", "main")
	lgit(t, root, "clone", "-q", origin, other)
	lgit(t, other, "config", "user.name", "Other")
	lgit(t, other, "config", "user.email", "other@example.invalid")
	execute(t, a, "init")
}

// task makes an approved task: its branch ID, one commit writing file
// with content, pushed; taken with that branch; a review answered APPROVE
// naming the branch tip. It returns the id and the tip.
func (f *landFix) task(title, file, content string) (id, tip string) {
	return f.taskWith(title, func() {
		if err := os.WriteFile(filepath.Join(f.a.Cwd, file), []byte(content), 0o644); err != nil {
			f.t.Fatal(err)
		}
	})
}

// taskWith is task with the branch's history made by build, run on the new
// branch (made from main) in the project clone; what build leaves changed is
// committed as the branch's last commit.
func (f *landFix) taskWith(title string, build func()) (id, tip string) {
	t := f.t
	id = newTicket(t, f.a, title)
	lgit(t, f.a.Cwd, "checkout", "-q", "-b", f.prefix+id, "main")
	build()
	lgit(t, f.a.Cwd, "add", "-A")
	lgit(t, f.a.Cwd, "commit", "-q", "--allow-empty", "-m", title+" ("+id+")")
	lgit(t, f.a.Cwd, "push", "-q", "origin", f.prefix+id)
	tip = lgit(t, f.a.Cwd, "rev-parse", "HEAD")
	lgit(t, f.a.Cwd, "checkout", "-q", "main")
	w := "w" + id // one worker per task: a name holds one doing task
	execute(t, f.a, "take", id, "--model", "test-model", "--as", w, "--branch", f.prefix+id)
	execute(t, f.a, "check", id, "1", "--as", w)
	execute(t, f.a, "review", id, "--by", "crab", "--as", w)
	f.answer(id, "APPROVE "+tip[:10]+" (CI 1 3/3)")
	return id, tip
}

func (f *landFix) answer(id, text string) {
	f.t.Helper()
	execute(f.t, f.a, "answer", id, text, "--as", "crab")
}

func (f *landFix) mainSHA() string { return lgit(f.t, f.origin, "rev-parse", "main") }

func (f *landFix) calls() string {
	b, _ := os.ReadFile(filepath.Join(f.fake, "calls"))
	return string(b)
}

func (f *landFix) setView(s string) {
	if err := os.WriteFile(filepath.Join(f.fake, "view.json"), []byte(s), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

// pending makes run (701 is the first land's, 702 the second's) look
// unfinished n times.
func (f *landFix) pending(run, n int) {
	if err := os.WriteFile(filepath.Join(f.fake, fmt.Sprintf("pending-%d", run)), []byte(fmt.Sprint(n)), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

// land runs hug land ARGS as crab, returning the exit code and all output.
func (f *landFix) land(args ...string) (int, string) {
	return runText(f.a, append([]string{"land"}, append(args, "--as", "crab")...)...)
}

func (f *landFix) ciRefs() string {
	return lgit(f.t, f.origin, "for-each-ref", "refs/heads/ci/")
}

func (f *landFix) moveMain(file, content string) {
	t := f.t
	lgit(t, f.other, "pull", "-q", "origin", "main")
	if err := os.WriteFile(filepath.Join(f.other, file), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	lgit(t, f.other, "add", "-A")
	lgit(t, f.other, "commit", "-q", "-m", "main moves")
	lgit(t, f.other, "push", "-q", "origin", "HEAD:main")
}

// Check 1: an approved task with a green CI lands by fast-forward and gets
// the on-main note; the caller gets one message.
func TestLandApprovedGreenFastForwards(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, tip := f.task("Feature", "feature.txt", "feature\n")
	before := f.mainSHA()
	f.pending(701, 2) // two looks at a run still going: the land waits, and says so
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	after := f.mainSHA()
	if after == before {
		t.Fatalf("origin main did not move: %s", after)
	}
	if got := lgit(t, f.origin, "rev-parse", after+"^1", after+"^2"); got != before+"\n"+tip {
		t.Fatalf("main is not a fast-forward of the old main with the branch merged in: parents\n%s\nwant %s %s", got, before, tip)
	}
	if got := lgit(t, f.origin, "show", "main:feature.txt"); got != "feature" {
		t.Fatalf("feature.txt on main: %q", got)
	}
	if msg := lgit(t, f.origin, "log", "-1", "--format=%B", after); !strings.Contains(msg, "("+id+")") || !strings.Contains(msg, "Model: test-model") {
		t.Fatalf("land commit message lacks the task id or the Model: trailer:\n%s", msg)
	}
	want := "on main " + after + " (CI RUN 701 3/3)"
	if n := notesOf(t, f.a, id); !strings.Contains(n, want) {
		t.Fatalf("notes lack %q:\n%s", want, n)
	}
	if len(f.msgs) != 1 || !strings.HasPrefix(f.msgs[0], "crab|"+id+"|") || !strings.Contains(f.msgs[0], after) {
		t.Fatalf("want one message to crab naming %s, got %q", after, f.msgs)
	}
	if f.waits != 2 {
		t.Fatalf("the land looked at the pending run and waited %d times, want 2", f.waits)
	}
	if !strings.Contains(out, "land "+id+": ") || !strings.Contains(out, "ci/"+id+"-land") {
		t.Fatalf("no progress lines in the output:\n%s", out)
	}
	if strings.Contains(f.calls(), "rerun") {
		t.Fatalf("gh was asked to rerun:\n%s", f.calls())
	}
}

// Check 2: a red job stops the land with the job's name in a note, no rerun,
// main unchanged.
func TestLandRedJobStopsNoRerun(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	before := f.mainSHA()
	f.setView(viewRed)
	code, out := f.land(id)
	if code == 0 {
		t.Fatalf("a red run landed:\n%s", out)
	}
	if !strings.Contains(out, "test (ubuntu)") || !strings.Contains(out, "fix: ") {
		t.Fatalf("output names no failing job or fix:\n%s", out)
	}
	if f.mainSHA() != before {
		t.Fatalf("main moved on a red run")
	}
	n := notesOf(t, f.a, id)
	if !strings.Contains(n, "test (ubuntu)=failure") || !strings.Contains(n, "fix: ") || strings.Contains(n, "on main") {
		t.Fatalf("note does not carry the failing job and a fix:\n%s", n)
	}
	if strings.Contains(f.calls(), "rerun") {
		t.Fatalf("gh was asked to rerun:\n%s", f.calls())
	}
	if len(f.msgs) != 1 || !strings.Contains(f.msgs[0], "test (ubuntu)") {
		t.Fatalf("want one message naming the job, got %q", f.msgs)
	}
}

// A run whose head is not the pushed SHA is not the land's run.
func TestLandRunOfAnotherShaIsRefused(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	before := f.mainSHA()
	f.setView(strings.ReplaceAll(viewGreen, "@SHA@", "0000000000000000000000000000000000000000"))
	if code, out := f.land(id); code == 0 || !strings.Contains(out, "0000000") {
		t.Fatalf("a run on another SHA landed: exit %d\n%s", code, out)
	}
	if f.mainSHA() != before {
		t.Fatal("main moved")
	}
}

// Check 5: a code conflict on the replay stops with the file list and a fix:
// line; nothing is pushed.
func TestLandCodeConflictStopsWithFiles(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Edits base", "base.txt", "branch\n")
	f.moveMain("base.txt", "main\n")
	before := f.mainSHA()
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, "conflict in base.txt") || !strings.Contains(out, "fix: ") {
		t.Fatalf("conflict not reported with the file and a fix: exit %d\n%s", code, out)
	}
	if f.mainSHA() != before || f.ciRefs() != "" {
		t.Fatalf("a conflict pushed something: main %s ci %q", f.mainSHA(), f.ciRefs())
	}
	if n := notesOf(t, f.a, id); !strings.Contains(n, "conflict in base.txt") {
		t.Fatalf("note lacks the conflict and its file:\n%s", n)
	}
	if strings.Contains(f.calls(), "run ") {
		t.Fatalf("CI was asked about after a conflict:\n%s", f.calls())
	}
}

// Check 5: a branch that edits CHANGELOG.md is refused; the fix names the fragment.
func TestLandRefusesChangelogEdit(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Edits changelog", "CHANGELOG.md", "# Changelog\n\n- mine\n")
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, "CHANGELOG.md") || !strings.Contains(out, "fix: ") || !strings.Contains(out, "changelog.d/"+id+".md") {
		t.Fatalf("CHANGELOG.md edit not refused with the fragment fix: exit %d\n%s", code, out)
	}
	if f.ciRefs() != "" {
		t.Fatalf("pushed %q", f.ciRefs())
	}
}

// Rule 2: the newest review answer must start APPROVE and name the tip.
func TestLandRefusesWithoutApproveOfTheTip(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, tip := f.task("Feature", "feature.txt", "feature\n")
	// A later AMEND is the newest answer: not approved.
	execute(t, f.a, "review", id, "--by", "crab", "--as", "w"+id)
	f.answer(id, "AMEND: one change")
	if code, out := f.land(id); code == 0 || !strings.Contains(out, id+" has no APPROVE") || !strings.Contains(out, "fix: ") {
		t.Fatalf("AMEND landed or gave no fix: exit %d\n%s", code, out)
	}
	// APPROVE naming no SHA.
	execute(t, f.a, "review", id, "--by", "crab", "--as", "w"+id)
	f.answer(id, "APPROVE")
	if code, out := f.land(id); code == 0 || !strings.Contains(out, "names no SHA") || !strings.Contains(out, "fix: ") {
		t.Fatalf("APPROVE without a SHA landed: exit %d\n%s", code, out)
	}
	// APPROVE of a SHA that is not the tip.
	execute(t, f.a, "review", id, "--by", "crab", "--as", "w"+id)
	f.answer(id, "APPROVE "+strings.Repeat("a", 10))
	if code, out := f.land(id); code == 0 || !strings.Contains(out, tip[:10]) || !strings.Contains(out, "fix: ") {
		t.Fatalf("APPROVE of another SHA landed: exit %d\n%s", code, out)
	}
	// APPROVE of the old tip after the branch moved on.
	execute(t, f.a, "review", id, "--by", "crab", "--as", "w"+id)
	f.answer(id, "APPROVE "+tip[:10])
	lgit(t, f.a.Cwd, "checkout", "-q", id)
	lgit(t, f.a.Cwd, "commit", "-q", "--allow-empty", "-m", "later")
	lgit(t, f.a.Cwd, "push", "-q", "origin", id)
	lgit(t, f.a.Cwd, "checkout", "-q", "main")
	if code, out := f.land(id); code == 0 || !strings.Contains(out, "tip") || !strings.Contains(out, "fix: ") {
		t.Fatalf("an approval of an old tip landed: exit %d\n%s", code, out)
	}
	if f.ciRefs() != "" || strings.Contains(f.calls(), "run ") {
		t.Fatalf("a refused land pushed %q or asked CI: %s", f.ciRefs(), f.calls())
	}
}

// Rule 2: a task with no review answer at all.
func TestLandRefusesTaskNeverReviewed(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id := newTicket(t, f.a, "Unreviewed")
	if code, out := f.land(id); code == 0 || !strings.Contains(out, id+" has no APPROVE") || !strings.Contains(out, "fix: hug task review "+id) {
		t.Fatalf("exit %d\n%s", code, out)
	}
}

// Rule 4: the repo's pretest runs on the replay; a FAIL stops with its first
// failing line, exit 2 stops unless --allow-skip.
func TestLandPretestFailStops(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, `echo "ok   pkg/a 0.1s"; echo "FAIL pkg/b 0.2s"; echo "FAIL pkg/c 0.3s"; exit 1`)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, "pretest FAIL on the replay: FAIL pkg/b 0.2s") || strings.Contains(out, "pkg/c") || !strings.Contains(out, "fix: ") {
		t.Fatalf("pretest FAIL not reported by its first failing line: exit %d\n%s", code, out)
	}
	if f.ciRefs() != "" {
		t.Fatalf("pushed after a pretest FAIL: %q", f.ciRefs())
	}
	if n := notesOf(t, f.a, id); !strings.Contains(n, "FAIL pkg/b 0.2s") {
		t.Fatalf("note lacks the failing line:\n%s", n)
	}
}

func TestLandPretestSkippedStopsUnlessAllowed(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, `echo "skipped pkg/a (load)"; case "$1" in --allow-skip) exit 0;; esac; exit 2`)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, "skipped") || !strings.Contains(out, "fix: hug land "+id+" --allow-skip") {
		t.Fatalf("exit 2 did not stop with the --allow-skip fix: exit %d\n%s", code, out)
	}
	if f.ciRefs() != "" {
		t.Fatalf("pushed after a skipped pretest: %q", f.ciRefs())
	}
	if code, out = f.land(id, "--allow-skip"); code != 0 {
		t.Fatalf("--allow-skip did not land: exit %d\n%s", code, out)
	}
}

// land.pretest in hug.toml on the board replaces scripts/pretest.
func TestLandPretestFromBoardConfig(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	if err := os.WriteFile(filepath.Join(f.a.Cwd, ".hug", "tasks", "hug.toml"), []byte("[land]\npretest = \"echo FAIL from-config; exit 1\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out := f.land(id); code == 0 || !strings.Contains(out, "FAIL from-config") {
		t.Fatalf("the configured pretest did not run: exit %d\n%s", code, out)
	}
}

// Rule 6: main moved while CI ran: replay again once on the new main, run CI
// on that SHA, then promote. The old run is not the new SHA's.
func TestLandMainMovedReplaysOnce(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.pending(701, 1)
	f.onWait = func(n int) {
		if n == 1 {
			f.moveMain("moved.txt", "moved\n")
		}
	}
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	shas := strings.Fields(mustRead(t, filepath.Join(f.fake, "shas")))
	if len(shas) != 2 || shas[0] == shas[1] {
		t.Fatalf("want CI asked about two different SHAs, got %v", shas)
	}
	after := f.mainSHA()
	if after != shas[1] {
		t.Fatalf("main is %s, want the second land %s", after, shas[1])
	}
	for _, p := range []string{"feature.txt", "moved.txt"} {
		if lgit(t, f.origin, "show", "main:"+p) == "" {
			t.Fatalf("%s missing on main", p)
		}
	}
	if n := notesOf(t, f.a, id); !strings.Contains(n, "on main "+after+" (CI RUN 702 3/3)") {
		t.Fatalf("notes:\n%s", n)
	}
}

// Rule 6: main moving again after the one replay stops the land.
func TestLandMainMovedTwiceStops(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.pending(701, 1)
	f.pending(702, 1) // the replay's run is still going at its first look too
	f.onWait = func(n int) { f.moveMain(fmt.Sprintf("moved%d.txt", n), "x\n") }
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, "moved") || !strings.Contains(out, "fix: hug land "+id) {
		t.Fatalf("exit %d\n%s", code, out)
	}
	if lgit(t, f.origin, "ls-tree", "--name-only", "main") == "" || strings.Contains(lgit(t, f.origin, "ls-tree", "--name-only", "main"), "feature.txt") {
		t.Fatal("feature landed although main moved twice")
	}
}

func mustRead(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Rule 6: the push to main retries network errors, 3 tries.
func (f *landFix) failMainPushes(n int, msg string) {
	t := f.t
	hook := filepath.Join(f.origin, "hooks", "pre-receive")
	script := fmt.Sprintf(`#!/bin/sh
while read old new ref; do
  if [ "$ref" = refs/heads/main ]; then
    n=$(cat "%s/pushes" 2>/dev/null || echo 0); echo $((n+1)) > "%s/pushes"
    if [ "$n" -lt %d ]; then echo "%s" >&2; exit 1; fi
  fi
done
`, f.fake, f.fake, n, msg)
	if err := os.WriteFile(hook, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestLandPushRetriesNetworkErrorsThreeTimes(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.failMainPushes(2, "fatal: unable to access 'https://example.invalid/': Could not resolve host")
	if code, out := f.land(id); code != 0 {
		t.Fatalf("two network errors then success did not land: exit %d\n%s", code, out)
	}
	if got := strings.TrimSpace(mustRead(t, filepath.Join(f.fake, "pushes"))); got != "3" {
		t.Fatalf("main was pushed %s times, want 3", got)
	}
}

// Rule 8: one land per repo; a second waits for the lock and says so.
func TestLandWaitsForTheLock(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	common := filepath.Join(f.a.Cwd, ".git")
	lock := filepath.Join(common, "hug-land.lock")
	if err := os.WriteFile(lock, []byte(fmt.Sprintf("%d other1\n", os.Getpid())), 0o644); err != nil {
		t.Fatal(err)
	}
	f.onWait = func(n int) {
		if n == 1 {
			os.Remove(lock)
		}
	}
	code, out := f.land(id)
	if code != 0 || !strings.Contains(out, "waiting for the land of other1") {
		t.Fatalf("exit %d\n%s", code, out)
	}
	if f.waits < 1 {
		t.Fatal("never waited")
	}
	if _, err := os.Stat(lock); err == nil {
		t.Fatal("the lock is still there after the land")
	}
}

// A lock whose pid is gone is not a holder.
func TestLandTakesOverADeadHoldersLock(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	c := exec.Command("true")
	if err := c.Run(); err != nil {
		t.Fatal(err)
	}
	lock := filepath.Join(f.a.Cwd, ".git", "hug-land.lock")
	if err := os.WriteFile(lock, []byte(fmt.Sprintf("%d dead1\n", c.Process.Pid)), 0o644); err != nil {
		t.Fatal(err)
	}
	f.onWait = func(int) { t.Fatal("waited for the lock of a process that is gone") }
	if code, out := f.land(id); code != 0 || f.waits != 0 {
		t.Fatalf("exit %d, waited %d times\n%s", code, f.waits, out)
	}
}

// (TestLandSeveralInTurn pinned one CI run per task; p9eehn superseded it: see
// TestLandBatchOneRunOneCommitEach.)

// Rule 2: the branch is the one recorded at take, not always the id.
func TestLandUsesTheBranchRecordedAtTake(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	f.prefix = "topic-"
	id, tip := f.task("Feature", "feature.txt", "feature\n")
	if code, out := f.land(id); code != 0 {
		t.Fatalf("exit %d\n%s", code, out)
	}
	if got := lgit(t, f.origin, "rev-parse", f.mainSHA()+"^2"); got != tip {
		t.Fatalf("main merged %s, want the tip %s of topic-%s", got, tip, id)
	}
}

// A conflict marker that git did not write stays out of main as well.
func TestLandRefusesConflictMarkersInTheMerge(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Marked", "marked.txt", "a\n<<<<<<< ours\nb\n=======\nc\n>>>>>>> theirs\n")
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, "conflict markers in marked.txt") || !strings.Contains(out, "fix: ") {
		t.Fatalf("exit %d\n%s", code, out)
	}
	if f.ciRefs() != "" {
		t.Fatalf("pushed %q", f.ciRefs())
	}
}

// 9xmegg: a task whose approved commit reaches main on another task's branch
// leaves landing by itself. A and B are approved at one tip whose commit names
// only A; hug land A puts the tip on main, B gets the landed note with the
// approved SHA and nobody is told to land it.
func TestLandCarriesAnotherTaskApprovedAtTheSameTip(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	a, tip := f.task("Carrier", "carried.txt", "x\n")
	b := newTicket(t, f.a, "Carried")
	execute(t, f.a, "take", b, "--model", "test-model", "--as", "wb", "--branch", f.prefix+a)
	execute(t, f.a, "check", b, "1", "--as", "wb")
	execute(t, f.a, "review", b, "--by", "crab", "--as", "wb")
	f.answer(b, "APPROVE "+tip[:10]+" (CI 1 3/3)")
	if st := stageOf(t, f.a, b); st != "landing" {
		t.Fatalf("B before the land: stage %q, want landing", st)
	}
	if code, out := f.land(a); code != 0 {
		t.Fatalf("land A: exit %d\n%s", code, out)
	}
	if st := stageOf(t, f.a, b); st == "landing" {
		t.Fatalf("B still in landing after its approved commit %s reached main\nnotes: %s", tip[:7], notesOf(t, f.a, b))
	}
	if n := notesOf(t, f.a, b); !strings.Contains(n, "landed "+tip[:7]+" on main") {
		t.Fatalf("B has no landed note with the approved SHA %s:\n%s", tip[:7], n)
	}
}

// 9xmegg: approved on a commit that is not on main, a task stays in landing.
func TestLandedNoteNeedsTheApprovedCommitOnMain(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	a, _ := f.task("Carrier", "carried.txt", "x\n")
	other, otherTip := f.task("Other", "other.txt", "y\n")
	_ = other
	if code, out := f.land(a); code != 0 {
		t.Fatalf("land A: exit %d\n%s", code, out)
	}
	if st := stageOf(t, f.a, other); st != "landing" {
		t.Fatalf("a task approved at %s, not on main: stage %q, want landing\n%s", otherTip[:7], st, notesOf(t, f.a, other))
	}
}

func stageOf(t *testing.T, a *App, id string) string {
	t.Helper()
	s, e := a.open(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	defer s.c.Close()
	d, e := s.s.Get(id)
	if e != nil {
		t.Fatal(e)
	}
	return d.Task.Stage
}

// 9xmegg review: the same hole one step later. B, approved at a tip whose
// commit names only A, got its landed note; the release that carries the tip
// must give B 'shipped in TAG (approved7)' and close it, and a task approved
// at a commit that is not in the tag gets nothing.
func TestLandCarriedTaskIsShippedByTheReleaseThatHoldsItsCommit(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	lgit(t, f.a.Cwd, "tag", "v0.1.0")
	deduced(t, f.a) // the first pass records where the tags are
	a, tip := f.task("Carrier", "carried.txt", "x\n")
	b := newTicket(t, f.a, "Carried")
	execute(t, f.a, "take", b, "--model", "test-model", "--as", "wb", "--branch", f.prefix+a)
	execute(t, f.a, "check", b, "1", "--as", "wb")
	execute(t, f.a, "review", b, "--by", "crab", "--as", "wb")
	f.answer(b, "APPROVE "+tip[:10]+" (CI 1 3/3)")
	c, _ := f.task("Not in the tag", "later.txt", "y\n")
	if code, out := f.land(a); code != 0 {
		t.Fatalf("land A: exit %d\n%s", code, out)
	}
	lgit(t, f.a.Cwd, "tag", "v0.1.1", "origin/main")
	deduced(t, f.a)
	if n := notesOf(t, f.a, b); !strings.Contains(n, "shipped in v0.1.1 ("+tip[:7]+")") {
		t.Fatalf("B has no shipped note naming the approved commit %s:\n%s", tip[:7], n)
	}
	if st := taskState(t, f.a, b); st != "done" {
		t.Fatalf("B is %q after the release that holds its commit, want done", st)
	}
	if n := notesOf(t, f.a, c); strings.Contains(n, "shipped in") {
		t.Fatalf("a task approved at a commit not in the tag got a shipped note:\n%s", n)
	}
}

func taskState(t *testing.T, a *App, id string) string {
	t.Helper()
	s, e := a.open(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	defer s.c.Close()
	d, e := s.s.Get(id)
	if e != nil {
		t.Fatal(e)
	}
	return d.Task.State
}

// 9xmegg review: a carried task closed before the release gets done_release
// by the same note, as a task named by a subject does.
func TestLandCarriedDoneTaskGetsDoneRelease(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	lgit(t, f.a.Cwd, "tag", "v0.1.0")
	deduced(t, f.a)
	a, tip := f.task("Carrier", "carried.txt", "x\n")
	b := newTicket(t, f.a, "Carried")
	execute(t, f.a, "take", b, "--model", "test-model", "--as", "wb", "--branch", f.prefix+a)
	execute(t, f.a, "check", b, "1", "--as", "wb")
	execute(t, f.a, "review", b, "--by", "crab", "--as", "wb")
	f.answer(b, "APPROVE "+tip[:10]+" (CI 1 3/3)")
	if code, out := f.land(a); code != 0 {
		t.Fatalf("land A: exit %d\n%s", code, out)
	}
	execute(t, f.a, "done", b, "--reflect", "nothing", "--as", "wb")
	lgit(t, f.a.Cwd, "tag", "v0.1.1", "origin/main")
	deduced(t, f.a)
	s, e := f.a.open(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	defer s.c.Close()
	d, e := s.s.Get(b)
	if e != nil {
		t.Fatal(e)
	}
	if d.Task.State != "done" || d.Task.Fields["done_release"] != "v0.1.1" {
		t.Fatalf("done %q, done_release %q, want done and v0.1.1\n%s", d.Task.State, d.Task.Fields["done_release"], d.SectionText("Notes"))
	}
}

// e0b12p: a branch that merged a since landed branch has several merge bases
// with main. Git's diff base...tip picked one of them and counted the release
// lines of the other side as the branch's own edit of CHANGELOG.md. Either side
// may be the release.
func TestLandSeveralMergeBasesAreNotAChangelogEdit(t *testing.T) {
	t.Parallel()
	for _, releaseOn := range []string{"a1", "b1"} {
		t.Run("release on "+releaseOn, func(t *testing.T) {
			f := newLandFix(t, "")
			o := f.other
			for _, br := range []string{"a1", "b1"} {
				lgit(t, o, "checkout", "-q", "-b", br, "main")
				if br == releaseOn {
					os.WriteFile(filepath.Join(o, "CHANGELOG.md"), []byte("# Changelog\n\n## v1\n"), 0o644)
				} else {
					os.WriteFile(filepath.Join(o, br+".txt"), []byte(br+"\n"), 0o644)
				}
				lgit(t, o, "add", "-A")
				lgit(t, o, "commit", "-q", "-m", br)
				lgit(t, o, "push", "-q", "origin", br)
			}
			// main holds both lines, merged here
			lgit(t, o, "checkout", "-q", "main")
			lgit(t, o, "merge", "-q", "--no-ff", "-m", "main takes a1 and b1", "a1", "b1")
			lgit(t, o, "push", "-q", "origin", "main")
			lgit(t, f.a.Cwd, "fetch", "-q", "origin")
			lgit(t, f.a.Cwd, "merge", "-q", "--ff-only", "origin/main")
			// the task's branch took the same two lines by its own merge
			id, _ := f.taskWith("Holds both", func() {
				lgit(t, f.a.Cwd, "reset", "-q", "--hard", "origin/a1")
				lgit(t, f.a.Cwd, "merge", "-q", "--no-ff", "-m", "the task merges b1", "origin/b1")
				if got := lgit(t, f.a.Cwd, "merge-base", "--all", "origin/main", "HEAD"); strings.Count(got, "\n") != 1 {
					t.Fatalf("the fixture must have two merge bases with main, got %q", got)
				}
				os.WriteFile(filepath.Join(f.a.Cwd, "mine.txt"), []byte("mine\n"), 0o644)
			})
			if code, out := f.land(id); code != 0 {
				t.Fatalf("a branch that did not edit CHANGELOG.md was refused: exit %d\n%s", code, out)
			}
		})
	}
}

// e0b12p: an edit of CHANGELOG.md inside a merged side branch is still refused.
func TestLandRefusesChangelogEditInsideAMerge(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.taskWith("Merges an edit", func() {
		br := lgit(t, f.a.Cwd, "rev-parse", "--abbrev-ref", "HEAD")
		lgit(t, f.a.Cwd, "checkout", "-q", "-b", "side")
		os.WriteFile(filepath.Join(f.a.Cwd, "CHANGELOG.md"), []byte("# Changelog\n\n- mine\n"), 0o644)
		lgit(t, f.a.Cwd, "commit", "-q", "-am", "side edit")
		lgit(t, f.a.Cwd, "checkout", "-q", br)
		os.WriteFile(filepath.Join(f.a.Cwd, "mine.txt"), []byte("mine\n"), 0o644)
		lgit(t, f.a.Cwd, "add", "-A")
		lgit(t, f.a.Cwd, "commit", "-q", "-m", "mine")
		lgit(t, f.a.Cwd, "merge", "-q", "--no-ff", "-m", "merge side", "side")
	})
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, "CHANGELOG.md") || !strings.Contains(out, "changelog.d/"+id+".md") {
		t.Fatalf("an edit inside a merge was not refused with the fragment fix: exit %d\n%s", code, out)
	}
	if f.ciRefs() != "" {
		t.Fatalf("pushed %q", f.ciRefs())
	}
}

// e0b12p review: the fix line works. A branch that edited CHANGELOG.md is
// refused, its member runs the line as printed (git checkout origin/main --
// CHANGELOG.md, commit, push), and it lands.
func TestLandChangelogFixLineLetsTheBranchLand(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Edits changelog", "CHANGELOG.md", "# Changelog\n\n- mine\n")
	if code, out := f.land(id); code == 0 || !strings.Contains(out, "git checkout origin/main -- CHANGELOG.md") {
		t.Fatalf("not refused with the fix line: exit %d\n%s", code, out)
	}
	lgit(t, f.a.Cwd, "checkout", "-q", f.prefix+id)
	lgit(t, f.a.Cwd, "checkout", "origin/main", "--", "CHANGELOG.md")
	if err := os.MkdirAll(filepath.Join(f.a.Cwd, "changelog.d"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.a.Cwd, "changelog.d", id+".md"), []byte("- mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	lgit(t, f.a.Cwd, "add", "-A")
	lgit(t, f.a.Cwd, "commit", "-q", "-m", "fragment instead ("+id+")")
	lgit(t, f.a.Cwd, "push", "-q", "origin", f.prefix+id)
	tip := lgit(t, f.a.Cwd, "rev-parse", "HEAD")
	lgit(t, f.a.Cwd, "checkout", "-q", "main")
	execute(t, f.a, "review", id, "--by", "crab", "--as", "w"+id)
	f.answer(id, "APPROVE "+tip[:10]+" (CI 1 3/3)")
	if code, out := f.land(id); code != 0 {
		t.Fatalf("the branch that followed the fix line did not land: exit %d\n%s", code, out)
	}
}

// e0b12p review: a conflict in CHANGELOG.md is the changelog refusal, not the
// general conflict text, and nothing is pushed.
func TestLandChangelogConflictIsTheChangelogRefusal(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Edits changelog", "CHANGELOG.md", "# Changelog\n\n- mine\n")
	f.moveMain("CHANGELOG.md", "# Changelog\n\n## v2\n")
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, "edits CHANGELOG.md") || !strings.Contains(out, "changelog.d/"+id+".md") || strings.Contains(out, "conflict in") {
		t.Fatalf("exit %d\n%s", code, out)
	}
	if f.ciRefs() != "" {
		t.Fatalf("pushed %q", f.ciRefs())
	}
}
