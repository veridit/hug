package task

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// The order an agent shows its open questions to a person in (s789h7).
// Every open question to a person holds a SLOT: the (time, task id,
// question number) of a question. A question starts in its own slot, so
// the order is oldest first, a tie in the minute going by task id, then
// number. Ordering questions permutes the slots those questions hold among
// themselves, so nobody else's question moves, and writes the slot a
// question now holds in its head line, "place STAMP ID#N":
//
//	- 2026-11-18T19:51 question 2 by nautilus to jhf (check 3, place 2026-11-18T19:50 abcdef#1):
//
// An older hug skips a part of the parens it does not know, so it reads
// the file as before, in time order. The time asked, the text and the
// number are never written.

// Slot is a place in the order of the questions to a person.
type Slot struct {
	At  time.Time
	Ok  bool   // At is a time that reads
	Raw string // the stamp as written
	ID  string // the task of the question the slot first belonged to
	N   int    // that question's number
}

var placePart = regexp.MustCompile(`^(\S+) (\S+)#(\d+)$`)

// ParseStamp reads a stamp as hug writes it: UTC with a Z, RFC 3339, or
// local to the minute.
func ParseStamp(stamp string) (time.Time, bool) {
	stamp = strings.Trim(strings.TrimSpace(stamp), `"'`)
	for _, layout := range []string{"2006-01-02T15:04:05Z", time.RFC3339, "2006-01-02T15:04"} {
		loc := time.Local
		if strings.HasSuffix(stamp, "Z") || strings.Contains(stamp, "+") {
			loc = time.UTC
		}
		if at, e := time.ParseInLocation(layout, stamp, loc); e == nil {
			return at, true
		}
	}
	return time.Time{}, false
}

// SlotFrom is the slot question n of task id holds: the place written on
// it when it reads, else its own (asked at at).
func SlotFrom(id, at, place string, n int) Slot {
	if m := placePart.FindStringSubmatch(strings.TrimSpace(place)); m != nil {
		k, _ := strconv.Atoi(m[3])
		return newSlot(m[1], m[2], k)
	}
	return newSlot(at, id, n)
}

func newSlot(stamp, id string, n int) Slot {
	t, ok := ParseStamp(stamp)
	return Slot{At: t, Ok: ok, Raw: strings.TrimSpace(stamp), ID: id, N: n}
}

// Text is the slot as a place part's value.
func (a Slot) Text() string { return a.Raw + " " + a.ID + "#" + strconv.Itoa(a.N) }

// Before says whether a comes before b: by time (a stamp that does not
// read after every one that does), then task id, then number.
func (a Slot) Before(b Slot) bool {
	switch {
	case a.Ok && b.Ok:
		if !a.At.Equal(b.At) {
			return a.At.Before(b.At)
		}
	case a.Ok != b.Ok:
		return a.Ok
	case a.Raw != b.Raw:
		return a.Raw < b.Raw
	}
	if a.ID != b.ID {
		return a.ID < b.ID
	}
	return a.N < b.N
}

// SlotOf is the slot question q of task id holds.
func SlotOf(id string, q AskedQuestion) Slot { return SlotFrom(id, q.At, q.Place, q.N) }

// QuestionRef names open questions of one task: question N, or every open
// question to the person when N is 0 (s789h7).
type QuestionRef struct {
	ID string
	N  int
}

type heldQuestion struct {
	id   string
	q    AskedQuestion
	slot Slot
}

// openTo are the open questions to who on ts, in order.
func openTo(ts []Task, who string) []heldQuestion {
	var out []heldQuestion
	for _, t := range ts {
		if t.State != "todo" && t.State != "doing" {
			continue
		}
		for _, q := range OpenQuestions(t) {
			if SameName(q.To, who) {
				out = append(out, heldQuestion{t.ID, q, SlotOf(t.ID, q)})
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].slot.Before(out[j].slot) })
	return out
}

// topSlots are k slots before every open question to who, in order: a
// second apart, counted back from the earliest one.
func topSlots(all []heldQuestion, k int, owners []heldQuestion) []Slot {
	first := Now().UTC()
	for _, h := range all {
		if h.slot.Ok && h.slot.At.Before(first) {
			first = h.slot.At
		}
	}
	out := make([]Slot, k)
	for i := range out {
		at := first.Add(-time.Duration(k-i) * time.Second).UTC()
		out[i] = newSlot(at.Format("2006-01-02T15:04:05Z"), owners[i].id, owners[i].q.N)
	}
	return out
}

func orderRefused(id, why string, to string) error {
	return &Error{Kind: "order refused", ID: id, Value: why, Fix: "hug task ls --asked --to " + to}
}

// OrderQuestions permutes the open questions refs name, all to to, among
// the places those questions hold now; nobody else's question moves. With
// top they go before every other open question to to (s789h7).
func (s *Store) OrderQuestions(to string, refs []QuestionRef, top bool) (Result, error) {
	to = strings.TrimSpace(to)
	if to == "" || len(refs) == 0 {
		return Result{}, &Error{Kind: "order refused", Value: "name whose questions and which, as ID#N", Fix: "hug task ask order --to NAME ID#N ID#N"}
	}
	ts, e := s.Tasks()
	if e != nil {
		return Result{}, e
	}
	all := openTo(ts, to)
	var named []heldQuestion
	seen := map[string]bool{}
	for _, r := range refs {
		t, e := Resolve(ts, r.ID)
		if e != nil {
			return Result{}, e
		}
		var hit []heldQuestion
		for _, h := range all {
			if h.id == t.ID && (r.N == 0 || h.q.N == r.N) {
				hit = append(hit, h)
			}
		}
		if len(hit) == 0 {
			what := "no open question to " + to
			if r.N > 0 {
				what = "question " + strconv.Itoa(r.N) + " is not open or not to " + to
			}
			return Result{}, orderRefused(t.ID, what, to)
		}
		for _, h := range hit {
			key := h.id + "#" + strconv.Itoa(h.q.N)
			if seen[key] {
				return Result{}, orderRefused(t.ID, key+" is named twice", to)
			}
			seen[key] = true
			named = append(named, h)
		}
	}
	var slots []Slot
	if top {
		slots = topSlots(all, len(named), named)
	} else {
		for _, h := range named {
			slots = append(slots, h.slot)
		}
		sort.SliceStable(slots, func(i, j int) bool { return slots[i].Before(slots[j]) })
	}
	var first Result
	touched := map[string]bool{}
	for i, h := range named {
		d, _, e := s.load(h.id)
		if e != nil {
			return Result{}, e
		}
		place := slots[i].Text()
		if own := newSlot(h.q.At, h.id, h.q.N); place == own.Text() {
			place = ""
		}
		if h.q.Place == place {
			continue
		}
		if e := d.setQuestionPlace(h.q.N, place); e != nil {
			return Result{}, e
		}
		if top {
			d.History(stamp() + " moved question " + strconv.Itoa(h.q.N) + " for " + to + " to the top")
		}
		r, e := s.finish(d, true)
		if e != nil {
			return Result{}, e
		}
		if !touched[h.id] && len(touched) == 0 {
			first = r
		}
		touched[h.id] = true
	}
	if len(touched) == 0 {
		t, _ := Resolve(ts, named[0].id)
		return Result{Task: t, Next: hint(t)}, nil
	}
	first.Changed = true
	return first, nil
}

// setQuestionPlace writes (or, with "", removes) the place part of
// question n's head line.
func (d *Document) setQuestionPlace(n int, place string) error {
	sec, ok := d.sections[QuestionsSection]
	if !ok {
		return &Error{Kind: "broken-file", ID: d.Task.ID, Fix: "hug task lint " + d.Task.ID}
	}
	lines := append([]string(nil), d.lines...)
	for i := sec[0] + 1; i < sec[1]; i++ {
		m := questionHead.FindStringSubmatch(strings.TrimRight(lines[i], "\r\n"))
		if m == nil || m[2] != strconv.Itoa(n) {
			continue
		}
		var parts []string
		for _, p := range strings.Split(m[5], ", ") {
			if p != "" && !strings.HasPrefix(p, "place ") {
				parts = append(parts, p)
			}
		}
		if place != "" {
			parts = append(parts, "place "+place)
		}
		head := fmt.Sprintf("- %s question %d by %s to %s", m[1], n, m[3], m[4])
		if len(parts) > 0 {
			head += " (" + strings.Join(parts, ", ") + ")"
		}
		lines[i] = head + ":" + d.newline
		d.replace(lines)
		return nil
	}
	return &Error{Kind: "broken-file", ID: d.Task.ID, Fix: "hug task lint " + d.Task.ID}
}
