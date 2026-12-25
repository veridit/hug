package land

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/internal/ghrun"
)

// fakeDownloadGH is a gh that, like the real one, refuses a file that is
// already there ('file exists'), and does what mode says on its first call
// (the counter is in the folder of the script).
func fakeDownloadGH(t *testing.T, first, later string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake gh is an sh script")
	}
	dir := t.TempDir()
	gh := filepath.Join(dir, "gh")
	script := `#!/bin/sh
n=$(cat "` + dir + `/n" 2>/dev/null || echo 0); n=$((n+1)); echo $n > "` + dir + `/n"
d=; while [ $# -gt 0 ]; do [ "$1" = -D ] && d=$2; shift; done
mk() {
  [ -e "$d/ran-windows-4.txt" ] && { echo "openat ran-windows-4.txt: file exists" >&2; exit 1; }
  echo shard > "$d/ran-windows-4.txt"
}
if [ $n = 1 ]; then ` + first + `; else ` + later + `; fi
`
	if err := os.WriteFile(gh, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return gh
}

func shrink(t *testing.T, gh, dl time.Duration) {
	t.Helper()
	wasGH, wasDL := ghrun.Timeout, DownloadTimeout
	ghrun.Timeout, DownloadTimeout = gh, dl
	t.Cleanup(func() { ghrun.Timeout, DownloadTimeout = wasGH, wasDL })
}

// g5rw1v check 1: the first download writes a file and times out; the retry
// starts with an empty folder and succeeds (it was 'openat ran-windows-4.txt:
// file exists', and nothing landed).
func TestRetriedDownloadStartsInAnEmptyFolder(t *testing.T) {
	gh := fakeDownloadGH(t, "mk; exec sleep 30", "mk; exit 0")
	shrink(t, 600*time.Millisecond, 600*time.Millisecond)
	var said []string
	e := Env{GH: gh, Wait: func() {}, Out: func(l string) { said = append(said, l) }}
	dl := t.TempDir()
	if err := e.downloadShards(context.Background(), t.TempDir(), "701", dl); err != nil {
		t.Fatalf("the retried download failed: %v (said %q)", err, said)
	}
	if b, err := os.ReadFile(filepath.Join(dl, "ran-windows-4.txt")); err != nil || !strings.Contains(string(b), "shard") {
		t.Fatalf("the file of the second try is missing: %v", err)
	}
	if len(said) == 0 || !strings.Contains(said[0], "network error, retry 1") {
		t.Fatalf("the retry was not said: %q", said)
	}
}

// g5rw1v check 2: a download that takes longer than a gh query's limit but
// less than its own is not cut.
func TestDownloadHasItsOwnLimit(t *testing.T) {
	gh := fakeDownloadGH(t, "sleep 2; mk; exit 0", "echo 'second try: the first was cut' >&2; exit 1")
	shrink(t, 600*time.Millisecond, 20*time.Second)
	dl := t.TempDir()
	e := Env{GH: gh, Wait: func() {}}
	if err := e.downloadShards(context.Background(), t.TempDir(), "701", dl); err != nil {
		t.Fatalf("a download of 2 s under a 20 s limit was cut: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dl, "ran-windows-4.txt")); err != nil {
		t.Fatalf("no file: %v", err)
	}
}

// Other gh calls keep the query limit.
func TestOtherGhCallsKeepTheQueryLimit(t *testing.T) {
	gh := fakeDownloadGH(t, "exec sleep 30", "exit 0")
	shrink(t, 600*time.Millisecond, 20*time.Second)
	start := time.Now()
	_, err := ghrun.Output(context.Background(), gh, t.TempDir(), "run", "view", "1")
	if err == nil || !strings.Contains(err.Error(), "timed out") || time.Since(start) > 10*time.Second {
		t.Fatalf("a query was not cut at its limit: %v after %v", err, time.Since(start))
	}
}
