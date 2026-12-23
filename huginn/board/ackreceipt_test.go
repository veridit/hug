package board_test

import (
	"testing"

	"github.com/veridit/hug/huginn/board"
	"github.com/veridit/hug/huginn/internal/task"
)

// xgnv9c: an item the session acknowledged is in its transcript, whether or
// not a "delivered to" line came first (the receipt's To is set only by a
// delivery line). The cue must not say it to that session again.
func TestAcknowledgedOnlyIsReached(t *testing.T) {
	ack := task.Receipt{State: task.ReceiptAcknowledged, By: "crab", At: "2026-11-20T11:34", Got: "crab"}
	if !board.DeliveredTo(task.Request{Receipt: ack}, "crab") {
		t.Error("request acknowledged by crab, no delivery line: said to crab again")
	}
	if !board.ReviewDeliveredTo(&task.Item{Kind: "review", N: 1, Receipt: ack}, "crab") {
		t.Error("review acknowledged by crab, no delivery line: said to crab again")
	}
	if !board.OutcomeDeliveredTo(&task.Outcome{N: 1, Receipt: &ack}, "crab") {
		t.Error("outcome acknowledged by crab, no delivery line: said to crab again")
	}
	// Another session's acknowledgement is not this one's.
	if board.DeliveredTo(task.Request{Receipt: ack}, "iwazaru") || board.OutcomeDeliveredTo(&task.Outcome{N: 1, Receipt: &ack}, "iwazaru") || board.ReviewDeliveredTo(&task.Item{Receipt: ack}, "iwazaru") {
		t.Error("crab's acknowledgement reached iwazaru")
	}
	// Pending with nothing sent: not reached.
	pend := task.Receipt{State: task.ReceiptPending}
	if board.DeliveredTo(task.Request{Receipt: pend}, "crab") || board.OutcomeDeliveredTo(&task.Outcome{N: 1, Receipt: &pend}, "crab") {
		t.Error("pending item counted as reached")
	}
}
