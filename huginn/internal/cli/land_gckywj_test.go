package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// gckywj: a clean replay whose local check ends red because generated files
// are stale runs [land] regenerate once, commits the listed files it
// changed on top of the land commit, pushes, and goes one more round.
// Against the Mac fixture (the macOS command is the local check).

const (
	stalePkg   = "testdata/screens"
	staleFile  = "testdata/screens/a.txt"
	redOnStale = "FAIL\texample.test/testdata/screens\t0.01s"
)

// macStale is a macOS command body that leaves a stray file in the folder,
// then fails with a go test package line until the screen says "regenerated".
func macStale(failLine string) string {
	return `touch testdata/screens/left.txt
if grep -q regenerated ` + staleFile + `; then
  ` + macGreen + `
else
  echo '--- FAIL: TestScreen (0.00s)'; echo '` + failLine + `'; exit 1
fi`
}

// regenLog is a regenerate command that logs each run and writes the screen.
func (f *landFix) regenLog(write string) string {
	return `echo run >> ` + filepath.Join(f.fake, "regen-ran") + `; ` + write
}

// goldenLand is a Mac fixture with [land] generated/regenerate and a task
// that adds a stale screen; mac is the macOS command body.
func (f *landFix) goldenLand(mac, regenerate string) string {
	f.macFix(mac, shardsCheck)
	f.boardRegen("testdata/screens/*.txt", regenerate)
	id := f.taskFiles("Adds a screen", staleFile, "stale\n")
	f.setView(viewMacQueued)
	// Each round's local run ends before the next look at GitHub's run: the
	// run's exit trap writes the fifo; no look reads a byte before a run
	// started (mac-ran) and none reads one twice for the same run.
	fifo := filepath.Join(f.root, "mac-done.fifo")
	rd, err := os.OpenFile(fifo, os.O_RDWR, 0)
	if err != nil {
		f.t.Fatal(err)
	}
	f.t.Cleanup(func() { rd.Close() })
	read := 0
	f.onWait = func(int) {
		if f.ranCount("mac-ran") > read {
			var one [1]byte
			if _, err := rd.Read(one[:]); err != nil && err != syscall.EINTR {
				f.t.Fatal(err)
			}
			read++
		}
	}
	return id
}

// stopsRed: the land stopped with today's red-check message and main unchanged.
func (f *landFix) stopsRed(id, before string, code int, out string) {
	f.t.Helper()
	if code == 0 || f.mainSHA() != before {
		f.t.Fatalf("the land did not stop with main unchanged: exit %d, main %s, before %s\n%s", code, f.mainSHA(), before, out)
	}
	if !strings.Contains(out, "the macOS tests failed on this Mac") || !strings.Contains(out, "fix: ") {
		f.t.Fatalf("the stop is not today's red-check message:\n%s", out)
	}
}

// Check 1: red until regenerate ran: one more round lands, the regenerate
// commit is its own commit after the land commit, the old CI run was
// cancelled, the note names the file, and what the red run left in the
// folder is not in it.
func TestLandRegeneratesGoldensAfterARedLocalCheck(t *testing.T) {
	f := newLandFix(t, "")
	id := f.goldenLand(macStale(redOnStale), f.regenLog("echo regenerated > "+staleFile))
	before := f.mainSHA()
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("a land red only on stale goldens did not land: exit %d\n%s", code, out)
	}
	after := f.mainSHA()
	if got := lgit(t, f.origin, "show", after+":"+staleFile); got != "regenerated" {
		t.Fatalf("%s on main is %q, want the regenerated content", staleFile, got)
	}
	log := lgit(t, f.origin, "log", "--first-parent", "--format=%s", before+".."+after)
	if !strings.Contains(log, "Land "+id+" on main ("+id+")") || !strings.Contains(log, "Regenerate") || strings.Count(log, "\n") != 1 {
		t.Fatalf("first-parent history since the old main:\n%s\nwant the land commit and one Regenerate commit", log)
	}
	if err := exec.Command("git", "-C", f.origin, "cat-file", "-e", after+":testdata/screens/left.txt").Run(); err == nil {
		t.Fatal("a file the red run left in the replay folder went into the regenerate commit")
	}
	n := notesOf(t, f.a, id)
	if !strings.Contains(n, "regenerate:") || !strings.Contains(n, staleFile) {
		t.Fatalf("note of %s does not name the regenerated file:\n%s", id, n)
	}
	if !strings.Contains(n, "step: cancelled CI run 701") {
		t.Fatalf("the outdated CI run 701 was not cancelled and recorded:\n%s", n)
	}
	if f.ranCount("mac-ran") != 2 || f.ranCount("regen-ran") != 1 {
		t.Fatalf("macOS command ran %d times, regenerate %d, want 2 and 1", f.ranCount("mac-ran"), f.ranCount("regen-ran"))
	}
}

// Check 2: still red after regenerate: the land stops with main unchanged;
// regenerate ran once and the local check twice, never a third time.
func TestLandRegenerateThenStillRedStops(t *testing.T) {
	f := newLandFix(t, "")
	id := f.goldenLand(`printf 'FAIL\texample.test/testdata/screens\t0.01s\n'; exit 1`, f.regenLog("echo regenerated > "+staleFile))
	before := f.mainSHA()
	code, out := f.land(id)
	f.stopsRed(id, before, code, out)
	if f.ranCount("mac-ran") != 2 || f.ranCount("regen-ran") != 1 {
		t.Fatalf("macOS command ran %d times, regenerate %d, want 2 and 1 (one round per land)", f.ranCount("mac-ran"), f.ranCount("regen-ran"))
	}
}

// Check 2: regenerate changes nothing: stop at once, saying so.
func TestLandRegenerateChangingNothingStops(t *testing.T) {
	f := newLandFix(t, "")
	id := f.goldenLand(macStale(redOnStale), f.regenLog("echo stale > "+staleFile))
	before := f.mainSHA()
	code, out := f.land(id)
	f.stopsRed(id, before, code, out)
	if !strings.Contains(out, "changed nothing") || f.ranCount("mac-ran") != 1 {
		t.Fatalf("want 'changed nothing' and one macOS run (got %d):\n%s", f.ranCount("mac-ran"), out)
	}
}

// Check 2: regenerate writes an unlisted file: stop, naming it.
func TestLandRegenerateTouchingAnUnlistedFileAfterRedStops(t *testing.T) {
	f := newLandFix(t, "")
	id := f.goldenLand(macStale(redOnStale), f.regenLog("echo regenerated > "+staleFile+"; echo oops > stray.txt"))
	before := f.mainSHA()
	code, out := f.land(id)
	f.stopsRed(id, before, code, out)
	if !strings.Contains(out, "stray.txt") || f.ranCount("mac-ran") != 1 {
		t.Fatalf("want stray.txt named and one macOS run (got %d):\n%s", f.ranCount("mac-ran"), out)
	}
}

// Check 2: the failing package holds no generated file: regenerate never runs.
func TestLandRedInAPackageWithoutGeneratedFilesDoesNotRegenerate(t *testing.T) {
	f := newLandFix(t, "")
	id := f.goldenLand(macStale("FAIL\texample.test/internal/other\t0.01s"), f.regenLog("echo regenerated > "+staleFile))
	before := f.mainSHA()
	code, out := f.land(id)
	f.stopsRed(id, before, code, out)
	if f.ranCount("regen-ran") != 0 || f.ranCount("mac-ran") != 1 {
		t.Fatalf("regenerate ran %d times and the macOS command %d, want 0 and 1", f.ranCount("regen-ran"), f.ranCount("mac-ran"))
	}
}

// Check 2: a red with no package line (a script failed) does not regenerate.
func TestLandRedWithoutAFailingPackageDoesNotRegenerate(t *testing.T) {
	f := newLandFix(t, "")
	id := f.goldenLand(macStale("FAIL"), f.regenLog("echo regenerated > "+staleFile))
	before := f.mainSHA()
	code, out := f.land(id)
	f.stopsRed(id, before, code, out)
	if f.ranCount("regen-ran") != 0 {
		t.Fatalf("regenerate ran %d times on a red that names no package", f.ranCount("regen-ran"))
	}
}

// Check 2: no [land] regenerate in hug.toml: the red stops as before.
func TestLandRedWithoutRegenerateConfiguredStops(t *testing.T) {
	f := newLandFix(t, "")
	id := f.goldenLand(macStale(redOnStale), f.regenLog("echo regenerated > "+staleFile))
	if err := os.WriteFile(filepath.Join(f.a.Cwd, ".hug", "tasks", "hug.toml"), []byte("[land]\ngenerated = [\"testdata/screens/*.txt\"]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	before := f.mainSHA()
	code, out := f.land(id)
	f.stopsRed(id, before, code, out)
	if f.ranCount("regen-ran") != 0 || f.ranCount("mac-ran") != 1 {
		t.Fatalf("regenerate ran %d times and the macOS command %d, want 0 and 1", f.ranCount("regen-ran"), f.ranCount("mac-ran"))
	}
}
