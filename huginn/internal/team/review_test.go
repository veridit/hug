package team

import (
	"strings"
	"testing"
	"time"
)

// s6cvz0: the watcher asks hug for the member's due reviews once per
// ReviewPoll, never every tick; what hug sends is said in the pane, a
// failure is told to the coordinator.
func TestWatcherResendsReviewsOncePerPoll(t *testing.T) {
	r := newIdleRig(t)
	var calls []string
	old := ReviewResend
	ReviewResend = func(name, dir string) ([]string, error) {
		calls = append(calls, name)
		if len(calls) == 3 {
			return nil, errTest("gone")
		}
		return []string{"abc123 review 1 reminder 1"}, nil
	}
	t.Cleanup(func() { ReviewResend = old })
	stop := r.c.watch()
	defer stop()
	r.step()
	r.step() // the same minute: not asked again
	if len(calls) != 1 {
		t.Fatalf("two ticks in one poll asked hug %d times, want 1", len(calls))
	}
	r.now = r.now.Add(ReviewPoll - time.Second)
	r.step()
	if len(calls) != 1 {
		t.Fatalf("a tick %s after the last asked again (%d calls)", ReviewPoll-time.Second, len(calls))
	}
	r.now = r.now.Add(time.Second)
	r.step()
	if len(calls) != 2 {
		t.Fatalf("a poll later: %d calls, want 2", len(calls))
	}
	r.now = r.now.Add(ReviewPoll)
	r.step()
	if told := strings.Join(r.sent, "\n"); len(calls) != 3 || !strings.Contains(told, "could not send") || !strings.Contains(told, "gone") {
		t.Fatalf("a failing resend: %d calls, told %q", len(calls), told)
	}
}

type errTest string

func (e errTest) Error() string { return string(e) }
