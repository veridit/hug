package cli

import (
	"context"
	"strings"
	"testing"
	"time"
)

// 3cxk52: what waits on the foreman: a review by it, a question to it.
func TestWaitsOnListsAReviewAndAQuestionOldestFirst(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	rev := newTicket(t, a, "Needs review")
	askd := newTicket(t, a, "Has a question")
	execute(t, a, "take", rev, "--model", "claude-sonnet-5-5", "--as", "wren")
	execute(t, a, "check", rev, "1", "evidence")
	execute(t, a, "review", rev, "--by", "foxy")
	execute(t, a, "take", askd, "--model", "claude-sonnet-5-5", "--as", "wren")
	execute(t, a, "ask", askd, "--to", "foxy", "which way?")
	ws, err := a.WaitsOn(context.Background(), "foxy")
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]string{}
	for _, w := range ws {
		kinds[w.Kind] = w.ID
		if w.Since.IsZero() || !strings.Contains(w.Command, w.ID) {
			t.Errorf("%+v: want a time and a command naming the task", w)
		}
	}
	if kinds["review"] != rev || kinds["question"] != askd || len(ws) != 2 {
		t.Errorf("waits %+v, want the review of %s and the question on %s", ws, rev, askd)
	}
	if none, _ := a.WaitsOn(context.Background(), "nobody"); len(none) != 0 {
		t.Errorf("waits on nobody: %+v", none)
	}
}

// stamp() writes local time: a review made now, in a zone four hours from UTC,
// has waited no time, not four hours.
func TestWaitsOnReadsStampsAsLocalTime(t *testing.T) {
	old := time.Local
	time.Local = time.FixedZone("T", -4*3600)
	defer func() { time.Local = old }()
	a := boardApp(t)
	rev := newTicket(t, a, "Needs review")
	execute(t, a, "take", rev, "--model", "claude-sonnet-5-5", "--as", "wren")
	execute(t, a, "check", rev, "1", "evidence")
	execute(t, a, "review", rev, "--by", "foxy")
	ws, err := a.WaitsOn(context.Background(), "foxy")
	if err != nil || len(ws) != 1 {
		t.Fatalf("%v %+v", err, ws)
	}
	if d := time.Since(ws[0].Since); d < -2*time.Minute || d > 5*time.Minute {
		t.Errorf("review waiting since %s, %s ago: want a few seconds (the stamp is local time)", ws[0].Since, d)
	}
}
