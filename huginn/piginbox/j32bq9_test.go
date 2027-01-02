package piginbox

import (
	"testing"
	"time"
)

// j32bq9: badger worked on jfhtt5 (active) and the row showed 2vjb3c, which
// waits for the release. The three lines are the board's real shapes.
func TestTaskInHandBeatsOneThatWaits(t *testing.T) {
	board := `{"id":"2vjb3c","stage":"waiting","assignee":["badger"],"waiting":{"on":"the next release","since":"2027-01-02T11:26Z"},"fields":{"doing_since":"2027-01-02T02:18"},"acceptance":[{"state":"open","text":"a"}]}
{"id":"ayvw9p","stage":"asked","assignee":["badger"],"asked":{"for":"jhf","what":"q","since":"2027-01-01T22:58"},"fields":{"doing_since":"2027-01-01T20:11"},"acceptance":[{"state":"open","text":"a"}]}
{"id":"jfhtt5","stage":"active","assignee":["badger"],"fields":{"doing_since":"2027-01-02T12:51Z"},"acceptance":[{"state":"open","text":"a"}]}
`
	got := BoardRows([]byte(board), time.UTC)["badger"]
	if got.Task != "jfhtt5" || got.Wait != "" {
		t.Fatalf("row = %s wait %q, want jfhtt5 in hand", got.Task, got.Wait)
	}
}
