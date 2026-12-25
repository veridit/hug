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
	at := func(v string) time.Time { // stamps are local time (task.ParseStamp)
		t, _ := task.ParseStamp(v)
		return t
	}
	people, _ := task.People(s.r.Dir)
	var out []WaitOn
	for _, t := range ts {
		if t.State == "done" || t.State == "dropped" {
			continue
		}
		if by := strings.TrimSpace(t.Fields["review_by"]); by != "" && task.SameName(by, who) && t.State == "doing" {
			out = append(out, WaitOn{"review", t.ID, "hug task show " + t.ID + `; hug task answer ` + t.ID + ` "APPROVE FULL-SHA ..." or "AMEND ..."`, at(t.Fields["review_since"])})
		}
		// Its own finished work (33yvtg): a coordinator is never poked about
		// its doing tasks, so the foreman's poke lists the ones no separate
		// review covers, with the command that asks another session.
		if t.State == "doing" && (t.Stage == "" || t.Stage == "active") && task.Holds(t, who) && !task.HasOpenQuestion(t) && task.AllOwnTicked(t, people, who) {
			// A covered task is not listed: one approved and landed is active
			// again while a person's check is open.
			if cover, tip := coverOf(s.r.Dir, t); cover == task.CoverNone || cover == task.CoverOlder {
				why := "no review covers it"
				if cover == task.CoverOlder {
					why = "a commit is newer than the last review"
				}
				cmd := "hug task review " + t.ID + " --by NAME (a session other than yours; hug task coordinator names the board's); it reads hug task show " + t.ID
				if tip != "" {
					cmd += " and git diff origin/main..." + tip
				}
				out = append(out, WaitOn{"own review", t.ID, why + ": " + cmd, at(t.Fields["doing_since"])})
			}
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
