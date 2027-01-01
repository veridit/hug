//go:build linux || darwin

package tui

import (
	"bytes"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

type lockedBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuf) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuf) Len() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Len()
}

func (l *lockedBuf) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

func openTestPty(t *testing.T) (master, slave *os.File) {
	t.Helper()
	m, s, err := openPty()
	if err != nil {
		t.Skipf("no pty here: %v", err)
	}
	t.Cleanup(func() { s.Close(); m.Close() })
	return m, s
}

// A copier that only gets to run after the deadline has passed (a loaded
// machine) still reads what is already in the pty: the editor's last line.
func TestCopyUntilReadsWhatIsWaitingAfterTheDeadline(t *testing.T) {
	master, slave := openTestPty(t)
	if _, err := slave.WriteString("boom\n"); err != nil {
		t.Fatal(err)
	}
	stop := make(chan time.Time, 1)
	stop <- time.Now().Add(-time.Second) // the deadline is long gone
	var out lockedBuf
	done := make(chan struct{})
	go func() { defer close(done); copyUntil(master, &out, stop) }()
	<-done
	if got := out.String(); !strings.Contains(got, "boom") {
		t.Fatalf("a line was waiting in the pty when the deadline had passed; copyUntil gave %q, want it to contain \"boom\"", got)
	}
}

// A program the editor left behind that never stops printing must not hold
// the copy: after the deadline at most 64 KB more is read.
func TestCopyUntilAfterTheDeadlineStopsForAWriterThatNeverStops(t *testing.T) {
	master, slave := openTestPty(t)
	quit := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		chunk := []byte(strings.Repeat("x", 1024))
		for {
			select {
			case <-quit:
				return
			default:
			}
			if _, err := slave.Write(chunk); err != nil {
				return
			}
		}
	}()
	t.Cleanup(func() { close(quit); master.Close(); wg.Wait() })
	stop := make(chan time.Time, 1)
	stop <- time.Now().Add(-time.Second)
	var out lockedBuf
	done := make(chan struct{})
	go func() { defer close(done); copyUntil(master, &out, stop) }()
	<-done // the test's own go timeout names a copy that never ends
	if n := out.Len(); n > 64*1024+4096 {
		t.Fatalf("read %d bytes after the deadline, want at most 64 KB (+ one buffer)", n)
	}
}
