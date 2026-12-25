package cli

import (
	"context"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/veridit/hug/huginn/internal/task"
)

// WaitOn is one thing that waits on a person or agent (3cxk52): a review by
// them, a question to them or a request routed to them, since when and the
// command that answers it.
type WaitOn struct {
	Kind, ID, Command string
	Since             time.Time
}

// WaitsOn lists what waits on who, oldest first, for hug team run's foreman
// poke. Read only.
func (a *App) WaitsOn(ctx context.Context, who string) ([]WaitOn, error) {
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
	co, _ := task.Coordinator(s.r.Dir)
	at := func(v string) time.Time {
		for _, layout := range []string{time.RFC3339, "2006-01-02T15:04", "2006-01-02 15:04", "2006-01-02"} {
			if t, e := time.ParseInLocation(layout, strings.TrimSpace(v), time.UTC); e == nil {
				return t
			}
		}
		return time.Time{}
	}
	var out []WaitOn
	for _, t := range ts {
		if t.State == "done" || t.State == "dropped" {
			continue
		}
		if by := strings.TrimSpace(t.Fields["review_by"]); by != "" && task.SameName(by, who) && t.State == "doing" {
			out = append(out, WaitOn{"review", t.ID, "hug task show " + t.ID + `; hug task answer ` + t.ID + ` "APPROVE FULL-SHA ..." or "AMEND ..."`, at(t.Fields["review_since"])})
		}
		for _, q := range task.QuestionsTo(t, who) {
			out = append(out, WaitOn{"question", t.ID, "hug task answer " + t.ID + " " + strconv.Itoa(q.N) + ` "the answer"`, at(q.At)})
		}
		for _, r := range task.RequestsFor(t, who, co) {
			out = append(out, WaitOn{"request", t.ID, "hug task show " + t.ID + `; then hug task resolve ` + t.ID + " " + strconv.Itoa(r.N) + ` "what changed"`, at(r.At)})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Since.Before(out[j].Since) })
	return out, nil
}
