package recall

import "testing"

// ss51aj: a board stamp is UTC with a Z; the cue says it in the machine's
// zone, not as UTC that reads like local time.
func TestCueTimeShowsTheStampInTheMachinesZone(t *testing.T) {
	t.Setenv("TZ", "America/New_York")
	if got := cueTime("2026-11-18T00:58Z"); got != "2026-11-17 19:58" {
		t.Errorf("a Z stamp at New York: %q", got)
	}
	if got := cueTime("2026-11-18T00:58"); got != "2026-11-18 00:58" {
		t.Errorf("an old zoneless stamp is already local: %q", got)
	}
	if got := cueTime("soon"); got != "soon" {
		t.Errorf("a stamp that does not read is shown as it is: %q", got)
	}
}
