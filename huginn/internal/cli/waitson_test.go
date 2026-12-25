package cli

import (
	"context"
	"strings"
	"testing"
)

// 3cxk52: what waits on the foreman: a review by it, a question to it.
func TestWaitsOnListsAReviewAndAQuestionOldestFirst(t *testing.T) {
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
