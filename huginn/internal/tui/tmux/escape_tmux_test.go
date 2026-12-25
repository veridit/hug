package tmux

import (
	"testing"
	"time"
)

// escape sends Escape with send and returns once the screen differs from
// what it was: the key after it then comes in a read of its own. Two keys in
// one read are Alt+key to a terminal program (ESC CR is Alt+Enter), which hug
// ignores, and a busy machine puts two tmux send-keys into one read (ka2ctn).
func escape(t *testing.T, screen func() string, send func()) {
	t.Helper()
	before := screen()
	send()
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if screen() != before {
			return
		}
	}
	t.Fatalf("Escape changed nothing on the screen in 15 s:\n%s", before)
}
