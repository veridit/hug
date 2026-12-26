package piginbox

import "time"

// PanelRead is what one draw of the coordinator's panel read from hug.
type PanelRead struct {
	CoordOK bool // `hug task coordinator` answered
	IsCoord bool // ... and named this session
	RowsOK  bool // `hug task ls` and `hug team ls` both answered
	Rows    []Row
}

// PanelDecision is what the draw does about the overlay.
type PanelDecision struct{ Mount, Unmount bool }

// PanelCtl decides when the panel is mounted, whether it replaces the widgets,
// which rows it shows and when hug is read again. No pig in it.
type PanelCtl struct{}

func (c *PanelCtl) Apply(now time.Time, r PanelRead) PanelDecision { return PanelDecision{} }
func (c *PanelCtl) Ended(now time.Time)                            {}
func (c *PanelCtl) Rendered()                                      {}
func (c *PanelCtl) Opened()                                        {}
func (c *PanelCtl) HidesWidgets() bool                             { return false }
func (c *PanelCtl) Coordinator() bool                              { return false }
func (c *PanelCtl) Rows() []Row                                    { return nil }
func (c *PanelCtl) Due(now time.Time) bool                         { return false }
