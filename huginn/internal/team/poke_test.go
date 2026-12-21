package team

import (
	"fmt"
	"testing"

	"github.com/veridit/hug/huginn/piginbox"
)

// xkc80k check 3: the turn ends the extension pokes are the member's own; after
// the cap no poke follows, the idle marker of that end stands, and hug team run
// tells the coordinator once (h31csj's notice).
func TestRunTellsTheCoordinatorOnceWhenThePokesRunOut(t *testing.T) {
	r := newIdleRig(t)
	rows := []byte(`{"id":"abc123","state":"doing","stage":"active","notes":"","acceptance":[{"text":"second","state":"open","checked":false}]}` + "\n")
	var pokes int
	r.c.Exec = func(_ string, _ []string, _ string, env []string) error {
		path := idlePath(t, env)
		p := &piginbox.Poker{}
		// A turn end per loop; after the cap no poke starts a turn, so the member
		// ends no more turns and the marker of the last end stands.
		for text := "x"; text != ""; {
			text = p.End(piginbox.TurnEnd{Path: path, Member: "wren", Rows: rows, Head: "h1", Now: r.now})
			if text != "" {
				pokes++
				piginbox.ClearIdle(path) // the poke starts a turn: before_agent_start
			}
		}
		for i := 0; i < 3; i++ {
			r.now = r.now.Add(piginbox.IdleGrace)
			r.step()
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if n, _ := r.idleTold(); pokes != piginbox.PokeCap || n != 1 {
		t.Fatalf("pokes = %d, told %d (%q); want %d pokes then one notice", pokes, n, fmt.Sprint(r.sent), piginbox.PokeCap)
	}
}
