package task

import (
	"regexp"
	"strings"
)

// Siblings of a bug (d4tcja). A bug is fixed as a family: when a bug is
// handed to review its author names a word of the fault, hug searches the
// branch for it and writes what it found as one History line:
//
//	- 2026-12-26T10:00 siblings of WORD at abc1234: 7 hits in 4 files, 2 of the files changed here; not changed: a.go:12 (+1 more)
//	- 2026-12-26T10:00 siblings: none, WHY
//	- 2026-12-26T10:00 siblings asked
//
// "siblings asked" is hug's own line: it asked once and does not ask again.

// SiblingsAsked is the History line hug writes when it has asked for the
// siblings of a bug's fix.
const SiblingsAsked = "siblings asked"

var siblingsLine = regexp.MustCompile(`^- \S+ (siblings(?: of | asked|: none).*)$`)

// Siblings is the newest siblings line of d ("siblings of ...", "siblings:
// none, ..."), "" when there is none, and whether hug has asked for it.
func (d *Document) Siblings() (line string, asked bool) {
	h := d.historyLines()
	for i := len(h) - 1; i >= 0; i-- {
		m := siblingsLine.FindStringSubmatch(strings.TrimRight(h[i], "\r\n"))
		if m == nil {
			continue
		}
		if m[1] == SiblingsAsked {
			asked = true
			continue
		}
		if line == "" {
			line = m[1]
		}
	}
	return line, asked
}

// AddSiblings writes line, the siblings search of the bug ref, to History.
func (s *Store) AddSiblings(ref, line string) (Result, error) {
	d, _, e := s.load(ref)
	if e != nil {
		return Result{}, e
	}
	d.History(stamp() + " " + strings.TrimSpace(line))
	return s.finish(d, true)
}

// AskSiblings records that hug asked for the siblings of ref's fix.
func (s *Store) AskSiblings(ref string) (Result, error) {
	return s.AddSiblings(ref, SiblingsAsked)
}
