//go:build linux || darwin

package tui

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
)

// A program the editor leaves behind (subl) holds stderr open: the message
// comes at once and the copy does not wait for its end of file.
func TestFailedEditorWithALeftBehindChildDoesNotWait(t *testing.T) {
	m, _ := filesModel(t)
	m = openTask(t, m, "000001")
	failingEditor(t, sublSays)
	pidfile := filepath.Join(t.TempDir(), "pid")
	t.Setenv("TUI_TEST_LEAVE", pidfile)
	t.Cleanup(func() {
		if b, err := os.ReadFile(pidfile); err == nil {
			if pid, err := strconv.Atoi(string(b)); err == nil {
				syscall.Kill(pid, syscall.SIGKILL)
			}
		}
	})
	m.runEditor(mustSelected(t, m))
	m, _ = finishEdit(t, m)
	// No clock: the child sleeps 30 s, so a copy that did not wait for it
	// leaves it alive when the editor's end is done.
	b, err := os.ReadFile(pidfile)
	if err != nil {
		t.Fatalf("the editor left no child behind: %v", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil {
		t.Fatalf("the child's pidfile holds %q: %v", b, err)
	}
	if syscall.Kill(pid, 0) != nil {
		t.Fatalf("the left-behind child %d is gone after the editor's end: the copy waited for it", pid)
	}
	if text := screenAt80(t, m); !strings.Contains(text, "subl --wait failed: "+sublSays) {
		t.Errorf("screen:\n%s", text)
	}
}

// crab's AMEND 1: select(2) takes only fds below 1024, and hug tui on a big
// board holds thousands of open files: the pty is then fd 3757. A failing
// editor must give its line there, not panic.
func TestFailedEditorWithTheDescriptorsUsedUp(t *testing.T) {
	var lim syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &lim); err != nil {
		t.Skip(err)
	}
	want := uint64(4096)
	if lim.Cur < want {
		old := lim
		lim.Cur = min(want, lim.Max)
		if err := syscall.Setrlimit(syscall.RLIMIT_NOFILE, &lim); err != nil || lim.Cur < 1300 {
			t.Skipf("cannot raise the file limit: %v", err)
		}
		t.Cleanup(func() { syscall.Setrlimit(syscall.RLIMIT_NOFILE, &old) })
	}
	var held []*os.File
	t.Cleanup(func() {
		for _, f := range held {
			f.Close()
		}
	})
	for {
		f, err := os.Open(os.DevNull)
		if err != nil {
			t.Skipf("no descriptors to hold: %v", err)
		}
		held = append(held, f)
		if f.Fd() > 1100 {
			break
		}
	}
	m, _ := filesModel(t)
	m = openTask(t, m, "000001")
	failingEditor(t, sublSays)
	m.runEditor(mustSelected(t, m))
	m, err := finishEdit(t, m)
	if err == nil {
		t.Fatal("the editor did not fail")
	}
	if text := screenAt80(t, m); !strings.Contains(text, "subl --wait failed: "+sublSays) {
		t.Errorf("screen:\n%s", text)
	}
}

// crab's AMEND 2: on macOS what is unread goes when the last writer closes;
// with the slave closed right after Start, 1 run of 16 side by side lost its
// last line. The line must never be lost, runs alone or side by side.
func TestLastLineIsNeverLostWhenRunsGoSideBySide(t *testing.T) {
	const side, rounds = 16, 20
	lost := make(chan string, side*rounds)
	var wg sync.WaitGroup
	for g := 0; g < side; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < rounds; i++ {
				cmd := exec.Command("sh", "-c", "echo boom >&2; exit 1")
				last, err := runCapturingStderr(cmd, io.Discard)
				if err == nil || last != "boom" {
					lost <- fmt.Sprintf("last %q err %v", last, err)
				}
			}
		}()
	}
	wg.Wait()
	close(lost)
	n := 0
	for l := range lost {
		n++
		if n <= 3 {
			t.Error(l)
		}
	}
	if n > 0 {
		t.Fatalf("%d of %d runs lost the last line", n, side*rounds)
	}
}

// crab's AMEND 4: an editor ended by a signal says the signal, not "exit -1".
func TestEditorEndedByASignalSaysTheSignal(t *testing.T) {
	cmd := exec.Command("sh", "-c", "kill -9 $$")
	last, err := runCapturingStderr(cmd, io.Discard)
	e := &editorError{words: []string{"subl", "--wait"}, last: last, err: err, noun: "task file", known: true}
	if got := e.Error(); !strings.Contains(got, "signal: killed") || strings.Contains(got, "-1") {
		t.Errorf("Error() = %q, want the signal and no -1", got)
	}
}
