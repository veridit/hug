package cli

import (
	"context"
	"strings"
	"testing"
	"time"
)

// s6cvz0: a review waiting on its reviewer is a request like any other.
// 6rb08b sat in crab's review for 10 h; its one notice scrolled away and
// hug task requests said "no open requests".

// at is a board time on a fixed day.
func at(h, m int) time.Time { return time.Date(2026, 12, 9, h, m, 0, 0, time.Local) }

// wolfTicksIntoReview: wolf ticks both own checks at 10:00, so the task is
// in review by crab since 10:00.
func wolfTicksIntoReview(t *testing.T, a *App, id string) {
	t.Helper()
	pinClock(t, at(10, 0))
	execute(t, a, "check", id, "1", "evidence: test one", "--as", "wolf")
	r := execute(t, a, "check", id, "2", "evidence: test two", "--as", "wolf")
	if st := r["task"].(Reply)["stage"]; st != "review" {
		t.Fatalf("setup: after the last own tick the stage is %v, want review", st)
	}
}

// TestReviewWaitingListedInRequests: check 1. A task in review by crab is
// in hug task requests for HUG_USER=crab with how long it has waited,
// beside the requests, oldest first, with the command that answers it;
// once crab answers, it is gone.
func TestReviewWaitingListedInRequests(t *testing.T) {
	a, id := reviewBoard(t, nil)
	wolfTicksIntoReview(t, a, id)
	pinClock(t, at(13, 5))
	a.Env["HUG_USER"] = "crab"
	_, out := runText(a, "requests")
	head := id + " review for crab, since 2026-12-09 10:00, waiting 3h 5m: Review by itself\n"
	if !strings.Contains(out, head) || !strings.Contains(out, "  fix: hug task answer "+id+` "looks right"`+"\n") {
		t.Fatalf("crab's requests lack the review (want a line %q and its fix):\n%s", head, out)
	}
	// A request written before the review sorts after it: oldest first.
	pinClock(t, at(9, 0))
	execute(t, a, "request", id, "please also check three", "--as", "jhf")
	pinClock(t, at(13, 5))
	_, out = runText(a, "requests")
	if r, q := strings.Index(out, id+" review for crab"), strings.Index(out, id+" request 1 by jhf"); r < 0 || q < 0 || q > r {
		t.Fatalf("the 09:00 request must come before the 10:00 review (request at %d, review at %d):\n%s", q, r, out)
	}
	// The same through JSON: the row names the review and its age.
	code, js, _ := runJSON(a, "requests", "--json")
	if code != 0 || !strings.Contains(js, `"review"`) || !strings.Contains(js, `"since":"2026-12-09T10:00"`) {
		t.Fatalf("requests --json lacks the review row (code %d):\n%s", code, js)
	}
	execute(t, a, "answer", id, "looks right")
	if _, out = runText(a, "requests"); strings.Contains(out, " review for crab") {
		t.Fatalf("after crab's answer the review is still listed:\n%s", out)
	}
}

// TestReviewResentEvery2hAtMost3: check 2. A review unanswered for 2 h is
// sent again to its reviewer, then every 2 h, 3 times in all; History keeps
// the count on the task; once answered, nothing more is sent. Each step
// below changes the number of messages crab's session has, or says it
// must not.
func TestReviewResentEvery2hAtMost3(t *testing.T) {
	jc := newFakeJcode(t)
	crab := jc.session(t, "crab", 2000, true)
	a, id := reviewBoard(t, jc)
	wolfTicksIntoReview(t, a, id)
	if n := len(jc.messages()); n != 1 {
		t.Fatalf("setup: the review notice is message %d of 1", n)
	}
	resend := func(h, m, want int, why string) {
		t.Helper()
		pinClock(t, at(h, m))
		got, err := a.ResendReviews(context.Background(), "crab")
		if err != nil {
			t.Fatalf("%02d:%02d ResendReviews: %v", h, m, err)
		}
		if len(got) != want || len(jc.messages()) != 1+countReminders(t, a, id) {
			t.Fatalf("%02d:%02d %s: ResendReviews returned %v, crab's session has %d messages, History holds %d reminders", h, m, why, got, len(jc.messages()), countReminders(t, a, id))
		}
	}
	resend(11, 59, 0, "1 h 59 m after the notice: not due")
	resend(12, 0, 1, "2 h after the notice: reminder 1")
	if f := taskFile(t, a, id); !strings.Contains(f, " review 1 reminder 1 of 3") {
		t.Fatalf("History lacks the count:\n%s", f)
	}
	sid, msg, _ := strings.Cut(jc.messages()[1], "\x00")
	if sid != crab || !strings.Contains(msg, "it is in review by you") || !strings.Contains(msg, "reminder 1 of 3") || strings.Contains(msg, "\n") {
		t.Fatalf("the reminder to %s is not one line with the notice and its count:\n%s", sid, msg)
	}
	resend(12, 0, 0, "the same minute again: once only")
	resend(13, 59, 0, "1 h 59 m after reminder 1: not due")
	resend(14, 0, 1, "reminder 2")
	resend(16, 0, 1, "reminder 3")
	resend(18, 0, 0, "after 3 reminders: no fourth")
	resend(23, 0, 0, "much later: still no fourth")
	if n := len(jc.messages()); n != 4 {
		t.Fatalf("crab got %d messages in all, want the notice and 3 reminders = 4", n)
	}
	// Only the reviewer's own reviews: a fresh review by crab, due at 12:00,
	// is not sent again for otter, and is for crab.
	c, cid := reviewBoard(t, jc)
	wolfTicksIntoReview(t, c, cid)
	// (crab's fake session works in board a only: what is checked on c is
	// the reminder History keeps, not a message.)
	pinClock(t, at(12, 0))
	if got, err := c.ResendReviews(context.Background(), "otter"); err != nil || len(got) != 0 || countReminders(t, c, cid) != 0 {
		t.Fatalf("a review by crab was sent again for otter: %v %v\n%s", got, err, taskFile(t, c, cid))
	}
	if got, err := c.ResendReviews(context.Background(), "crab"); err != nil || len(got) != 1 || countReminders(t, c, cid) != 1 {
		t.Fatalf("the same review was not sent again for crab: %v %v\n%s", got, err, taskFile(t, c, cid))
	}
	// The waiting side wakes it (crab's AMEND on a5d2434c): crab runs no team
	// run, so wolf, who holds the task, is the one asked. The reminder goes
	// to crab; a member who neither holds nor reviews it sends nothing.
	d, did := reviewBoard(t, jc)
	wolfTicksIntoReview(t, d, did)
	pinClock(t, at(12, 0))
	if got, err := d.ResendReviews(context.Background(), "otter"); err != nil || len(got) != 0 || countReminders(t, d, did) != 0 {
		t.Fatalf("otter holds nothing and reviews nothing, yet: %v %v", got, err)
	}
	if got, err := d.ResendReviews(context.Background(), "wolf"); err != nil || len(got) != 1 || countReminders(t, d, did) != 1 {
		t.Fatalf("wolf's watcher did not send its task's review again: %v %v\n%s", got, err, taskFile(t, d, did))
	}
	if f := taskFile(t, d, did); !strings.Contains(f, " review 1 not delivered to crab") && !strings.Contains(f, " review 1 delivered to crab") {
		t.Fatalf("the reminder was not aimed at crab, review_by:\n%s", f)
	}
	// An answered review is never reminded: a second task, answered at 11:00.
	b, bid := reviewBoard(t, jc)
	wolfTicksIntoReview(t, b, bid)
	b.Env["HUG_USER"] = "crab"
	pinClock(t, at(11, 0))
	execute(t, b, "answer", bid, "looks right")
	before := len(jc.messages())
	pinClock(t, at(12, 30))
	if got, err := b.ResendReviews(context.Background(), "crab"); err != nil || len(got) != 0 || len(jc.messages()) != before {
		t.Fatalf("an answered review was reminded: %v %v, messages %d -> %d", got, err, before, len(jc.messages()))
	}
}

// countReminders is how many reminder lines id's History holds.
func countReminders(t *testing.T, a *App, id string) int {
	t.Helper()
	return strings.Count(taskFile(t, a, id), " reminder ")
}
