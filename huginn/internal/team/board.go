package team

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/veridit/hug/internal/cond"
)

// srnb1s: a member that waits does not read the board again and again. Once
// per beat the watcher asks BoardStamp for a cheap look at the board (no task
// is read, no git started); the passes read the board only when the stamp
// changed since their last read.

// BoardStamp is a short string that changes whenever the board of the
// member's folder dir changes. hug sets it (huginn/run/team.go); nil, or an
// error: the passes read the board on every poll, as before.
var BoardStamp func(name, dir string) (string, error)

// ReviewRecheck is how long the review pass goes without reading an unchanged
// board: a reminder comes due by the clock (task.ReviewRemindEvery), not by a
// write.
const ReviewRecheck = 10 * time.Minute

// boardMemo is what the watcher last read from the board, with the stamp the
// board had just before it was read (a write after the stamp changes it
// again, so a read is never trusted longer than the board stays as it was).
type boardMemo struct {
	tick  int    // the watcher's tick of the stamp below
	stamp string // this tick's stamp
	ok    bool   // the stamp could be taken

	waits     []CIWait
	waitsAt   string
	waitsKnow bool

	rows      []byte
	rowsAt    string
	rowsKnow  bool
	rowsWorld bool // a row has a wait that ends without a write

	reviewAt   string
	reviewTime time.Time
	reviewKnow bool
}

// stamp is the board's stamp, taken once per tick however many passes ask.
func (w *watcher) stamp() (string, bool) {
	m := &w.board
	if m.tick == w.tick && w.tick != 0 {
		return m.stamp, m.ok
	}
	m.tick, m.stamp, m.ok = w.tick, "", false
	if BoardStamp != nil {
		if s, err := BoardStamp(w.c.Name, w.c.Cwd); err == nil {
			m.stamp, m.ok = s, true
		}
	}
	return m.stamp, m.ok
}

// ciWaits is CIWaits, read again only when the board changed.
func (w *watcher) ciWaits() ([]CIWait, error) {
	m := &w.board
	s, ok := w.stamp()
	if ok && m.waitsKnow && m.waitsAt == s {
		return m.waits, nil
	}
	waits, err := CIWaits(w.c.Name, w.c.Cwd)
	if err != nil {
		m.waitsKnow = false
		return nil, err
	}
	m.waits, m.waitsAt, m.waitsKnow = waits, s, ok
	return waits, nil
}

// doingRows is DoingRows, read again when the board changed or a row waits
// on something a write does not end (a branch, a tag, the machine's load).
func (w *watcher) doingRows() ([]byte, error) {
	m := &w.board
	s, ok := w.stamp()
	if ok && m.rowsKnow && m.rowsAt == s && !m.rowsWorld {
		return m.rows, nil
	}
	rows, err := DoingRows(w.c.Name, w.c.Cwd)
	if err != nil {
		m.rowsKnow = false
		return nil, err
	}
	m.rows, m.rowsAt, m.rowsKnow, m.rowsWorld = rows, s, ok, worldWaits(rows)
	return rows, nil
}

// worldWaits reports whether a row of rows has a wait that is not a CI run
// (whose end the CI pass tells from gh): a date, a branch, a tag, the
// machine's load, or one hug cannot parse. Any of them can end with nothing
// written to the board, so such rows are read again every LivePoll; the date
// in a row's waiting.until is judged by the clock on the cached row.
func worldWaits(rows []byte) bool {
	for _, line := range strings.Split(string(rows), "\n") {
		var row liveRow
		if json.Unmarshal([]byte(line), &row) != nil {
			continue
		}
		for _, wt := range row.Waits {
			if cd, err := cond.Parse(wt.Text); err != nil || cd.Kind != cond.CI {
				return true
			}
		}
	}
	return false
}

// reviewsQuiet reports whether the review pass may skip its read: the board
// is as it was at the last read, and that was under ReviewRecheck ago.
func (w *watcher) reviewsQuiet(now time.Time) bool {
	m := &w.board
	s, ok := w.stamp()
	return ok && m.reviewKnow && m.reviewAt == s && now.Sub(m.reviewTime) < ReviewRecheck
}
