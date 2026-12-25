package tmux

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// escape sends Escape and returns once the screen shows it was handled, so
// the next key comes in a read of its own. Two keys in one read are Alt+key
// to a terminal program (ESC CR is Alt+Enter), which hug ignores, and on a
// busy machine two tmux send-keys arrive in one read (ka2ctn). Every Escape
// in this package goes through here: a wait after a bare Escape can be true
// before it is handled (a crumb "list" is also in "list › PANE").
//
// Handled is: a settled screen (two equal reads) that differs from the
// settled one before Escape, with none of gone on it. Name in gone what the
// Escape must take away wherever something else on the screen moves by
// itself (a load's spinner, a pulsing sign).
func escape(t *testing.T, screen func() string, send func(...string), gone ...string) {
	t.Helper()
	settled := func(deadline time.Time, ok func(string) bool) (string, bool) {
		last := screen()
		for time.Now().Before(deadline) {
			time.Sleep(50 * time.Millisecond)
			s := screen()
			if s == last && ok(s) {
				return s, true
			}
			last = s
		}
		return last, false
	}
	before, _ := settled(time.Now().Add(2*time.Second), func(string) bool { return true })
	send("Escape")
	s, ok := settled(time.Now().Add(15*time.Second), func(s string) bool {
		return s != before && !slices.ContainsFunc(gone, func(g string) bool { return strings.Contains(s, g) })
	})
	if !ok {
		t.Fatalf("Escape was not handled in 15 s (must go: %q):\n%s", gone, s)
	}
}
