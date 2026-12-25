package team

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	hugtask "github.com/veridit/hug/huginn/internal/task"
)

// 9er4ew: the foreman's start message leads to the last foreman's handover.
// Table of cases:
//  1 a handover by the coordinator: the start names its task and says to read
//    the notes after it; the read line is written once pig is started
//  2 the same board started again: nothing is named
//  3 a newer handover: named again
//  4 a start that fails before the session exists writes no read line
//  5 another person's handover, and a note after the handover, change nothing
//  6 no handover: the start message is today's

type foremanHandoverRig struct {
	r     *rig
	store *hugtask.Store
	reads []string
}

func newForemanHandoverRig(t *testing.T) *foremanHandoverRig {
	t.Helper()
	r := newRig(t)
	repo := foremanRepo(t, r, foremanToml)
	h := &foremanHandoverRig{r: r, store: &hugtask.Store{Root: filepath.Join(repo, ".hug", "tasks"), DepsMode: "warn"}}
	old := MarkHandoverRead
	t.Cleanup(func() { MarkHandoverRead = old })
	MarkHandoverRead = func(name, dir, task string) error {
		h.reads = append(h.reads, task)
		_, err := h.store.MarkHandoverRead(task, name)
		return err
	}
	return h
}

func (h *foremanHandoverRig) task(t *testing.T, title string) string {
	t.Helper()
	res, err := h.store.New(hugtask.NewOptions{Title: title, Goal: "g", Acceptance: []string{"a"}})
	if err != nil {
		t.Fatal(err)
	}
	return res.Task.ID
}

func (h *foremanHandoverRig) start(t *testing.T) string {
	t.Helper()
	n := len(h.r.exec)
	if err := h.r.c.Run("foreman"); err != nil || len(h.r.exec) != n+1 {
		t.Fatalf("start: err %v, forks %d -> %d", err, n, len(h.r.exec))
	}
	e := h.r.exec[n]
	return e[len(e)-1]
}

// at makes History stamps of the h:m of 2026-12-25 (sleeping is not allowed).
func at(t *testing.T, hm string) {
	t.Helper()
	old := hugtask.Now
	t.Cleanup(func() { hugtask.Now = old })
	v, err := time.ParseInLocation("2006-01-02T15:04", "2026-12-25T"+hm, time.Local)
	if err != nil {
		t.Fatal(err)
	}
	hugtask.Now = func() time.Time { return v }
}

func TestForemanStartNamesTheCoordinatorsHandoverOnceAndWritesTheReadLine(t *testing.T) {
	h := newForemanHandoverRig(t)
	id := h.task(t, "the one")
	other := h.task(t, "other")
	// 6: no handover: today's message.
	if msg := h.start(t); msg != foremanStart {
		t.Fatalf("no handover, message changed:\n%s", msg)
	}
	if len(h.reads) != 0 {
		t.Fatalf("read line written with nothing to read: %v", h.reads)
	}
	// 5: another person's handover, and a note, name nothing.
	at(t, "09:00")
	h.store.NoteHandover(other, "handover: wren's", "wren")
	h.store.Note(other, "a note")
	if msg := h.start(t); msg != foremanStart {
		t.Fatalf("wren's handover named:\n%s", msg)
	}
	// 1: the coordinator's.
	at(t, "10:00")
	h.store.NoteHandover(id, "handover: crab's", "crab")
	at(t, "10:10")
	h.store.Note(id, "later: what changed since")
	msg := h.start(t)
	if !strings.HasPrefix(msg, foremanStart) && !strings.Contains(msg, "hug task show "+id) {
		t.Fatalf("handover not named:\n%s", msg)
	}
	for _, want := range []string{id, "handover", "and the notes after it"} {
		if !strings.Contains(msg, want) {
			t.Errorf("start message lacks %q:\n%s", want, msg)
		}
	}
	if len(h.reads) != 1 || h.reads[0] != id {
		t.Fatalf("read lines %v, want [%s]", h.reads, id)
	}
	// 2: the second start is silent.
	at(t, "11:00")
	if msg := h.start(t); msg != foremanStart || len(h.reads) != 1 {
		t.Errorf("second start named it again (%d reads):\n%s", len(h.reads), msg)
	}
	// 3: a new handover is named again.
	at(t, "12:00")
	h.store.NoteHandover(other, "handover: crab's second", "crab")
	if msg := h.start(t); !strings.Contains(msg, other) || len(h.reads) != 2 {
		t.Errorf("new handover not named (%d reads):\n%s", len(h.reads), msg)
	}
}

func TestAFailedForemanStartLeavesTheHandoverUnread(t *testing.T) {
	h := newForemanHandoverRig(t)
	id := h.task(t, "the one")
	at(t, "10:00")
	h.store.NoteHandover(id, "handover: crab's", "crab")
	h.r.c.Env = append(h.r.c.Env, "FAKE_PIG_FAIL=1") // the base build fails: no session
	if err := h.r.c.Run("foreman"); err == nil {
		t.Fatal("the start should fail")
	}
	if len(h.reads) != 0 || len(h.r.exec) != 0 {
		t.Fatalf("failed start: reads %v, forks %d", h.reads, len(h.r.exec))
	}
	h.r.c.Env = h.r.c.Env[:len(h.r.c.Env)-1]
	if msg := h.start(t); !strings.Contains(msg, id) {
		t.Errorf("after the failed start the handover is not named:\n%s", msg)
	}
}
