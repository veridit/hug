package tui

import (
	"strings"
	"sync"

	tea "github.com/charmbracelet/bubbletea"
)

// 109bj2: a delivery asks git about every session folder and writes a commit,
// seconds on a big board. It runs as a command, off the UI thread: what was
// written is shown at once; the receipt is shown when it comes.

// delivery is one write handed to the coordinator: the task, what kind of
// write, who wrote it, and what the message line said when it was started.
type delivery struct {
	id, kind, by string
	path         string // the task's file when it was written
	message      string // the message line right after the write
	movedTo      string
	commit       *commitJob // the write's commit: the delivery starts after it (zg8hme)
}

// deliveredMsg says a delivery ended: its receipt or its error, and the
// board as it is after the receipt was written.
type deliveredMsg struct {
	delivery
	receipt string
	err     error
	gen     int      // the model's generation when the delivery began
	sn      snapshot // the board after it
}

// deliveries are the deliveries a step has asked for; afterUpdate starts them.
type deliveryQueue struct {
	wg      sync.WaitGroup // Run waits on it before it returns (the reader quit)
	pending []delivery
	// started are the commands of the ones the last afterUpdate started (a
	// test takes their results).
	started []tea.Cmd
}

// startDelivery runs d in a goroutine of its own, counted from now: the
// program may quit without ever running the command it returns (bubbletea
// drops commands once it quits), and Run still waits for the delivery. The
// command only waits for the result.
func (m model) startDelivery(d delivery) tea.Cmd {
	q, deliver, s, loads, closes, lint, gen := m.deliveries, m.opts.Deliver, m.store, m.loads, m.closes, m.opts.Lint, m.gen
	result := make(chan deliveredMsg, 1)
	q.wg.Add(1)
	go func() {
		defer q.wg.Done()
		if d.commit != nil {
			// An agent is never told of an answer git does not have.
			<-d.commit.done
			if d.commit.err != nil {
				result <- deliveredMsg{delivery: d, gen: gen, sn: loadSnapshot(s, loads, closes, lint)}
				return
			}
		}
		receipt, err := deliver(d.id, d.kind, d.by)
		result <- deliveredMsg{delivery: d, receipt: receipt, err: err, gen: gen, sn: loadSnapshot(s, loads, closes, lint)}
	}()
	return func() tea.Msg { return <-result }
}

// waitDeliveries ends when every delivery started has ended.
func (m model) waitDeliveries() {
	if m.deliveries != nil {
		m.deliveries.wg.Wait()
	}
}

// applyDelivered shows a delivery's end: the receipt in the message line when
// the reader still reads the line the write left, an error whatever the
// reader reads, and the board with the receipt on its task, by id, wherever
// the reader moved.
func (m *model) applyDelivered(msg deliveredMsg) {
	switch {
	case msg.err != nil:
		m.message = msg.err.Error()
	case msg.receipt != "" && m.message == msg.message:
		if msg.movedTo != "" && strings.HasPrefix(msg.message, msg.movedTo) {
			// The receipt after the moved note (crab 20:07Z).
			m.message = msg.movedTo + " · " + msg.receipt + strings.TrimPrefix(msg.message, msg.movedTo)
		} else {
			m.message += ": " + msg.receipt
		}
	}
	switch {
	case msg.gen != m.gen || m.busy():
		m.stale = true // the screen changed meanwhile: a reload reads it again
	default:
		m.applyKeeping(msg.sn)
		m.refreshed = true
	}
}
