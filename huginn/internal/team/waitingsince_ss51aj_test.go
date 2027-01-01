package team

import (
	"strings"
	"testing"
	"time"
)

// ss51aj check 5: a time still to come is never "waiting since", nor a
// negative age; a past one shows in the zone of the machine.
func TestWaitingSinceLeavesOutATimeToCome(t *testing.T) {
	t.Setenv("TZ", "Europe/Oslo")
	now := time.Date(2027, 1, 1, 19, 52, 0, 0, time.UTC)
	if got := waitingSince(now.Add(-18*time.Minute), now); got != ", waiting since 20:34 (18m0s)" {
		t.Fatalf("a past time: %q", got)
	}
	got := waitingSince(now.Add(4*time.Hour+42*time.Minute), now)
	if got != "" || strings.Contains(got, "-") {
		t.Fatalf("a time to come is shown: %q", got)
	}
}
