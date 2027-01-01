package task

import (
	"strings"
	"testing"
	"time"
)

// s6cvz0: RemindReview is the one place that decides a reminder is due. It
// answers 0 for a task that is not in review, for another reviewer, and
// before 2 h; 1, 2, 3 on each 2 h after, then 0 for good. The count is
// History's, so a second store reads the same.
func TestRemindReview(t *testing.T) {
	s, id := newStore(t)
	if e := SetCoordinator(s.Root, "crab"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Take(id, "wolf"); e != nil {
		t.Fatal(e)
	}
	old := Now
	t.Cleanup(func() { Now = old })
	at := func(h, m int) { Now = func() time.Time { return time.Date(2026, 12, 9, h, m, 0, 0, time.UTC) } }
	remind := func(who string, want int, why string) {
		t.Helper()
		if k, e := s.RemindReview(id, who); e != nil || k != want {
			t.Fatalf("%s: RemindReview(%s) = %d, %v; want %d", why, who, k, e, want)
		}
	}
	at(10, 0)
	remind("crab", 0, "task not in review")
	if _, e := s.CheckWith(id, 1, ""); e != nil {
		t.Fatal(e)
	}
	if by, e := s.StartReview(id, "wolf"); by != "crab" || e != nil {
		t.Fatalf("setup StartReview = %q %v", by, e)
	}
	at(12, 0)
	remind("otter", 0, "another reviewer's review")
	remind("wolf", 1, "the member holding it: its watcher wakes it (crab runs no team run)")
	remind("crab", 0, "the reviewer asking in the same minute: one count for the task")
	// A handover: hippo is the assignee now, wolf held it (held_by): wolf's
	// watcher still wakes the review, and otter still may not.
	if _, e := s.Set(id, "assignee", "hippo"); e != nil {
		t.Fatal(e)
	}
	at(14, 0)
	remind("otter", 0, "never held it")
	remind("wolf", 2, "held it before the handover (held_by), assignee is hippo now")
	at(16, 0)
	remind("crab", 3, "2 h after the second")
	at(20, 0)
	remind("crab", 0, "after the third")
	d, _ := s.Get(id)
	if d.Task.ReviewReminded != 3 || strings.Count(string(d.Bytes()), " review 1 reminder ") != 3 {
		t.Fatalf("History does not hold 3 reminders (ReviewReminded %d):\n%s", d.Task.ReviewReminded, d.Bytes())
	}
	if w, ok := ReviewWaiting(d.Task, Now()); !ok || w.By != "crab" || w.Reminders != 3 || w.Age != "10h 0m" || w.Since != "2026-12-09T10:00Z" {
		t.Fatalf("ReviewWaiting = %+v %v", w, ok)
	}
	if _, ok := ReviewWaiting(Task{State: "doing", Stage: "active", Fields: map[string]string{}}, Now()); ok {
		t.Fatal("a task not in review is waiting")
	}
}

// ss51aj check 5: a review_since still to come (a stamp of another zone) is a
// wait of 0m, never a negative age.
func TestReviewWaitingNeverNegative(t *testing.T) {
	t.Setenv("TZ", "UTC")
	now := time.Date(2027, 1, 1, 19, 0, 0, 0, time.UTC)
	tk := Task{State: "doing", Stage: "review", Assignee: []string{"crab"}, Fields: map[string]string{"review_by": "crab", "review_since": "2027-01-01T23:42Z"}}
	w, ok := ReviewWaiting(tk, now)
	if !ok || w.Age != "0m" {
		t.Fatalf("ReviewWaiting = %+v %v, want age 0m", w, ok)
	}
}
