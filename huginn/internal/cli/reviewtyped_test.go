package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

// 33yvtg step B: a typed hug task review ID --by NAME reaches NAME as the
// tick of the last check does: the same Deliver, the same receipt.

func TestATypedReviewIsDeliveredToItsReviewer(t *testing.T) {
	t.Parallel()
	jc := newFakeJcode(t)
	lion := jc.session(t, "lion", 2000, true)
	a, id := reviewBoard(t, jc)
	r := execute(t, a, "review", id, "--by", "lion", "--as", "wolf")
	if r["review_receipt"] != "pending, delivered to lion ("+lion+")" {
		t.Fatalf("review receipt %v", r["review_receipt"])
	}
	msgs := jc.messages()
	if len(msgs) != 1 {
		t.Fatalf("daemon got %d messages, want 1: %q", len(msgs), msgs)
	}
	sid, msg, _ := strings.Cut(msgs[0], "\x00")
	board := realPath(t, a.Cwd)
	want := "hug: wolf asks you to review " + id + " (Review by itself) on board " + filepath.Base(board) + " (" + board + "): it is in review by you. Read it (hug task show " + id + "), then answer: hug task answer " + id + ` "looks right" (or what to change) [hug ` + id + " review 1 "
	if sid != lion || !strings.HasPrefix(msg, want) || strings.Contains(msg, "\n") {
		t.Fatalf("message to %s:\n%s\nwant one line starting\n%s", sid, msg, want)
	}
	if f := taskFile(t, a, id); !strings.Contains(f, " review 1 delivered to lion ("+lion+")") {
		t.Fatalf("History lacks the delivery:\n%s", f)
	}
	// The same command again changes nothing and sends nothing.
	execute(t, a, "review", id, "--by", "lion", "--as", "wolf")
	if n := len(jc.messages()); n != 1 {
		t.Fatalf("a repeated review sent %d messages", n)
	}
}

func TestATypedReviewByTheReviewerItselfSendsNothing(t *testing.T) {
	t.Parallel()
	jc := newFakeJcode(t)
	jc.session(t, "lion", 2000, true)
	a, id := reviewBoard(t, jc)
	r := execute(t, a, "review", id, "--by", "lion", "--as", "lion")
	if _, ok := r["review_receipt"]; ok || len(jc.messages()) != 0 {
		t.Fatalf("a reviewer who typed it was sent it: %v %q", r["review_receipt"], jc.messages())
	}
}

func TestATypedReviewOfAParkedTaskIsDelivered(t *testing.T) {
	t.Parallel()
	jc := newFakeJcode(t)
	lion := jc.session(t, "lion", 2000, true)
	a, id := reviewBoard(t, jc)
	execute(t, a, "wait", id, "CI run 9", "--as", "wolf")
	r := execute(t, a, "review", id, "--by", "lion", "--as", "wolf")
	if r["review_receipt"] != "pending, delivered to lion ("+lion+")" {
		t.Fatalf("review receipt %v", r["review_receipt"])
	}
	if f := taskFile(t, a, id); !strings.Contains(f, "(review, parked)") || !strings.Contains(f, " review 1 delivered to lion") {
		t.Fatalf("History of a parked review:\n%s", f)
	}
	// A second review of the parked task, after the answer, is review 2.
	execute(t, a, "answer", id, "looks right", "--as", "lion")
	execute(t, a, "review", id, "--by", "lion", "--as", "wolf")
	if f := taskFile(t, a, id); !strings.Contains(f, " review 2 delivered to lion") {
		t.Fatalf("the second parked review is not review 2:\n%s", f)
	}
}
