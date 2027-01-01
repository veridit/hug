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

// ss51aj, through foremanStep: a wait whose Since is still to come (a stamp
// read in the wrong zone; "-4h47m0s" in a real poke) is poked with no time
// in the text: no "waiting since", no negative age.
func TestForemanPokeOfATimeToComeHasNoTime(t *testing.T) {
	r := foremanLiveRig(t)
	future := []Waiting{{Kind: "review", ID: "ahead0", Command: `hug task answer ahead0 "APPROVE FULL-SHA ..."`, Since: r.now.Add(4*time.Hour + 47*time.Minute)}}
	ForemanWaits = func(name, dir string) ([]Waiting, error) { return future, nil }
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.writeLog(activeRow, r.now.Add(-11*time.Minute))
		r.step()
		if len(r.pokes) != 1 || !strings.Contains(r.pokes[0], "ahead0") || !strings.Contains(r.pokes[0], `hug task answer ahead0`) {
			t.Fatalf("pokes %q, want one naming ahead0 and its command", r.pokes)
		}
		if p := r.pokes[0]; strings.Contains(p, "waiting since") || strings.Contains(p, "-4h") || strings.Contains(p, "(-") {
			t.Errorf("a time to come is in the poke: %q", p)
		}
		return nil
	}
	if err := r.c.Run("foreman"); err != nil {
		t.Fatal(err)
	}
}
