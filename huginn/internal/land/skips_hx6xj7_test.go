package land

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// hx6xj7: a macOS shard whose screen tests were skipped on a busy CPU passes,
// and the land says how many were skipped in its result line.
func TestMacSkipNoteCountsSkippedScreenTests(t *testing.T) {
	dir := t.TempDir()
	if got := macSkipNote(dir); got != "" {
		t.Fatalf("no logs: note %q, want none", got)
	}
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("pkg-1.log", "ok  \tgithub.com/veridit/hug/huginn/internal/tui\t3.1s\n")
	if got := macSkipNote(dir); got != "" {
		t.Fatalf("no skips: note %q, want none", got)
	}
	write("pkg-2.log", "--- SKIP: TestTmuxGolden (0.00s)\nhug: 2 screen tests skipped: CPU busy: TestTmuxGolden, TestTmuxReload\nfix: go test ...\nok  \tgithub.com/veridit/hug/huginn/internal/tui/tmux\t1.0s\n")
	write("pkg-3.log", "hug: 1 screen test skipped: CPU busy: TestTmuxSearchResults\nok  \tx\t1s\n")
	got := macSkipNote(dir)
	want := "3 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs"
	if got != want {
		t.Fatalf("note %q, want %q", got, want)
	}
	if one := strings.Count(got, "3"); one != 1 {
		t.Fatalf("note %q", got)
	}
}
