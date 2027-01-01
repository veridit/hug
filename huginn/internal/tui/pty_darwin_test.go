package tui

import (
	"sync"
	"testing"
)

// macOS answers open("/dev/ptmx") with its own "open it again" (errno -6)
// when several are opened at the same moment (CI run 53178515069: an
// editor's last line was lost, because no pty meant nothing captured).
// openPty opens again: side by side, every one gets its pty.
func TestOpenPtySideBySideNeverFails(t *testing.T) {
	const side, rounds = 16, 300
	failed := make(chan error, side*rounds)
	var wg sync.WaitGroup
	for g := 0; g < side; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < rounds; i++ {
				m, s, err := openPty()
				if err != nil {
					failed <- err
					continue
				}
				s.Close()
				m.Close()
			}
		}()
	}
	wg.Wait()
	close(failed)
	if n := len(failed); n > 0 {
		t.Fatalf("%d of %d openPty failed: %v", n, side*rounds, <-failed)
	}
}
