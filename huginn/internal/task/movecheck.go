package task

import (
	"fmt"
	"strconv"
	"strings"
)

// MoveCheck moves acceptance check n of ref to place to (sz4vk6). expect is
// the start of check n's text as the caller saw it: two people may write at
// once, and a number alone can point at another check by now, so a move
// whose expect is not the start of check n's text is refused and writes
// nothing. The tick or strike goes with the check. What names a check by
// number and is live follows it in the same write: the open questions and
// the asked_check and waiting_ask_check fields. Notes and History written
// before stay as they were; one History line says what moved.
func (s *Store) MoveCheck(ref string, n, to int, expect string) (Result, error) {
	d, _, e := s.load(ref)
	if e != nil {
		return Result{}, e
	}
	before := string(d.Bytes())
	if e = d.MoveCheck(n, to, expect, s.Actor); e != nil {
		return Result{}, e
	}
	return s.finish(d, before != string(d.Bytes()))
}

// MoveCheck is Store.MoveCheck on a document; who is named in History.
func (d *Document) MoveCheck(n, to int, expect, who string) error {
	items := d.Task.Acceptance
	show := "hug task show " + d.Task.ID
	if n < 1 || n > len(items) {
		return &Error{Kind: "acceptance-index", ID: d.Task.ID, Value: fmt.Sprintf("check %d: %s has %d checks", n, d.Task.ID, len(items)), Fix: show}
	}
	if to < 1 || to > len(items) {
		return &Error{Kind: "acceptance-index", ID: d.Task.ID, Value: fmt.Sprintf("to %d: %s has %d checks", to, d.Task.ID, len(items)), Fix: show}
	}
	expect = strings.TrimSpace(expect)
	if expect == "" {
		return &Error{Kind: "no-expect", ID: d.Task.ID, Value: fmt.Sprintf("moving check %d needs the start of its text, as you saw it, so a check that changed is not moved by its number", n), Fix: fmt.Sprintf("hug task set %s --move-check %d --to %d --expect %s", d.Task.ID, n, to, shellQuote(oneLineShort(items[n-1].Text, 30)))}
	}
	if txt := items[n-1].Text; !strings.HasPrefix(txt, expect) && !strings.HasPrefix(promotedInner(txt), expect) {
		return &Error{Kind: "check-changed", ID: d.Task.ID, Value: fmt.Sprintf("check %d now reads %q, not %q", n, oneLineShort(items[n-1].Text, 60), expect), Fix: show}
	}
	if n == to {
		return nil
	}
	// Each check is a block: its "- [ ]" line and the lines that continue it,
	// up to the next check or the end of the section (the blank lines that
	// end the section stay at the end). The blocks swap places whole.
	sec, ok := d.sections["Acceptance"]
	if !ok {
		return &Error{Kind: "broken-file", ID: d.Task.ID, Fix: "hug task lint " + d.Task.ID}
	}
	end := sec[1]
	for end > items[len(items)-1].Line && strings.TrimSpace(d.lines[end-1]) == "" {
		end--
	}
	blocks := make([][]string, len(items))
	for i, it := range items {
		stop := end
		if i+1 < len(items) {
			stop = items[i+1].Line - 1
		}
		blocks[i] = append([]string(nil), d.lines[it.Line-1:stop]...)
	}
	// The file may end inside the last check with no newline: every block
	// ends with one while they move, and the new last block loses it again.
	noEOL := !strings.HasSuffix(blocks[len(blocks)-1][len(blocks[len(blocks)-1])-1], "\n")
	if noEOL {
		last := blocks[len(blocks)-1]
		last[len(last)-1] += d.newline
	}
	order := make([]int, len(items))
	for i := range order {
		order[i] = i
	}
	moved := order[n-1]
	order = append(order[:n-1], order[n:]...)
	order = append(order[:to-1], append([]int{moved}, order[to-1:]...)...)
	var rebuilt []string
	for _, from := range order {
		rebuilt = append(rebuilt, blocks[from]...)
	}
	if noEOL {
		rebuilt[len(rebuilt)-1] = strings.TrimSuffix(strings.TrimSuffix(rebuilt[len(rebuilt)-1], "\n"), "\r")
	}
	first := items[0].Line - 1
	lines := append([]string(nil), d.lines[:first]...)
	lines = append(lines, rebuilt...)
	lines = append(lines, d.lines[end:]...)
	d.replace(lines)
	// follow maps a check's old number to its new one.
	follow := func(old int) int {
		switch {
		case old == n:
			return to
		case n < to && old > n && old <= to:
			return old - 1
		case n > to && old >= to && old < n:
			return old + 1
		}
		return old
	}
	if e := d.renumberQuestions(follow); e != nil {
		return e
	}
	for _, k := range []string{"asked_check", "waiting_ask_check"} {
		if c, e := strconv.Atoi(strings.TrimSpace(d.Task.Fields[k])); e == nil && follow(c) != c {
			if e := d.SetField(k, strconv.Itoa(follow(c))); e != nil {
				return e
			}
		}
	}
	lo, hi := to, n-1 // moved up: checks to..n-1 are now to+1..n
	if n < to {
		lo, hi = n+1, to // moved down: n+1..to are now n..to-1
	}
	shift := ""
	if lo == hi {
		shift = fmt.Sprintf("check %d is now %d", lo, follow(lo))
	} else {
		shift = fmt.Sprintf("checks %d-%d are now %d-%d", lo, hi, follow(lo), follow(hi))
	}
	d.History(fmt.Sprintf("%s moved check %d to %d by %s: %q (%s; notes before this line name the old numbers)", stamp(), n, to, strings.TrimSpace(who), oneLineShort(items[n-1].Text, 60), shift))
	return nil
}

// checkToken is the "(check N" opening a question head's meta, or "check N"
// after another part: both are written with check first (questionHeadAt).
var checkToken = lazy(`\(check \d+([,)])`)

// renumberQuestions rewrites "check N" in the head of every open question.
// A question that was answered or withdrawn is record and stays.
func (d *Document) renumberQuestions(follow func(int) int) error {
	sec, ok := d.sections[QuestionsSection]
	if !ok {
		return nil
	}
	open := map[int]AskedQuestion{}
	for _, q := range d.Task.Questions {
		if q.Open() && q.Check > 0 && follow(q.Check) != q.Check {
			open[q.N] = q
		}
	}
	if len(open) == 0 {
		return nil
	}
	lines := append([]string(nil), d.lines...)
	for i := sec[0] + 1; i < sec[1]; i++ {
		raw := strings.TrimRight(lines[i], "\r\n")
		m := questionHead().FindStringSubmatch(raw)
		if m == nil {
			continue
		}
		num, _ := strconv.Atoi(m[2])
		q, ok := open[num]
		if !ok {
			continue
		}
		nl := lines[i][len(raw):]
		// Only the check token changes: a place or show in the head stays.
		head := checkToken().ReplaceAllString(raw, "(check "+strconv.Itoa(follow(q.Check))+"$1")
		lines[i] = head + nl
	}
	d.replace(lines)
	return nil
}

// OneLineShort is a text on one line, cut to n characters.
func OneLineShort(s string, n int) string { return oneLineShort(s, n) }

// promotedInner is the text inside what hug task promote wrote ("done when
// task:X is done (TEXT)"), so a check promoted since it was shown is still
// the one that was meant; other text comes back as it is.
func promotedInner(s string) string {
	if i := strings.Index(s, " is done ("); i > 0 && strings.HasSuffix(s, ")") {
		return s[i+len(" is done (") : len(s)-1]
	}
	return s
}
