package team

import (
	"fmt"
	"testing"

	"github.com/veridit/hug/huginn/piginbox"
)

// xkc80k check 3, as pg9hn8 moved it: after a turn end the member's pokes are
// the team run's; a poke starts a turn, so the next stall is a grace later;
// after the cap no poke follows and the team run tells the coordinator once
// (h31csj's notice).
func TestRunTellsTheCoordinatorOnceWhenThePokesRunOut(t *testing.T) {
	r := newIdleRig(t)
	r.rows = `{"id":"abc123","state":"doing","stage":"active","notes":"","acceptance":[{"text":"second","state":"open","checked":false}]}` + "\n"
	r.c.Exec = func(_ string, _ []string, _ string, env []string) error {
		piginbox.WriteIdle(idlePath(t, env), piginbox.Idle{Member: "wren", Task: "abc123", At: r.now}) // the turn end
		for i := 0; i < 5; i++ {
			r.now = r.now.Add(piginbox.IdleGrace)
			r.step()
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if n, _ := r.idleTold(); len(r.pokes) != piginbox.PokeCap || n != 1 {
		t.Fatalf("pokes = %d, told %d (%q); want %d pokes then one notice", len(r.pokes), n, fmt.Sprint(r.sent), piginbox.PokeCap)
	}
}
