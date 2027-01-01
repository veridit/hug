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
	inflight time.Time // a read began (the /team-panel command's own, or TakeDue's); zero when none runs
	quick    int       // overlays in a row that ended within panelQuick of mounting
}

const (
	panelRetry    = 5 * time.Second
	panelRefresh  = 60 * time.Second
	panelMaxTries = 12
	panelQuick    = 5 * time.Second // an overlay that ends sooner did not really mount
	panelGiveUp   = 3               // quick ends in a row: stop mounting until /team-panel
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
	c.inflight = time.Time{} // the read that was under way has answered, well or not
	switch {
	case !r.CoordOK:
		c.fail(now)
		return d
	case !r.IsCoord:
		d.Unmount = c.mounting
		c.isCoord, c.rows = false, nil
		c.retryAt, c.tries = time.Time{}, 0
		return d
	}
	c.isCoord = true
	if r.RowsOK {
		c.rows, c.retryAt, c.tries = r.Rows, time.Time{}, 0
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
// ended within 5 s of mounting, so no more are mounted until /team-panel.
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

// Opened is /team-panel opening the list: it reads hug itself, at once, so that read counts as under
// way and the loop does not ask for a second one.
func (c *PanelCtl) Opened(now time.Time) {
	c.mu.Lock()
	if c.isCoord {
		c.inflight = now
		c.quick = 0 // /team-panel tries to mount again after a give-up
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

// panelReadMax is how long a read counts as under way when no answer comes
// (three hug calls of 3 s at most, and a draw that returned early).
const panelReadMax = 15 * time.Second

func (c *PanelCtl) due(now time.Time) bool {
	if !c.inflight.IsZero() && now.Sub(c.inflight) < panelReadMax {
		return false // one read at a time
	}
	if !c.retryAt.IsZero() && !now.Before(c.retryAt) {
		return true
	}
	return c.isCoord && c.mounting && now.Sub(c.lastTry) >= panelRefresh
}

// Due is whether hug should be read now: a retry's time has come, or the
// coordinator's panel is up and the last try is a minute old; never while a
// read is under way.
func (c *PanelCtl) Due(now time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.due(now)
}

// TakeDue is Due, and when it is true the read is under way: the caller reads
// now, and Apply with the answer ends it.
func (c *PanelCtl) TakeDue(now time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.due(now) {
		return false
	}
	c.inflight = now
	return true
}
