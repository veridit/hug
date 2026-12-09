package app_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/app"
	"github.com/veridit/hug/muninn/internal/config"
	"github.com/veridit/hug/muninn/internal/scopetest"
)

// 1qe1xk ruling 5: capture's save writes memories.json and muninn.db (the
// suppression, the reinforcements) first, then deactivates the retired unit
// in the index as a step of its own. A capture killed between the two
// (HUG_TEST_SPLIT_PAUSE stops it there) leaves the unit active in the
// index; the next pass deactivates it.
func TestCaptureKilledBetweenFilesNextPassDeactivates(t *testing.T) {
	f := scopetest.New(t)
	f.Bind(t, "alpha")
	old := f.Units["Alpha"]
	fakeCapture(t, f, line("correction", "high", "Use the revised quartz protocol.", old.SID))
	if err := config.Save(f.App.Cfg); err != nil {
		t.Fatal(err)
	}
	gap := filepath.Join(t.TempDir(), "gap")
	cmd := exec.Command(os.Args[0], "-test.run=^TestCaptureSplitChild$", "-test.count=1")
	cmd.Env = append(os.Environ(), "HUG_CAPTURE_KILL_CHILD=split", "HUG_CAPTURE_KILL_CWD="+f.Cwd,
		"HUG_CAPTURE_KILL_HOME="+filepath.Join(f.Root, "alpha", ".jcode"), "HUG_TEST_SPLIT_PAUSE="+gap)
	out, _ := os.CreateTemp(t.TempDir(), "child")
	t.Cleanup(func() { out.Close() }) // before TempDir's RemoveAll (cleanups run last-first)
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	for {
		if _, err := os.Stat(gap); err == nil {
			break
		}
		select {
		case err := <-done:
			b, _ := os.ReadFile(out.Name())
			t.Fatalf("the capture ended (%v) without stopping between the muninn.db write and the index write: %s", err, b)
		case <-time.After(10 * time.Millisecond):
		}
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	<-done
	// Windows cannot delete the TempDir while this handle is open.
	out.Close()
	if !f.App.DB.IsSuppressed(old.SID) {
		t.Logf("%s is not suppressed: a native target is retired in memories.json only", old.SID)
	}
	var active int
	if err := f.App.DB.QueryRow(`SELECT active FROM units WHERE id=?`, old.ID).Scan(&active); err != nil || active != 1 {
		t.Fatalf("killed between the writes, unit %s has active=%d (%v): the gap is not between the two files", old.SID, active, err)
	}
	if _, err := f.App.Reindex(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := f.App.DB.QueryRow(`SELECT active FROM units WHERE id=?`, old.ID).Scan(&active); err != nil || active != 0 {
		t.Fatalf("after the next pass, unit %s has active=%d (%v), want 0", old.SID, active, err)
	}
	t.Logf("SPLIT capture retiring %s killed between muninn.db and the index; the next pass set it inactive", old.SID)
}

func TestCaptureSplitChild(t *testing.T) {
	if os.Getenv("HUG_CAPTURE_KILL_CHILD") != "split" {
		t.Skip("subprocess helper")
	}
	a, err := app.Open(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b := a.Bound(os.Getenv("HUG_CAPTURE_KILL_HOME"), os.Getenv("HUG_CAPTURE_KILL_CWD"))
	if _, err := b.Capture(context.Background(), a, captureOpts("split-kill")); err != nil {
		t.Fatal(err)
	}
}
