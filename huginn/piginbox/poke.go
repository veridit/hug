package piginbox

import "time"

// PokeCap is how many pokes one unchanged state gets (crab's ruling on xkc80k).
const PokeCap = 2

// Poker decides, at each turn end of a team member, whether hug pokes it on.
type Poker struct{}

// TurnEnd is what the extension knows at an agent_end.
type TurnEnd struct {
	Path   string // the idle marker (HUG_TEAM_IDLE), "" for none
	Member string
	Busy   bool   // work follows this end: a retry or a queued message
	Rows   []byte // hug task ls --state doing --mine --jsonl
	Head   string // the worktree's HEAD, "" when unknown
	Now    time.Time
}

// End returns the text to send the member as its next turn, "" for none.
func (p *Poker) End(t TurnEnd) string { return "" }
