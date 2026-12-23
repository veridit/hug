package cli

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// sbbwt5: on a Mac the land reads GitHub's run every round while the local
// macOS run works. Whichever side passes first on the land commit counts; a
// red job on either side stops it. The macOS command here is held: a child
// that holds a fifo open until it dies, so the fifo's EOF says the Mac's run
// and its children are gone.

// heldMac makes the fixture a Mac whose macOS command never ends by itself.
// The returned func opens the fifo's reader: it returns when the child has
// opened it (the run is working) and gives the reader to close and drain.
func (f *landFix) heldMac() (hold func() *os.File) {
	t := f.t
	fifo := filepath.Join(f.root, "child.fifo")
	if err := exec.Command("mkfifo", fifo).Run(); err != nil {
		t.Skipf("no mkfifo: %v", err)
	}
	f.macFix(`sleep 3600 > "`+fifo+`" &
wait`, shardsCheck)
	return func() *os.File {
		r, err := os.Open(fifo)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
}

// Check 1 and 3: GitHub turns green while the local macOS run still works:
// the land goes to main without waiting for it, and the Mac's run and its
// child are gone when it has. On today's code macDecide waits for the local
// run, which never ends here: the land never returns (the failure).
func TestLandGitHubGreenWhileMacStillRunsLandsAtOnce(t *testing.T) {
	f := newLandFix(t, "")
	hold := f.heldMac()
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.write("view-call-1.json", viewMacQueued)
	var reader *os.File
	f.onWait = func(n int) {
		if n == 1 {
			reader = hold() // blocks until the macOS run's child is running
			f.setView(viewGreen)
		}
	}
	before := f.mainSHA()
	code, out := f.land(id)
	if reader == nil {
		t.Fatalf("the land never looked at GitHub's run again while the macOS run worked:\n%s", out)
	}
	defer reader.Close()
	if code != 0 {
		t.Fatalf("GitHub all green with the local macOS run still working did not land: exit %d\n%s", code, out)
	}
	if f.mainSHA() == before {
		t.Fatal("main did not move")
	}
	if f.ranCount("shards-ran") != 0 {
		t.Fatal("test-shards' checks ran on a land GitHub decided")
	}
	// Check 3: EOF when every holder of the fifo is gone.
	if _, err := io.ReadAll(reader); err != nil {
		t.Fatal(err)
	}
}

// Check 2: GitHub's macOS job turns red (it ran a step and failed) while the
// local run still works: the land stops, main is unchanged, the run is ended.
func TestLandGitHubMacRedWhileMacStillRunsStopsAtOnce(t *testing.T) {
	f := newLandFix(t, "")
	hold := f.heldMac()
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.write("view-call-1.json", viewMacQueued)
	var reader *os.File
	f.onWait = func(n int) {
		if n == 1 {
			reader = hold()
			f.setView(viewMacRanRed)
		}
	}
	before := f.mainSHA()
	code, out := f.land(id)
	if reader == nil {
		t.Fatalf("the land never looked at GitHub's run again while the macOS run worked:\n%s", out)
	}
	defer reader.Close()
	if code == 0 || !strings.Contains(out, "test (macos 1/3)=failure") || !strings.Contains(out, "fix: ") {
		t.Fatalf("a red macOS job on GitHub did not stop the land: exit %d\n%s", code, out)
	}
	if f.mainSHA() != before {
		t.Fatal("main moved")
	}
	if f.ranCount("shards-ran") != 0 {
		t.Fatal("test-shards' checks ran on a run that had failed")
	}
	if _, err := io.ReadAll(reader); err != nil {
		t.Fatal(err)
	}
}
