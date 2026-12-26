package piginbox

import (
	"sync"
	"time"
)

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
type PanelCtl struct {
	mu       sync.Mutex
	isCoord  bool // the last good read said this session is the coordinator
	rows     []Row
	mounting bool // the overlay is mounted (Custom is running)
	rendered bool // the overlay has drawn since it was mounted
	lastTry  time.Time
	retryAt  time.Time
	tries    int
	forced   bool
	quick    int // overlays in a row that ended within panelQuick of mounting
}

const (
	panelRetry    = 5 * time.Second
	panelRefresh  = 60 * time.Second
	panelMaxTries = 12
	panelQuick    = 5 * time.Second // an overlay that ends sooner did not really mount
	panelGiveUp   = 3               // quick ends in a row: stop mounting until F2
)

// fail is a read that did not answer: nothing shown changes; read again soon.
func (c *PanelCtl) fail(now time.Time) {
	if c.tries < panelMaxTries {
		c.tries++
		c.retryAt = now.Add(panelRetry)
		return
	}
	c.retryAt = time.Time{}
}

// Apply takes one draw's reads. A read that failed is not an empty team: the
// panel keeps what it showed.
func (c *PanelCtl) Apply(now time.Time, r PanelRead) PanelDecision {
	c.mu.Lock()
	defer c.mu.Unlock()
	var d PanelDecision
	c.lastTry = now
	switch {
	case !r.CoordOK:
		c.fail(now)
		return d
	case !r.IsCoord:
		d.Unmount = c.mounting
		c.isCoord, c.rows = false, nil
		c.retryAt, c.tries, c.forced = time.Time{}, 0, false
		return d
	}
	c.isCoord = true
	if r.RowsOK {
		c.rows, c.retryAt, c.tries, c.forced = r.Rows, time.Time{}, 0, false
	} else {
		c.fail(now)
	}
	if !c.mounting && c.quick < panelGiveUp {
		c.mounting, d.Mount = true, true
	}
	return d
}

// Ended is Custom returning (no UI yet, an error, the overlay hidden) after
// ran: the overlay is gone, the widgets come back, and the next draw mounts it
// again. gaveUp is true when this was the last try: three overlays in a row
// ended within 5 s of mounting, so no more are mounted until F2.
func (c *PanelCtl) Ended(now time.Time, ran time.Duration) (gaveUp bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.mounting, c.rendered = false, false
	if ran < panelQuick {
		c.quick++
	} else {
		c.quick = 0
	}
	if c.quick >= panelGiveUp {
		c.retryAt = time.Time{}
		return c.isCoord
	}
	if c.isCoord {
		c.tries, c.retryAt = 0, now.Add(panelRetry)
	}
	return false
}

// Rendered is the overlay's first draw: from now it replaces the widgets.
func (c *PanelCtl) Rendered() {
	c.mu.Lock()
	c.rendered = true
	c.mu.Unlock()
}

// Opened is F2: the rows are read again at once.
func (c *PanelCtl) Opened() {
	c.mu.Lock()
	if c.isCoord {
		c.forced = true
		c.quick = 0 // F2 tries to mount again after a give-up
	}
	c.mu.Unlock()
}

// HidesWidgets is whether the panel stands in for the two widgets above the
// input: only while it is mounted and has drawn.
func (c *PanelCtl) HidesWidgets() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.isCoord && c.mounting && c.rendered
}

// Coordinator is whether the last good read named this session.
func (c *PanelCtl) Coordinator() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.isCoord
}

// Rows are the rows of the last good read.
func (c *PanelCtl) Rows() []Row {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.rows
}

// Due is whether hug should be read now: a retry's time has come, F2 asked, or
// the coordinator's panel is up and the last read is a minute old.
func (c *PanelCtl) Due(now time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	switch {
	case !c.retryAt.IsZero() && !now.Before(c.retryAt):
		return true
	case c.forced:
		return true
	}
	return c.isCoord && c.mounting && now.Sub(c.lastTry) >= panelRefresh
}
