package piginbox

import "time"

// The coordinator's team panel (h89d0c): a floating panel at the top of pig's
// screen, drawn by pig/hug/panel.go from these pure functions.

// PanelFolded is the panel at rest: one line.
func PanelFolded(rows []Row, self string, width int) string { return "" }

// PanelOpen is the panel F2 opens.
func PanelOpen(rows []Row, self string, width, height int, now time.Time) []string { return nil }

// WaitsOn names who a wait is on ("" when the wait does not say).
func WaitsOn(wait string) string { return "" }

// PanelState is whether the panel is open.
type PanelState struct{}

func (p *PanelState) Open() bool          { return false }
func (p *PanelState) Toggle() bool        { return false }
func (p *PanelState) Fold()               {}
func (p *PanelState) Input(source string) {}
