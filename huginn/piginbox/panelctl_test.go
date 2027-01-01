package piginbox

import (
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)

func coordRead(rows ...Row) PanelRead {
	return PanelRead{CoordOK: true, IsCoord: true, RowsOK: true, Rows: rows}
}

// 1 of crab's review: live only while the overlay runs. One mount at a time;
// when Custom returns, the next draw mounts again, and the widgets are hidden
// only from the first Render until the overlay ends.
func TestPanelCtlMountsOnceAndAgainAfterTheOverlayEnded(t *testing.T) {
	var c PanelCtl
	if d := c.Apply(t0, coordRead(Row{Name: "panda"})); !d.Mount {
		t.Fatal("the first draw of a coordinator must mount the panel")
	}
	if c.HidesWidgets() {
		t.Fatal("the widgets must stay until the panel has drawn (Render)")
	}
	if d := c.Apply(t0.Add(time.Second), coordRead(Row{Name: "panda"})); d.Mount {
		t.Fatal("a second mount while the first runs")
	}
	c.Rendered()
	if !c.HidesWidgets() {
		t.Fatal("once the panel has drawn it replaces the widgets")
	}
	c.Ended(t0.Add(2*time.Second), time.Minute) // Custom returned: no UI yet, an error, the overlay ended
	if c.HidesWidgets() {
		t.Fatal("the widgets must come back when the panel ended")
	}
	if !c.Due(t0.Add(2*time.Second + 5*time.Second)) {
		t.Fatal("after an ended overlay a draw is due in 5 s, to mount it again")
	}
	if d := c.Apply(t0.Add(8*time.Second), coordRead(Row{Name: "panda"})); !d.Mount {
		t.Fatal("the next draw after the overlay ended must mount again")
	}
}

// 2: a read that fails is not an empty team: keep what was shown, read again
// in 5 s (at most 12 times in a row).
func TestPanelCtlFailedReadsKeepWhatWasShown(t *testing.T) {
	var c PanelCtl
	c.Apply(t0, coordRead(Row{Name: "panda"}))
	c.Rendered()
	// coordinator read failed
	if d := c.Apply(t0.Add(time.Minute), PanelRead{}); d.Mount || d.Unmount {
		t.Fatalf("a failed coordinator read changed the overlay: %+v", d)
	}
	if !c.Coordinator() || !c.HidesWidgets() || len(c.Rows()) != 1 {
		t.Fatalf("a failed coordinator read dropped the panel: coord %v hides %v rows %v", c.Coordinator(), c.HidesWidgets(), c.Rows())
	}
	if c.Due(t0.Add(time.Minute+4*time.Second)) || !c.Due(t0.Add(time.Minute+5*time.Second)) {
		t.Fatal("the retry is due at 5 s, not before")
	}
	// rows read failed (coordinator answered yes)
	c.Apply(t0.Add(2*time.Minute), PanelRead{CoordOK: true, IsCoord: true})
	if len(c.Rows()) != 1 || !c.HidesWidgets() {
		t.Fatalf("a failed rows read emptied the panel: %v", c.Rows())
	}
	if !c.Due(t0.Add(2*time.Minute + 5*time.Second)) {
		t.Fatal("a failed rows read is read again in 5 s")
	}
	// success clears the retry and replaces the rows
	c.Apply(t0.Add(3*time.Minute), coordRead(Row{Name: "wren"}, Row{Name: "sheep"}))
	if len(c.Rows()) != 2 || c.Due(t0.Add(3*time.Minute+5*time.Second)) {
		t.Fatalf("a good read must replace the rows and end the retry: %v", c.Rows())
	}
	// bounded: 12 failures in a row, then it waits for the next event
	now := t0.Add(4 * time.Minute)
	for i := 0; i < 13; i++ {
		now = now.Add(time.Second)
		c.Apply(now, PanelRead{})
		if i < 11 && !c.Due(now.Add(5*time.Second)) {
			t.Fatalf("failure %d: no retry due in 5 s", i+1)
		}
	}
	if c.Due(now.Add(5 * time.Second)) {
		t.Fatal("still retrying after 12 failures in a row")
	}
}

// 3: no longer the coordinator: the panel ends, the widgets come back.
func TestPanelCtlNoLongerCoordinatorEndsThePanel(t *testing.T) {
	var c PanelCtl
	c.Apply(t0, coordRead(Row{Name: "panda"}))
	c.Rendered()
	d := c.Apply(t0.Add(time.Minute), PanelRead{CoordOK: true, IsCoord: false})
	if !d.Unmount {
		t.Fatal("a session that is no longer the coordinator must end its panel")
	}
	if c.Coordinator() || c.Rows() != nil {
		t.Fatalf("still coordinator %v rows %v", c.Coordinator(), c.Rows())
	}
	c.Ended(t0.Add(time.Minute), time.Minute) // Hide returned
	if c.HidesWidgets() {
		t.Fatal("the widgets must be back")
	}
	if d := c.Apply(t0.Add(2*time.Minute), PanelRead{CoordOK: true}); d.Mount {
		t.Fatal("a non-coordinator mounted a panel")
	}
}

// 4: the rows are read again when F2 opens the panel and every 60 s while it
// is up, never while a read is younger.
func TestPanelCtlReadsAgainOnOpenAndEvery60Seconds(t *testing.T) {
	var c PanelCtl
	c.Apply(t0, coordRead(Row{Name: "panda"}))
	if c.Due(t0.Add(59 * time.Second)) {
		t.Fatal("a read 59 s old is read again")
	}
	if !c.Due(t0.Add(60 * time.Second)) {
		t.Fatal("a read 60 s old is not read again")
	}
	c.Apply(t0.Add(60*time.Second), coordRead(Row{Name: "panda"}))
	if c.Due(t0.Add(61 * time.Second)) {
		t.Fatal("due again right after a read")
	}
	var other PanelCtl // not a coordinator: nothing is due
	other.Apply(t0, PanelRead{CoordOK: true})
	if other.Due(t0.Add(time.Hour)) {
		t.Fatal("a session that is not the coordinator reads every minute")
	}
}

// Custom that returns at once every time (no UI) is not tried in a loop: after
// three quick ends nothing is mounted until /team-panel.
func TestPanelCtlGivesUpAfterThreeQuickEndsUntilTheCommand(t *testing.T) {
	var c PanelCtl
	now := t0
	for i := 0; i < 3; i++ {
		if d := c.Apply(now, coordRead(Row{Name: "panda"})); !d.Mount {
			t.Fatalf("try %d: no mount", i+1)
		}
		now = now.Add(time.Second)
		gave := c.Ended(now, time.Second)
		if gave != (i == 2) {
			t.Fatalf("try %d: gaveUp = %v", i+1, gave)
		}
		now = now.Add(5 * time.Second)
	}
	if d := c.Apply(now, coordRead(Row{Name: "panda"})); d.Mount {
		t.Fatal("mounted a fourth time")
	}
	c.Opened(now)
	if d := c.Apply(now, coordRead(Row{Name: "panda"})); !d.Mount {
		t.Fatal("/team-panel must try to mount again")
	}
}

// Review of bb55489: after F2 with hug failing, the loop asked for a read at
// every tick (300 reads in 300 s). F2's own read is one read, whatever it
// answers, and the failures are bounded as without F2.
func TestPanelCtlOneF2IsOneReadAndFailuresAreBounded(t *testing.T) {
	run := func(f2 bool) (reads int) {
		var c PanelCtl
		c.Apply(t0, coordRead(Row{Name: "panda"}))
		now := t0.Add(10 * time.Second)
		if f2 {
			c.Opened(now) // the handler's own read:
			reads++
			if c.Due(now) {
				t.Fatal("F2's read is under way, and a second one is due")
			}
			c.Apply(now, PanelRead{}) // hug fails
		}
		for s := 0; s < 300; s++ {
			now = now.Add(time.Second)
			if c.TakeDue(now) {
				reads++
				c.Apply(now, PanelRead{}) // hug fails
			}
		}
		return reads
	}
	without, with := run(false), run(true)
	if with > without+1 {
		t.Fatalf("300 s of failing reads: %d with F2, %d without; F2 may add its own one read", with, without)
	}
	if with > 12+300/60+1 {
		t.Fatalf("%d reads in 300 s of failures: not bounded", with)
	}
}

// A read that is under way is not asked for again, but one that never answers
// does not block the loop for ever.
func TestPanelCtlOneReadAtATime(t *testing.T) {
	var c PanelCtl
	c.Apply(t0, coordRead(Row{Name: "panda"}))
	if !c.TakeDue(t0.Add(60 * time.Second)) {
		t.Fatal("a minute-old read is not due")
	}
	if c.TakeDue(t0.Add(61 * time.Second)) {
		t.Fatal("a second read while the first is under way")
	}
	if !c.TakeDue(t0.Add(76 * time.Second)) {
		t.Fatal("a read that never answered blocks the loop for ever")
	}
	// an answer, even a failed one, ends the read: its retry is taken in 5 s
	var d PanelCtl
	d.Apply(t0, coordRead(Row{Name: "panda"}))
	d.TakeDue(t0.Add(60 * time.Second))
	d.Apply(t0.Add(60*time.Second), PanelRead{})
	if !d.TakeDue(t0.Add(65 * time.Second)) {
		t.Fatal("the retry after a failed read waited for the 15 s limit: Apply did not end the read")
	}
}
