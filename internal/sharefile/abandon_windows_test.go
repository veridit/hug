//go:build windows

package sharefile

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

// The child half of TestAbandonedFolderLock, run in a process of its own.
// HUG_SHAREFILE_CHILD=take takes the folder lock and exits without
// releasing it; =probe waits for the folder mutex without blocking, says
// what Windows answered, and exits (owning it, if it got it).
func TestSharefileChild(t *testing.T) {
	mode, dir := os.Getenv("HUG_SHAREFILE_CHILD"), os.Getenv("HUG_SHAREFILE_DIR")
	if mode == "" {
		t.Skip("only as TestAbandonedFolderLock's child")
	}
	switch mode {
	case "take":
		lockFolder(dir) // never unlocked: the exit abandons it
		fmt.Println("took")
	case "probe":
		ev, err := windows.WaitForSingleObject(folderMutex(dir), 0)
		switch {
		case err != nil:
			fmt.Println("error", err)
		case ev == windows.WAIT_OBJECT_0:
			fmt.Println("free")
		case ev == windows.WAIT_ABANDONED:
			fmt.Println("abandoned")
		case ev == uint32(windows.WAIT_TIMEOUT):
			fmt.Println("held")
		default:
			fmt.Println("event", ev)
		}
	}
	os.Exit(0)
}

func child(t *testing.T, mode, dir string) string {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestSharefileChild$", "-test.count=1")
	cmd.Env = append(os.Environ(), "HUG_SHAREFILE_CHILD="+mode, "HUG_SHAREFILE_DIR="+dir)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("child %s: %v\n%s", mode, err, out)
	}
	return strings.TrimSpace(string(bytes.Split(out, []byte("\n"))[0]))
}

// TestAbandonedFolderLock (w3kxm2): a hug process that dies holding a
// folder's lock (killed between taking it and releasing it) must not stop
// the next one. Windows hands an abandoned mutex to the next waiter with
// WAIT_ABANDONED; lockFolder takes that as the lock. Here, with this
// process holding the mutex open, a child process
// takes the lock and exits without releasing it, a second child sees it
// abandoned (and leaves it abandoned again), then this process reads in the
// folder, and afterwards the lock is free for another process: the read
// took the abandoned lock and gave it back.
func TestAbandonedFolderLock(t *testing.T) {
	if os.Getenv("HUG_SHAREFILE_CHILD") != "" {
		t.Skip("child")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "setup-files-x.json")
	if err := os.WriteFile(path, []byte("whole"), 0o644); err != nil {
		t.Fatal(err)
	}
	// This process holds the folder's mutex open, as other hug processes
	// would: a named mutex with no handle left goes away with its last
	// owner, and the next process makes a fresh, free one (the control of CI
	// 48393778208 found it "free" without this).
	if folderMutex(dir) == 0 {
		t.Fatal("no folder mutex")
	}
	if got := child(t, "take", dir); got != "took" {
		t.Fatalf("child take said %q", got)
	}
	if got := child(t, "probe", dir); got != "abandoned" {
		t.Fatalf("after a child exited holding the lock another process found it %q, want abandoned", got)
	}
	b, err := ReadFile(path)
	if err != nil || string(b) != "whole" {
		t.Fatalf("read in a folder whose lock was abandoned: %q, %v", b, err)
	}
	if got := child(t, "probe", dir); got != "free" {
		t.Fatalf("after the read took the abandoned lock another process found it %q, want free: the read kept it", got)
	}
}
