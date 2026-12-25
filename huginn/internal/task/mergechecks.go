package task

import (
	"regexp"
	"strconv"
	"strings"
)

// alignChecks gives base, ours and theirs the same order of checks before
// the merge, when one side has moved a check (sz4vk6). mergeItems merges by
// number: a move on one side met a tick on the other would merge delta|alpha
// with "alpha ticked" as one check each, losing a check and the tick.
//
// Checks are matched by their text (the first line, without the box or the
// strike-through). Only when every check of base is found once on a side,
// the side has none fewer, and some side holds them in another order, the
// docs are reordered to the order of the side that moved; when both moved,
// the board's (theirs) wins and ours is kept in a note, as for any single
// value. Checks a side added stand after base's, in their own order. Two
// checks of one text are matched in the order they stand. What names a check
// by number follows it in every doc: the open questions' "check N" and
// asked_check, waiting_ask_check. If a text was edited on a side the match
// fails and nothing is reordered: the merge is then by number, as before.
func alignChecks(b, o, t *mergeDoc, keep func(string, []string, []string, bool)) {
	bl, ok1 := b.sections["Acceptance"]
	ol, ok2 := o.sections["Acceptance"]
	tl, ok3 := t.sections["Acceptance"]
	if !(ok1 && ok2 && ok3) {
		return
	}
	_, be := keyed(bl, isItem)
	_, oe := keyed(ol, isItem)
	_, te := keyed(tl, isItem)
	om, ook := matchChecks(be, oe)
	tm, tok := matchChecks(be, te)
	if !ook || !tok {
		return
	}
	omoved, tmoved := !increasing(om), !increasing(tm)
	if !omoved && !tmoved {
		return
	}
	// The order: base's checks as the moving side holds them.
	src := tm
	if !tmoved {
		src = om
	}
	target := orderOf(src) // target[k] = the base index that stands k-th
	if omoved && tmoved && !equalInts(orderOf(om), orderOf(tm)) {
		keep("the order of the checks", checkOrderLines(be, om), checkOrderLines(be, tm), true)
	}
	reorder := func(d *mergeDoc, lines []string, entries [][]string, match []int) {
		pre, _ := keyed(lines, isItem)
		_, tail := trimBlank(entries[len(entries)-1])
		used := make([]bool, len(entries))
		var out []string
		newPos := make([]int, len(entries)) // old index -> new index
		k := 0
		out = append(out, pre...)
		for _, bi := range target {
			j := match[bi]
			used[j] = true
			newPos[j] = k
			out = append(out, itemOnly(entries[j])...)
			k++
		}
		for j := range entries {
			if !used[j] {
				newPos[j] = k
				out = append(out, itemOnly(entries[j])...)
				k++
			}
		}
		d.sections["Acceptance"] = append(out, tail...)
		follow := func(old int) int {
			if old >= 1 && old <= len(newPos) {
				return newPos[old-1] + 1
			}
			return old
		}
		renumberChecks(d, follow)
	}
	identity := make([]int, len(be))
	for i := range identity {
		identity[i] = i
	}
	// Question heads open in any doc are renumbered in all three, so one
	// question reads the same in each before they are merged.
	open := openQuestionNumbers(b, o, t)
	b.renumberOnly, o.renumberOnly, t.renumberOnly = open, open, open
	reorder(b, bl, be, identity)
	reorder(o, ol, oe, om)
	reorder(t, tl, te, tm)
}

var checkTextRe = regexp.MustCompile(`^- \[[ xX]\] (.*)$`)

// checkKey is a check's text: its first line without the box, and without
// the strike-through a struck check wears.
func checkKey(entry []string) string {
	first := strings.TrimSpace(strings.TrimRight(entry[0], "\r\n"))
	m := checkTextRe.FindStringSubmatch(first)
	if m == nil {
		return first
	}
	s := m[1]
	if strings.HasPrefix(s, "~~") {
		if i := strings.Index(s[2:], "~~"); i >= 0 {
			return s[2 : 2+i]
		}
	}
	return s
}

// matchChecks finds base's checks in a side: match[i] is the side's index of
// base's i-th check, equal texts matched in the order they stand. ok is
// false when a check of base is not found or the side has fewer.
func matchChecks(base, side [][]string) (match []int, ok bool) {
	if len(side) < len(base) {
		return nil, false
	}
	at := map[string][]int{}
	for j, e := range side {
		k := checkKey(e)
		at[k] = append(at[k], j)
	}
	next := map[string]int{}
	for _, e := range base {
		k := checkKey(e)
		if next[k] >= len(at[k]) {
			return nil, false
		}
		match = append(match, at[k][next[k]])
		next[k]++
	}
	return match, true
}

func increasing(m []int) bool {
	for i := 1; i < len(m); i++ {
		if m[i] < m[i-1] {
			return false
		}
	}
	return true
}

// orderOf lists base's indexes in the order the side holds them.
func orderOf(match []int) []int {
	idx := make([]int, len(match))
	for i := range idx {
		idx[i] = i
	}
	// insertion sort by side position (the lists are short)
	for i := 1; i < len(idx); i++ {
		for j := i; j > 0 && match[idx[j]] < match[idx[j-1]]; j-- {
			idx[j], idx[j-1] = idx[j-1], idx[j]
		}
	}
	return idx
}

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func checkOrderLines(base [][]string, match []int) []string {
	var out []string
	for n, bi := range orderOf(match) {
		out = append(out, strconv.Itoa(n+1)+". "+checkKey(base[bi])+"\n")
	}
	return out
}

// openQuestionNumbers is the numbers of the questions open in any doc.
func openQuestionNumbers(docs ...*mergeDoc) map[int]bool {
	open := map[int]bool{}
	for _, d := range docs {
		for _, q := range parseQuestions(d.sections[QuestionsSection]) {
			if q.Open() {
				open[q.N] = true
			}
		}
	}
	return open
}

var (
	headCheckRe = regexp.MustCompile(`\(check (\d+)([,)])`)
	fieldNumRe  = regexp.MustCompile(`"?(\d+)"?`)
)

// renumberChecks rewrites, in d, the check numbers that name a check by its
// place: the head of each question in d.renumberOnly, asked_check and
// waiting_ask_check.
func renumberChecks(d *mergeDoc, follow func(int) int) {
	if lines, ok := d.sections[QuestionsSection]; ok {
		out := append([]string(nil), lines...)
		for i, l := range out {
			raw := strings.TrimRight(l, "\r\n")
			m := questionHead().FindStringSubmatch(raw)
			if m == nil {
				continue
			}
			if n, _ := strconv.Atoi(m[2]); !d.renumberOnly[n] {
				continue
			}
			head := headCheckRe.ReplaceAllStringFunc(raw, func(s string) string {
				sub := headCheckRe.FindStringSubmatch(s)
				c, _ := strconv.Atoi(sub[1])
				return "(check " + strconv.Itoa(follow(c)) + sub[2]
			})
			out[i] = head + l[len(raw):]
		}
		d.sections[QuestionsSection] = out
	}
	for _, k := range []string{"asked_check", "waiting_ask_check"} {
		raw, ok := d.fm[k]
		if !ok || len(raw) != 1 {
			continue
		}
		line := strings.TrimRight(raw[0], "\r\n")
		if i := strings.Index(line, ":"); i >= 0 {
			v := strings.TrimSpace(line[i+1:])
			if m := fieldNumRe.FindStringSubmatch(v); m != nil && m[0] == v {
				c, _ := strconv.Atoi(m[1])
				d.fm[k] = []string{line[:i+1] + " " + strings.Replace(v, m[1], strconv.Itoa(follow(c)), 1) + raw[0][len(line):]}
			}
		}
	}
}
