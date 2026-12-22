package ghrun

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// 6rb08b: a gh call killed at its deadline says 'timed out', not 'signal:
// killed', so hug land treats it as a network error and retries it.
func TestOutputDeadlineSaysTimedOut(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake gh is an sh script")
	}
	dir := t.TempDir()
	gh := filepath.Join(dir, "gh")
	if err := os.WriteFile(gh, []byte("#!/bin/sh\nexec sleep 30\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	was := Timeout
	Timeout = 100 * time.Millisecond
	defer func() { Timeout = was }()
	_, err := Output(context.Background(), gh, dir, "run", "view", "1")
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("error %v, want one saying 'timed out'", err)
	}
	// A caller that cancelled is not a timeout.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Output(ctx, gh, dir, "run", "view", "1"); err == nil || strings.Contains(err.Error(), "timed out") {
		t.Fatalf("a cancelled call reads %v, want no 'timed out'", err)
	}
}
