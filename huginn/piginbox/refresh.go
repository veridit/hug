package piginbox

import "time"

// What a finished tool call asks of the widget (takvrv).
type Refresh int

const (
	RefreshNone    Refresh = iota // nothing changed: no redraw, no hug call
	RefreshContext                // only the context use is old: redraw with the rows already read
	RefreshTask                   // the task may have changed: read the rows again
)

// ContextEvery is the oldest the context use on the widget may be in a
// running turn, when a tool call finishes.
const ContextEvery = 30 * time.Second

// RefreshPolicy decides at each finished tool call whether the widget is
// redrawn (takvrv). Stub: always RefreshNone.
type RefreshPolicy struct {
	last time.Time
}

// Drawn records that the widget was drawn at now (load, agent start, agent end).
func (p *RefreshPolicy) Drawn(now time.Time) { p.last = now }

// AfterTool is the answer for the tool_result event data at now.
func (p *RefreshPolicy) AfterTool(data map[string]any, now time.Time) Refresh {
	return RefreshNone
}
