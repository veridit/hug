package piginbox

import (
	"testing"
	"time"
)

// ss51aj: a zoneless (old) stamp is read in loc, a stamp with a Z is one
// moment; of two doing tasks an hour apart the later is chosen by moment.
func TestBoardRowsReadOldAndZStampsAsMoments(t *testing.T) {
	ny, _ := time.LoadLocation("America/New_York")
	// 14:30 in New York is 19:30Z; 18:30Z is an hour before.
	line := func(id, since string) string {
		return `{"id":"` + id + `","title":"t","stage":"active","assignee":["sheep"],"fields":{"doing_since":"` + since + `"},"acceptance":[{"state":"open","text":"a"}]}` + "\n"
	}
	rows := BoardRows([]byte(line("oldold", "2027-01-01T14:30")+line("newnew", "2027-01-01T18:30Z")), ny)
	if got := rows["sheep"].Task; got != "oldold" {
		t.Fatalf("the task taken last (14:30 New York = 19:30Z) is oldold, got %s", got)
	}
	ask := `{"id":"aaaaaa","title":"t","stage":"asked","assignee":["crab"],"acceptance":[{"state":"open","text":"a"}],"asked":{"by":"crab","for":"jhf","since":"2027-01-01T19:30Z","what":"w"}}` + "\n"
	if s := BoardRows([]byte(ask), ny)["crab"].Since; !s.Equal(time.Date(2027, 1, 1, 19, 30, 0, 0, time.UTC)) {
		t.Fatalf("asked since %v, want 19:30Z", s)
	}
}
