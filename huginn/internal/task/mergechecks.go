package task

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// mergeChecks merges the acceptance section of the three documents in one
// step (sz4vk6), before the other sections are merged, and writes the result
// into all three so mergeItems then finds nothing left to decide.
//
// Each side's checks are first paired with base's: by text (without the
// strike-through and without the wrapping hug task promote gives), then the
// ones left over in the order they stand. A side with fewer checks than base
// is left to mergeItems. A pair is merged as one value (a conflict: the
// board's, ours in a note). The list is then written in one order: the whole
// order of the side that moved base's checks (the board's when both did, with
// ours kept in a note) with its added checks in place; the other side's added
// checks go after the check that stood before them, behind the added checks
// already there. From each side's old number to the new number follows the
// map the questions need: the open questions' "check N", asked_check and
// waiting_ask_check are rewritten in every doc, moved or not.
func alignChecks(b, o, t *mergeDoc, keep func(string, []string, []string, bool)) {
	bl, ok1 := b.sections["Acceptance"]
	ol, ok2 := o.sections["Acceptance"]
	tl, ok3 := t.sections["Acceptance"]
	if !(ok1 && ok2 && ok3) {
		return
	}
	bpre, be := keyed(bl, isItem)
	opre, oe := keyed(ol, isItem)
	tpre, te := keyed(tl, isItem)
	if len(be) == 0 || len(oe) < len(be) || len(te) < len(be) {
		return
	}
	om, tm := pairChecks(be, oe), pairChecks(be, te)
	oseq, tseq := sideSeq(om, len(oe)), sideSeq(tm, len(te))
	omoved, tmoved := !baseIncreasing(oseq), !baseIncreasing(tseq)
	prim, sec, pm, sm, primT := tseq, oseq, tm, om, true
	if omoved && !tmoved {
		prim, sec, pm, sm, primT = oseq, tseq, om, tm, false
	}
	if omoved && tmoved && !equalInts(baseOrder(oseq), baseOrder(tseq)) {
		keep("the order of the checks", checkOrderLines(be, oseq), checkOrderLines(be, tseq), true)
	}
	// An entry holds the index of one check in base, ours and theirs (-1: absent).
	type ent struct{ b, o, t int }
	set := func(e *ent, primary bool, j int) {
		if primary == primT {
			e.t = j
		} else {
			e.o = j
		}
	}
	secIdx := func(e ent) int {
		if primT {
			return e.o
		}
		return e.t
	}
	var merged []ent
	for _, x := range prim {
		e := ent{-1, -1, -1}
		if x >= 0 {
			e.b = x
			set(&e, true, pm[x])
			set(&e, false, sm[x])
		} else {
			set(&e, true, -1-x)
		}
		merged = append(merged, e)
	}
	for i, x := range sec {
		if x >= 0 {
			continue
		}
		at, skip := -1, false
		if !baseFollows(sec[i+1:]) { // nothing of base after it: it stands last
			at = len(merged) - 1
		} else if i > 0 {
			prev := sec[i-1]
			want := -1 - prev
			if prev >= 0 {
				want, skip = sm[prev], true
			}
			for k, e := range merged {
				if secIdx(e) == want {
					at = k
				}
			}
		} else {
			skip = true
		}
		if skip { // behind the primary's added checks that follow the anchor
			for at+1 < len(merged) && merged[at+1].b < 0 && secIdx(merged[at+1]) < 0 {
				at++
			}
		}
		e := ent{-1, -1, -1}
		set(&e, false, -1-x)
		merged = append(merged, ent{})
		copy(merged[at+2:], merged[at+1:])
		merged[at+1] = e
	}
	// The merged list: each entry one value.
	nl := t.newline
	lines := func(x []string) []string {
		out := append([]string(nil), itemOnly(x)...)
		if n := len(out); n > 0 && !strings.HasSuffix(out[n-1], "\n") {
			out[n-1] += nl
		}
		return out
	}
	pre, c := pick3(bpre, opre, tpre, true, true, true)
	if c {
		keep("the text above the acceptance items", opre, tpre, true)
	}
	var out []string
	out = append(out, pre...)
	nb, no, nt := make([]int, len(be)+1), make([]int, len(oe)+1), make([]int, len(te)+1)
	for k, e := range merged {
		if e.b >= 0 {
			nb[e.b+1] = k + 1
		}
		if e.o >= 0 {
			no[e.o+1] = k + 1
		}
		if e.t >= 0 {
			nt[e.t+1] = k + 1
		}
		var bv, ov, tv []string
		if e.b >= 0 {
			bv = lines(be[e.b])
		}
		if e.o >= 0 {
			ov = lines(oe[e.o])
		}
		if e.t >= 0 {
			tv = lines(te[e.t])
		}
		switch {
		case e.b < 0 && e.o >= 0:
			out = append(out, ov...)
		case e.b < 0:
			out = append(out, tv...)
		default:
			v, c := pick3(bv, ov, tv, true, true, true)
			if c {
				keep(fmt.Sprintf("check %d", k+1), ov, tv, true)
			}
			out = append(out, v...)
		}
	}
	_, tail := trimBlank(te[len(te)-1])
	out = append(out, tail...)
	open := openQuestionNumbers(b, o, t)
	b.renumberOnly, o.renumberOnly, t.renumberOnly = open, open, open
	renumberChecks(b, func(n int) int { return mapNum(nb, n) })
	renumberChecks(o, func(n int) int { return mapNum(no, n) })
	renumberChecks(t, func(n int) int { return mapNum(nt, n) })
	b.sections["Acceptance"], o.sections["Acceptance"], t.sections["Acceptance"] = out, out, out
}

func mapNum(m []int, n int) int {
	if n >= 1 && n < len(m) && m[n] > 0 {
		return m[n]
	}
	return n
}

// pairChecks pairs each of base's checks with one of a side's: by text,
// then what is left over in the order it stands. match[i] is the side's
// index for base's i-th check.
func pairChecks(base, side [][]string) []int {
	match := make([]int, len(base))
	used := make([]bool, len(side))
	at := map[string][]int{}
	for j, e := range side {
		k := checkKey(e)
		at[k] = append(at[k], j)
	}
	for i, e := range base {
		match[i] = -1
		k := checkKey(e)
		if l := at[k]; len(l) > 0 {
			match[i], at[k] = l[0], l[1:]
			used[match[i]] = true
		}
	}
	j := 0
	for i := range match {
		if match[i] >= 0 {
			continue
		}
		for used[j] {
			j++
		}
		match[i], used[j] = j, true
	}
	return match
}

// sideSeq is the side's checks in order: a base index, or -1-j for its j-th
// check that base has no pair for.
func sideSeq(match []int, n int) []int {
	at := map[int]int{}
	for i, j := range match {
		at[j] = i
	}
	out := make([]int, n)
	for j := range out {
		if i, ok := at[j]; ok {
			out[j] = i
		} else {
			out[j] = -1 - j
		}
	}
	return out
}

func baseFollows(seq []int) bool {
	for _, x := range seq {
		if x >= 0 {
			return true
		}
	}
	return false
}

func baseOrder(seq []int) []int {
	var out []int
	for _, x := range seq {
		if x >= 0 {
			out = append(out, x)
		}
	}
	return out
}

func baseIncreasing(seq []int) bool {
	o := baseOrder(seq)
	for i := 1; i < len(o); i++ {
		if o[i] < o[i-1] {
			return false
		}
	}
	return true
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
			s = s[2 : 2+i]
		}
	}
	// hug task promote wraps the text: "done when task:X is done (TEXT)".
	if i := strings.Index(s, " is done ("); i > 0 && strings.HasSuffix(s, ")") {
		s = s[i+len(" is done (") : len(s)-1]
	}
	return s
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

func checkOrderLines(base [][]string, seq []int) []string {
	var out []string
	for n, bi := range baseOrder(seq) {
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
