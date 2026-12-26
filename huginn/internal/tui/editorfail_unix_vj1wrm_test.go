//go:build linux || darwin

package tui

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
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
	start := time.Now()
	m, _ = finishEdit(t, m)
	if took := time.Since(start); took > 5*time.Second { // the child sleeps 30 s
		t.Fatalf("the editor's end took %v: the copy waited for the left-behind child", took)
	}
	if _, err := os.Stat(pidfile); err != nil {
		t.Fatalf("the editor left no child behind: %v", err)
	}
	if text := screenAt80(t, m); !strings.Contains(text, "subl --wait failed: "+sublSays) {
		t.Errorf("screen:\n%s", text)
	}
}
