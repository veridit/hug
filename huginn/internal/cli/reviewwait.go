package cli

import (
	"context"
	"io"
	"strconv"
	"strings"

	"github.com/veridit/hug/huginn/internal/task"
)

// ResendReviews sends again, to reviewer, every review waiting on it that is
// due (s6cvz0): unanswered for task.ReviewRemindEvery since the notice or
// the last reminder, at most task.ReviewRemindMax times. It goes the way
// the first notice does (Deliver, kind review) and returns "ID review N
// reminder K" for each sent. There is no timer of its own: whatever already
// wakes calls it (hug team run's watcher, once a poll).
func (a *App) ResendReviews(ctx context.Context, reviewer string) ([]string, error) {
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
		if !task.SameName(t.Fields["review_by"], reviewer) {
			continue
		}
		release := s.turn()
		k, err := s.s.RemindReview(t.ID, reviewer)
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
