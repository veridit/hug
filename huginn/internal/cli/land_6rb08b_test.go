package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// 6rb08b: hug land survives a sleep or a network drop. Network errors of git
// and gh are retried for up to 30 minutes of the injected clock, one line per
// retry; auth and rejected pushes stop at once; land fetches only the refs it
// needs; a second land of the same task re-reads the recorded CI run; on macOS
// land holds a no-idle-sleep assertion. Nothing here sleeps: LandWait is a
// hook that advances a fake clock.

// clock makes the land's clock a fake that every LandWait advances by 30 s,
// the real pause between looks.
func (f *landFix) clock() {
	now := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	f.a.LandNow = func() time.Time { return now }
	inner := f.a.LandWait
	f.a.LandWait = func() {
		now = now.Add(30 * time.Second)
		inner()
	}
}

// fakeGit puts a git on PATH that passes everything to the real git except
// the fetches of hug land (recognised by its -c merge.conflictStyle=merge):
// each is logged to fake/fetches, and while fake/failfetch holds a number
// above 0 it is decremented and the fetch fails with the text of
// fake/fetchmsg, as git would.
func (f *landFix) fakeGit() {
	t := f.t
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(f.root, "gitbin")
	script := fmt.Sprintf(`#!/bin/sh
land=; fetch=
for a in "$@"; do
  [ "$a" = merge.conflictStyle=merge ] && land=1
  [ "$a" = fetch ] && fetch=1
done
if [ -n "$land" ] && [ -n "$fetch" ]; then
  echo "$*" >> "%[2]s/fetches"
  n=$(cat "%[2]s/failfetch" 2>/dev/null || echo 0)
  if [ "$n" -gt 0 ]; then
    echo $((n-1)) > "%[2]s/failfetch"
    cat "%[2]s/fetchmsg" >&2
    exit 128
  fi
fi
exec "%[1]s" "$@"
`, real, f.fake)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func (f *landFix) failFetches(n int, msg string) {
	f.t.Helper()
	f.write("failfetch", fmt.Sprint(n))
	f.write("fetchmsg", msg+"\n")
}

func (f *landFix) fetches() []string {
	b, _ := os.ReadFile(filepath.Join(f.fake, "fetches"))
	return strings.Split(strings.TrimSpace(string(b)), "\n")
}

const sshDown = "ssh: connect to host github.com port 22: Operation timed out\nfatal: Could not read from remote repository.\n\nPlease make sure you have the correct access rights\nand the repository exists."

// Check 1: a fetch that fails with a connect error twice, then works, lands;
// one retry line per failure, each naming the error.
func TestLandRetriesFetchConnectErrors(t *testing.T) {
	f := newLandFix(t, "")
	f.fakeGit()
	f.clock()
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.failFetches(2, sshDown)
	before := f.mainSHA()
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("two connect errors then success did not land: exit %d\n%s", code, out)
	}
	if f.mainSHA() == before {
		t.Fatal("main did not move")
	}
	if got := count(out, "network error, retry "); got != 2 {
		t.Fatalf("%d retry lines, want 2 (one per failure):\n%s", got, out)
	}
	if !strings.Contains(out, "ssh: connect to host github.com port 22") {
		t.Fatalf("a retry line does not name the error:\n%s", out)
	}
	if f.waits != 2 {
		t.Fatalf("waited %d times, want 2 (one per retry)", f.waits)
	}
}

// 'cannot lock ref' (a concurrent fetch in the same repository) is the same
// family: transient, safe to repeat.
func TestLandRetriesCannotLockRef(t *testing.T) {
	f := newLandFix(t, "")
	f.fakeGit()
	f.clock()
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.failFetches(2, "error: cannot lock ref 'refs/remotes/origin/hug/tasks': is at 1134856 but expected 51b7410\nfatal: unable to update local ref")
	if code, out := f.land(id); code != 0 || count(out, "network error, retry ") != 2 {
		t.Fatalf("exit %d, want 0 with two retry lines:\n%s", code, out)
	}
}

// The wait is bounded: 30 minutes of the clock from the first failure, one
// line per retry, then a stop with a fix: line and nothing pushed.
func TestLandRetryStopsAfterThirtyMinutes(t *testing.T) {
	f := newLandFix(t, "")
	f.fakeGit()
	f.clock()
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.failFetches(100000, sshDown)
	before := f.mainSHA()
	code, out := f.land(id)
	if code == 0 {
		t.Fatalf("a fetch that never works landed:\n%s", out)
	}
	if f.waits < 59 || f.waits > 61 {
		t.Fatalf("waited %d times of 30 s, want 60 (30 minutes)", f.waits)
	}
	if got := count(out, "network error, retry "); got != f.waits {
		t.Fatalf("%d retry lines for %d waits, want one each", got, f.waits)
	}
	if !strings.Contains(out, "30m") || !strings.Contains(out, "fix: ") || !strings.Contains(out, "ssh: connect") {
		t.Fatalf("the stop does not say 30m, the error and a fix: line:\n%s", out)
	}
	if f.mainSHA() != before || f.ciRefs() != "" {
		t.Fatal("something was pushed")
	}
}

// Check 2: an auth error stops at once with its fix: line, on a fetch and on
// a push to main (a 403 'unable to access' is not a network error).
func TestLandAuthErrorsAreNeverRetried(t *testing.T) {
	t.Run("fetch", func(t *testing.T) {
		f := newLandFix(t, "")
		f.fakeGit()
		f.clock()
		id, _ := f.task("Feature", "feature.txt", "feature\n")
		f.failFetches(100000, "git@github.com: Permission denied (publickey).\nfatal: Could not read from remote repository.")
		code, out := f.land(id)
		if code == 0 || !strings.Contains(out, "Permission denied") || !strings.Contains(out, "fix: ") {
			t.Fatalf("exit %d, want a stop naming Permission denied with a fix: line:\n%s", code, out)
		}
		if f.waits != 0 || strings.Contains(out, "network error, retry") || len(f.fetches()) != 1 {
			t.Fatalf("retried: %d waits, %d fetches\n%s", f.waits, len(f.fetches()), out)
		}
	})
	t.Run("push", func(t *testing.T) {
		f := newLandFix(t, "")
		f.clock()
		id, _ := f.task("Feature", "feature.txt", "feature\n")
		before := f.mainSHA()
		f.failMainPushes(99, "remote: Permission to veridit/hug.git denied to nobody.\nfatal: unable to access 'https://github.com/veridit/hug.git/': The requested URL returned error: 403")
		code, out := f.land(id)
		if code == 0 || !strings.Contains(out, "denied") || !strings.Contains(out, "fix: ") {
			t.Fatalf("exit %d, want a stop naming the denial with a fix: line:\n%s", code, out)
		}
		if got := strings.TrimSpace(mustRead(t, filepath.Join(f.fake, "pushes"))); got != "1" {
			t.Fatalf("main was pushed %s times, want 1", got)
		}
		if f.mainSHA() != before || strings.Contains(out, "network error, retry") {
			t.Fatalf("main moved or a retry line was printed:\n%s", out)
		}
	})
}

// A push to main that keeps hitting network errors is retried for the same
// 30 minutes, not 3 tries (it replaces the old 3-tries test).
func TestLandPushRetriesNetworkErrorsForThirtyMinutes(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	f.clock()
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	before := f.mainSHA()
	f.failMainPushes(100000, "fatal: unable to access 'https://example.invalid/': Could not resolve host")
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, "30m") || !strings.Contains(out, "fix: hug land "+id) {
		t.Fatalf("exit %d\n%s", code, out)
	}
	if f.waits < 59 || f.waits > 61 {
		t.Fatalf("waited %d times of 30 s, want 60", f.waits)
	}
	if f.mainSHA() != before {
		t.Fatal("main moved")
	}
}

// gh: a view that cannot connect is retried like git (the 1tym83 death:
// 'gh could not read CI run 3 times: error connecting to api.github.com'),
// while a gh error that is not the network still stops after 3.
func (f *landFix) ghWrapper() {
	t := f.t
	inner := f.a.GH
	wrap := filepath.Join(f.root, "bin2", "gh")
	script := fmt.Sprintf(`#!/bin/sh
if [ "$1 $2" = "run view" ] && [ -f "%[2]s/viewfail" ]; then
  n=$(cat "%[2]s/viewfail"); if [ "$n" -gt 0 ]; then
    echo $((n-1)) > "%[2]s/viewfail"; cat "%[2]s/viewmsg" >&2; exit 1
  fi
fi
exec "%[1]s" "$@"
`, inner, f.fake)
	if err := os.MkdirAll(filepath.Dir(wrap), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(wrap, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	f.a.GH = wrap
}

func (f *landFix) failViews(n int, msg string) {
	f.write("viewfail", fmt.Sprint(n))
	f.write("viewmsg", msg+"\n")
}

func TestLandRetriesGhNetworkErrors(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	f.clock()
	f.ghWrapper()
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.failViews(7, "error connecting to api.github.com\ncheck your internet connection or https://githubstatus.com")
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("seven connect errors of gh run view, then success, did not land: exit %d\n%s", code, out)
	}
	if got := count(out, "network error, retry "); got != 7 {
		t.Fatalf("%d retry lines, want 7:\n%s", got, out)
	}
}

func TestLandGhErrorThatIsNotTheNetworkStopsAfterThree(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	f.clock()
	f.ghWrapper()
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.failViews(100000, "HTTP 404: Not Found (https://api.github.com/repos/x/y/actions/runs/701)")
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, "could not read CI run 701 3 times") || !strings.Contains(out, "fix: ") {
		t.Fatalf("exit %d\n%s", code, out)
	}
	if strings.Contains(out, "network error, retry") {
		t.Fatalf("a 404 was called a network error:\n%s", out)
	}
}

// Rule 2: land fetches origin main and the task branch, never every ref.
// Evidence of the harm: a lock on a ref land has no use for (the board's
// refs/remotes/origin/hug/tasks) made the full fetch fail.
func TestLandFetchesOnlyWhatItNeeds(t *testing.T) {
	f := newLandFix(t, "")
	f.fakeGit()
	f.clock()
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	// origin has a hug/tasks branch the project clone has not fetched, and
	// the clone holds the lock on that remote-tracking ref, as a concurrent
	// board fetch does.
	lgit(t, f.other, "pull", "-q", "origin", "main")
	lgit(t, f.other, "push", "-q", "-f", "origin", "HEAD:refs/heads/hug/tasks")
	common := lgit(t, f.a.Cwd, "rev-parse", "--path-format=absolute", "--git-common-dir")
	lock := filepath.Join(common, "refs", "remotes", "origin", "hug", "tasks.lock")
	if err := os.MkdirAll(filepath.Dir(lock), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(lock, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("a locked ref land does not use stopped it: exit %d\n%s", code, out)
	}
	for i, l := range f.fetches() {
		// The cleanup after the land (qv0wy1) fetches main and the task's exact branches.
		if !strings.HasSuffix(l, " origin main "+id) && !(i > 0 && strings.HasSuffix(l, " origin main")) && !strings.Contains(l, " origin main refs/heads/"+id) {
			t.Errorf("fetch %d does not name origin main (and the branch %s before the replay): %q", i+1, id, l)
		}
	}
	if strings.Contains(out, "network error, retry") {
		t.Fatalf("land retried, so it still fetched the locked ref:\n%s", out)
	}
}

// Rule 3: a land that died after its CI run was recorded, run again with
// main unchanged, re-reads that run instead of replaying and pushing again.
func (f *landFix) landDiesReadingCI(id string) {
	t := f.t
	f.failViews(100000, "error connecting to api.github.com")
	code, out := f.land(id)
	if code == 0 {
		t.Fatalf("the first land should have died reading CI:\n%s", out)
	}
	n := notesOf(t, f.a, id)
	for _, want := range []string{"step: replayed ", "step: pushed ", "step: CI run 701 on "} {
		if !strings.Contains(n, want) {
			t.Fatalf("the first land did not record %q on the task:\n%s", want, n)
		}
	}
	f.write("viewfail", "0")
}

func TestLandResumesTheRecordedRun(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, `echo ran >> "$(git rev-parse --path-format=absolute --git-common-dir)/pretest-ran"`)
	f.clock()
	f.ghWrapper()
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.landDiesReadingCI(id)
	pushed := lgit(t, f.origin, "rev-parse", "refs/heads/ci/"+id+"-land")
	before := f.mainSHA()
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("the second land: exit %d\n%s", code, out)
	}
	if !strings.Contains(out, "resuming") || !strings.Contains(out, "CI run 701") {
		t.Fatalf("no line says the land resumes CI run 701:\n%s", out)
	}
	if got := lgit(t, f.origin, "rev-parse", "main"); got != pushed || got == before {
		t.Fatalf("main is %s, want the recorded replay %s (was %s)", got, pushed, before)
	}
	if got := len(strings.Split(strings.TrimSpace(mustRead(t, filepath.Join(f.fake, "shas"))), "\n")); got != 1 {
		t.Fatalf("gh was asked for a CI run %d times, want 1 (no second replay):\n%s", got, f.calls())
	}
	common := lgit(t, f.a.Cwd, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if got := strings.Count(mustRead(t, filepath.Join(common, "pretest-ran")), "ran"); got != 1 {
		t.Fatalf("pretest ran %d times, want 1", got)
	}
	if n := notesOf(t, f.a, id); !strings.Contains(n, "on main "+pushed+" (CI RUN 701 3/3)") {
		t.Fatalf("notes:\n%s", n)
	}
}

// ... but not when main moved: then the recorded replay is not what would
// land, and the land starts over.
func TestLandDoesNotResumeWhenMainMoved(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	f.clock()
	f.ghWrapper()
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.landDiesReadingCI(id)
	f.moveMain("moved.txt", "x\n")
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, out)
	}
	if strings.Contains(out, "resuming") {
		t.Fatalf("resumed a run replayed on an older main:\n%s", out)
	}
	if got := len(strings.Split(strings.TrimSpace(mustRead(t, filepath.Join(f.fake, "shas"))), "\n")); got != 2 {
		t.Fatalf("gh was asked for a CI run %d times, want 2 (a new replay)", got)
	}
	if got := lgit(t, f.origin, "show", "main:moved.txt"); got != "x" {
		t.Fatalf("the new main lost moved.txt: %q", got)
	}
}

// ... nor when the recorded run is red: a red run still stops.
func TestLandResumedRedRunStops(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	f.clock()
	f.ghWrapper()
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.landDiesReadingCI(id)
	f.setView(viewRed)
	before := f.mainSHA()
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, "test (ubuntu)=failure") || !strings.Contains(out, "fix: ") {
		t.Fatalf("exit %d\n%s", code, out)
	}
	if f.mainSHA() != before {
		t.Fatal("main moved on a red run")
	}
}

// Rule 4: on macOS land holds a no-idle-sleep assertion, caffeinate -i -w PID,
// for its whole run; elsewhere it does not.
func (f *landFix) fakeCaffeinate() {
	t := f.t
	dir := filepath.Join(f.root, "cafbin")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\necho \"$*\" >> \"" + f.fake + "/caffeinate\"\nexec sleep 3600\n"
	if err := os.WriteFile(filepath.Join(dir, "caffeinate"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestLandHoldsTheMacAwakeOnDarwin(t *testing.T) {
	f := newLandFix(t, "")
	f.fakeCaffeinate()
	f.a.LandOS = "darwin"
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, out)
	}
	want := fmt.Sprintf("caffeinate -i -s -w %d", os.Getpid())
	if !strings.Contains(out, want) {
		t.Fatalf("no line says land runs %q:\n%s", want, out)
	}
	// xq5eyn: the fake got both flags and the land's own pid (the line is the land's word, the log the fake's).
	log, err := os.ReadFile(filepath.Join(f.fake, "caffeinate"))
	if err != nil || strings.TrimSpace(string(log)) != "-i -s -w "+strconv.Itoa(os.Getpid()) {
		t.Fatalf("the fake caffeinate was run with %q (%v), want \"-i -s -w %d\"", log, err, os.Getpid())
	}
	if !strings.Contains(out, "mains power") || !strings.Contains(out, "battery") {
		t.Fatalf("the line does not say mains power only and that a closed Mac on battery still sleeps:\n%s", out)
	}
}

func TestLandHoldsNothingAwakeElsewhere(t *testing.T) {
	f := newLandFix(t, "")
	f.fakeCaffeinate()
	f.a.LandOS = "linux"
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	code, out := f.land(id)
	if code != 0 || strings.Contains(out, "caffeinate") {
		t.Fatalf("exit %d, caffeinate mentioned on linux:\n%s", code, out)
	}
	if _, err := os.Stat(filepath.Join(f.fake, "caffeinate")); err == nil {
		t.Fatal("caffeinate was run on linux")
	}
}

// ... nor when the branch moved after the recorded replay (a new tip, a new
// approval): the recorded run tested another tip.
func TestLandDoesNotResumeWhenTheTipChanged(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	f.clock()
	f.ghWrapper()
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.landDiesReadingCI(id)
	lgit(t, f.a.Cwd, "checkout", "-q", id)
	if err := os.WriteFile(filepath.Join(f.a.Cwd, "more.txt"), []byte("more\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	lgit(t, f.a.Cwd, "add", "-A")
	lgit(t, f.a.Cwd, "commit", "-q", "-m", "more ("+id+")")
	lgit(t, f.a.Cwd, "push", "-q", "origin", id)
	tip := lgit(t, f.a.Cwd, "rev-parse", "HEAD")
	lgit(t, f.a.Cwd, "checkout", "-q", "main")
	execute(t, f.a, "review", id, "--by", "crab", "--as", "w"+id)
	f.answer(id, "APPROVE "+tip[:10]+" (CI 2 3/3)")
	code, out := f.land(id)
	if code != 0 || strings.Contains(out, "resuming") {
		t.Fatalf("exit %d, or resumed a run of another tip:\n%s", code, out)
	}
	if got := len(strings.Split(strings.TrimSpace(mustRead(t, filepath.Join(f.fake, "shas"))), "\n")); got != 2 {
		t.Fatalf("gh was asked for a CI run %d times, want 2 (a new replay)", got)
	}
	if got := lgit(t, f.origin, "show", "main:more.txt"); got != "more" {
		t.Fatalf("more.txt on main: %q", got)
	}
}

// xq5eyn: hug task land --help says what is held and that battery differs.
func TestLandHelpSaysMainsPowerOnly(t *testing.T) {
	t.Parallel()
	h := commandHelp("land")
	for _, w := range []string{"caffeinate -i -s -w PID", "mains power", "battery", "closed Mac still sleeps"} {
		if !strings.Contains(h, w) {
			t.Errorf("hug task land --help lacks %q", w)
		}
	}
}
