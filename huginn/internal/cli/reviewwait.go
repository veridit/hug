package cli

import (
	"context"
	"io"
	"strconv"
	"strings"

	"github.com/veridit/hug/huginn/internal/task"
)

// ResendReviews sends again every due review that who is the reviewer of or
// holds (s6cvz0). The waiting side wakes it: the watcher of the member
// holding the task is alive and idle while it waits, and the reviewer (a
// coordinator in a jcode session) runs no team run. The reminder goes to
// review_by whoever who is: unanswered for task.ReviewRemindEvery since the
// notice or the last reminder, at most task.ReviewRemindMax times, the way
// the first notice goes (Deliver, kind review). Returns "ID review N
// reminder K" for each sent. No timer of its own: hug team run's watcher
// calls it once a poll.
func (a *App) ResendReviews(ctx context.Context, who string) ([]string, error) {
	c := *a
	b := &c
	b.In, b.Out, b.Err = strings.NewReader(""), io.Discard, io.Discard
	s, err := b.open(ctx)
	if err != nil {
		return nil, err
	}
	defer s.c.Close()
	ts, err := s.s.Tasks()
	if err != nil {
		return nil, err
	}
	var sent []string
	for _, t := range ts {
		if strings.TrimSpace(t.Fields["review_by"]) == "" || !task.SameName(t.Fields["review_by"], who) && !task.IsAssignee(t, who) {
			continue
		}
		release := s.turn()
		k, err := s.s.RemindReview(t.ID, who)
		release()
		if err != nil || k == 0 {
			if err != nil {
				return sent, err
			}
			continue
		}
		if err := s.commit("hug task review " + t.ID + " reminder " + strconv.Itoa(k)); err != nil {
			return sent, err
		}
		if _, err := b.Deliver(s.s, s.r.Dir, s.r.Root, t.ID, "review", "", s.commit); err != nil {
			return sent, err
		}
		n := 0
		if t.Review != nil {
			n = t.Review.N
		}
		sent = append(sent, t.ID+" review "+strconv.Itoa(n)+" reminder "+strconv.Itoa(k))
	}
	return sent, nil
}
