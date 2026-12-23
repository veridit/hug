package task

import (
	"os"
	"strings"
	"testing"
)

// xgnv9c: one notion of "seen" for an answer, the receipt. q2adr8 and byj479
// are the real Histories (copied from hug/tasks): jhf answered for crab,
// the answer was delivered to crab and acknowledged by crab the same minute,
// the task closed. Crab never wrote on them afterwards, so no read line:
// the answer was announced again weeks later.

func fixture(t *testing.T, name string) *Document {
	t.Helper()
	b, e := os.ReadFile("testdata/" + name + ".md")
	if e != nil {
		t.Fatal(e)
	}
	return Parse(name+".md", b)
}

func TestAcknowledgedAnswerIsNotAnnounced(t *testing.T) {
	for _, id := range []string{"q2adr8", "byj479"} {
		d := fixture(t, id)
		if d.Task.State != "done" {
			t.Fatalf("%s: fixture state %q", id, d.Task.State)
		}
		if a := d.Task.Answer; a != nil {
			t.Fatalf("%s: unread answer %+v although answer 1 was acknowledged by crab and the task is done", id, a)
		}
		if AnswerFor(d.Task, "crab") {
			t.Fatalf("%s: AnswerFor crab", id)
		}
		// The History alone (the task not done): acknowledged is seen.
		if a := unseenAnswer(d.historyLines()); a != nil {
			t.Fatalf("%s: History alone gives unread answer %+v", id, a)
		}
	}
}

const ackHead = `- 2026-11-20T11:34 answered asked (check 6), by jhf, for crab (doing/asked -> doing/active):
  > q one
  first answer
`

func hist(lines ...string) []string {
	var out []string
	for _, l := range lines {
		for _, p := range strings.SplitAfter(l, "\n") {
			if p != "" {
				out = append(out, p)
			}
		}
	}
	return out
}

func TestDeliveredNotAcknowledgedIsAnnounced(t *testing.T) {
	h := hist(ackHead, "- 2026-11-20T11:34 answer 1 delivered to crab (session_crab_1)\n")
	if a := unseenAnswer(h); a == nil || a.Text != "first answer" {
		t.Fatalf("delivered only: %+v", a)
	}
	// Acknowledged by somebody else is not the asker's.
	h2 := append(append([]string{}, h...), "- 2026-11-20T11:35 answer 1 acknowledged by iwazaru\n")
	if a := unseenAnswer(h2); a == nil {
		t.Fatal("acknowledged by another name cleared the answer")
	}
	// Acknowledged by the asker: seen.
	h3 := append(append([]string{}, h...), "- 2026-11-20T11:35 answer 1 acknowledged by crab\n")
	if a := unseenAnswer(h3); a != nil {
		t.Fatalf("acknowledged by the asker still unseen: %+v", a)
	}
	// A later answer on the same task is news again; the receipt of the
	// first one does not cover it.
	h4 := append(append([]string{}, h3...), hist(strings.Replace(ackHead, "11:34", "12:00", 1), "")[0:3]...)
	h4[len(h4)-1] = "  second answer\n"
	a := unseenAnswer(h4)
	if a == nil || a.Text != "second answer" || a.n != 2 {
		t.Fatalf("later answer: %+v", a)
	}
	// Its acknowledgement is for answer 2 only: an ack line of answer 1 that
	// comes after answer 2 does not clear it.
	h5 := append(append([]string{}, h4...), "- 2026-11-20T12:01 answer 1 acknowledged by crab\n")
	if a := unseenAnswer(h5); a == nil || a.n != 2 {
		t.Fatalf("answer 1's ack cleared answer 2: %+v", a)
	}
	h6 := append(append([]string{}, h4...), "- 2026-11-20T12:01 answer 2 acknowledged by crab\n")
	if a := unseenAnswer(h6); a != nil {
		t.Fatalf("answer 2 acknowledged still unseen: %+v", a)
	}
}

// The coordinator still hears the outcome when the asker acknowledged first
// and acted afterwards (41hhgn check 11).
func TestOutcomeAfterAcknowledgement(t *testing.T) {
	h := hist(ackHead,
		"- 2026-11-20T11:34 answer 1 delivered to crab (session_crab_1)\n",
		"- 2026-11-20T11:34 answer 1 acknowledged by crab\n",
		"- 2026-11-20T12:10 crab read the answer: hug task note x \"did it\"\n")
	cur, o := readAnswers(h)
	if cur != nil {
		t.Fatalf("answer still unseen: %+v", cur)
	}
	if o == nil || o.For != "crab" || o.By != "jhf" || o.N != 1 || o.Text != `hug task note x "did it"` || o.Answer != "first answer" {
		t.Fatalf("outcome: %+v", o)
	}
	// markRead: an acknowledged answer is still the asker's to act on, so
	// the write that acts on it writes the read line with the outcome.
	d := fixture(t, "byj479")
	if !markRead(d, "crab", "hug task note byj479 \"x\"") {
		t.Fatal("markRead wrote no outcome for an acknowledged answer on a done task")
	}
	if h := strings.Join(d.historyLines(), ""); !strings.Contains(h, "crab read the answer: hug task note byj479") {
		t.Fatalf("History lacks the read line:\n%s", h)
	}
	_, o = readAnswers(d.historyLines())
	if o == nil || o.N != 1 {
		t.Fatalf("outcome after markRead: %+v", o)
	}
	// And it is told once: a second write adds no second read line.
	d2 := Parse("byj479.md", []byte(strings.Join(d.lines, "")))
	if markRead(d2, "crab", "again") {
		t.Fatal("second write wrote a second outcome")
	}
}

// A done or dropped task announces no answer to anybody, acknowledged or not.
func TestDoneTaskAnnouncesNoAnswer(t *testing.T) {
	d := fixture(t, "byj479")
	raw := strings.Join(d.lines, "")
	raw = strings.Replace(raw, "- 2026-11-20T09:53 answer 1 acknowledged by crab\n", "", 1)
	d2 := Parse("byj479.md", []byte(raw))
	if d2.Task.State != "done" || d2.Task.Answer != nil {
		t.Fatalf("done task, answer unacknowledged: state %q answer %+v", d2.Task.State, d2.Task.Answer)
	}
	if unseenAnswer(d2.historyLines()) == nil {
		t.Fatal("test is empty: the History alone must still hold the unseen answer")
	}
	dropped := Parse("byj479.md", []byte(strings.Replace(raw, `state: "done"`, `state: "dropped"`, 1)))
	if dropped.Task.State != "dropped" || dropped.Task.Answer != nil {
		t.Fatalf("dropped task: state %q answer %+v", dropped.Task.State, dropped.Task.Answer)
	}
	// The same History on a task still doing is announced (nobody acknowledged it).
	doing := Parse("byj479.md", []byte(strings.Replace(raw, `state: "done"`, `state: "doing"`, 1)))
	if doing.Task.State != "doing" || doing.Task.Answer == nil || doing.Task.Answer.For != "crab" {
		t.Fatalf("doing task, answer unacknowledged: state %q answer %+v", doing.Task.State, doing.Task.Answer)
	}
}
